package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"

	"github.com/godror/godror"
)

// StringToInteger function to convert string to integer part
func StringToInteger(stringValue string) int {
	defer PanicHandler(true, false, "Panic Error encountered in StringToInteger Function")
	intValue, err := strconv.Atoi(stringValue)
	if err != nil {
		intValue = 0
	}
	return intValue
}

func StringToInteger64(stringValue string) int64 {
	defer PanicHandler(true, false, "Panic Error encountered in StringToInteger64 Function")
	intValue, err := strconv.ParseInt(stringValue, 10, 64)
	if err != nil {
		intValue = 0
	}
	return intValue
}

func StringToFloat(stringValue string) float64 {
	defer PanicHandler(true, false, "Panic Error encountered in StringToFloat Function")
	intValue, err := strconv.ParseFloat(stringValue, 64)
	if err != nil {
		intValue = 0
	}
	return intValue
}

// IntegerToString function to convert integer to string part
func IntegerToString(intValue int) string {
	defer PanicHandler(true, false, "Panic Error encountered in IntegerToString Function")
	stringValue := strconv.Itoa(intValue)
	return stringValue
}

// Integer64ToString function to convert integer64 to string part
func Integer64ToString(intValue int64) string {
	defer PanicHandler(true, false, "Panic Error encountered in IntegerToString Function")
	stringValue := strconv.FormatInt(intValue, 10)
	return stringValue
}

// FloatToString function to convert float64 to string part
func FloatToString(floatValue float64) string {
	defer PanicHandler(true, false, "Panic Error encountered in FloatToString Function")
	if floatValue > 0 {
		stringValue := strconv.FormatFloat(floatValue, 'f', 6, 64)
		return stringValue
	} else {
		return ""
	}
}

// BoolToString function to convert boolean to string part
func BoolToString(boolValue bool) string {
	defer PanicHandler(true, false, "Panic Error encountered in BoolToString Function")
	stringValue := strconv.FormatBool(boolValue)
	return stringValue
}

func KeyValuePairstoString(m map[string]interface{}) string {
	defer PanicHandler(true, false, "Panic Error encountered in KeyValuePairstoString Function")
	b := new(bytes.Buffer)
	for key, value := range m {
		fmt.Fprintf(b, "    %s:%s    ", key, value.(string))
	}
	return b.String()
}

func MapStringInterfaceToMapStringString(m map[string]interface{}) map[string]string {
	defer PanicHandler(true, false, "Panic Error encountered in MapStringInterfaceToMapStringString Function")
	data := make(map[string]string)
	for key, value := range m {
		data[key] = InterfaceToString(value)
	}
	return data
}

func Stripslashes(str string) string {
	defer PanicHandler(true, false, "Panic Error encountered in Stripslashes Function")
	stripSlash := strings.Replace(str, "\\", "", -1)
	return stripSlash
}

func InterfaceToString(data interface{}) string {
	defer PanicHandler(true, false, "Panic Error encountered in InterfaceToString Function")
	result := ""
	switch x := data.(type) {
	case nil:
		result = ""
	case string:
		result = data.(string)
	case int:
		value := data.(int)
		result = strconv.Itoa(value)
	case int64:
		num := data.(int64)
		result = strconv.FormatInt(num, 10)
	case time.Time:
		date := data.(time.Time)
		result = date.Format("02-01-2006 15:04:05 -0700")
	case float64:
		value := data.(float64)
		result = strconv.FormatFloat(value, 'f', 0, 64)
	case map[string]interface{}:
		jsonData, err := json.Marshal(data)
		if err != nil {
			fmt.Println("Error:", err)
			SendErrAlerts(err, "Error in conversion of interfaces{} to string")
			return result
		}
		result = string(jsonData)
	case []byte:
		result = string(x)
	case godror.Number:
		result = data.(godror.Number).String()
	default:
		fmt.Printf("Value : %v", data)
		fmt.Println(data, " found as ", x)
	}
	return result
}

func InterfaceToStringV1(data interface{}) string {
	defer PanicHandler(true, false, "Panic Error encountered in InterfaceToString Function")
	result := ""
	switch x := data.(type) {
	case nil:
		result = ""
	case string:
		result = data.(string)
	case int:
		value := data.(int)
		result = strconv.Itoa(value)
	case int64:
		num := data.(int64)
		result = strconv.FormatInt(num, 10)
	case time.Time:
		date := data.(time.Time)
		result = date.Format("02-01-2006 15:04:05 -0700")
	case float64:
		value := data.(float64)
		result = strconv.FormatFloat(value, 'f', 0, 64)
	case map[string]interface{}:
		jsonData, err := json.Marshal(data)
		if err != nil {
			fmt.Println("Error:", err)
			SendErrAlerts(err, "Error in conversion of interfaces{} to string")
			return result
		}
		result = string(jsonData)
	case map[string]string:
		jsonData, err := json.Marshal(data)
		if err != nil {
			fmt.Println("Error:", err)
			SendErrAlerts(err, "Error in conversion to string")
			return result
		}
		result = string(jsonData)
	case []byte:
		result = string(x)
	case godror.Number:
		result = data.(godror.Number).String()
	default:
		// fmt.Printf("Value : %v", data)
		// fmt.Println(data, " found as ", x)
	}
	return result
}

