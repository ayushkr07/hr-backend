package database

import (
	"database/sql"
	"errors"
	"fmt"
	"hr-backend/sharedUtilities/lib/utils"
	"time"

	_ "github.com/godror/godror"
	"github.com/jackc/pgx/v4/stdlib"
	_ "github.com/lib/pq"
	"go.elastic.co/apm/module/apmsql/v2"
)

var (
	mainpgConnection               *sql.DB
	mainConnection                 *sql.DB
	cslDbConnection                *sql.DB
	historyPgDbConnection          *sql.DB
	approvalpgConnection           *sql.DB
	imbuyreqpgConnection           *sql.DB
	enqweberppgConnection          *sql.DB
	enqpgConnection                *sql.DB
	mainpgwriteConnection          *sql.DB
	mainpgreadpgbouncerConnection  *sql.DB
	mainpgwritepgbouncerConnection *sql.DB
)

func init() {
	apmsql.Register("pgx", stdlib.GetDefaultDriver())
}

func GetDatabaseConnection(database string) (*sql.DB, error) {
	defer utils.PanicHandler(true, false, "Panic Encountered in GetDatabaseConnection function.")
	var err error
	switch database {
	case "main":

		if mainConnection != nil {
			err = mainConnection.Ping()
			if err == nil {
				return mainConnection, err
			}
		}
		err = GetOracleConnection(database)
		return mainConnection, err

	case "mainpg":
		if mainpgConnection != nil {
			err = mainpgConnection.Ping()
			if err == nil {
				return mainpgConnection, err
			}
		}
		err = GetPostGresConnection(database)
		return mainpgConnection, err

	case "approvalpg":
		if approvalpgConnection != nil {
			err = approvalpgConnection.Ping()
		} else {
			err = GetPostGresConnection(database)
		}
		return approvalpgConnection, err

	case "csl_db":

		if cslDbConnection != nil {
			err = cslDbConnection.Ping()
		} else {
			err = GetPostGresConnection(database)
		}
		return cslDbConnection, err

	case "historyPG":

		if historyPgDbConnection != nil {
			err = historyPgDbConnection.Ping()
		} else {
			err = GetPostGresConnection(database)
		}
		return historyPgDbConnection, err

	case "imbuyreq":

		if imbuyreqpgConnection != nil {
			err = imbuyreqpgConnection.Ping()
			if err == nil {
				return imbuyreqpgConnection, err
			}
		}
		err = GetPostGresConnection(database)
		return imbuyreqpgConnection, err

	case "enqweberp":

		if enqweberppgConnection != nil {
			err = enqweberppgConnection.Ping()
			if err == nil {
				return enqweberppgConnection, err
			}
		}
		err = GetPostGresConnection(database)
		return enqweberppgConnection, err

	case "enq":

		if enqpgConnection != nil {
			err = enqpgConnection.Ping()
			if err == nil {
				return enqpgConnection, err
			}
		}
		err = GetPostGresConnection(database)
		return enqpgConnection, err

	case "mainpgwrite":

		if mainpgwriteConnection != nil {
			err = mainpgwriteConnection.Ping()
			if err == nil {
				return mainpgwriteConnection, err
			}
		}
		err = GetPostGresConnection(database)
		return mainpgwriteConnection, err
	case "merpmainpgread":
		if mainpgreadpgbouncerConnection != nil {
			err = mainpgreadpgbouncerConnection.Ping()
			if err == nil {
				return mainpgreadpgbouncerConnection, err
			}
		}
		err = GetPostGresConnection(database)
		return mainpgreadpgbouncerConnection, err

	case "merpmainpgwrite":
		if mainpgwritepgbouncerConnection != nil {
			err = mainpgwritepgbouncerConnection.Ping()
			if err == nil {
				return mainpgwritepgbouncerConnection, err
			}
		}
		err = GetPostGresConnection(database)
		return mainpgwritepgbouncerConnection, err

	}

	return nil, err
}

func GetOracleConnection(database string) error {
	defer utils.PanicHandler(true, false, "Panic Encountered in GetOracleConnection function.")
	var err error
	username := utils.GetString("database.oracle." + database + ".username")
	password := utils.GetSecret("database.oracle." + database + ".password")
	host := utils.GetString("database.oracle." + database + ".host")
	port := utils.GetString("database.oracle." + database + ".port")
	sid := utils.GetString("database.oracle." + database + ".db")

	oracleConnString := username + "/" + password + "@" + host + ":" + port + "/" + sid
	connection, err := sql.Open("godror", oracleConnString)
	connection.SetConnMaxLifetime(0)

	switch database {
	case "main":
		setIdleOpenConn("main", connection)
		mainConnection = connection
	default:
		return errors.New("incorrect/no db name provided")
	}
	return err
}

