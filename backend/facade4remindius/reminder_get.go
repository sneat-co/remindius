package facade4remindius

import (
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/remindius/backend/dal4remindius"
	"github.com/sneat-co/remindius/backend/dto4remindius"
	"github.com/sneat-co/sneat-go-core/facade"
)

// GetReminder returns a reminder record. Space membership is enforced by the
// module space worker; a not-found error (record.IsNotFound) is returned if absent.
func GetReminder(ctx facade.ContextWithUser, request dto4remindius.ReminderRequest) (reminder dal4remindius.ReminderEntry, err error) {
	if err = request.Validate(); err != nil {
		return
	}
	err = dal4remindius.RunReminderWorker(ctx, request,
		func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *dal4remindius.ReminderWorkerParams) (err error) {
			reminder = params.Reminder
			return nil
		},
	)
	if err != nil {
		err = fmt.Errorf("GetReminder(): %w", err)
	}
	return
}
