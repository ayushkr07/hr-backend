package utils

import (
	"os"
	"runtime/debug"
	"strings"
)

func PanicHandler(gchatAlertReq bool, mailRequired bool, panicMessage string) {
	if panicCheck := recover(); panicCheck != nil {
		panicErr := panicCheck.(error)
		additionalInfo := ""
		if len(panicMessage) > 0 {
			additionalInfo = panicMessage + "<br>The error encountered is :- " + panicErr.Error()
		}
		env := strings.ToUpper(os.Getenv("GO_ENV"))
		x := string(debug.Stack())
		message := ""
		if mailRequired {
			category := "BI-SOA-Panic_mails"
			from := env + " MERP-GO Cluster Alerts"
			subject := env + " - MERP-GO Cluster Panic Alerts"
			x = strings.ReplaceAll(x, "\t", "<span>&nbsp;&nbsp;&nbsp;&nbsp;</span>")
			x = strings.ReplaceAll(x, "\n", "<br>")

			message = "<b style='font-size:1.2vw'>Panic error : </b><br><br><b>Stack Trace :- </b><br>" + x + "<br>" + "<b style='font-size:1.2vw'>" + additionalInfo + "</b>"
			go SendAlertMail(message, from, subject, category)
		}

		if gchatAlertReq {
			spaceName := "alerts"
			x = strings.ReplaceAll(x, "<br>", "\n")
			additionalInfo = panicMessage + "\n*The error is :- " + panicErr.Error() + "*"

			message = "*PANIC ERROR ENCOUNTERED !!!!*\n\n*Stack Trace :-*\n" + x + "\n" + additionalInfo + "\n*=========================================================================*\n\n"
			go SendGchatMessage(message, "panic_alerts", spaceName)
		}
		return
	}
}
