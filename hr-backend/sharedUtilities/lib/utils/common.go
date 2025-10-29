package utils

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"
	"github.com/rs/xid"
)

// IsPresent function to check if key in map exists or not
func IsPresent(mapData map[string]interface{}, key string) bool {
	if _, ok := mapData[key]; ok {
		return true
	}
	return false
}

func IsNumeric(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

// function to create custom text logs
func CreateCustomlog(data string, path string) {

	// Ensure the directory exists before creating the file
	//fmt.Println("log file path in createcustomlog" + path)
	dir := filepath.Dir(path)
	//fmt.Println("log dir path in createcustomlog" + dir)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		err1 := os.MkdirAll(dir, 0755) // Create parent directories if they don't exist
		if err1 != nil {
			//fmt.Println("error in createcustomlog" + err1.Error())
			FailOnError(err1, "Error creating log directory")
			return
		}
	}

	hasError := createFile(path)
	if hasError == 0 {
		// open file using READ & WRITE permission
		var file, err = os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			FailOnError(err, "error while opening file!")
			return
		}
		defer file.Close()

		// write some text line-by-line to file
		_, err = file.WriteString(data + "\n")
		if err != nil {
			FailOnError(err, "error while writing changes!")
			return
		}
		// save changes
		err = file.Sync()
		if err != nil {
			FailOnError(err, "error while saving changes!")
			return
		}
	}
}

// function to create a new file
func createFile(path string) int {
	hasError := 0
	var err error
	_, err = os.Stat(path)

	if os.IsNotExist(err) {
		var file *os.File
		file, err = os.Create(path)
		if err != nil {
			FailOnError(err, "error while creating file!")
			hasError++
		} else {
			defer file.Close()
		}
	} else if err != nil {
		FailOnError(err, "error in createFile function!")
		hasError++
	}

	return hasError
}

func GetContextMutex(c *gin.Context) *sync.Mutex {
	defer PanicHandler(true, false, "Panic Error encountered in GetContextMutex")
	mutex, mutexExists := c.Get("mutex")
	if !mutexExists {
		newmutex := &sync.Mutex{}
		c.Set("mutex", newmutex)
		return newmutex
	}
	return mutex.(*sync.Mutex)
}

// function to get mail categories
func GetMailCategory(mailtype string) string {
	switch mailtype {
	case "panic":
		return GetStringConstant("mailcategories.panicmail")
	case "error":
		return GetStringConstant("mailcategories.errormail")
	case "custom":
		return GetStringConstant("mailcategories.custommail")
	default:
		return GetStringConstant("mailcategories.custommail")
	}
}

// GetTimeInNanoSeconds function to get time in nano-seconds
func GetTimeInNanoSeconds() float64 {
	return float64(time.Now().UnixNano())
}

func GetTimeStampCurrent() string {
	return time.Now().Format("Jan 2, 2006 at 3:04:05.000 PM -0700")
}
func GetCurrentTimeStampFormat() string {
	return time.Now().Format("02-Jan-2006 15:04:05 PM")
}

// GenerateUniqueId function to generate unique id
func GenerateUniqueId() string {
	uniqueId := xid.New().String() + xid.New().String() + xid.New().String()
	return uniqueId
}

// function to swap value of 2 string
func SwapStrings(string1 string, string2 string) (string, string) {
	defer PanicHandler(true, false, "Panic Error encountered in SwapStrings Function")
	temp := string1
	string1 = string2
	string2 = temp
	return string1, string2
}

// function to check strings against entered regex expressions
func StringRegexCheck(pattern string, stringToBeChecked string) bool {
	defer PanicHandler(true, false, "Panic Error encountered in StringRegexCheck Function")
	regexMatch, err := regexp.MatchString(pattern, stringToBeChecked)
	if err != nil {
		SendErrAlerts(err, "String Regex matching error")
		return false
	}
	return regexMatch
}

// assigns empty string if parameter inserted is nil interface
func GetStringValue(value interface{}) string {
	if value != nil {
		return value.(string)
	}
	return ""
}

