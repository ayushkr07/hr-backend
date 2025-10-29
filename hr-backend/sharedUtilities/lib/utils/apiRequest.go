package utils

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"hr-backend/sharedUtilities/tracing"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/parnurzeal/gorequest"
)

// ApiGetQueryFunction function to hit the get api requests
func ApiGetQueryFunction(apiDomain string, apiRoute string, dataPosted map[string]interface{}, timeout time.Duration) ([]byte, []error) {
	var queryPath string
	for key, value := range dataPosted {
		valueQuery := url.QueryEscape(fmt.Sprintf("%v", value))
		queryPath = queryPath + key + "=" + valueQuery + "&"
	}
	queryPath = strings.TrimRight(queryPath, "&")
	apiHitUrl := GetApiHitUrl(apiDomain, apiRoute)
	request := gorequest.New().Timeout(timeout)
	_, responseData, errSlice := request.Get(apiHitUrl).Query(queryPath).End()
	return []byte(responseData), errSlice
}

func ApiPostJsonQueryFunction(apiHitUrl string, dataPosted map[string]interface{}, timeout time.Duration) (string, error) {
	defer PanicHandler(true, false, "Panic error encountered in ApiPostJsonQueryFunction!")
	responseStr := ""
	requestparams, err := json.Marshal(dataPosted)
	if err != nil {
		FailOnError(err, "Error with Unmarshalling the Request Data")
	} else {
		client := http.Client{
			Timeout: timeout,
		}
		resp, err := client.Post(apiHitUrl, "application/json", strings.NewReader(string(requestparams)))
		if err != nil {
			FailOnError(err, "Error with API response")
		} else {
			if resp != nil && resp.Body != nil {
				defer resp.Body.Close()
			}
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				FailOnError(err, "Error with API response Marshalling")
			} else {
				responseStr = string(body)
			}
		}
	}
	return responseStr, err
}

func ApiPostMixedQueryFunction(apiHitUrl string, dataPosted map[string]interface{}, timeout time.Duration) int {
	defer PanicHandler(true, false, "Panic Encountered in ApiPostMixedQueryFunction function.")
	parametersJson, err := json.Marshal(dataPosted)
	statusCode := 204
	if err != nil {
		FailOnError(err, "Error in Marshalling; ApiPostMixedQueryFunction")
	} else {
		request := gorequest.New().Timeout(timeout)
		gorequestResponse, _, _ := request.Post(apiHitUrl).Set("Content-Type", "application/json").Send(string(parametersJson)).End()
		statusCode = gorequestResponse.StatusCode
	}
	return statusCode
}

func ApiPostQueryFunction(apiDomain string, apiRoute string, dataPosted map[string]interface{}, timeout time.Duration) ([]byte, []error) {
	apiHitUrl := GetApiHitUrl(apiDomain, apiRoute)
	request := gorequest.New().Timeout(timeout)
	_, responseData, errSlice := request.Post(apiHitUrl).Type("multipart").SendMap(dataPosted).End()
	return []byte(responseData), errSlice
}

func ApiPosturlencodedFunction(apiHitUrl string, dataPosted url.Values, timeout time.Duration) (string, error) {
	defer PanicHandler(true, false, "Panic error encountered in ApiPosturlencodedFunction!")
	responseStr := ""

	client := http.Client{
		Timeout: timeout,
	}

	req, err2 := http.NewRequest("POST", apiHitUrl, strings.NewReader(dataPosted.Encode()))
	if err2 != nil {
		FailOnError(err2, "Error creating request")
		return responseStr, err2
	}

	// Set the Content-Type header to application/x-www-form-urlencoded
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	resp, err := client.Do(req)
	if err != nil {
		FailOnError(err, "Error with API response")
	} else {
		if resp != nil && resp.Body != nil {
			defer resp.Body.Close()
		}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			FailOnError(err, "Error with API response Marshalling")
		} else {
			responseStr = string(body)
		}
	}

	return responseStr, err
}

