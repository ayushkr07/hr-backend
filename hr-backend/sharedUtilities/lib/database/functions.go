package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"hr-backend/sharedUtilities/lib/utils"
	"hr-backend/sharedUtilities/tracing"
	"io"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"

	_ "github.com/godror/godror"
	"github.com/newrelic/go-agent/v3/newrelic"
)

// DataRow structure to hold the query result
type DataRowStore struct {
	GridRank        int
	UntouchedHTLead int
	TodAppt         int
	WelMeet         int
	TodRem          int
	PenRen          int
	Segment         int
	BDConnect       int
	BuyLeadActive   int
}

// SelectQuerySql function to execute sql queries
func SelectQuerySql(sqlConnection *sql.DB, query string, params []interface{}, timeout time.Duration, newRelicData map[string]interface{}, txn *newrelic.Transaction) ([]map[string]string, error) {
	defer utils.PanicHandler(true, false, "Panic Encountered in SelectQuerySql function.")
	finalResult := make([]map[string]string, 0)
	var err error
	var result *sql.Rows
	newRelicProduct := newrelic.DatastorePostgres

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	if strings.ToLower(utils.InterfaceToString(newRelicData["dbName"])) == "main" {
		newRelicProduct = newrelic.DatastoreOracle
	}
	seg := txn.StartSegment(utils.InterfaceToString(newRelicData["segment"]))
	ds := &newrelic.DatastoreSegment{
		StartTime:          txn.StartSegmentNow(),
		Operation:          "SELECT",
		Product:            newRelicProduct,
		Collection:         utils.InterfaceToString(newRelicData["collection"]),
		ParameterizedQuery: query,
	}
	result, err = sqlConnection.QueryContext(ctx, query, params...)
	ds.End()
	seg.End()
	if err != nil {
		return finalResult, err
	}
	defer result.Close()
	cols, _ := result.Columns()

	for result.Next() {
		data := make(map[string]interface{})
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i := range columns {
			columnPointers[i] = &columns[i]
		}
		err := result.Scan(columnPointers...)
		if err != nil {
			fmt.Println(err.Error())
		}
		for i, colName := range cols {
			data[colName] = columns[i]
		}
		data_temp := utils.MapStringInterfaceToMapStringString(data)
		finalResult = append(finalResult, data_temp)
	}
	return finalResult, err
}

// returns data as []interface{} to handle byte arrays
func GenericSelectQuerySql(sqlConnection *sql.DB, query string, params []interface{}, timeout time.Duration, newRelicData map[string]interface{}, txn *newrelic.Transaction) ([]interface{}, error) {
	defer utils.PanicHandler(true, false, "Panic Encountered in SelectQuerySql function.")
	all_data := make([]interface{}, 0)
	var err error
	var result *sql.Rows
	newRelicProduct := newrelic.DatastorePostgres

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	if strings.ToLower(utils.InterfaceToString(newRelicData["dbName"])) == "main" {
		newRelicProduct = newrelic.DatastoreOracle
	}
	seg := txn.StartSegment(utils.InterfaceToString(newRelicData["segment"]))
	ds := &newrelic.DatastoreSegment{
		StartTime:          txn.StartSegmentNow(),
		Operation:          "SELECT",
		Product:            newRelicProduct,
		Collection:         utils.InterfaceToString(newRelicData["collection"]),
		ParameterizedQuery: query,
	}

	result, err = sqlConnection.QueryContext(ctx, query, params...)

	ds.End()
	seg.End()
	if err != nil {
		return all_data, err
	}
	defer result.Close()
	cols, _ := result.Columns()

	for result.Next() {
		data := make(map[string]interface{})
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i := range columns {
			columnPointers[i] = &columns[i]
		}
		err := result.Scan(columnPointers...)
		if err != nil {
			fmt.Println(err.Error())
		}
		for i, colName := range cols {
			data[colName] = columns[i]
		}
		all_data = append(all_data, data)
	}
	return all_data, err
}

