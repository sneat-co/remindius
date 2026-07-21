package dal4remindius

import (
	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/remindius/backend/const4remindius"
	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/remindius/backend/dto4remindius"
	"github.com/sneat-co/sneat-core-modules/spaceus/dal4spaceus"
	"github.com/sneat-co/sneat-go-core/facade"
)

// ReminderWorkerParams carries the space-module record and the target reminder
// into a reminder worker, plus the updates to apply to the reminder record.
type ReminderWorkerParams struct {
	*dal4spaceus.ModuleSpaceWorkerParams[*dbo4remindius.RemindiusSpaceDbo]
	Reminder        ReminderEntry
	ReminderUpdates []update.Update
}

// ReminderWorker mutates a single reminder inside a read-write transaction.
type ReminderWorker = func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *ReminderWorkerParams) (err error)

// RunReminderWorker loads the target reminder in a space-scoped read-write
// transaction (space membership enforced by the spaceus module worker), runs
// the worker, then applies any collected reminder updates.
func RunReminderWorker(ctx facade.ContextWithUser, request dto4remindius.ReminderRequest, worker ReminderWorker) (err error) {
	err = dal4spaceus.RunModuleSpaceWorkerWithUserCtx(ctx, request.SpaceID, const4remindius.ExtensionID, new(dbo4remindius.RemindiusSpaceDbo),
		func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, spaceWorkerParams *dal4spaceus.ModuleSpaceWorkerParams[*dbo4remindius.RemindiusSpaceDbo]) (err error) {
			params := ReminderWorkerParams{
				ModuleSpaceWorkerParams: spaceWorkerParams,
				Reminder:                NewReminderEntry(request.SpaceID, request.ReminderID),
			}
			if err = GetReminderForUpdate(ctx, tx, params.Reminder); err != nil {
				return err
			}
			if err = worker(ctx, tx, &params); err != nil {
				return err
			}
			if len(params.ReminderUpdates) > 0 {
				if err = tx.Update(ctx, params.Reminder.Record.Key(), params.ReminderUpdates); err != nil {
					return
				}
			}
			return
		})
	return
}