func DaysToYearsMonthsDays(days int) string {
	duration := time.Duration(days) * 24 * time.Hour
	date := time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC).Add(duration)

	years := date.Year() - 1
	months := int(date.Month()) - 1
	remainingDays := date.Day() - 1

	result := fmt.Sprintf("%d year %d months and %d days", years, months, remainingDays)

	return result
}
func MergeMaps(map1, map2 map[string]string) map[string]string {
	mergedMap := make(map[string]string)
	for key, value := range map1 {
		mergedMap[key] = value
	}
	for key, value := range map2 {
		mergedMap[key] = value
	}
	return mergedMap
}

func CustomFormat(n float64, d int) string {
	// Format the number with the specified decimal places
	formatted := strconv.FormatFloat(n, 'f', d, 64)
	parts := strings.Split(formatted, ".")
	intPart := parts[0]
	decPart := ""
	if d > 0 {
		decPart = "." + parts[1]
	}

	reversedInt := ReverseString(intPart)
	commaPos := 3 // Calculate the position where commas should be inserted
	if d > 0 {
		commaPos += d + 1
	}

	if len(reversedInt) > commaPos { // Insert commas at the appropriate positions
		reversedInt = InsertCommas(reversedInt, commaPos)
	}
	result := reversedInt + decPart // Combine the reversed integer and decimal parts

	return ReverseString(result) // Reverse the final result and return
}

func ReverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func InsertCommas(s string, pos int) string {
	var parts []string
	for pos < len(s) {
		parts = append(parts, s[:pos])
		s = s[pos:]
	}
	parts = append(parts, s)
	return strings.Join(parts, ",")
}

func TrimTrailingZeroes(s interface{}) string {
	var finalString string
	str := strconv.FormatFloat(s.(float64), 'f', 6, 64)
	trimmedValue := strings.TrimRight(str, "0")

	if strings.HasSuffix(trimmedValue, ".") {
		finalString = trimmedValue[:len(trimmedValue)-1]
	} else {
		finalString = trimmedValue
	}
	return finalString
}
func IsNumericCheck(val interface{}) bool {
	switch val := val.(type) {
	case string:
		_, err := strconv.Atoi(val)
		return err == nil
	case int, int8, int16, int32, int64:
		return true
	case uint, uint8, uint16, uint32, uint64:
		return true
	case float32, float64:
		return true
	default:
		return false
	}
}

// Returns true if the list contains the search element
func FindElementInSortedSlice(slice []int, element int) bool {
	index := sort.Search(len(slice), func(i int) bool { return slice[i] >= element })
	return index < len(slice) && slice[index] == element
}

func Comparedates(date1Str string, date2Str string, logs *MerpGoLogs) string {
	defer PanicHandler(true, false, "Panic Error encountered in Comparedates function in common file")

	date1, err := time.Parse(time.RFC3339, date1Str)
	if err != nil {
		logs.Error += "Error parsing date1:" + err.Error()
		return "1996-04-01T00:00:00Z"
	}

	date2, err := time.Parse(time.RFC3339, date2Str)
	if err != nil {
		logs.Error += "Error parsing date2:" + err.Error()
		return "1996-04-01T00:00:00Z"
	}

	if date1.Before(date2) {
		return date2Str
	} else if date1.After(date2) {
		return date1Str
	} else {
		return date1Str
	}

}

func ComparedatesNew(date1Str string, date2Str string, logs *MerpGoLogs) string {
	defer PanicHandler(true, false, "Panic Error encountered in Comparedates function in common file")

	if date1Str == "" {
		return date2Str
	}

	if date2Str == "" {
		return date1Str
	}

	date1, err := time.Parse("02-01-2006 15:04:05 -0700", date1Str)
	if err != nil {
		logs.Error += "Error parsing date1:" + err.Error()
		return date2Str
	}

	date2, err := time.Parse("02-01-2006 15:04:05 -0700", date2Str)
	if err != nil {
		logs.Error += "Error parsing date2:" + err.Error()
		return date1Str
	}

	if date1.Before(date2) {
		return date2Str
	} else if date1.After(date2) {
		return date1Str
	} else {
		return date1Str
	}

}

