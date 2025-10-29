package serializers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"

	"hr-backend/sharedUtilities/lib/utils"

	"github.com/gin-gonic/gin"
)

func ExtractParams(c *gin.Context) map[string]string {
	defer utils.PanicHandler(true, false, "Panic Enountered in ExtractParams function")

	params := make(map[string]string)

	// Extract query parameters for GET requests
	if c.Request.Method == "GET" {
		for key, values := range c.Request.URL.Query() {
			if len(values) > 0 {
				params[key] = values[0]
			} else {
				params[key] = ""
			}
		}
	}

	// Extract form parameters for POST requests
	if c.Request.Method == "POST" {
		c.Request.ParseMultipartForm(1024)
		for key, values := range c.Request.PostForm {
			if len(values) > 0 {
				params[key] = values[0]
			} else {
				params[key] = ""
			}
		}
	}

	if c.Request.Method == "PUT" {
		for key, values := range c.Request.URL.Query() {
			if len(values) > 0 {
				params[key] = values[0]
			} else {
				params[key] = ""
			}
		}

		if strings.Contains(c.Request.Header.Get("Content-Type"), "application/json") {
			requestBody, readAllErr := io.ReadAll(c.Request.Body)    // storing request body in variable
			bodyReader := io.NopCloser(bytes.NewBuffer(requestBody)) // creating a reader with requestBody

			if readAllErr != nil {
				params["extract_error"] = readAllErr.Error()
			} else {
				postParams := make(map[string]interface{})
				decodeErr := json.NewDecoder(bodyReader).Decode(&postParams) // decoding the bodyReader
				if decodeErr != nil {
					params["extract_error"] = decodeErr.Error()
				} else {
					for key, values := range postParams {
						params[key] = utils.InterfaceToString(values)
					}
				}
			}

			c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody)) // storing requestBody in c.Request.Body so that it can be decoded once again
		}
	}

	return params
}

// function to extract parameters in json body along with url or postForm for POST requests
func ExtractMultipartPOSTParams(c *gin.Context, paramType string) map[string]string {
	params := make(map[string]string)

	if paramType == "url" {
		for key, values := range c.Request.URL.Query() {
			if len(values) > 0 {
				params[key] = values[0]
			} else {
				params[key] = ""
			}
		}
	} else if paramType == "postForm" {
		c.Request.ParseMultipartForm(1024)
		for key, values := range c.Request.PostForm {
			if len(values) > 0 {
				params[key] = values[0]
			} else {
				params[key] = ""
			}
		}
	}

	// adding for extracting json parameters from POST requests
	if strings.Contains(c.Request.Header.Get("Content-Type"), "application/json") {
		requestBody, readAllErr := io.ReadAll(c.Request.Body)    // storing request body in variable
		bodyReader := io.NopCloser(bytes.NewBuffer(requestBody)) // creating a reader with requestBody

		if readAllErr != nil {
			params["extract_error"] = readAllErr.Error()
		} else {
			postParams := make(map[string]interface{})
			decodeErr := json.NewDecoder(bodyReader).Decode(&postParams) // decoding the bodyReader
			if decodeErr != nil {
				params["extract_error"] = decodeErr.Error()
			} else {
				for key, values := range postParams {
					params[key] = utils.InterfaceToString(values)
				}
			}
		}

		c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody)) // storing requestBody in c.Request.Body so that it can be decoded once again
	}

	return params
}

func ExtractParamsRaw(c *gin.Context) gin.H {
	defer utils.PanicHandler(true, false, "Panic Enountered in ExtractParamsRaw function")
	params := make(map[string]interface{})

	if (c.Request.Method == "POST" || c.Request.Method == "PUT") && c.Request.Header.Get("Content-Type") == "application/json" {
		// Parse the JSON data into a map
		var jsonData map[string]interface{}
		if err := json.NewDecoder(c.Request.Body).Decode(&jsonData); err != nil {
			utils.SendErrAlerts(err, "Error in ExtractParamsRaw function.")
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return nil
		}

		// Add the JSON parameters to the params map
		for key, value := range jsonData {
			params[key] = value
		}

	}
	return gin.H{"params": params}
}

func ExtractParamsRecursiveRaw(c *gin.Context) gin.H {
	defer utils.PanicHandler(true, false, "Panic Encountered in ExtractParamsRecursiveRaw function")
	params := make(map[string]interface{})

	if c.Request.Method == "POST" && c.Request.Header.Get("Content-Type") == "application/json" {
		// Parse the JSON data into a map
		var jsonData map[string]interface{}
		if err := json.NewDecoder(c.Request.Body).Decode(&jsonData); err != nil {
			utils.SendErrAlerts(err, "Error in ExtractParamsRaw function.")
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return nil
		}

		// Function to handle nested JSON structures
		var processJSON func(data map[string]interface{}, prefix string)
		processJSON = func(data map[string]interface{}, prefix string) {
			for key, value := range data {
				newKey := key
				if prefix != "" {
					newKey = fmt.Sprintf("%s.%s", prefix, key)
				}

				switch v := value.(type) {
				case map[string]interface{}:
					processJSON(v, newKey)
				default:
					params[newKey] = v
				}
			}
		}

		// Process the JSON parameters
		processJSON(jsonData, "")

	}
	return gin.H{"params": params}
}