func InterfaceToStringNew(data interface{}) string {
	defer PanicHandler(true, false, "Panic Error encountered in InterfaceToString Function")
	result := ""
	switch x := data.(type) {
	case nil:
		result = ""
	case string:
		result = data.(string)
	case int:
		value := data.(int)
		result = strconv.Itoa(value)
	case int64:
		num := data.(int64)
		result = strconv.FormatInt(num, 10)
	case time.Time:
		date := data.(time.Time)
		result = date.Format("02-01-2006 15:04:05 -0700")
	case float64:
		value := data.(float64)
		result = strconv.FormatFloat(value, 'f', 6, 64)
		result = strings.Trim(result, "0")
		result = strings.Trim(result, ".")
	case map[string]interface{}:
		jsonData, err := json.Marshal(data)
		if err != nil {
			fmt.Println("Error:", err)
			SendErrAlerts(err, "Error in conversion of interfaces{} to string")
			return result
		}
		result = string(jsonData)
	case []byte:
		result = string(x)
	case godror.Number:
		result = data.(godror.Number).String()
	default:
		fmt.Printf("Value : %v", data)
		fmt.Println(data, " found as ", x)
	}
	return result
}

// function to convert string to html
func convert2html(str string) string {
	defer PanicHandler(true, false, "Panic Error encountered in convert2html Function")
	res1 := strings.Replace(str, "\r\n", "<br>", -2)
	mail := `<pre> ` + res1 + `</pre>`
	return mail
}

// function to convert slice of error in error string
func SliceOfErrorToString(errSlice []error) string {
	var errorStrings []string
	for _, err := range errSlice {
		errorStrings = append(errorStrings, err.Error())
	}
	return strings.Join(errorStrings, ", ")
}

// function to convert slice of byte in string
func SliceOfByteToString(byteSlice []byte) string {
	var byteStrings []string
	for _, byte := range byteSlice {
		byteStrings = append(byteStrings, string(byte))
	}
	return strings.Join(byteStrings, ", ")
}

// function to convert interface to int
func IntConvertor(value interface{}) int {
	defer PanicHandler(true, false, "Panic Error encountered in IntConvertor Function")
	var num int
	switch x := value.(type) {
	case float64:
		num = int(value.(float64))
	case int:
		num = value.(int)
	case int64:
		num = int(value.(int64))
	case string:
		num, _ = strconv.Atoi(value.(string))
	case []uint8:
		tempVal := value.([]uint8)
		intVal, _ := strconv.ParseInt(string(tempVal), 10, 64)
		num = int(intVal)
	default:
		{
			fmt.Println(value, " found as ", x)
			return -1
		}
	}
	return num
}

// function to get value of database table's column
func ColTypeValue(value interface{}, dataType string) interface{} {
	defer PanicHandler(true, false, "Panic encountered in ColTypeValue function")

	var actualVal interface{}

	if dataType == "string" {
		actualVal = InterfaceToString(value)
	} else if dataType == "int" {
		actualVal = IntConvertor(value)
	} else if dataType == "bool" {
		actualVal = value.(bool)
	} else {
		actualVal = InterfaceToString(value)
	}

	return actualVal
}

func ConvertDateFormat(dateStr, inputFormat, outputFormat string, logs *MerpGoLogs) (string, error) {
	defer PanicHandler(true, false, "Panic Error encountered in ConvertDateFormat function in conversion file")

	parsedDate, err := time.Parse(inputFormat, dateStr)
	if err != nil {
		logs.Error += "error parsing date in ConvertDateFormat: " + err.Error()
		return "", fmt.Errorf("error parsing date: %v", err)
	}
	return parsedDate.Format(outputFormat), nil
}

var commonFormats = []string{
	"2006-01-02",                // YYYY-MM-DD
	"02-01-2006",                // DD-MM-YYYY
	"01/02/2006",                // MM/DD/YYYY
	"02/01/2006",                // DD/MM/YYYY
	"2006/01/02",                // YYYY/MM/DD
	"2006.01.02",                // YYYY.MM.DD
	"02 Jan 2006",               // DD Mon YYYY
	"Jan 02, 2006",              // Mon DD, YYYY
	"Monday, 02-Jan-06",         // Day, DD-Mon-YY
	"2006-01-02T15:04:05Z07:00", // ISO 8601
	"02-01-06",                  // DD-MM-YY
	"2006-01-02 15:04:05",
}

