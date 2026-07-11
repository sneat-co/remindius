package facade4remindius

import (
	"fmt"
	"strings"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/remindius/backend/dal4remindius"
	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/remindius/backend/dto4remindius"
	"github.com/sneat-co/sneat-go-core/facade"
)

// Delegate reassigns a reminder to another responsible person ("Ask someone
// else"), without changing its lifecycle state. Only active/snoozed reminders
// can be delegated.
func Delegate(ctx facade.ContextWithUser, request dto4remindius.DelegateReminderRequest) error {
	if err := request.Validate(); err != nil {
		return err
	}
	assignTo := strings.TrimSpace(request.AssignTo)
	return dal4remindius.RunReminderWorker(ctx, request.ReminderRequest,
		func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *dal4remindius.ReminderWorkerParams) (err error) {
			data := params.Reminder.Data
			if data.Status != dbo4remindius.StatusActive && data.Status != dbo4remindius.StatusSnoozed {
				return fmt.Errorf("cannot delegate a reminder in status %q", data.Status)
			}
			now := time.Now()
			userID := ctx.User().GetUserID()
			data.AssignedTo = assignTo
			data.UpdatedAt = now
			data.UpdatedBy = userID
			data.History = append(data.History, dbo4remindius.HistoryEntry{
				At: now, By: userID, From: data.Status, To: data.Status,
				Note: "Delegated to " + assignTo,
			})
			if err = data.Validate(); err != nil {
				return fmt.Errorf("reminder invalid after delegate: %w", err)
			}
			if err = tx.Set(ctx, params.Reminder.Record); err != nil {
				return fmt.Errorf("failed to write reminder record: %w", err)
			}
			return nil
		},
	)
}
