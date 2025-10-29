package utils

import (
	"os"
	"strings"
	"time"
)

func CMailService(dataPosted map[string]interface{}) (string, error) {
	defer PanicHandler(true, false, "Panic Error in Cmail Service")
	str := ""
	url := GetApiHitUrl("cmail", "mail")
	timeout := time.Duration(GetInt("apis.cmail.timeout")) * (time.Second)
	if url == "" {
		env := strings.ToUpper(os.Getenv("GO_ENV"))
		if env == "DEV" {
			url = "http://dev-cnotify.indiamart.com/mail"
			timeout = 5 * (time.Second)
		} else {
			url = "http://cmail.imutils.com/mail"
			timeout = 1 * (time.Second)
		}
	}
	str, err := ApiPostJsonQueryFunction(url, dataPosted, timeout)
	return str, err
}

// function to get processid and template id for central mailer on the basis of mail category
func GetCmailTemplateProcessId(category string) (string, string) {
	defer PanicHandler(true, false, "Panic Error in GetCmailTemplateProcessId")

	switch category {
	case category:
		return GetString("apis.cmail." + category + ".processId"), GetString("apis.cmail." + category + ".templateId")

	default:
		return GetString("apis.cmail.default.processId"), GetString("apis.cmail.default.templateId")
	}
}
