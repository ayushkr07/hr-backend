package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/newrelic/go-agent/v3/integrations/nrgin"
	"github.com/newrelic/go-agent/v3/newrelic"
	"go.elastic.co/apm/module/apmgin/v2"
)

func SetupMiddleware(r *gin.Engine) {
	defer PanicHandler(true, false, "Panic Error encountered in SetupMiddleware")

	// Set up New Relic
	newRelicLicense := GetSecret("new-relic.licensekey")
	newRelicAppName := GetString("new-relic.appname")

	if newRelicLicense == "" {
		return
	}

	app, err := newrelic.NewApplication(
		newrelic.ConfigAppName(newRelicAppName),
		newrelic.ConfigLicense(newRelicLicense),
		newrelic.ConfigDistributedTracerEnabled(true),
	)
	app = nil
	err = nil
	if err != nil {
		fmt.Println("New Relic initiation failed!! Error: ", err)
		return
	}
	r.Use(nrgin.Middleware(app))

	// For APM
	r.Use(APMMiddleware(r)) // Attach APM middleware

	// access logs
	r.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		requestParams := ""
		if param.Method == "GET" {
			jsonParams, _ := json.Marshal(param.Request.URL.Query())
			requestParams = string(jsonParams)
		} else if param.Method == "POST" {
			CompleteReequestParams := make(map[string]url.Values)
			CompleteReequestParams["POST"] = param.Request.PostForm
			CompleteReequestParams["GET"] = param.Request.URL.Query()
			jsonParams, _ := json.Marshal(CompleteReequestParams)
			requestParams = string(jsonParams)
		} else if param.Method == "PUT" {
			jsonParams, _ := json.Marshal(param.Request.URL.Query())
			requestParams = string(jsonParams)
		}
		parsedURL, _ := url.Parse(param.Request.RequestURI)
		hostname, _ := os.Hostname()
		// Create a JSON object with the log data
		logData := gin.H{
			"serverTime":           param.TimeStamp.Add(-param.Latency).Format("2006-01-02 15:04:05"),
			"code":                 param.StatusCode,
			"request_type":         param.Method,
			"request_url":          parsedURL.Path,
			"response_time":        param.Latency.Microseconds(),
			"remote_addr":          param.ClientIP,
			"ErrorMessage":         param.ErrorMessage,
			"body_bytes_sent":      param.Request.ContentLength,
			"http_user_agent":      param.Request.UserAgent(),
			"http_x_forwarded_for": param.Request.Header.Get("X-Forwarded-For"),
			"request_params":       requestParams,
			"HOSTNAME":             hostname,
			"module":               Module,
		}
		// Convert the JSON object to a string
		logString, _ := json.Marshal(logData)

		currentTime := time.Now().Local()
		accessLogpath := filepath.Join("/var/log", "/application/hr-cluster")
		accessLogFileName := accessLogpath + "/accessLog_" + currentTime.Format("02_01_2006") + ".log"
		CreateCustomlog(string(logString), accessLogFileName)

		return fmt.Sprintf("%s\n", string(logString))
	}))

	r.Use(gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, recovered interface{}) {
		spaceName := "alerts"
		errorString := recovered.(error).Error()
		x := string(debug.Stack())
		x = strings.ReplaceAll(x, "<br>", "\n")
		additionalInfo := "\n*The error is :- " + errorString + "*"

		requestParams := ""
		if c.Request.Method == "GET" {
			jsonParams, _ := json.Marshal(c.Request.URL.Query())
			requestParams = string(jsonParams)
		} else if c.Request.Method == "POST" {
			c.Request.ParseMultipartForm(1024)
			jsonParams, _ := json.Marshal(c.Request.PostForm)
			requestParams = string(jsonParams)
		} else if c.Request.Method == "PUT" {
			jsonParams, _ := json.Marshal(c.Request.URL.Query())
			requestParams = string(jsonParams)
		}
		parsedURL, _ := url.Parse(c.Request.RequestURI)
		currentTime := time.Now()
		currentTimeString := currentTime.Format("2006-01-02 15:04:05")

		inputString := "*Input Params:*\n*Request Method:* " + c.Request.Method + "\n*Request URL:*" + parsedURL.Path + "\n*Request Params:* " + requestParams + "\n\n" + "*Time on Error Occured:* " + currentTimeString + "\n\n"

		message := "*PANIC ERROR ENCOUNTERED !!!!*\n\n*Stack Trace :-*\n" + x + "\n" + inputString + additionalInfo + "\n*=========================================================================*\n\n"
		go SendGchatMessage(message, "panic_alerts", spaceName)
		panicOutput := make(map[string]interface{})
		panicOutput["status"] = 500
		panicOutput["message"] = "Panic error occurred!!"
		c.JSON(http.StatusInternalServerError, panicOutput)
	}))
}
func SetupMiddlewareV1(r *gin.Engine) {
	defer PanicHandler(true, false, "Panic Error encountered in SetupMiddleware")
	// For APM
	r.Use(APMMiddleware(r)) // Attach APM middleware

	// access logs
	r.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		requestParams := ""
		if param.Method == "GET" {
			jsonParams, _ := json.Marshal(param.Request.URL.Query())
			requestParams = string(jsonParams)
		} else if param.Method == "POST" {
			CompleteReequestParams := make(map[string]url.Values)
			CompleteReequestParams["POST"] = param.Request.PostForm
			CompleteReequestParams["GET"] = param.Request.URL.Query()
			jsonParams, _ := json.Marshal(CompleteReequestParams)
			requestParams = string(jsonParams)
		} else if param.Method == "PUT" {
			jsonParams, _ := json.Marshal(param.Request.URL.Query())
			requestParams = string(jsonParams)
		}
		parsedURL, _ := url.Parse(param.Request.RequestURI)
		hostname, _ := os.Hostname()
		// Create a JSON object with the log data
		logData := gin.H{
			"serverTime":           param.TimeStamp.Add(-param.Latency).Format("2006-01-02 15:04:05"),
			"code":                 param.StatusCode,
			"request_type":         param.Method,
			"request_url":          parsedURL.Path,
			"response_time":        param.Latency.Microseconds(),
			"remote_addr":          param.ClientIP,
			"ErrorMessage":         param.ErrorMessage,
			"body_bytes_sent":      param.Request.ContentLength,
			"http_user_agent":      param.Request.UserAgent(),
			"http_x_forwarded_for": param.Request.Header.Get("X-Forwarded-For"),
			"request_params":       requestParams,
			"HOSTNAME":             hostname,
			"module":               Module,
		}
		// Convert the JSON object to a string
		logString, _ := json.Marshal(logData)

		currentTime := time.Now().Local()
		accessLogpath := filepath.Join("/var/log", "/application/hr-cluster")
		accessLogFileName := accessLogpath + "/accessLog_" + currentTime.Format("02_01_2006") + ".log"
		CreateCustomlog(string(logString), accessLogFileName)

		return fmt.Sprintf("%s\n", string(logString))
	}))

	r.Use(gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, recovered interface{}) {
		spaceName := "alerts"
		errorString := recovered.(error).Error()
		x := string(debug.Stack())
		x = strings.ReplaceAll(x, "<br>", "\n")
		additionalInfo := "\n*The error is :- " + errorString + "*"

		requestParams := ""
		if c.Request.Method == "GET" {
			jsonParams, _ := json.Marshal(c.Request.URL.Query())
			requestParams = string(jsonParams)
		} else if c.Request.Method == "POST" {
			c.Request.ParseMultipartForm(1024)
			jsonParams, _ := json.Marshal(c.Request.PostForm)
			requestParams = string(jsonParams)
		} else if c.Request.Method == "PUT" {
			jsonParams, _ := json.Marshal(c.Request.URL.Query())
			requestParams = string(jsonParams)
		}
		parsedURL, _ := url.Parse(c.Request.RequestURI)
		currentTime := time.Now()
		currentTimeString := currentTime.Format("2006-01-02 15:04:05")

		inputString := "*Input Params:*\n*Request Method:* " + c.Request.Method + "\n*Request URL:*" + parsedURL.Path + "\n*Request Params:* " + requestParams + "\n\n" + "*Time on Error Occured:* " + currentTimeString + "\n\n"

		message := "*PANIC ERROR ENCOUNTERED !!!!*\n\n*Stack Trace :-*\n" + x + "\n" + inputString + additionalInfo + "\n*=========================================================================*\n\n"
		go SendGchatMessage(message, "panic_alerts", spaceName)
		panicOutput := make(map[string]interface{})
		panicOutput["status"] = 500
		panicOutput["message"] = "Panic error occurred!!"
		c.JSON(http.StatusInternalServerError, panicOutput)
	}))
}

func CorsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Origin, Accept")
		c.Writer.Header().Set("Access-Control-Max-Age", "300")
		c.Writer.Header().Set("agent", "mw-b439a4514c277ce6fccc8f28ca817183")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(200)
			return
		}

		c.Next()
	}
}

// APMMiddleware attaches APM to all incoming requests in Gin
func APMMiddleware(r *gin.Engine) gin.HandlerFunc {
	return apmgin.Middleware(r) // Uses default APM configuration
}
