package utils

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func GenerateOutputandLog(c *gin.Context, logs *MerpGoLogs, output interface{}, statuscode int) {
	defer PanicHandler(true, false, "Panic Error encountered in GenerateOutputandLog")
	startValue := logs.StartTime
	starttime := InterfaceToString(startValue)
	layout := "Jan 2, 2006 at 3:04:05.000 PM -0700"
	t, _ := time.Parse(layout, starttime)
	start := float64(t.UnixNano())
	end := GetTimeInNanoSeconds()
	responsetime := int((end - start) / 1000000)

	logs.ResponseTime = responsetime
	logs.LogType = "MERP_Go_Cluster"

	logs.UniqueId = GenerateUniqueId()

	if statuscode == http.StatusNoContent {
		statuscode = http.StatusOK
	}
	c.JSON(statuscode, output)
	go WriteLog(*logs, c)
}

func GenerateOutputandLogForAbortRequest(c *gin.Context, logs *MerpGoLogs, output interface{}, statuscode int) {
	defer PanicHandler(true, false, "Panic Error encountered in GenerateOutputandLog")
	startValue := logs.StartTime
	starttime := InterfaceToString(startValue)
	layout := "Jan 2, 2006 at 3:04:05.000 PM -0700"
	t, _ := time.Parse(layout, starttime)
	start := float64(t.UnixNano())
	end := GetTimeInNanoSeconds()
	responsetime := int((end - start) / 1000000)

	logs.ResponseTime = responsetime
	logs.LogType = "MERP_Go_Cluster"
	logs.UniqueId = GenerateUniqueId()

	if statuscode == http.StatusNoContent {
		statuscode = http.StatusOK
	}

	c.AbortWithStatus(statuscode)
	go WriteLog(*logs, c)
}

func GenerateOutputandLogMinify(c *gin.Context, logs *MerpGoLogs, output interface{}, statuscode int) {
	defer PanicHandler(true, false, "Panic Error encountered in GenerateOutputandLog")

	// Capture start and end time for logging
	startValue := logs.StartTime
	starttime := InterfaceToString(startValue)
	layout := "Jan 2, 2006 at 3:04:05.000 PM -0700"
	t, _ := time.Parse(layout, starttime)
	start := float64(t.UnixNano())
	end := GetTimeInNanoSeconds()
	responsetime := int((end - start) / 1000000)

	logs.ResponseTime = responsetime
	logs.LogType = "MERP_Go_Cluster"
	logs.UniqueId = GenerateUniqueId()

	// Default status code to OK if no content
	if statuscode == http.StatusNoContent {
		statuscode = http.StatusOK
	}

	// Minify the JSON output
	// Marshal the output to JSON without indentation
	minifiedJSON, err := json.Marshal(output)
	if err != nil {
		// Handle error if marshaling fails
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate response"})
		return
	}

	// Set the Content-Type to application/json and return the minified JSON response
	c.Header("Content-Type", "application/json")
	c.Data(statuscode, "application/json", minifiedJSON)

	// Log the details in the background (this will not block the response)
	go WriteLog(*logs, c)
}