func ComparedatesForAnyFormat(date1Str string, date2Str string, logs *MerpGoLogs, layout string) (string, int) {

	defer PanicHandler(true, false, "Panic Error encountered in ComparedatesForAnyFormat function in common file")

	date1, err := time.Parse(layout, date1Str)
	if err != nil {
		logs.Error += "Error parsing date1:" + err.Error()
		return layout, 0
	}

	date2, err := time.Parse(layout, date2Str)
	if err != nil {
		logs.Error += "Error parsing date2:" + err.Error()
		return layout, 0
	}

	if date1.Before(date2) {
		return date2Str, 1
	} else if date1.After(date2) {
		return date1Str, 2
	} else {
		return date1Str, 3
	}

}

func ComparedatesFormat2(dateStr1 string, dateStr2 string, logs *MerpGoLogs) string {
	defer PanicHandler(true, false, "Panic Error encountered in ComparedatesFormat2 function in common file")

	layout := "02-Jan-2006 15:04:05"

	date1, err := time.Parse(layout, dateStr1)
	if err != nil {
		logs.Error += "Error parsing date1:" + err.Error()
		return layout
	}

	date2, err := time.Parse(layout, dateStr2)
	if err != nil {
		logs.Error += "Error parsing date2:" + err.Error()
		return layout
	}

	if date1.Before(date2) {
		return dateStr2
	} else if date1.After(date2) {
		return dateStr1
	} else {
		return dateStr2
	}

}

// DeepCopyMap function for map[string]interface{}
func DeepCopyMap(src map[string]interface{}) map[string]interface{} {
	dest := make(map[string]interface{})
	for key, value := range src {
		dest[key] = deepCopyValue(value)
	}
	return dest
}

// deepCopyValue handles deep copying of various types
func deepCopyValue(value interface{}) interface{} {
	defer PanicHandler(true, false, "Panic Error encountered in deepCopyValue function in common file")

	switch v := value.(type) {
	case map[string]interface{}:
		return DeepCopyMap(v)
	case []interface{}:
		return deepCopySlice(v)
	case []map[string]interface{}:
		return DeepCopySliceOfMaps(v)
	default:
		return v
	}
}

// deepCopySlice handles deep copying of slices
func deepCopySlice(src []interface{}) []interface{} {
	defer PanicHandler(true, false, "Panic Error encountered in deepCopySlice function in common file")

	dest := make([]interface{}, len(src))
	copy(dest, src) // Use copy instead of loop for efficiency
	for i, value := range src {
		dest[i] = deepCopyValue(value)
	}
	return dest
}

// DeepCopySliceOfMaps function for []map[string]interface{}
func DeepCopySliceOfMaps(src []map[string]interface{}) []map[string]interface{} {
	defer PanicHandler(true, false, "Panic Error encountered in DeepCopySliceOfMaps function in common file")

	dest := make([]map[string]interface{}, len(src))
	for i, value := range src {
		dest[i] = DeepCopyMap(value)
	}
	return dest
}

func DateDifference(date1, date2 string, logs *MerpGoLogs, layout string) (int, error) {
	defer PanicHandler(true, false, "Panic Error encountered in DateDifference function in common file")

	d1, err := time.Parse(layout, date1)
	if err != nil {
		logs.Error += "error in d1 DateDifference function" + err.Error()
		return 0, err
	}

	d2, err := time.Parse(layout, date2)
	if err != nil {
		logs.Error += "error in d2 DateDifference function" + err.Error()
		return 0, err
	}
	Diff := d2.Sub(d1)

	hrs := Diff.Hours()

	days := int(hrs / 24)

	return days, nil
}

