package onboardingsubmit

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"onboarding/apm"
	"onboarding/onboardingservice"
	"onboarding/tracing"
	"onboarding/utils"
)

// OnboardingSubmit handles the form submission controller for Area Manager onboarding
func OnboardingSubmit(c *gin.Context) {
	defer utils.PanicHandler(true, false, "Panic Encountered at OnboardingSubmitController")

	var logs utils.MerpGoLogs
	logs.StartTime = utils.GetTimeStampCurrent()
	logs.ServiceName = strings.ToUpper("OnboardingSubmit")
	logs.ServicePath = "/go/api/hr-apis/v1/emp-hr-connect"
	logs.ClientIP = c.ClientIP()

	ctxapm, txnapm := tracing.GetAPMTxnContext(c)
	var output any
	var status int

	// Start APM segment for serialisation (legacy compatibility)
	segment := txnapm.StartSpan("Serialisation", "serialisation", nil)
	segment.End()

	// Authentication segment (for consistency)
	authSegment := txnapm.StartSpan("Authentication", "authentication", nil)
	status = http.StatusOK // Assume valid token or handled upstream
	authSegment.End()

	// ------------------------------
	// Call the new OnboardingSubmit service
	// ------------------------------
	status, output = onboardingservice.OnboardingSubmit(c, make(map[string]any), &logs, txnapm, ctxapm, status)

	// ------------------------------
	// Logging & Response
	// ------------------------------
	logSegment := txnapm.StartSpan("Logging", "logging", nil)
	utils.GenerateOutputandLog(c, &logs, output, status)
	logSegment.End()
}