// PredictDateFormat tries to determine the date format from a given date string
func PredictDateFormat(dateStr string) (string, error) {
	var err error

	for _, format := range commonFormats {
		if _, err = time.Parse(format, dateStr); err == nil {
			return format, nil
		}
	}

	return "", err
}

func ConvertDateFormatAutoInputDetect(dateStr, outputFormat string, logs *MerpGoLogs) (string, error) {
	defer PanicHandler(true, false, "Panic Error encountered in ConvertDateFormatAutoInputDetect function in conversion file")

	inputformat, err := PredictDateFormat(dateStr)

	if err != nil {
		logs.Error += "error parsing date in predicting input: " + err.Error()
		return "", err
	}

	parsedDate, err1 := time.Parse(inputformat, dateStr)
	if err1 != nil {
		logs.Error += "error parsing date in ConvertDateFormatAutoInputDetect ConvertDateFormat: " + err1.Error()
		return "", fmt.Errorf("error parsing date: %v", err1)
	}
	return parsedDate.Format(outputFormat), nil
}

func ConvertMonthToTitleCase(dateStr string, logs *MerpGoLogs) string {
	defer PanicHandler(true, false, "Panic Error encountered in ConvertMonthToTitleCase function in conversion file")

	parts := strings.Split(dateStr, "-")
	if len(parts) < 3 {
		logs.Error += "Error calculating  ConvertMonthToTitleCase Invalid date format:" + dateStr
		return dateStr
	}

	titleCaser := cases.Title(language.English)

	parts[1] = titleCaser.String(strings.ToLower(parts[1]))

	formattedDateStr1 := strings.Join(parts, "-")
	return formattedDateStr1
}

func TrimMap(m map[string]string) {
	for key, val := range m {
		m[key] = strings.TrimSuffix(val, ",")
	}
}

func ConvertStringSliceToInterfaceSlice(input []map[string]string) []map[string]interface{} {
	var result []map[string]interface{}
	for _, stringMap := range input {
		interfaceMap := make(map[string]interface{})
		for key, value := range stringMap {
			interfaceMap[key] = value
		}
		result = append(result, interfaceMap)
	}
	return result
}

func Deg2rad(deg float64) float64 {
	return deg * (math.Pi / 180)
}

func Rad2deg(rad float64) float64 {
	return rad * (180 / math.Pi)
}

func RoundToDecimalPlaces(value float64, places int) float64 {
	pow := math.Pow(10, float64(places))
	return math.Round(value*pow) / pow
}

func TransformKeyandValue(key string, value interface{}, re *regexp.Regexp) (string, interface{}) {
	upperKey := strings.ToUpper(key)
	switch v := value.(type) {
	case string:
		return upperKey, re.ReplaceAllString(v, "")
	case int:
		return upperKey, fmt.Sprintf("%d", v)
	case nil:
		return upperKey, ""
	case float64:
		if v == float64(int64(v)) {
			return upperKey, fmt.Sprintf("%d", int64(v))
		}
		return upperKey, fmt.Sprintf("%f", v)

	case int64:
		return upperKey, fmt.Sprintf("%d", v)
	default:
		return upperKey, value
	}
}

func ConvertToStringMapInterface(input []map[string]string) []map[string]interface{} {
	result := make([]map[string]interface{}, len(input))
	for i, m := range input {
		newMap := make(map[string]interface{})
		for k, v := range m {
			newMap[k] = v
		}
		result[i] = newMap
	}
	return result
}
func TrimOutputResp(outResp interface{}, rangeVal int) string {
	trimmedOutput := InterfaceToString(outResp)
	if len(trimmedOutput) > rangeVal {
		trimmedOutput = trimmedOutput[:rangeVal]
	}
	return trimmedOutput
}
func GetFloatValue(data map[string]interface{}, key string) float64 {
	if val, exists := data[key]; exists {
		switch v := val.(type) {
		case float64:
			return v
		case int:
			return float64(v)
		case int64:
			return float64(v)
		case string:
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				return f
			}
		}
	}
	return 0
}

func ConvertMapStringStringToMapStringInterface(original map[string]string) map[string]interface{} {
	newMap := make(map[string]interface{})
	for k, v := range original {
		newMap[k] = v
	}
	return newMap
}

func GetDefaultStringFromMapStringInterface(data map[string]interface{}, key string, defaultValue string) string {
	if val, exists := data[key]; exists {
		return strings.TrimSpace(fmt.Sprintf("%v", val))
	}
	return defaultValue
}