func MakeNumberMasked(mobileNo string) string {
	defer PanicHandler(true, false, "Panic Error encountered in MakeNumberMasked function in common file")

	mobileNo = strings.TrimSpace(mobileNo)

	if len(mobileNo) >= 10 {
		mobileNo = mobileNo[len(mobileNo)-10:]

		if IsNumericCheck(mobileNo) {
			return mobileNo[:2] + "*****" + mobileNo[len(mobileNo)-3:]
		}
	}
	return ""
}

func MakeEmailMasked(email string) string {
	defer PanicHandler(true, false, "Panic Error encountered in MakeEmailMasked function in common file")

	email = strings.TrimSpace(email)
	if email == "" {
		return email
	}

	mailParts := strings.Split(email, "@")
	if len(mailParts) != 2 {
		return email // Return as-is if email is not in the expected format
	}

	mailId := mailParts[0]
	domain := mailParts[1]
	var maskedMailId strings.Builder

	modVal := 3
	if len(mailId) >= 12 {
		modVal = 4
	}

	for i := 0; i < len(mailId); i++ {
		if i%modVal == 0 {
			maskedMailId.WriteByte(mailId[i])
		} else {
			maskedMailId.WriteByte('*')
		}
	}

	return maskedMailId.String() + "@" + domain
}

func AesEncryption(plainText, password string, logs *MerpGoLogs) string {
	defer PanicHandler(true, false, "Panic Error encountered in AesEncryption function in common file")

	// Replace characters
	replaceDirty := map[string]string{
		"+": "_PLUS_",
		"/": "_SLASH_",
		"=": "_EQUALS_",
	}

	hash := sha256.New()
	hash.Write([]byte(password))
	key := hash.Sum(nil)[:32]

	iv := make([]byte, aes.BlockSize)

	block, err := aes.NewCipher(key)
	if err != nil {
		logs.Error += "error in block  AesEncryption function" + err.Error()
		return ""
	}
	mode := cipher.NewCBCEncrypter(block, iv)

	paddedText := pad([]byte(plainText), aes.BlockSize)

	cipherText := make([]byte, len(paddedText))
	mode.CryptBlocks(cipherText, paddedText)

	encrypted := base64.StdEncoding.EncodeToString(cipherText)

	for old, new := range replaceDirty {
		encrypted = strings.ReplaceAll(encrypted, old, new)
	}

	return encrypted
}

func pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padtext...)
}

func LastMetDateMapping(daysDiffValue int, companyUntouchFlag int) int {
	defer PanicHandler(true, false, "Panic Error encountered in LastMetDateMapping function in common file")

	valueReturn := 0
	if companyUntouchFlag == 1 {
		valueReturn = 5
	} else if daysDiffValue >= 0 && daysDiffValue <= 30 {
		valueReturn = 1
	} else if daysDiffValue > 30 && daysDiffValue <= 60 {
		valueReturn = 2
	} else if daysDiffValue > 60 && daysDiffValue <= 90 {
		valueReturn = 3
	} else if daysDiffValue > 90 {
		valueReturn = 4
	}
	return valueReturn
}

func StsCreateDateMapping(daysDiffValue int) int {
	defer PanicHandler(true, false, "Panic Error encountered in StsCreateDateMapping function in common file")

	valueReturn := 0
	if daysDiffValue >= 0 && daysDiffValue <= 30 {
		valueReturn = 1
	} else if daysDiffValue > 30 && daysDiffValue <= 90 {
		valueReturn = 2
	} else if daysDiffValue > 90 {
		valueReturn = 3
	}
	return valueReturn
}

func LastActiveDateMapping(daysDiffValue int) int {
	defer PanicHandler(true, false, "Panic Error encountered in LastActiveDateMapping function in common file")

	valueReturn := 0
	if daysDiffValue >= 0 && daysDiffValue <= 7 {
		valueReturn = 1
	} else if daysDiffValue > 7 && daysDiffValue <= 14 {
		valueReturn = 2
	} else if daysDiffValue > 14 && daysDiffValue <= 30 {
		valueReturn = 3
	} else if daysDiffValue > 30 {
		valueReturn = 4
	}
	return valueReturn
}

