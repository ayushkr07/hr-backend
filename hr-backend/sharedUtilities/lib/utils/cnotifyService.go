package utils

import (
	"os"
	"strings"
	"time"
	"net/url"

)

func CNotifyService(dataPosted url.Values) (string, error) {
	defer PanicHandler(true, false, "Panic Error in CNotify Service")
	str := ""
	url := GetApiHitUrl("cnotify", "notification")
	timeout := time.Duration(GetInt("apis.cnotify.timeout")) * (time.Second)
	if url == "" {
		env := strings.ToUpper(os.Getenv("GO_ENV"))
		if env == "DEV" {
			url = "http://dev-cnotify.indiamart.com/notification"
			timeout = 5 * (time.Second)
		} else {
			url = "http://cnotify.imutils.com/notification"
			timeout = 1 * (time.Second)
		}
	}
	str, err := ApiPosturlencodedFunction(url, dataPosted, timeout)

	return str, err
}