// ExecuteQuerySql function to execute sql queries
func ExecuteQuerySql(sqlConnection *sql.DB, query string, params []interface{}, returningIdRequired bool, timeout time.Duration, newRelicData map[string]interface{}, txn *newrelic.Transaction, isPG ...bool) (int64, error) {
	defer utils.PanicHandler(true, false, "Panic Encountered in ExecuteQuerySql function.")
	var PgDB bool
	for _, val := range isPG {
		PgDB = val
	}
	if PgDB {
		returningIdRequired = false
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()
	var id int64 = 0
	newRelicProduct := newrelic.DatastorePostgres
	if returningIdRequired && !PgDB {
		outparam := sql.Out{Dest: &id}
		params = append(params, outparam)
	}
	if strings.ToLower(utils.InterfaceToString(newRelicData["dbName"])) == "main" {
		newRelicProduct = newrelic.DatastoreOracle
	}
	if strings.ToLower(utils.InterfaceToString(newRelicData["dbName"])) == "csl_db" {
		newRelicProduct = newrelic.DatastorePostgres
	}
	seg := txn.StartSegment(utils.InterfaceToString(newRelicData["segment"]))
	ds := &newrelic.DatastoreSegment{
		StartTime:          txn.StartSegmentNow(),
		Operation:          utils.InterfaceToString(newRelicData["operation"]),
		Product:            newRelicProduct,
		Collection:         utils.InterfaceToString(newRelicData["collection"]),
		ParameterizedQuery: query,
	}
	var pgResult *sql.Row
	var result sql.Result
	var err error
	if PgDB {
		pgResult = sqlConnection.QueryRowContext(ctx, query, params...)
	} else {
		result, err = sqlConnection.ExecContext(ctx, query, params...)
	}
	ds.End()
	seg.End()
	if PgDB {
		err = pgResult.Scan(&id)
	}
	if err != nil {
		return 0, err
	}
	if !returningIdRequired && !PgDB {
		returningId, err := result.RowsAffected()
		return returningId, err
	} else {
		return id, err
	}
}

func ExecuteProcedureWithRefcursorPG(pgparams []interface{}, pgquery string, db *sql.DB, txn *newrelic.Transaction, newRelicData map[string]interface{}) ([]map[string]interface{}, error) {
	defer utils.PanicHandler(true, false, "Panic Encountered in ExecuteProcedureWithRefcursorPGV2 function.")
	finalOutput := make([]map[string]interface{}, 0)
	var err error

	newRelicProduct := newrelic.DatastorePostgres
	if strings.ToLower(utils.InterfaceToString(newRelicData["dbName"])) == "main" {
		newRelicProduct = newrelic.DatastoreOracle
	}

	_, err = db.Exec("BEGIN;")
	if err != nil {
		return finalOutput, err
	}

	stmt, err := db.Prepare(pgquery)

	seg := txn.StartSegment(utils.InterfaceToString(newRelicData["segment"]))
	ds := &newrelic.DatastoreSegment{
		StartTime:          txn.StartSegmentNow(),
		Operation:          utils.InterfaceToString(newRelicData["operation"]),
		Product:            newRelicProduct,
		Collection:         utils.InterfaceToString(newRelicData["collection"]),
		ParameterizedQuery: pgquery,
	}

	if err != nil {
		_, _ = db.Exec("ROLLBACK;")
		return finalOutput, err
	}
	_, err = stmt.Exec(pgparams...)
	if err != nil {
		_, _ = db.Exec("ROLLBACK;")
		return finalOutput, err
	}

	var result *sql.Rows
	var Fetcherr error

	result, Fetcherr = db.Query("FETCH ALL FROM out_cur;")

	if Fetcherr != nil {
		_, _ = db.Exec("ROLLBACK;")
		return finalOutput, Fetcherr
	}
	defer result.Close()
	ds.End()
	seg.End()

	columns, err := result.Columns()

	if err != nil {
		return finalOutput, err
	}

	colCount := len(columns)

	for result.Next() {
		output := make(map[string]interface{}, colCount)
		pointers := make([]interface{}, colCount)
		containers := make([]sql.NullString, colCount)
		for i := range containers {
			pointers[i] = &containers[i]
		}

		err := result.Scan(pointers...)

		if err != nil {
			return finalOutput, err
		}

		for j := range columns {
			output[columns[j]] = containers[j].String
		}

		finalOutput = append(finalOutput, output)

	}

	_, err = db.Exec("COMMIT;")

	if err != nil {
		return finalOutput, err
	}
	return finalOutput, nil
}

func ExecuteProcedureWithRefcursorPGV1(pgparams []interface{}, pgquery string, db *sql.DB, txn *newrelic.Transaction, newRelicData map[string]interface{}, cursorname string) ([]map[string]interface{}, error) {
	defer utils.PanicHandler(true, false, "Panic Encountered in ExecuteProcedureWithRefcursorPGV1 function.")
	finalOutput := make([]map[string]interface{}, 0)
	var err error

	newRelicProduct := newrelic.DatastorePostgres
	if strings.ToLower(utils.InterfaceToString(newRelicData["dbName"])) == "main" {
		newRelicProduct = newrelic.DatastoreOracle
	}

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel() // Ensure the context is cancelled to free up resources

	txOptions := &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  true,
	}

	txt, err := db.BeginTx(ctx, txOptions)
	if err != nil {
		fmt.Println("Error BeginTx:", err)
		return finalOutput, err
	}

	stmt, err := txt.Prepare(pgquery)
	if err != nil {
		fmt.Println("Error Prepare:", err)
		txt.Rollback()
		return finalOutput, err
	}

	fmt.Println("stmt " + cursorname + ";")

	// defer stmt.Close() // Close prepared statement after use

	seg := txn.StartSegment(utils.InterfaceToString(newRelicData["segment"]))
	ds := &newrelic.DatastoreSegment{
		StartTime:          txn.StartSegmentNow(),
		Operation:          utils.InterfaceToString(newRelicData["operation"]),
		Product:            newRelicProduct,
		Collection:         utils.InterfaceToString(newRelicData["collection"]),
		ParameterizedQuery: pgquery,
	}

	if err != nil {
		txt.Rollback()
		return finalOutput, err
	}
	_, err = stmt.Exec(pgparams...)
	if err != nil {
		txt.Rollback()
		fmt.Println("Error Exec:", err)
		return finalOutput, err
	}

	var result *sql.Rows
	var Fetcherr error

	fetchstatement := "FETCH ALL FROM " + cursorname + ";"

	result, Fetcherr = txt.Query(fetchstatement)

	fmt.Println(fetchstatement)

	if Fetcherr != nil {
		txt.Rollback()
		fmt.Println(Fetcherr.Error(), cursorname)
		return finalOutput, Fetcherr
	}
	defer result.Close()
	ds.End()
	seg.End()

	columns, err := result.Columns()

	if err != nil {
		return finalOutput, err
	}

	colCount := len(columns)

	for result.Next() {
		output := make(map[string]interface{}, colCount)
		pointers := make([]interface{}, colCount)
		containers := make([]sql.NullString, colCount)
		for i := range containers {
			pointers[i] = &containers[i]
		}

		err := result.Scan(pointers...)

		if err != nil {
			return finalOutput, err
		}

		for j := range columns {
			output[columns[j]] = containers[j].String
		}

		finalOutput = append(finalOutput, output)

	}

	// Explicitly close the cursor
	_, closeErr := txt.Exec("CLOSE " + cursorname + ";")
	if closeErr != nil {
		txt.Rollback()
		fmt.Println("Error closing cursor:", closeErr)
		return finalOutput, err
	}

	fmt.Println("CLOSE " + cursorname + ";")

	err = txt.Commit()

	fmt.Println("COMMIT " + cursorname + ";")

	if err != nil {
		return finalOutput, err
	}
	return finalOutput, nil
}