func InArray(val string, array []string) bool {
	defer PanicHandler(true, false, "Panic Error encountered in InArray function in common file")

	for _, v := range array {
		if v == val {
			return true
		}
	}
	return false
}

func IsArrayContainkey(slice []string, item string) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

func CapitalizeFirstLetter(word string) string {
	if len(word) == 0 {
		return word
	}
	firstChar := unicode.ToUpper(rune(word[0])) // Uppercase the first letter
	rest := strings.ToLower(word[1:])           // Convert the rest to lowercase
	return string(firstChar) + rest
}

func ContainsDate(dates []time.Time, date time.Time) bool {
	defer PanicHandler(true, false, "Panic error encountered in ContainsDate function!!")

	for _, d := range dates {
		if d.Equal(date) {
			return true
		}
	}
	return false
}

func IsBoolString(str string) (bool, bool) {
	switch str {
	case "1", "t", "T", "true", "TRUE", "True":
		return true, true
	case "0", "f", "F", "false", "FALSE", "False":
		return false, true
	}
	return false, false
}

func IncrementStringNum(number string, incrementBy int64) (string, string) {
	intValue, err := strconv.ParseInt(number, 10, 64)
	if err != nil {
		return number, err.Error()
	}
	intValue += incrementBy
	return fmt.Sprintf("%d", intValue), ""
}
func Round(x float64, precision int) float64 {
	factor := math.Pow(10, float64(precision))
	return math.Round(x*factor) / factor
}

// function to create Insert query dynamically
func InsertQueryCreator(tableName string, schema map[string]string, insertParams map[string]string, isPG bool, returnIdRequired bool, returnParams map[string]string, dateFormat string) (string, []interface{}, error) {
	params := []interface{}{}
	var returnIdCol string
	var funcErr error

	// Retrieve the return ID column name if required
	if returnIdRequired {
		returnIdCol = returnParams["returnIdCol"]
	}

	// Begin constructing the query
	query := "INSERT INTO " + tableName + " ("
	valuesClause := "VALUES ("
	i := 1

	for col, val := range insertParams {
		// Get the column name, type, and size from the schema
		fmt.Println(col, val)
		colName, colType, colSize := TableSchema(col, schema)
		// fmt.Println(fmt.Sprintln("%v , %v, %v ->", colName, colType, colSize))
		colVal := ColTypeValue(val, colType)

		// Validate the length of the value
		if len(val) == 0 {
			colVal = nil
		}

		if len(InterfaceToString(colVal)) > colSize {
			// for strings
			if strColVal, ok := colVal.(string); ok {
				colVal = strColVal[0:colSize]
			}
		}

		if colName != "" {
			// Add column name to the query and placeholder for the value
			query += colName + ", "
			if isPG {
				valuesClause += "$" + InterfaceToString(i) + ", "
			} else {
				fmt.Println("colName->", colName)
				if strings.Contains(strings.ToLower(col), "date") {
					temp := "TO_DATE(:" + colName + ", " + dateFormat + "), "
					valuesClause += temp
				} else {
					valuesClause += ":" + colName + ", "
				}
			}
			// Append the actual value to the params slice
			params = append(params, colVal)
			// fmt.Println("colValue->", colVal)
			i++
		}

	}

	if funcErr == nil {
		// Remove trailing commas and complete the query
		query = strings.TrimRight(query, ", ") + ") "
		valuesClause = strings.TrimRight(valuesClause, ", ") + ") "

		// Combine query and values clause
		query += valuesClause

		// Append RETURNING clause if required
		if returnIdRequired {
			if isPG {
				query += " RETURNING " + returnIdCol
			} else {
				query += " RETURNING " + returnIdCol + " INTO :id "
			}
		}
	}

	return query, params, funcErr
}