func ApiPostformdataFunction(apiHitUrl string, dataPosted map[string]interface{}, timeout time.Duration) (string, error) {
	defer PanicHandler(true, false, "Panic error encountered in ApiPostformdataFunction!")
	responseStr := ""

	payload := &bytes.Buffer{}
	writer := multipart.NewWriter(payload)

	for key, value := range dataPosted {
		valueStr := fmt.Sprintf("%v", value)
		writer.WriteField(key, valueStr)
	}

	writer.Close()

	client := http.Client{
		Timeout: timeout,
	}

	req, err2 := http.NewRequest("POST", apiHitUrl, payload)
	if err2 != nil {
		SendErrAlerts(err2, "Error creating request")
		return responseStr, err2
	}

	// Set the Content-Type header to application/x-www-form-urlencoded
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := client.Do(req)
	if err != nil {
		SendErrAlerts(err, "Error with API response")
	} else {
		if resp != nil && resp.Body != nil {
			defer resp.Body.Close()
		}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			SendErrAlerts(err, "Error with API response Marshalling")
		} else {
			responseStr = string(body)
		}
	}

	return responseStr, err
}
func FetchDataFromURL(url string, params map[string]string) (map[string]string, error) {
	var data map[string]string

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return data, err
	}

	// Add query parameters to the request
	query := req.URL.Query()
	for key, value := range params {
		query.Add(key, value)
	}
	req.URL.RawQuery = query.Encode()

	resp, err := client.Do(req)
	if err != nil {
		return data, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return data, fmt.Errorf("HTTP request failed with status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return data, err
	}

	err = json.Unmarshal(body, &data)
	if err != nil {
		return data, err
	}

	return data, nil
}