func ExecuteQueryPg(dbConnection *sql.DB, query string, params []interface{}, returnColumns []string, timeout int, newRelicData map[string]interface{}, txn *newrelic.Transaction) ([]map[string]string, error) {
	defer utils.PanicHandler(true, false, "Panic Encountered in ExecuteQueryPg function.")
	var err error
	data := make([]map[string]string, 0)
	newRelicProduct := newrelic.DatastorePostgres

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()
	var rows *sql.Rows

	seg := txn.StartSegment(utils.InterfaceToString(newRelicData["segment"]))
	ds := &newrelic.DatastoreSegment{
		StartTime:          txn.StartSegmentNow(),
		Operation:          "SELECT",
		Product:            newRelicProduct,
		Collection:         utils.InterfaceToString(newRelicData["collection"]),
		ParameterizedQuery: query,
	}
	if returnColumns != nil {
		rows, err = dbConnection.QueryContext(ctx, query, params...)
	} else {
		_, err = dbConnection.ExecContext(ctx, query, params...)
		return data, err
	}
	ds.End()
	seg.End()

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		result := make(map[string]interface{})
		values := make([]interface{}, len(columns))
		valuePointers := make([]interface{}, len(columns))
		for i := range columns {
			valuePointers[i] = &values[i]
		}
		if err := rows.Scan(valuePointers...); err != nil {
			return nil, err
		}
		for i, col := range columns {
			if b, ok := values[i].([]byte); ok {
				result[col] = string(b)
			} else {
				result[col] = values[i]
			}
		}
		data_temp := utils.MapStringInterfaceToMapStringString(result)
		data = append(data, data_temp)
	}

	return data, nil
}

func ExecuteQueryPginterface(dbConnection *sql.DB, query string, params []interface{}, returnColumns []string, timeout int, newRelicData map[string]interface{}, txn *newrelic.Transaction) ([]map[string]interface{}, error) {
	defer utils.PanicHandler(true, false, "Panic Encountered in ExecuteQueryPg function.")
	var err error
	data := make([]map[string]interface{}, 0)
	newRelicProduct := newrelic.DatastorePostgres

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	var rows *sql.Rows
	seg := txn.StartSegment(utils.InterfaceToString(newRelicData["segment"]))
	ds := &newrelic.DatastoreSegment{
		StartTime:          txn.StartSegmentNow(),
		Operation:          "SELECT",
		Product:            newRelicProduct,
		Collection:         utils.InterfaceToString(newRelicData["collection"]),
		ParameterizedQuery: query,
	}

	// Execute query and handle the result based on returnColumns
	if returnColumns != nil {
		rows, err = dbConnection.QueryContext(ctx, query, params...)
	} else {
		_, err = dbConnection.ExecContext(ctx, query, params...)
		return data, err
	}
	ds.End()
	seg.End()

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		result := make(map[string]interface{})
		values := make([]interface{}, len(columns))
		valuePointers := make([]interface{}, len(columns))

		// Create appropriate pointers for each column value
		for i := range columns {
			valuePointers[i] = &values[i]
		}

		// Scan the row data into the pointers
		if err := rows.Scan(valuePointers...); err != nil {
			return nil, err
		}

		// Process each column value
		for i, col := range columns {
			val := values[i]
			switch v := val.(type) {
			case []byte:
				result[col] = string(v) // If it's []byte, convert to string
			case nil:
				result[col] = nil // Handle NULL as nil
			default:
				result[col] = v // Preserve other types (int, float, etc.)
			}
		}

		// Map the result and append to data
		// data_temp := utils.MapStringInterfaceToMapStringString(result)
		data = append(data, result)
	}

	return data, nil
}

