package tracing

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.elastic.co/apm/module/apmhttp/v2"
	"go.elastic.co/apm/v2"
)

func GetAPMTxnContext(c *gin.Context) (context.Context, *apm.Transaction) {
	return c.Request.Context(), apm.TransactionFromContext(c.Request.Context())
}

// StartAPMSpan starts a new span within an existing transaction.
func StartAPMSpan(ctx context.Context, spanName, spanType string) (*apm.Span, context.Context) {
	span, ctx := apm.StartSpan(ctx, spanName, spanType)
	return span, ctx
}

// EndAPMSpan safely ends a span.
func EndAPMSpan(span *apm.Span) {
	if span != nil {
		span.End()
	}
}

// EndAPMTxn safely ends an APM transaction.
func EndAPMTxn(txn *apm.Transaction) {
	if txn != nil {
		txn.End()
	}
}

func StartAPMSpanFromTxn(txn *apm.Transaction, spanName, spanType string) *apm.Span {
	if txn == nil {
		return nil
	}
	span := txn.StartSpan(spanName, spanType, nil)
	return span
}

func APMWrapClient(client *http.Client) *http.Client {
	return apmhttp.WrapClient(client)
}
