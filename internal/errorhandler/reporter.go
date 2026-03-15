package errorhandler

import (
	"log"
)

// ReportError centralizes error logging to avoid swallowed errors or scattered console output.
// In a full implementation, this could report to Sentry or another service.
func ReportError(err error) {
	if err != nil {
		log.Printf("[ERROR] %v", err)
	}
}