// function to create Update Query dynamically.
func UpdateQueryCreator(tableName string, Schema map[string]string, updateParams map[string]string, whereParams map[string]string, isPG bool, returnIdRequired bool, returnParams map[string]string, dateFormat string) (string, []interface{}, error) {
	params, i := []interface{}{}, 1
	var funcErr error
	var returnIdCol string

	if returnIdRequired {
		returnIdCol = returnParams["returnIdCol"]
	}

	query := "Update " + tableName + " set "

	for key, val := range updateParams {
		colName, colType, colSize := TableSchema(key, Schema)
		colVal := ColTypeValue(val, colType)

		if len(val) == 0 {
			colVal = nil
		}

		if len(InterfaceToString(colVal)) > colSize {
			// for strings
			if strColVal, ok := colVal.(string); ok {
				colVal = strColVal[0:colSize]
			}
		}
		if colName != "" {
			if isPG {
				query += colName + " = $" + InterfaceToString(i) + ", "
			} else {
				fmt.Println("colName->", colName)
				if strings.Contains(strings.ToLower(key), "date") {
					temp := colName + " = TO_DATE(:" + key + ", " + dateFormat + "), "
					query += temp
				} else {
					query += colName + " = :" + colName + ", "
				}
			}
			params = append(params, colVal)
			i++
		}
	}

	fmt.Println("funcError->", funcErr)

	if funcErr == nil {
		query = strings.TrimRight(query, ", ")

		query += " WHERE "
		extraWhereConditions := whereParams["extra_conditions"]
		delete(whereParams, "extra_conditions")
		fmt.Println("whereParams->", whereParams)

		for whereCol, colValue := range whereParams {
			if isPG {
				query += " " + whereCol + " = $" + InterfaceToString(i) + " AND"
			} else {
				query += " " + whereCol + " = :" + whereCol + InterfaceToString(i) + " AND"
			}
			params = append(params, colValue)
			i++
		}

		query = strings.TrimRight(query, "AND")
		query += " " + extraWhereConditions

		if isPG {
			if returnIdRequired {
				query += " RETURNING " + returnIdCol
			}
		} else {
			if returnIdRequired {
				query += " RETURNING " + returnIdCol + " INTO :id "
			}
		}
	}

	return query, params, funcErr
}

// function to create Select query dynamically
func BuildDynamicSelectQuery(
	table string, // Main table name
	columns []string, // Columns to select
	conditions map[string]interface{}, // WHERE clause conditions (key: column, value: condition)
	joins []string, // Join clauses (e.g., []string{"INNER JOIN dept ON emp.dept_id = dept.dept_id"})
	groupBy []string, // GROUP BY columns
	orderBy []string, // ORDER BY columns
	limit int, // Limit number of results
	offset int, // Offset for pagination
	isPG bool,
) (string, []interface{}) {
	// String builder for constructing the query
	var query strings.Builder
	var values []interface{} // To hold values for placeholders (?)

	// Base SELECT clause
	query.WriteString("SELECT ")
	if len(columns) > 0 {
		query.WriteString(strings.Join(columns, ", "))
	} else {
		query.WriteString("*") // Default to select all columns if none are specified
	}

	// FROM clause
	query.WriteString(" FROM ")
	query.WriteString(table)

	// Append any join clauses if provided
	if len(joins) > 0 {
		for _, join := range joins {
			query.WriteString(" ")
			query.WriteString(join)
		}
	}

	// WHERE clause
	if len(conditions) > 0 {
		query.WriteString(" WHERE ")
		conditionStrings := []string{}
		i := 1
		for col, val := range conditions {
			fmt.Println("col->", col)
			fmt.Println("val->", val)
			if isPG {
				conditionStrings = append(conditionStrings, fmt.Sprintf("%s = $%d", col, i)) // Use ? as placeholder
				i++
			} else {
				conditionStrings = append(conditionStrings, fmt.Sprintf("%s = :d", col, i)) // Use ? as placeholder
			}
			values = append(values, val)
		}
		query.WriteString(strings.Join(conditionStrings, " AND "))
	}

	// GROUP BY clause
	if len(groupBy) > 0 {
		query.WriteString(" GROUP BY ")
		query.WriteString(strings.Join(groupBy, ", "))
	}

	// ORDER BY clause
	if len(orderBy) > 0 {
		query.WriteString(" ORDER BY ")
		query.WriteString(strings.Join(orderBy, ", "))
	}

	// Add LIMIT and OFFSET for pagination
	if limit > 0 {
		query.WriteString(fmt.Sprintf(" LIMIT %d", limit))
	}
	if offset > 0 {
		query.WriteString(fmt.Sprintf(" OFFSET %d", offset))
	}

	// Return the constructed query and the values to be used in a prepared statement
	return query.String(), values
}
func TableSchema(pseudoColName string, Schema map[string]string) (string, string, int) {
	columnName, colType, colSize := "", "", 0

	if colSchemainMap, exists := Schema[pseudoColName]; exists {
		colSlice := strings.Split(colSchemainMap, ",")
		columnName = colSlice[0]
		colType = colSlice[1]
		colSize = StringToInteger(colSlice[2])
	}

	return columnName, colType, colSize
}

