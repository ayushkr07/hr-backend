package utils

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

// SendAlertMail function for sending alert mail via cmail!
func SendAlertMail(msg string, fromname string, subject string, category string) {
	if os.Getenv("GO_ENV") == "" {
		mailinfo := fmt.Sprintf("Mail:\nFrom: %s\nSubject: %s\nBody: \n%s", fromname, subject, msg)
		fmt.Println(mailinfo)
	} else {
		if category != "" {
			body := convert2html(msg)
			data := make(map[string]string)
			data["unique_id"] = GenerateUniqueId()
			data["category"] = category
			data["mailfrom"] = "merp@indiamart.com"
			data["mailfromname"] = fromname
			data["subject"] = subject
			data["body"] = body
			data["to"] = "merpalerts@indiamart.com"

			ErrMail(data)
		}
	}
}

func ErrMail(data map[string]string) {
	defer PanicHandler(true, false, "Panic Error in Error Mailer")
	t := time.Now()
	var x = t.Format("01_02_2006")
	path, customLogs := filepath.Join("/var/log", "/application/hr-cluster")+"/errorMailer"+x+".txt", ""

	umail, sentdate, umailid := "MERP", "", ""
	currentTime := time.Now()
	sentdate = currentTime.Format("01-02-2006")
	date_time := currentTime.Format("20060102150405")
	random_no := (rand.Intn(99-10) + 10)
	s2 := strconv.Itoa(random_no)
	umailid = umail + "-66717-" + date_time + "-" + s2

	webhook := map[string]interface{}{
		"iilglusrid": "66717",
		"sentdate":   sentdate,
		"umailid":    umailid,
	}

	dynamic_html_tags := map[string]interface{}{
		"body": data["body"],
	}

	ccArr := []string{}
	process_id, template_id := GetCmailTemplateProcessId(data["category"])
	if process_id == "" || template_id == "" {
		env := strings.ToUpper(os.Getenv("GO_ENV"))
		process_id = "BI-SOA-ERROR"
		if env == "DEV" {
			template_id = "1019"
		} else {
			template_id = "795"
		}
	}
	params := map[string]interface{}{
		"processid":   process_id,
		"toEmail":     "merpalerts@indiamart.com",
		"emp_id":      "66717",
		"template_id": template_id,
		"fromEmail":   "Merp@indiamart.com",
		"macro": map[string]interface{}{
			"subject":  data["subject"],
			"category": data["category"],
			"fromName": data["mailfromname"],
		},
		"dynamic_html_tags": dynamic_html_tags,
		"cc":                ccArr,
		"webhook_params":    webhook,
	}

	marshaldata, _ := json.Marshal(params)
	inputdata := string(marshaldata)
	customLogs += "Params sent to API :- " + inputdata + "\n"

	resbody, err := CMailService(params)
	if err != nil {
		customLogs += "API Call error :- " + err.Error() + "\n"
	}
	var apires map[string]interface{}
	json.Unmarshal([]byte(resbody), &apires)
	webhookkey, _ := json.Marshal(webhook)
	webhookId := string(webhookkey)

	customLogs += "CMail API Response :- " + string(resbody) + "\n"
	customLogs += "Webhook id :- " + webhookId + "\n"
	customLogs += "==============================================================================\n\n"
	go CreateCustomlog(customLogs, path)
}

// FailOnError function send mail via centralised mailer when error!
func FailOnError(err error, msg string) {

	env := strings.ToUpper(os.Getenv("GO_ENV"))
	hostname, _ := os.Hostname()
	if err != nil {
		category := "BI-SOA-ERROR-MAILS"
		fmt.Println("The error encountered : ", err.Error())
		fmt.Println(msg)

		stackTrace := string(debug.Stack())
		stackTrace = strings.ReplaceAll(stackTrace, "\t", "<span>&nbsp;&nbsp;&nbsp;&nbsp;</span>")
		stackTrace = strings.ReplaceAll(stackTrace, "\n", "<br>")

		from := env + " Merp-Go Cluster Alerts"
		subject := env + " - Merp-Go Cluster Error Alerts"
		message := msg + "<br><b style='font-size:1vw'>The error encountered is :- " + err.Error()
		message += "<br><br>Hostname : " + hostname
		message += "<br>Module : " + Module
		message += "<br><br>Stack Trace :- </b><br>" + stackTrace
		go SendAlertMail(message, from, subject, category)
	}
}
