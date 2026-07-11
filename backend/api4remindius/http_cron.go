package api4remindius

import (
	"net/http"
	"time"

	"github.com/sneat-co/remindius/backend/facade4remindius"
	"github.com/sneat-co/sneat-go-core/apicore"
)

// httpCronSweep is the scheduler entry point: it sweeps active/snoozed reminders
// due on or before now across all spaces, sending a gentle nudge for each and
// expiring the overdue ones. Triggered by Cloud Scheduler (no user auth — this
// route is secured at the infrastructure layer, like other /cron endpoints).
func httpCronSweep(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	result, err := facade4remindius.RunDueSweep(ctx, time.Now())
	apicore.ReturnJSON(ctx, w, r, http.StatusOK, err, &result)
}
