package api4remindius

import (
	"net/http"

	"github.com/sneat-co/sneat-go-core/extension"
)

// RegisterHttpRoutes registers the Remindius HTTP write endpoints. Reads are
// served to the frontend via Firestore (security-rule scoped); all mutations go
// through these facade-backed endpoints for validation + membership enforcement.
func RegisterHttpRoutes(handle extension.HTTPHandleFunc) {
	handle(http.MethodPost, "/v0/remindius/create_reminder", httpPostCreateReminder)
	handle(http.MethodPost, "/v0/remindius/mark_done", httpPostMarkDone)
	handle(http.MethodPost, "/v0/remindius/snooze", httpPostSnooze)
	handle(http.MethodPost, "/v0/remindius/wake", httpPostWake)
	handle(http.MethodPost, "/v0/remindius/decline", httpPostDecline)
	handle(http.MethodPost, "/v0/remindius/cancel", httpPostCancel)
	handle(http.MethodPost, "/v0/remindius/delegate", httpPostDelegate)

	// Scheduler-triggered sweep of due reminders (nudge + expire). Infra-secured.
	handle(http.MethodPost, "/v0/remindius/cron/sweep", httpCronSweep)
}
