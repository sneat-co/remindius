package facade4remindius

import (
	"fmt"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/remindius/backend/dal4remindius"
	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/remindius/backend/dto4remindius"
	"github.com/sneat-co/sneat-go-core/facade"
)

// MarkDone marks a reminder completed.
func MarkDone(ctx facade.ContextWithUser, request dto4remindius.ReminderRequest) error {
	return applyTransition(ctx, request, dbo4remindius.StatusCompleted, "")
}

// Snooze puts an active reminder to snoozed.
func Snooze(ctx facade.ContextWithUser, request dto4remindius.ReminderRequest) error {
	return applyTransition(ctx, request, dbo4remindius.StatusSnoozed, "")
}

// Wake returns a snoozed reminder to active.
func Wake(ctx facade.ContextWithUser, request dto4remindius.ReminderRequest) error {
	return applyTransition(ctx, request, dbo4remindius.StatusActive, "")
}

// Decline marks a reminder as "can't do it" (terminal).
func Decline(ctx facade.ContextWithUser, request dto4remindius.ReminderRequest) error {
	return applyTransition(ctx, request, dbo4remindius.StatusDeclined, "Can't do it")
}

// Cancel cancels a reminder (terminal).
func Cancel(ctx facade.ContextWithUser, request dto4remindius.ReminderRequest) error {
	return applyTransition(ctx, request, dbo4remindius.StatusCancelled, "")
}

// applyTransition runs a lifecycle transition on a reminder, rejecting illegal
// ones (responsibility-core#REQ:transitions), appending a history entry and
// writing the authoritative record. It also best-effort syncs the space brief.
func applyTransition(ctx facade.ContextWithUser, request dto4remindius.ReminderRequest, to dbo4remindius.ReminderStatus, note string) error {
	if err := request.Validate(); err != nil {
		return err
	}
	return dal4remindius.RunReminderWorker(ctx, request,
		func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *dal4remindius.ReminderWorkerParams) (err error) {
			data := params.Reminder.Data
			from := data.Status
			if !dbo4remindius.CanTransition(from, to) {
				return fmt.Errorf("illegal transition %q -> %q for reminder %s", from, to, params.Reminder.ID)
			}

			// Read everything before any writes: Firestore (and the Firestore-
			// faithful in-memory adapter) refuses a transaction read that
			// follows a buffered write, so the best-effort space-brief lookup
			// must happen before tx.Set() below (collect-then-apply).
			getRecordsErr := params.GetRecords(ctx, tx)

			now := time.Now()
			userID := ctx.User().GetUserID()
			data.Status = to
			data.UpdatedAt = now
			data.UpdatedBy = userID
			data.History = append(data.History, dbo4remindius.HistoryEntry{
				At: now, By: userID, From: from, To: to, Note: note,
			})
			if err = data.Validate(); err != nil {
				return fmt.Errorf("reminder invalid after transition: %w", err)
			}
			// Write the full record (authoritative source of truth).
			if err = tx.Set(ctx, params.Reminder.Record); err != nil {
				return fmt.Errorf("failed to write reminder record: %w", err)
			}
			// Best-effort keep the denormalised space brief in sync.
			if getRecordsErr == nil {
				if brief := params.SpaceModuleEntry.Data.Reminders[params.Reminder.ID]; brief != nil {
					brief.Status = to
					params.AddSpaceModuleUpdates(
						update.ByFieldPath([]string{"reminders", params.Reminder.ID, "status"}, to))
				}
			}
			return nil
		},
	)
}
