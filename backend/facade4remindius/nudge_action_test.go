package facade4remindius

import (
	"testing"

	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/remindius/backend/notify4remindius"
)

func TestHandleNudgeAction(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)

	// Mark done → completed.
	doneID := createReminder(t, ctx, testUserID, createReq("Bins", testUserID))
	if err := HandleNudgeAction(userCtx(ctx, testUserID), reminderRequest(testSpaceID, doneID), notify4remindius.ActionMarkDone); err != nil {
		t.Fatalf("HandleNudgeAction(done): %v", err)
	}
	if s := getStatus(t, ctx, testUserID, doneID); s != dbo4remindius.StatusCompleted {
		t.Errorf("status = %q, want completed", s)
	}

	// Snooze → snoozed.
	snoozeID := createReminder(t, ctx, testUserID, createReq("Bins2", testUserID))
	if err := HandleNudgeAction(userCtx(ctx, testUserID), reminderRequest(testSpaceID, snoozeID), notify4remindius.ActionSnooze); err != nil {
		t.Fatalf("HandleNudgeAction(snooze): %v", err)
	}
	if s := getStatus(t, ctx, testUserID, snoozeID); s != dbo4remindius.StatusSnoozed {
		t.Errorf("status = %q, want snoozed", s)
	}

	// Unknown action → error.
	if err := HandleNudgeAction(userCtx(ctx, testUserID), reminderRequest(testSpaceID, snoozeID), "bogus"); err == nil {
		t.Error("unknown action should error")
	}
}
