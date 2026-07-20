package facade4remindius

import (
	"context"
	"testing"
	"time"

	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/remindius/backend/notify4remindius"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

type captureNotifySender struct{ count int }

func (c *captureNotifySender) SendTelegram(context.Context, notify4remindius.Target, notify4remindius.Nudge) error {
	c.count++
	return nil
}
func (c *captureNotifySender) SendEmail(context.Context, string, notify4remindius.Nudge) error {
	c.count++
	return nil
}

// Integration test: create real reminders, run the sweep, assert nudges are
// delivered and overdue ones are expired.
func TestSweepDueReminders(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
	today := now.Format("2006-01-02")
	tomorrow := now.AddDate(0, 0, 1).Format("2006-01-02")

	mk := func(title, due string) string {
		req := createReq(title, "contact-bob")
		req.Due = &dbo4remindius.DueSpec{Date: due}
		return createReminder(t, ctx, testUserID, req)
	}
	overdueID := mk("Overdue", yesterday)
	todayID := mk("Due today", today)
	_ = mk("Future", tomorrow)

	sender := &captureNotifySender{}
	notify4remindius.SetSender(sender)

	resolve := func(context.Context, coretypes.SpaceID, string) (notify4remindius.Recipient, error) {
		return notify4remindius.Recipient{Telegram: &notify4remindius.Target{BotID: "b", ChatID: 1}}, nil
	}

	result, err := SweepDueReminders(ctx, now, resolve)
	if err != nil {
		t.Fatalf("SweepDueReminders: %v", err)
	}
	if result.Due != 2 {
		t.Errorf("Due = %d, want 2 (overdue + today)", result.Due)
	}
	if result.Nudged != 2 {
		t.Errorf("Nudged = %d, want 2", result.Nudged)
	}
	if result.Expired != 1 {
		t.Errorf("Expired = %d, want 1 (overdue only)", result.Expired)
	}
	if sender.count != 2 {
		t.Errorf("sender delivered %d nudges, want 2", sender.count)
	}
	if s := getStatus(t, ctx, testUserID, overdueID); s != dbo4remindius.StatusExpired {
		t.Errorf("overdue status = %q, want expired", s)
	}
	if s := getStatus(t, ctx, testUserID, todayID); s != dbo4remindius.StatusActive {
		t.Errorf("due-today status = %q, want active (not past due)", s)
	}
}
