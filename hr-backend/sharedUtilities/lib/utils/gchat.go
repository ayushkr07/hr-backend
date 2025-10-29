package utils

import (
	"errors"
	"os"
	"runtime/debug"
	"strings"
	"time"
)

// send gchat message
func SendGchatMessage(message string, processName string, spaceName string) bool {
	defer PanicHandler(false, true, "Panic encountered in SendGchatMessage function.\nProcess name :- "+processName+"\nMessage being sent by gchat :- \n"+message)

	values := make(map[string]interface{})
	values["text"] = message

	var spaceid, key, token = "", "", ""
	spaceid = GetSecret("gchat." + spaceName + ".spaceid")
	key = GetSecret("gchat." + spaceName + ".key")
	token = GetSecret("gchat." + spaceName + "." + processName + ".token")

	if spaceid == "" || key == "" || token == "" {
		FailOnError(errors.New("secrets not found"), "Secrets not found for "+processName+" & "+spaceName)
		return false
	}

	timeout := time.Duration(GetInt("apis.gchat.timeout")) * (time.Second)
	urlString := GetApiHitUrl("gchat", "service") + spaceid + "/messages?key=" + key + "&token=" + token

	apiResponse := ApiPostMixedQueryFunction(urlString, values, timeout)
	if apiResponse != 200 {
		FailOnError(errors.New("gchat message not sent"), "Gchat Message not sent for "+processName+" & "+spaceName+"\nMessage being sent by gchat :- \n"+message)
		return false
	} else {
		return true
	}
}

// function to send Error alerts on google space
func SendErrAlerts(err error, msg string) {
	defer PanicHandler(false, true, "Panic encountered in SendErrAlerts function.\nMessage being sent by gchat :- \n"+msg)

	spaceName := "alerts"
	processName := GetStringConstant("gchat.process")

	stackTrace := string(debug.Stack())
	stackTrace = strings.ReplaceAll(stackTrace, "<br>", "\n")
	hostname, _ := os.Hostname()

	errString := "The Error is :- " + err.Error() + "\n"
	msg = strings.Join([]string{errString, msg}, "")
	msg += "\n\nHostname : " + hostname
	msg += "\nModule : " + Module
	msg += "\n\nStack Trace :- \n" + stackTrace
	msg += "\n=========================================================================\n"

	go SendGchatMessage(msg, processName, spaceName)
}