func CloseOracleConnection(database string) error {
	defer utils.PanicHandler(true, false, "Panic Encountered in CloseOracleConnection function.")
	var err error
	switch database {
	case "main":
		if mainConnection != nil {
			err = mainConnection.Close()
			if err == nil {
				mainConnection = nil
			}
		}
	}
	return err
}

func setIdleOpenConn(dbName string, connection *sql.DB) {
	defer utils.PanicHandler(true, false, "Panic encountered in SetIdleOpenConn function")
	switch dbName {
	case dbName:
		maxIdleConn := utils.GetIntConstant("db." + dbName + ".maxidle")
		maxOpenConn := utils.GetIntConstant("db." + dbName + ".maxopen")
		connection.SetMaxIdleConns(maxIdleConn)
		connection.SetMaxOpenConns(maxOpenConn)
	default:
		fmt.Println("No DB name is provided")
	}
}

func SetPoolConnections(dbName string, maxOpenConn int, maxIdleConn int) {
	defer utils.PanicHandler(true, false, "Panic encountered in SetPoolConnections function")
	switch dbName {
	case dbName:
		utils.SetConstant("db."+dbName+".maxopen", maxOpenConn)
		utils.SetConstant("db."+dbName+".maxidle", maxIdleConn)
	default:
		utils.SendErrAlerts(errors.New("dbName is empty"), "Error in SetPoolConnections function")
	}
}

func GetPostGresConnection(database string) error {
	var err error
	var password string
	// fetching credentials
	username := utils.GetString("database.postgres." + database + ".username")
	// password := utils.GetSecret("database.postgres." + database + ".password")
	if database == "merpmainpgwrite" || database == "merpmainpgread" {
		password = utils.GetString("database.postgres." + database + ".password")
	} else {
		password = utils.GetSecret("database.postgres." + database + ".password")
	}
	host := utils.GetString("database.postgres." + database + ".host")
	port := utils.GetString("database.postgres." + database + ".port")
	dbName := utils.GetString("database.postgres." + database + ".db")
	sslMode := utils.GetString("database.postgres." + database + ".sslmode")

	// postgres connection string
	/*
		pgConnString := "host=" + host + " port=" + port + " user=" + username + " dbname=" + dbName + " sslmode=" + sslMode + " password=" + password
		// connecting to the postgres
		connection, err := sql.Open("postgres", pgConnString)
	*/
	pgConnString := "postgres://" + username + ":" + password + "@" + host + ":" + port + "/" + dbName + "?sslmode=" + sslMode
	// Open DB using APM-wrapped pgx driver
	connection, err := apmsql.Open("pgx", pgConnString)
	connection.SetConnMaxLifetime(0)
	connection.SetConnMaxIdleTime(5 * time.Minute)

	switch database {
	case "mainpg":
		setIdleOpenConn("mainpg", connection)
		mainpgConnection = connection
	case "csl_db":
		setIdleOpenConn("csl_db", connection)
		cslDbConnection = connection
	case "historyPG":
		setIdleOpenConn("historyPG", connection)
		historyPgDbConnection = connection
	case "approvalpg":
		setIdleOpenConn("approvalpg", connection)
		approvalpgConnection = connection
	case "imbuyreq":
		setIdleOpenConn("imbuyreq", connection)
		imbuyreqpgConnection = connection
	case "enqweberp":
		setIdleOpenConn("enqweberp", connection)
		enqweberppgConnection = connection
	case "enq":
		setIdleOpenConn("enq", connection)
		enqpgConnection = connection
	case "mainpgwrite":
		setIdleOpenConn("mainpgwrite", connection)
		mainpgwriteConnection = connection
	case "merpmainpgwrite":
		setIdleOpenConn("merpmainpgwrite", connection)
		mainpgwritepgbouncerConnection = connection
	case "merpmainpgread":
		setIdleOpenConn("merpmainpgread", connection)
		mainpgreadpgbouncerConnection = connection
	default:
		return errors.New("incorrect/no db name provided")
	}
	return err
}
