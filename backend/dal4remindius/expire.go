package dal4remindius

import (
	"context"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/remindius/backend/dbo4remindius"
)

// ExpireReminderRecord transitions an active/snoozed reminder to `expired` at the
// data layer — a system/scheduler operation that (unlike the facade) does not go
// through the space-membership worker, because the sweep acts across spaces the
// cron actor is not a member of. Returns whether it changed the record.
func ExpireReminderRecord(ctx context.Context, db dal.DB, entry ReminderEntry, actor string, now time.Time) (expired bool, err error) {
	err = db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		// Reset on every attempt: `expired` is read by the caller after the
		// transaction returns, so a value latched by an earlier aborted
		// attempt (snapshot-isolation conflict, auto-retried) must not leak
		// into a successful retry that takes a different branch below.
		expired = false
		if e := GetReminderForUpdate(ctx, tx, entry); e != nil {
			return e
		}
		d := entry.Data
		if !dbo4remindius.CanTransition(d.Status, dbo4remindius.StatusExpired) {
			return nil
		}
		from := d.Status
		d.Status = dbo4remindius.StatusExpired
		d.UpdatedAt = now
		d.UpdatedBy = actor
		d.History = append(d.History, dbo4remindius.HistoryEntry{
			At: now, By: actor, From: from, To: dbo4remindius.StatusExpired, Note: "Due date passed",
		})
		expired = true
		return tx.Set(ctx, entry.Record)
	})
	return
}