func FetchDataFromURLV1(url string, params map[string]string, timeout ...time.Duration) (map[string]interface{}, error) {
	var data map[string]interface{}

	var clientTimeout time.Duration
	if len(timeout) > 0 {
		clientTimeout = timeout[0]
	} else {
		clientTimeout = 6 * time.Second
	}

	client := &http.Client{
		Timeout: clientTimeout,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return data, err
	}

	// Add query parameters to the request
	query := req.URL.Query()
	for key, value := range params {
		query.Add(key, value)
	}
	req.URL.RawQuery = query.Encode()

	resp, err := client.Do(req)
	if err != nil {
		return data, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return data, fmt.Errorf("HTTP request failed with status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return data, err
	}

	err = json.Unmarshal(body, &data)
	if err != nil {
		return data, err
	}

	return data, nil
}

func FetchDataFromURLV2(url string, params map[string]string, timeout ...time.Duration) (interface{}, error) {
	var result interface{}

	var clientTimeout time.Duration
	if len(timeout) > 0 {
		clientTimeout = timeout[0]
	} else {
		clientTimeout = 6 * time.Second
	}

	client := &http.Client{
		Timeout: clientTimeout,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return result, err
	}

	// Add query parameters to the request
	query := req.URL.Query()
	for key, value := range params {
		query.Add(key, value)
	}
	req.URL.RawQuery = query.Encode()

	resp, err := client.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return result, fmt.Errorf("HTTP request failed with status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return result, err
	}

	// Unmarshal into a generic interface to handle both objects and arrays
	err = json.Unmarshal(body, &result)
	if err != nil {
		return result, err
	}
	return result, nil
}

func ApiPostQueryFunctionV1(apiHitUrl string, dataPosted map[string]interface{}) ([]byte, []error) {
	request := gorequest.New()
	_, responseData, err := request.Post(apiHitUrl).Type("multipart").SendMap(dataPosted).End()
	return []byte(responseData), err
}

func ApiPostPlainTextQueryFunction(apiHitUrl string, dataPosted map[string]interface{}, timeout time.Duration) (string, error) {
	defer PanicHandler(true, false, "Panic error encountered in ApiPostPlainTextQueryFunction!")
	jsonData, err := json.Marshal(dataPosted)
	if err != nil {
		return "", err
	}
	responseStr := ""
	client := http.Client{
		Timeout: timeout,
	}

	req, err := http.NewRequest("POST", apiHitUrl, strings.NewReader(string(jsonData)))
	if err != nil {
		FailOnError(err, "Error creating request")
		return "", err
	}

	req.Header.Set("Content-Type", "text/plain")

	resp, err := client.Do(req)
	if err != nil {
		FailOnError(err, "Error executing API request")
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		FailOnError(err, "Error reading API response")
		return "", err
	}

	responseStr = string(body)
	return responseStr, nil
}

func ApiGetPlainTextQueryFunction(apiHitUrl string, timeout time.Duration) (string, error) {
	client := &http.Client{
		Timeout: timeout,
	}

	req, err := http.NewRequest("GET", apiHitUrl, nil)
	if err != nil {
		return "", fmt.Errorf("error creating request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("error executing API request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error reading API response: %w", err)
	}

	return string(body), nil
}

func ApiPostJsonQueryFunctionWithAuthHeader(apiHitUrl string, dataPosted map[string]interface{}, timeout time.Duration, authToken string) (string, error) {
	defer PanicHandler(true, false, "Panic error encountered in ApiPostJsonQueryFunctionWithAuthHeader!")
	responseStr := ""

	// Convert data to JSON
	requestParams, err := json.Marshal(dataPosted)
	if err != nil {
		FailOnError(err, "Error with Marshalling the Request Data")
		return "", err
	}

	// Create a new HTTP request
	req, err := http.NewRequest("POST", apiHitUrl, bytes.NewBuffer(requestParams))
	if err != nil {
		FailOnError(err, "Error creating request")
		return "", err
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")   // JSON content type
	req.Header.Set("Authorization", "Bearer "+authToken) // Authentication token

	// Create an HTTP client with timeout
	client := &http.Client{
		Timeout: timeout,
	}

	// Send the request
	resp, err := client.Do(req)
	if err != nil {
		FailOnError(err, "Error with API response")
		return "", err
	}
	defer resp.Body.Close() // Ensure the body is closed

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		FailOnError(err, "Error with API response reading")
		return "", err
	}

	responseStr = string(body)
	return responseStr, nil
}

func FetchDataFromURLV3(url string, params map[string]string, timeout ...time.Duration) (map[string]interface{}, error) {
	var data map[string]interface{}

	var clientTimeout time.Duration
	if len(timeout) > 0 {
		clientTimeout = timeout[0]
	} else {
		clientTimeout = 6 * time.Second
	}

	client := &http.Client{
		Timeout: clientTimeout,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return data, err
	}

	// Add query parameters to the request
	query := req.URL.Query()
	for key, value := range params {
		query.Add(key, value)
	}
	req.URL.RawQuery = query.Encode()

	resp, err := client.Do(req)
	if err != nil {
		return data, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return data, err
	}

	err = json.Unmarshal(body, &data)
	if err != nil {
		indexofbrac := bytes.IndexByte(body, '{')
		if indexofbrac == -1 {
			return data, err
		} else {
			refinedBody := body[indexofbrac:]
			err = json.Unmarshal(refinedBody, &data)
			return data, err
		}
	}

	return data, nil
}
func ApiPostMixedQueryFunctionV2(apiHitUrl string, dataPosted map[string]interface{}, timeout time.Duration) gorequest.Response {
	defer PanicHandler(true, false, "Panic Encountered in ApiPostMixedQueryFunctionV2 function.")
	parametersJson, err := json.Marshal(dataPosted)
	var resp gorequest.Response
	// resp.StatusCode = 204
	if err != nil {
		FailOnError(err, "Error in Marshalling; ApiPostMixedQueryFunction")
	} else {
		request := gorequest.New().Timeout(timeout)
		gorequestResponse, _, _ := request.Post(apiHitUrl).Set("Content-Type", "application/json").Send(string(parametersJson)).End()
		fmt.Println("gorequestResponse->", gorequestResponse)
		resp = gorequestResponse
	}
	return resp
}
func FetchDataFromURLWithAPM(url string, params map[string]string, ctx context.Context, timeout ...time.Duration) (interface{}, error) {
	var result interface{}

	var clientTimeout time.Duration
	if len(timeout) > 0 {
		clientTimeout = timeout[0]
	} else {
		clientTimeout = 6 * time.Second
	}

	client := &http.Client{
		Timeout: clientTimeout,
	}

	client = tracing.APMWrapClient(client)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return result, err
	}

	query := req.URL.Query()
	for key, value := range params {
		query.Add(key, value)
	}
	req.URL.RawQuery = query.Encode()

	resp, err := client.Do(req.WithContext(ctx))
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return result, fmt.Errorf("HTTP request failed with status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return result, err
	}

	err = json.Unmarshal(body, &result)
	if err != nil {
		return result, err
	}
	return result, nil
}

func ApiPostPlainTextQueryFunctionWithAPM(apiHitUrl string, dataPosted map[string]interface{}, timeout time.Duration, ctx context.Context) (string, error) {
	defer PanicHandler(true, false, "Panic error encountered in ApiPostPlainTextQueryFunction!")
	jsonData, err := json.Marshal(dataPosted)
	if err != nil {
		return "", err
	}
	responseStr := ""
	client := http.Client{
		Timeout: timeout,
	}

	clientAdd := tracing.APMWrapClient(&client)

	client = *clientAdd

	req, err := http.NewRequest("POST", apiHitUrl, strings.NewReader(string(jsonData)))
	if err != nil {
		FailOnError(err, "Error creating request")
		return "", err
	}

	req.Header.Set("Content-Type", "text/plain")

	resp, err := client.Do(req.WithContext(ctx))
	if err != nil {
		FailOnError(err, "Error executing API request")
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		FailOnError(err, "Error reading API response")
		return "", err
	}

	responseStr = string(body)
	return responseStr, nil
}
