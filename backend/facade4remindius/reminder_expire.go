package facade4remindius

import (
	"time"

	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/remindius/backend/dto4remindius"
	"github.com/sneat-co/sneat-go-core/facade"
)

// ExpireIfOverdue transitions an active/snoozed reminder to `expired` when its
// due date has passed (day-granular). Returns whether it expired.
//
// This is the "what happens if you do nothing" path and the precondition for
// gentle escalation — intended to be driven by a scheduler that sweeps due
// reminders. It is a no-op for reminders that are terminal, undated,
// text-only-dated, or not yet due.
func ExpireIfOverdue(ctx facade.ContextWithUser, request dto4remindius.ReminderRequest, now time.Time) (expired bool, err error) {
	if err = request.Validate(); err != nil {
		return false, err
	}
	r, err := GetReminder(ctx, request)
	if err != nil {
		return false, err
	}
	d := r.Data
	if d.Status != dbo4remindius.StatusActive && d.Status != dbo4remindius.StatusSnoozed {
		return false, nil // not applicable
	}
	if !d.Due.IsPastDate(now) {
		return false, nil // no past due date
	}
	if err = applyTransition(ctx, request, dbo4remindius.StatusExpired, "Due date passed"); err != nil {
		return false, err
	}
	return true, nil
}