func FormatCurrency(amount int) string {
	defer PanicHandler(true, false, "Panic error encountered in FormatCurrency function!!")

	str := fmt.Sprintf("%d", amount)
	n := len(str)
	if n <= 3 {
		return "INR " + str
	}
	lastThree := str[n-3:]
	rest := str[:n-3]
	formatted := strings.Builder{}
	for i, r := range rest {
		if i > 0 && (len(rest)-i)%2 == 0 {
			formatted.WriteString(",")
		}
		formatted.WriteRune(r)
	}
	return "INR " + formatted.String() + "," + lastThree
}

func NumeralMapping(number int) string {
	defer PanicHandler(true, false, "Panic error encountered in NumeralMapping function!!")

	ends := []string{"th", "st", "nd", "rd", "th", "th", "th", "th", "th", "th"}

	if number%100 >= 11 && number%100 <= 13 {
		return fmt.Sprintf("%dth", number)
	}

	return fmt.Sprintf("%d%s", number, ends[number%10])
}

func GetEncryptedID(id string) string {
	key := "1996c39iil"
	strVal := rc4(key, id)
	encID := base64.StdEncoding.EncodeToString([]byte(strVal))
	return encID
}

// rc4 encrypts the input string using the RC4 algorithm with the provided key
func rc4(key, str string) string {
	// Initialize the state array
	s := make([]int, 256)
	for i := 0; i < 256; i++ {
		s[i] = i
	}

	// Scramble the state array using the key
	j := 0
	for i := 0; i < 256; i++ {
		j = (j + s[i] + int(key[i%len(key)])) % 256
		s[i], s[j] = s[j], s[i]
	}

	// RC4 encryption
	i, j := 0, 0
	var res bytes.Buffer
	for y := 0; y < len(str); y++ {
		i = (i + 1) % 256
		j = (j + s[i]) % 256
		s[i], s[j] = s[j], s[i]
		k := s[(s[i]+s[j])%256]
		res.WriteByte(str[y] ^ byte(k))
	}

	return res.String()
}

func MakeAccountMasked(accNum string) string {
	maskedAccNum := ""
	if len(accNum) >= 6 {
		maskedAccNum = accNum[:3]
		for i := 0; i < len(accNum)-6; i += 1 {
			maskedAccNum += "*"
		}
		maskedAccNum += accNum[:len(accNum)-3]
	} else {
		maskedAccNum = accNum
	}
	return maskedAccNum
}

func FormatDate(dateStr string) string {
	parsedTime, err := time.Parse("02-01-2006 15:04:05 -0700", dateStr)
	if err != nil {
		return dateStr
	}
	return strings.ToUpper(parsedTime.Format("02-Jan-06"))
}

func MD5Hash(text string) string {
	hash := md5.Sum([]byte(text))      // Compute MD5 hash
	return hex.EncodeToString(hash[:]) // Convert to hex string
}
