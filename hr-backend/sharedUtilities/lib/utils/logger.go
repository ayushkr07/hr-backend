package utils

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

var applogFile *os.File
var Module string

func getAppLogFile() *os.File {
	filePath := GetKibanaLogPath()
	logFile, err := os.OpenFile(filePath, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0666)
	if err != nil {
		SendErrAlerts(err, "Error in getAppLogFile func!!")
		panic(err)
	}
	return logFile
}

func SetModule(mod string) {
	Module = mod
}

// GetKibanaLogPath function to get the project root path
func GetKibanaLogPath() string {
	defer PanicHandler(true, false, "Panic Error encountered in GetKibanaLogPath")
	currentTime := time.Now().Local()
	path := filepath.Join("/var/log", "/application/hr-cluster")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		err1 := os.MkdirAll(path, 0755)
		fmt.Println(err1)
		SendErrAlerts(err, "Error in GetKibanaLogPath func!!")
	}
	kibanaLogPath := filepath.Join(path, "/applicationLog_"+currentTime.Format("02_01_2006")+".log")
	return kibanaLogPath
}

func WriteLog(logs MerpGoLogs, c *gin.Context) {

	logs.LogType = "MERP_Go_Cluster"

	logs.ModuleName = Module
	hostname, _ := os.Hostname()
	logs.Hostname = hostname
	mutex := GetContextMutex(c)

	jsonLogs, err := json.Marshal(logs)
	if err != nil {
		fmt.Println(err.Error())
		SendErrAlerts(err, "Error while json Marshalling in Write logs")
	}
	jsonLogString := string(jsonLogs)
	currentTime := time.Now().Local().Format("02_01_2006")

	mutex.Lock()
	if applogFile == nil || !strings.Contains(applogFile.Name(), currentTime) {
		applogFile = getAppLogFile()
	}

	if _, err := applogFile.WriteString(jsonLogString + "\n"); err != nil {
		fmt.Println(err.Error())
		SendErrAlerts(err, "Error while Writing application logs")
		panic(err)
	}
	mutex.Unlock()
}
