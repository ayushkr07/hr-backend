package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/newrelic/go-agent/v3/integrations/nrgin"
)

var Ping = func(c *gin.Context) {
	txn := nrgin.Transaction(c)
	segment := txn.StartSegment("Fetch String")
	c.String(http.StatusOK, "pong from hr module!")
	segment.End()
}
