package facade4remindius

import (
	"context"
	"time"

	"github.com/sneat-co/remindius/backend/dal4remindius"
	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/remindius/backend/notify4remindius"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/strongo/logus"
)

const sweepActor = "system:remindius-sweep"

// RecipientResolver resolves a reminder's assignedTo (a contact) into a delivery
// recipient. It is provided by the host (sneat-go), which has contactus + bot
// access. Returning a zero Recipient (nil error) means "not reachable off-app" —
// the sweep then falls through to in-app per the channel policy.
type RecipientResolver func(ctx context.Context, spaceID coretypes.SpaceID, assignedTo string) (notify4remindius.Recipient, error)

// SweepResult summarises one sweep run.
type SweepResult struct {
	Due     int
	Nudged  int
	Expired int
}

// recipientResolver is the host-provided resolver (sneat-go wires the real one
// via SetRecipientResolver at start-up). Nil means in-app only.
var recipientResolver RecipientResolver

// SetRecipientResolver installs the assignedTo → Recipient resolver.
func SetRecipientResolver(r RecipientResolver) { recipientResolver = r }

// RunDueSweep runs a sweep using the wired resolver. This is the scheduler entry
// point (called from the cron HTTP handler).
func RunDueSweep(ctx context.Context, now time.Time) (SweepResult, error) {
	return SweepDueReminders(ctx, now, recipientResolver)
}

// SweepDueReminders finds active/snoozed reminders due on or before `now` across
// ALL spaces and, for each, sends a gentle nudge (resolved recipient + default
// channel policy) and expires it when its due date has passed. It runs as a
// system job (data-layer, cross-space) driven by a scheduler; per-reminder
// errors are logged and do not abort the sweep. resolve may be nil (in-app only).
func SweepDueReminders(ctx context.Context, now time.Time, resolve RecipientResolver) (result SweepResult, err error) {
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return result, err
	}
	refs, err := dal4remindius.ListDueReminderRefs(ctx, db, now, 500)
	if err != nil {
		return result, err
	}
	result.Due = len(refs)

	for _, ref := range refs {
		entry := dal4remindius.NewReminderEntry(ref.SpaceID, ref.ReminderID)
		if e := dal4remindius.GetReminderByID(ctx, db, entry); e != nil {
			logus.Errorf(ctx, "remindius sweep: load %s/%s: %v", ref.SpaceID, ref.ReminderID, e)
			continue
		}
		d := entry.Data
		if d.Status != dbo4remindius.StatusActive && d.Status != dbo4remindius.StatusSnoozed {
			continue
		}

		// Nudge.
		nudge := notify4remindius.BuildNudge(ref.ReminderID, d)
		var recipient notify4remindius.Recipient
		if resolve != nil {
			if r, e := resolve(ctx, ref.SpaceID, d.AssignedTo); e != nil {
				logus.Debugf(ctx, "remindius sweep: resolve %q: %v", d.AssignedTo, e)
			} else {
				recipient = r
			}
		}
		if _, e := notify4remindius.Deliver(ctx, notify4remindius.DefaultChannelPolicy(), recipient, nudge); e != nil {
			logus.Debugf(ctx, "remindius sweep: deliver %s/%s: %v", ref.SpaceID, ref.ReminderID, e)
		} else {
			result.Nudged++
		}

		// Expire if the due date has passed.
		if d.Due.IsPastDate(now) {
			if expired, e := dal4remindius.ExpireReminderRecord(ctx, db, entry, sweepActor, now); e != nil {
				logus.Errorf(ctx, "remindius sweep: expire %s/%s: %v", ref.SpaceID, ref.ReminderID, e)
			} else if expired {
				result.Expired++
			}
		}
	}
	return result, nil
}