func ExecProcOracle(sqlConnection *sql.DB, query string, params map[string]interface{}, returnCursorBinds []string, timeout time.Duration, newRelicData map[string]interface{}, txn *newrelic.Transaction) ([]map[string]interface{}, error) {
	defer utils.PanicHandler(true, false, "Panic Encountered in SelectQuerySql function.")
	finalResult := make([]map[string]interface{}, 0)
	var err error
	cursors := make([]driver.Rows, len(returnCursorBinds))
	newRelicProduct := newrelic.DatastorePostgres

	var bind []interface{}
	for key, value := range params {
		bind = append(bind, sql.Named(key, value))
	}
	if len(returnCursorBinds) > 0 {
		for i := range returnCursorBinds {
			bind = append(bind, sql.Named(returnCursorBinds[i], sql.Out{Dest: &cursors[i]}))
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()
	if strings.ToLower(utils.InterfaceToString(newRelicData["dbName"])) == "main" {
		newRelicProduct = newrelic.DatastoreOracle
	}
	seg := txn.StartSegment(utils.InterfaceToString(newRelicData["segment"]))
	ds := &newrelic.DatastoreSegment{
		StartTime:          txn.StartSegmentNow(),
		Operation:          "PROCEDURE",
		Product:            newRelicProduct,
		Collection:         utils.InterfaceToString(newRelicData["collection"]),
		ParameterizedQuery: query,
	}
	_, err = sqlConnection.ExecContext(ctx, query, bind...)
	ds.End()
	seg.End()
	if err != nil {
		return finalResult, err
	}

	for i := 0; i < len(cursors); i++ {
		cols := cursors[i].Columns()
		tempReslt := make([]driver.Value, len(cols))
		for {
			err = cursors[i].Next(tempReslt)
			if err == io.EOF {
				break
			} else if err != nil {
				break
			}
			data := make(map[string]interface{})
			columns := make([]interface{}, len(cols))
			columnPointers := make([]interface{}, len(cols))
			for i := range columns {
				columnPointers[i] = &columns[i]
			}
			for i, colName := range cols {
				data[colName] = tempReslt[i]
			}
			finalResult = append(finalResult, data)
		}
	}

	return finalResult, nil
}

func BuildselectQueryNew(tableName string, columns []string, columnAlias []string, conditions map[string]interface{}) (string, []interface{}) {
	defer utils.PanicHandler(true, false, "Panic Encountered in BuildselectQueryNew function.")

	var columnsWithAliases []string
	if len(columns) == len(columnAlias) {
		var count = len(columns)
		for i := 0; i < count; i++ {
			columnsWithAliases = append(columnsWithAliases, fmt.Sprintf(`%s AS "%s"`, columns[i], strings.ToUpper(columnAlias[i])))
		}
	} else if len(columns) > 0 {
		for _, val := range columns {
			columnsWithAliases = append(columnsWithAliases, fmt.Sprintf(`%s AS "%s"`, val, strings.ToUpper(val)))
		}
	} else {
		columnsWithAliases = append(columnsWithAliases, "*")
	}

	query := fmt.Sprintf(`SELECT %s FROM %s`, strings.Join(columnsWithAliases, ", "), tableName)
	var values []interface{}

	if len(conditions) > 0 {
		conditionsList := []string{}
		count := 1
		for column, value := range conditions {

			if value == "" || value == int64(0) {
				continue
			}
			conditionsList = append(conditionsList, fmt.Sprintf(`%s = :`+column, column))
			values = append(values, value)
			count = count + 1
		}

		query += fmt.Sprintf(" WHERE %s", strings.Join(conditionsList, " AND "))
	}

	return query, values
}

func BuildselectQuery(tableName string, columns []string, conditions map[string]interface{}) (string, []interface{}) {

	var columnsWithAliases []string
	for _, val := range columns {
		columnsWithAliases = append(columnsWithAliases, fmt.Sprintf(`%s AS "%s"`, val, strings.ToUpper(val)))
	}

	query := fmt.Sprintf(`SELECT %s FROM %s`, strings.Join(columnsWithAliases, ", "), tableName)
	var values []interface{}

	if len(conditions) > 0 {
		conditionsList := []string{}
		count := 1
		for column, value := range conditions {

			if value == "" || value == int64(0) {
				continue
			}
			conditionsList = append(conditionsList, fmt.Sprintf(`%s = $`+strconv.Itoa(count), column))
			values = append(values, value)
			count = count + 1
		}

		query += fmt.Sprintf(" WHERE %s", strings.Join(conditionsList, " AND "))
	}

	return query, values
}

func ExecuteQueryPgWithGlidMap(dbConnection *sql.DB, query string, params []interface{}, returnColumns []string, timeout int, flag int, newRelicData map[string]interface{}, txn *newrelic.Transaction) (map[string]map[string]string, error) {
	defer utils.PanicHandler(true, false, "Panic Encountered in ExecuteQueryPgWithGlidMap function.")
	var err error
	var glidValue string
	var exists bool
	data := make(map[string]map[string]string)
	newRelicProduct := newrelic.DatastorePostgres

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()
	var rows *sql.Rows

	seg := txn.StartSegment(utils.InterfaceToString(newRelicData["segment"]))
	ds := &newrelic.DatastoreSegment{
		StartTime:          txn.StartSegmentNow(),
		Operation:          "SELECT",
		Product:            newRelicProduct,
		Collection:         utils.InterfaceToString(newRelicData["collection"]),
		ParameterizedQuery: query,
	}
	if returnColumns != nil {
		rows, err = dbConnection.QueryContext(ctx, query, params...)
	} else {
		_, err = dbConnection.ExecContext(ctx, query, params...)
		return data, err
	}
	ds.End()
	seg.End()

	if err != nil {
		if err == context.DeadlineExceeded {
			return nil, errors.New("context timed out")
		} else if strings.Contains(err.Error(), "pq: canceling statement") {
			return nil, errors.New("query timed out")
		} else if strings.Contains(err.Error(), "pq: canceling statement due to statement timeout") {
			return nil, errors.New("query timed out")
		} else if strings.Contains(err.Error(), "statement timeout") {
			return nil, errors.New("query timed out")
		} else {
			return nil, err
		}
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		if err == context.DeadlineExceeded {
			return nil, errors.New("context timed out")
		} else if strings.Contains(err.Error(), "pq: canceling statement") {
			return nil, errors.New("query timed out")
		} else if strings.Contains(err.Error(), "pq: canceling statement due to statement timeout") {
			return nil, errors.New("query timed out")
		} else if strings.Contains(err.Error(), "statement timeout") {
			return nil, errors.New("query timed out")
		} else {
			return nil, err
		}
	}

	for rows.Next() {
		result := make(map[string]interface{})
		values := make([]interface{}, len(columns))
		valuePointers := make([]interface{}, len(columns))
		for i := range columns {
			valuePointers[i] = &values[i]
		}
		if err := rows.Scan(valuePointers...); err != nil {
			return nil, err
		}
		for i, col := range columns {
			if b, ok := values[i].([]byte); ok {
				result[col] = string(b)
			} else {
				result[col] = values[i]
			}
		}
		dataTemp := utils.MapStringInterfaceToMapStringString(result)
		if flag == 1 {
			glidValue, exists = dataTemp["glusr_usr_id"]
		} else {
			glidValue, exists = dataTemp["sts_fk_glusr_id"]
		}
		if !exists {
			return nil, fmt.Errorf("glid column not found in result set")
		}
		data[glidValue] = dataTemp
	}

	return data, nil
}

// Function to execute query and store results in []DataRow
func ExecuteQueryPgWithDataRow(dbConnection *sql.DB, query string, params []interface{}, timeout int, newRelicData map[string]interface{}, txn *newrelic.Transaction) ([]DataRowStore, error) {

	newRelicProduct := newrelic.DatastorePostgres
	// Create a context with a timeout
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()
	seg := txn.StartSegment(utils.InterfaceToString(newRelicData["segment"]))
	ds := &newrelic.DatastoreSegment{
		StartTime:          txn.StartSegmentNow(),
		Operation:          "SELECT",
		Product:            newRelicProduct,
		Collection:         utils.InterfaceToString(newRelicData["collection"]),
		ParameterizedQuery: query,
	}
	// Execute the query
	rows, err := dbConnection.QueryContext(ctx, query, params...)
	ds.End()
	seg.End()

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Prepare a slice to store the DataRow structs
	var dataRows []DataRowStore

	// Iterate through the rows
	for rows.Next() {
		var row DataRowStore

		// Scan the result into the DataRow struct
		err := rows.Scan(&row.GridRank, &row.UntouchedHTLead, &row.TodAppt, &row.WelMeet, &row.TodRem, &row.PenRen, &row.Segment, &row.BDConnect, &row.BuyLeadActive)
		if err != nil {
			return nil, err
		}

		// Append the row to the slice
		dataRows = append(dataRows, row)
	}

	// Check for any errors encountered during iteration
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return dataRows, nil
}

func GetData(tableName string, columns []string, conditions map[string]interface{}, txn *newrelic.Transaction, segmentName string) ([]map[string]string, string) {
	defer utils.PanicHandler(true, false, "Panic Encountered in GetData function.")

	Result := []map[string]string{}
	Connectionseg := txn.StartSegment("Database Connection")

	mainConnection, dbConnErr := GetDatabaseConnection("mainpg")
	if dbConnErr != nil {
		utils.SendErrAlerts(dbConnErr, "Main postgres db Connection error in "+segmentName+" func")
		return Result, "Error in GetDatabaseConnection: " + dbConnErr.Error()
	}
	Connectionseg.End()

	buildquery := txn.StartSegment("buildquery")
	query, params := BuildselectQuery(tableName, columns, conditions)
	buildquery.End()

	newRelicData := make(map[string]interface{}, 1)
	newRelicData["dbName"] = "mainpg"
	newRelicData["collection"] = tableName + "table"
	newRelicData["segment"] = "postgres SQL - " + segmentName

	executeQueryPg := txn.StartSegment("ExecuteQueryPg")
	Result, QueryExecErr := ExecuteQueryPg(mainConnection, query, params, columns, 1, newRelicData, txn)
	executeQueryPg.End()

	if QueryExecErr != nil {
		utils.SendErrAlerts(QueryExecErr, "Error in Select query execution in "+segmentName+" func")
		return Result, "Error in ExecuteQueryPg: " + QueryExecErr.Error()
	}

	return Result, ""

}

func GetDataOracle(tableName string, columns []string, columnsAlias []string, conditions map[string]interface{}, txn *newrelic.Transaction, segmentName string, timeout time.Duration) ([]map[string]string, string) {
	defer utils.PanicHandler(true, false, "Panic Encountered in GetDataOracle function.")

	Result := []map[string]string{}
	Connectionseg := txn.StartSegment("Database Connection")

	mainConnection, dbConnErr := GetDatabaseConnection("main")
	if dbConnErr != nil {
		utils.SendErrAlerts(dbConnErr, "Main Oracle  db Connection error in "+segmentName+" func")
		return Result, "Error in GetDatabaseConnection: " + dbConnErr.Error()
	}
	Connectionseg.End()

	buildquery := txn.StartSegment("buildquery")
	query, params := BuildselectQueryNew(tableName, columns, columnsAlias, conditions)
	buildquery.End()

	newRelicData := make(map[string]interface{}, 1)
	newRelicData["dbName"] = "main"
	newRelicData["collection"] = tableName + "table"
	newRelicData["segment"] = "Oracle SQL - " + segmentName

	executeQueryPg := txn.StartSegment("ExecuteQueryOracle")
	Result, QueryExecErr := SelectQuerySql(mainConnection, query, params, timeout, newRelicData, txn)
	executeQueryPg.End()

	if QueryExecErr != nil {
		utils.SendErrAlerts(QueryExecErr, "Error in Select query execution in "+segmentName+" func")
		return Result, "Error in SelectQuerySql: " + QueryExecErr.Error()
	}

	return Result, ""
}

func ExecuteQueryOraclePROC(query string, database string, params map[string]interface{}, returnVariableBinds []string, timeOut ...time.Duration) (map[string]interface{}, error) {
	defer utils.PanicHandler(true, false, "Panic error in ExecuteQueryOracle function")
	data := make(map[string]interface{})
	output := make(map[string]string)
	var returnCount int = 0

	if returnVariableBinds != nil {
		returnCount = len(returnVariableBinds)
	}
	dbConnection, err := GetDatabaseConnection(database)
	if err != nil {
		return data, err
	}

	var bind []interface{}
	out := make([]string, returnCount)
	for key, value := range params {
		bind = append(bind, sql.Named(key, value))
	}
	for i := range returnVariableBinds {
		bind = append(bind, sql.Named(returnVariableBinds[i], sql.Out{Dest: &out[i]}))
	}

	var ctx context.Context
	var cancel context.CancelFunc
	if len(timeOut) > 0 {
		ctx, cancel = context.WithTimeout(context.Background(), timeOut[0]*time.Second)
	} else {
		ctx, cancel = context.WithTimeout(context.Background(), 1*time.Second)
	}

	defer cancel()
	result, err := dbConnection.ExecContext(ctx, query, bind...)

	if returnVariableBinds != nil {
		for i := range out {
			output[returnVariableBinds[i]] = out[i]
		}
	}

	data["ReturnData"] = output
	if result != nil {
		var err1 error
		data["Rowsaffected"], err1 = result.RowsAffected()
		if err1 != nil {
			data["RowsaffectedErr"] = err1
		}
	}

	return data, err
}

func ExecSalesInvoiceProc(
	db *sql.DB,
	params map[string]interface{},
	timeout time.Duration,
) (map[string]interface{}, error) {
	// Output placeholders
	var (
		outSqlError         int
		outInvoiceID        int
		outSqlErrorMsg      string
		outArInvoiceDetails string // Assuming it's a string (e.g., CLOB or VARCHAR)
	)

	// SQL query to execute the procedure
	query := `
	BEGIN 
		PCK_INVOICE_V1.SP_SALES_INVOICE(
			:IN_COMPANYID,
			:IN_SERVICE_DETAIL,
			:IN_CREATEDBYEMPID,
			:IN_AMOUNT,
			:IN_TAXRATE,
			:IN_TAXAMOUNT,
			:IN_TOTALAMOUNT,
			:OUT_SQL_ERROR,
			:OUT_INVOICE_ID,
			:OUT_SQL_ERROR_MSG,
			:IN_SALESEXECID,
			:IN_COMPLOCID,
			:IN_UPDATEFLAG,
			:IN_CONTACTPERSON,
			:IN_INVOICEDATE,
			:IN_BIGBRANDS,
			:IN_GLUSR_USR_ID,
			:OUT_AR_INVOICE_DETAILS_CUR
		); 
	END;`

	// Prepare the bind variables
	bindParams := []interface{}{
		sql.Named("IN_COMPANYID", params["IN_COMPANYID"]),
		sql.Named("IN_SERVICE_DETAIL", params["IN_SERVICE_DETAIL"]),
		sql.Named("IN_CREATEDBYEMPID", params["IN_CREATEDBYEMPID"]),
		sql.Named("IN_AMOUNT", params["IN_AMOUNT"]),
		sql.Named("IN_TAXRATE", params["IN_TAXRATE"]),
		sql.Named("IN_TAXAMOUNT", params["IN_TAXAMOUNT"]),
		sql.Named("IN_TOTALAMOUNT", params["IN_TOTALAMOUNT"]),
		sql.Named("OUT_SQL_ERROR", sql.Out{Dest: &outSqlError}),
		sql.Named("OUT_INVOICE_ID", sql.Out{Dest: &outInvoiceID}),
		sql.Named("OUT_SQL_ERROR_MSG", sql.Out{Dest: &outSqlErrorMsg}),
		sql.Named("IN_SALESEXECID", params["IN_SALESEXECID"]),
		sql.Named("IN_COMPLOCID", params["IN_COMPLOCID"]),
		sql.Named("IN_UPDATEFLAG", params["IN_UPDATEFLAG"]),
		sql.Named("IN_CONTACTPERSON", params["IN_CONTACTPERSON"]),
		sql.Named("IN_INVOICEDATE", params["IN_INVOICEDATE"]),
		sql.Named("IN_BIGBRANDS", params["IN_BIGBRANDS"]),
		sql.Named("IN_GLUSR_USR_ID", params["IN_GLUSR_USR_ID"]),
		sql.Named("OUT_AR_INVOICE_DETAILS_CUR", sql.Out{Dest: &outArInvoiceDetails}),
	}

	// Execute the procedure with timeout
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	_, err := db.ExecContext(ctx, query, bindParams...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute procedure: %w", err)
	}

	// Collect output results
	results := map[string]interface{}{
		"OUT_SQL_ERROR":              outSqlError,
		"OUT_INVOICE_ID":             outInvoiceID,
		"OUT_SQL_ERROR_MSG":          outSqlErrorMsg,
		"OUT_AR_INVOICE_DETAILS_CUR": outArInvoiceDetails,
	}

	return results, nil
}

func SelectQuerySqlV1(sqlConnection *sql.DB, query string, params []interface{}, timeout time.Duration, newRelicData map[string]interface{}, txn *newrelic.Transaction) ([]map[string]interface{}, error) {
	defer utils.PanicHandler(true, false, "Panic Encountered in SelectQuerySqlV1 function.")
	finalResult := make([]map[string]string, 0)
	var resultfinal []map[string]interface{}
	var err error
	var result *sql.Rows
	newRelicProduct := newrelic.DatastorePostgres

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	if strings.ToLower(utils.InterfaceToString(newRelicData["dbName"])) == "main" {
		newRelicProduct = newrelic.DatastoreOracle
	}
	seg := txn.StartSegment(utils.InterfaceToString(newRelicData["segment"]))
	ds := &newrelic.DatastoreSegment{
		StartTime:          txn.StartSegmentNow(),
		Operation:          "SELECT",
		Product:            newRelicProduct,
		Collection:         utils.InterfaceToString(newRelicData["collection"]),
		ParameterizedQuery: query,
	}
	result, err = sqlConnection.QueryContext(ctx, query, params...)
	ds.End()
	seg.End()
	if err != nil {
		return resultfinal, err
	}
	defer result.Close()
	cols, _ := result.Columns()

	for result.Next() {
		data := make(map[string]interface{})
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i := range columns {
			columnPointers[i] = &columns[i]
		}
		err := result.Scan(columnPointers...)
		if err != nil {
			fmt.Println(err.Error())
		}
		for i, colName := range cols {
			data[colName] = columns[i]
		}
		data_temp := utils.MapStringInterfaceToMapStringString(data)
		finalResult = append(finalResult, data_temp)
	}
	for _, row := range finalResult {
		newRow := make(map[string]interface{})
		for key, value := range row {
			if value == "" {
				newRow[key] = nil
			} else {
				newRow[key] = value
			}
		}
		resultfinal = append(resultfinal, newRow)
	}
	return resultfinal, err
}

func ExecuteQueryPgNewRelicFree(dbConnection *sql.DB, query string, params []interface{}, returnColumns []string, timeout int) ([]map[string]string, error) {
	defer utils.PanicHandler(true, false, "Panic Encountered in ExecuteQueryPg function.")
	var err error
	data := make([]map[string]string, 0)

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()
	var rows *sql.Rows

	if returnColumns != nil {
		rows, err = dbConnection.QueryContext(ctx, query, params...)
	} else {
		_, err = dbConnection.ExecContext(ctx, query, params...)
		return data, err
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		result := make(map[string]interface{})
		values := make([]interface{}, len(columns))
		valuePointers := make([]interface{}, len(columns))
		for i := range columns {
			valuePointers[i] = &values[i]
		}
		if err := rows.Scan(valuePointers...); err != nil {
			return nil, err
		}
		for i, col := range columns {
			if b, ok := values[i].([]byte); ok {
				result[col] = string(b)
			} else {
				result[col] = values[i]
			}
		}
		data_temp := utils.MapStringInterfaceToMapStringString(result)
		data = append(data, data_temp)
	}

	return data, nil
}

func SelectQuerySqlNewRelicFree(sqlConnection *sql.DB, query string, params []interface{}, timeout time.Duration) ([]map[string]interface{}, error) {
	defer utils.PanicHandler(true, false, "Panic Encountered in SelectQuerySqlNewRelicFree function.")
	finalResult := make([]map[string]string, 0)
	var resultfinal []map[string]interface{}
	var err error
	var result *sql.Rows

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	result, err = sqlConnection.QueryContext(ctx, query, params...)
	if err != nil {
		return resultfinal, err
	}
	defer result.Close()
	cols, _ := result.Columns()

	for result.Next() {
		data := make(map[string]interface{})
		columns := make([]interface{}, len(cols))
		columnPointers := make([]interface{}, len(cols))
		for i := range columns {
			columnPointers[i] = &columns[i]
		}
		err := result.Scan(columnPointers...)
		if err != nil {
			fmt.Println(err.Error())
		}
		for i, colName := range cols {
			data[colName] = columns[i]
		}
		data_temp := utils.MapStringInterfaceToMapStringString(data)
		finalResult = append(finalResult, data_temp)
	}
	for _, row := range finalResult {
		newRow := make(map[string]interface{})
		for key, value := range row {
			if value == "" {
				newRow[key] = nil
			} else {
				newRow[key] = value
			}
		}
		resultfinal = append(resultfinal, newRow)
	}
	return resultfinal, err
}

func ExecuteQuerySqlNewRelicFree(sqlConnection *sql.DB, query string, params []interface{}, returningIdRequired bool, timeout time.Duration, isPG ...bool) (int64, error) {
	defer utils.PanicHandler(true, false, "Panic Encountered in ExecuteQuerySqlNewRelicFree function.")

	var PgDB bool
	for _, val := range isPG {
		PgDB = val
	}
	if PgDB {
		returningIdRequired = false
	}

	// Ensure timeout is in seconds
	ctx, cancel := context.WithTimeout(context.Background(), timeout*time.Second)
	defer cancel()

	var id int64 = 0
	var err error

	fmt.Println("Executing Query:", query)
	fmt.Println("With Parameters:", params)

	if returningIdRequired && !PgDB {
		outparam := sql.Out{Dest: &id}
		params = append(params, outparam)
	}

	if PgDB {
		pgResult := sqlConnection.QueryRowContext(ctx, query, params...)
		err = pgResult.Scan(&id)
		if err != nil {
			fmt.Println("QueryRowContext Error:", err)
			return 0, err
		}
	} else {
		result, err := sqlConnection.ExecContext(ctx, query, params...)
		if err != nil {
			fmt.Println("ExecContext Error:", err)
			return 0, err
		}

		if !returningIdRequired {
			returningId, err := result.RowsAffected()
			if err != nil {
				fmt.Println("RowsAffected Error:", err)
			}
			return returningId, err
		}
	}

	return id, err
}

func ExecuteQueryPgNewRelicFreeV1(dbConnection *sql.DB, query string, params []interface{}, returnColumns []string, timeout int, superCtx context.Context) ([]map[string]string, error) {
	defer utils.PanicHandler(true, false, "Panic Encountered in ExecuteQueryPgNewRelicFreeV1 function.")
	var err error
	data := make([]map[string]string, 0)
	querySpan, childCtx := tracing.StartAPMSpan(superCtx, "PGDBQUERY", "pgDBQuery")
	defer tracing.EndAPMSpan(querySpan)
	ctx, cancel := context.WithTimeout(childCtx, time.Duration(timeout)*time.Second)
	defer cancel()
	var rows *sql.Rows

	if returnColumns != nil {
		rows, err = dbConnection.QueryContext(ctx, query, params...)
	} else {
		_, err = dbConnection.ExecContext(ctx, query, params...)
		return data, err
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		result := make(map[string]interface{})
		values := make([]interface{}, len(columns))
		valuePointers := make([]interface{}, len(columns))
		for i := range columns {
			valuePointers[i] = &values[i]
		}
		if err := rows.Scan(valuePointers...); err != nil {
			return nil, err
		}
		for i, col := range columns {
			if b, ok := values[i].([]byte); ok {
				result[col] = string(b)
			} else {
				result[col] = values[i]
			}
		}
		data_temp := utils.MapStringInterfaceToMapStringString(result)
		data = append(data, data_temp)
	}

	return data, nil
}

func ExecuteQueryPgNewRelicFreeV2(dbConnection *sql.DB, query string, params []interface{}, returnColumns []string, timeout int, superCtx context.Context) ([]map[string]string, error) {
	defer utils.PanicHandler(true, false, "Panic Encountered in ExecuteQueryPg function.")
	var err error
	data := make([]map[string]string, 0)
	querySpan, childCtx := tracing.StartAPMSpan(superCtx, "PGDBQUERY", "pgDBQuery")
	defer tracing.EndAPMSpan(querySpan)
	ctx, cancel := context.WithTimeout(childCtx, time.Duration(timeout)*time.Second)
	defer cancel()

	// Start explicit transaction
	tx, err := dbConnection.BeginTx(ctx, &sql.TxOptions{ReadOnly: false}) // Always false since we might write
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Check if query has RETURNING clause
	hasReturning := strings.Contains(strings.ToUpper(query), "RETURNING")

	if hasReturning {
		// Handle queries with RETURNING clause (INSERT/UPDATE/DELETE with RETURNING)
		rows, err := tx.QueryContext(ctx, query, params...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		columns, err := rows.Columns()
		if err != nil {
			return nil, err
		}

		for rows.Next() {
			result := make(map[string]interface{})
			values := make([]interface{}, len(columns))
			valuePointers := make([]interface{}, len(columns))
			for i := range columns {
				valuePointers[i] = &values[i]
			}
			if err := rows.Scan(valuePointers...); err != nil {
				return nil, err
			}
			for i, col := range columns {
				if b, ok := values[i].([]byte); ok {
					result[col] = string(b)
				} else {
					result[col] = values[i]
				}
			}
			data_temp := utils.MapStringInterfaceToMapStringString(result)
			data = append(data, data_temp)
		}

		if err = rows.Err(); err != nil {
			return nil, err
		}
	} else if returnColumns != nil {
		// Handle SELECT queries
		rows, err := tx.QueryContext(ctx, query, params...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		columns, err := rows.Columns()
		if err != nil {
			return nil, err
		}

		for rows.Next() {
			result := make(map[string]interface{})
			values := make([]interface{}, len(columns))
			valuePointers := make([]interface{}, len(columns))
			for i := range columns {
				valuePointers[i] = &values[i]
			}
			if err := rows.Scan(valuePointers...); err != nil {
				return nil, err
			}
			for i, col := range columns {
				if b, ok := values[i].([]byte); ok {
					result[col] = string(b)
				} else {
					result[col] = values[i]
				}
			}
			data_temp := utils.MapStringInterfaceToMapStringString(result)
			data = append(data, data_temp)
		}

		if err = rows.Err(); err != nil {
			return nil, err
		}
	} else {
		// Handle INSERT/UPDATE/DELETE without RETURNING
		rowRes, err := tx.ExecContext(ctx, query, params...)
		if err != nil {
			return nil, err
		}

		rowAffected, _ := rowRes.RowsAffected()
		datamap := make(map[string]string)
		datamap["rowAffected"] = fmt.Sprintf("%d", rowAffected)
		data = append(data, datamap)
	}

	// Commit the transaction if no errors occurred
	if err == nil {
		err = tx.Commit()
	}
	return data, err
}