func BindParams(inputs interface{}, c *gin.Context, logs *utils.MerpGoLogs) map[string]interface{} {
	defer utils.PanicHandler(true, false, "Panic Encountered in BindParams function")

	bindOutput := make(map[string]interface{})

	if err := c.ShouldBind(inputs); err != nil {
		bindOutput["status"] = http.StatusBadRequest
		bindOutput["message"] = "Invalid param datatype!"
		bindOutput["data"] = make([]interface{}, 0)
		logs.Code, logs.Message, logs.Error = http.StatusBadRequest, "Invalid params datatype!", err.Error()
	} else {
		paramsMap := make(map[string]interface{})
		val := reflect.Indirect(reflect.ValueOf(inputs))
		typ := val.Type()

		for i := 0; i < val.NumField(); i++ {
			field := val.Field(i)
			if field.IsValid() && field.CanInterface() {
				fieldName := typ.Field(i).Tag.Get("form")
				if fieldName != "" {
					paramsMap[fieldName] = field.Interface()
				}
			}
		}

		paramsMap["hostname"] = c.Request.Host
		bindOutput["status"] = http.StatusOK
		bindOutput["message"] = "Success"
		bindOutput["data"] = paramsMap
	}
	return bindOutput
}

func BindParamsNew(inputs interface{}, c *gin.Context, logs *utils.MerpGoLogs) map[string]interface{} {
	defer utils.PanicHandler(true, false, "Panic Encountered in BindParams function")

	bindOutput := make(map[string]interface{})

	if err := c.ShouldBind(inputs); err != nil {
		bindOutput["status"] = http.StatusBadRequest
		bindOutput["message"] = "Invalid param datatype!"
		bindOutput["data"] = make([]interface{}, 0)
		logs.Code, logs.Message, logs.Error = http.StatusBadRequest, "Invalid params datatype!", err.Error()
		return bindOutput // Return early in case of error
	}

	paramsMap := make(map[string]interface{})
	val := reflect.Indirect(reflect.ValueOf(inputs))
	typ := val.Type()

	// Iterate over the fields of the main struct
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldName := typ.Field(i).Tag.Get("form")
		if fieldName == "" {
			fieldName = typ.Field(i).Tag.Get("json") // Fallback to JSON tag
		}

		if field.IsValid() && field.CanInterface() {
			paramsMap[fieldName] = field.Interface() // Store the field value

			// Check if this field is toBeInserted and is a map or struct
			if fieldName == "toBeInserted" || fieldName == "toBeUpdated" {
				if field.Kind() == reflect.Slice {
					// Handle slice of maps (if toBeInserted is a slice of objects)
					slice := field.Interface().([]interface{})
					nestedData := make([]map[string]interface{}, len(slice))

					for j := 0; j < len(slice); j++ {
						if nestedMap, ok := slice[j].(map[string]interface{}); ok {
							nestedData[j] = nestedMap // Add the nested key-value pairs
						}
					}

					paramsMap[fieldName] = nestedData // Store the slice of maps
				} else if field.Kind() == reflect.Map {
					// Handle single map if toBeInserted is a single object
					nestedData := make(map[string]interface{})
					for _, key := range field.MapKeys() {
						nestedData[key.String()] = field.MapIndex(key).Interface()
					}
					paramsMap[fieldName] = nestedData // Store the nested data
				} else if field.Kind() == reflect.Struct {
					// Handle struct (if toBeInserted is a struct)
					nestedData := make(map[string]interface{})
					for j := 0; j < field.NumField(); j++ {
						nestedField := field.Field(j)
						nestedFieldName := field.Type().Field(j).Tag.Get("json")
						if nestedFieldName == "" {
							nestedFieldName = field.Type().Field(j).Name
						}
						nestedData[nestedFieldName] = nestedField.Interface()
					}
					paramsMap[fieldName] = nestedData // Store the nested data
				}
			}
		}
	}

	// Add hostname to the params map
	paramsMap["hostname"] = c.Request.Host
	bindOutput["status"] = http.StatusOK
	bindOutput["message"] = "Success"
	bindOutput["data"] = paramsMap
	return bindOutput
}

func BindParamsNewArray(inputs interface{}, c *gin.Context, logs *utils.MerpGoLogs) map[string]interface{} {
	defer utils.PanicHandler(true, false, "Panic Encountered in BindParams function")

	bindOutput := make(map[string]interface{})

	if err := c.ShouldBindJSON(inputs); err != nil {
		bindOutput["status"] = http.StatusBadRequest
		bindOutput["message"] = "Invalid param datatype!"
		bindOutput["data"] = make([]interface{}, 0)
		logs.Code, logs.Message, logs.Error = http.StatusBadRequest, "Invalid params datatype!", err.Error()
		return bindOutput
	}

	// Convert inputs to a map using reflection
	paramsMap := make(map[string]interface{})
	val := reflect.Indirect(reflect.ValueOf(inputs))
	typ := val.Type()

	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldName := typ.Field(i).Tag.Get("json")

		if fieldName == "" {
			fieldName = typ.Field(i).Name
		}

		if field.IsValid() && field.CanInterface() {
			paramsMap[fieldName] = field.Interface()
		}
	}

	// Add hostname
	paramsMap["hostname"] = c.Request.Host

	// Success response
	bindOutput["status"] = http.StatusOK
	bindOutput["message"] = "Success"
	bindOutput["data"] = paramsMap

	return bindOutput
}
