package facade4remindius

import (
	"context"
	"testing"
	"time"

	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/remindius/backend/dto4remindius"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
)

func createReq(title, assignedTo string) dto4remindius.CreateReminderRequest {
	return dto4remindius.CreateReminderRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: testSpaceID},
		Title:        title,
		AssignedTo:   assignedTo,
	}
}

func getStatus(t *testing.T, ctx context.Context, actor, id string) dbo4remindius.ReminderStatus {
	t.Helper()
	got, err := GetReminder(userCtx(ctx, actor), reminderRequest(testSpaceID, id))
	if err != nil {
		t.Fatalf("GetReminder failed: %v", err)
	}
	return got.Data.Status
}

// AC: create-assigned-to-another
func TestCreateReminder_AssignedToAnother(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	id := createReminder(t, ctx, testUserID, createReq("Put the bins out", "user2"))

	got, err := GetReminder(userCtx(ctx, testUserID), reminderRequest(testSpaceID, id))
	if err != nil {
		t.Fatalf("GetReminder failed: %v", err)
	}
	if got.Data.Status != dbo4remindius.StatusActive {
		t.Errorf("status = %q, want active", got.Data.Status)
	}
	if got.Data.CreatedBy != testUserID {
		t.Errorf("createdBy = %q, want %q", got.Data.CreatedBy, testUserID)
	}
	if got.Data.AssignedTo != "user2" {
		t.Errorf("assignedTo = %q, want user2", got.Data.AssignedTo)
	}
}

func TestCreateReminder_WithCalendariusDue(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	req := createReq("Passport renewal", testUserID)
	req.Due = &dbo4remindius.DueSpec{Date: "2026-08-01", Time: "09:00", Text: "before holiday"}
	id := createReminder(t, ctx, testUserID, req)

	got, err := GetReminder(userCtx(ctx, testUserID), reminderRequest(testSpaceID, id))
	if err != nil {
		t.Fatalf("GetReminder failed: %v", err)
	}
	if got.Data.Due == nil || got.Data.Due.Date != "2026-08-01" || got.Data.Due.Time != "09:00" {
		t.Errorf("due = %+v, want date 2026-08-01 time 09:00", got.Data.Due)
	}
}

func TestCreateReminder_InvalidDueRejected(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	req := createReq("Bad due", testUserID)
	req.Due = &dbo4remindius.DueSpec{Date: "not-a-date"}
	if _, err := CreateReminder(userCtx(ctx, testUserID), req); err == nil {
		t.Error("CreateReminder with an invalid due date should be rejected")
	}
}

func TestExpireIfOverdue(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
	tomorrow := now.AddDate(0, 0, 1).Format("2006-01-02")

	// Overdue → expires.
	overdue := createReq("Overdue", testUserID)
	overdue.Due = &dbo4remindius.DueSpec{Date: yesterday}
	overdueID := createReminder(t, ctx, testUserID, overdue)
	expired, err := ExpireIfOverdue(userCtx(ctx, testUserID), reminderRequest(testSpaceID, overdueID), now)
	if err != nil {
		t.Fatalf("ExpireIfOverdue failed: %v", err)
	}
	if !expired {
		t.Error("overdue reminder should expire")
	}
	if s := getStatus(t, ctx, testUserID, overdueID); s != dbo4remindius.StatusExpired {
		t.Errorf("status = %q, want expired", s)
	}

	// Future due → not expired.
	future := createReq("Future", testUserID)
	future.Due = &dbo4remindius.DueSpec{Date: tomorrow}
	futureID := createReminder(t, ctx, testUserID, future)
	if expired, _ = ExpireIfOverdue(userCtx(ctx, testUserID), reminderRequest(testSpaceID, futureID), now); expired {
		t.Error("future-dated reminder should not expire")
	}

	// No due date → not expired.
	undated := createReminder(t, ctx, testUserID, createReq("Undated", testUserID))
	if expired, _ = ExpireIfOverdue(userCtx(ctx, testUserID), reminderRequest(testSpaceID, undated), now); expired {
		t.Error("undated reminder should not expire")
	}
	if s := getStatus(t, ctx, testUserID, undated); s != dbo4remindius.StatusActive {
		t.Errorf("undated status = %q, want active", s)
	}
}

// AC: mark-done-completes
func TestMarkDone_Completes(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	id := createReminder(t, ctx, testUserID, createReq("Bins", testUserID))

	if err := MarkDone(userCtx(ctx, testUserID), reminderRequest(testSpaceID, id)); err != nil {
		t.Fatalf("MarkDone failed: %v", err)
	}
	if s := getStatus(t, ctx, testUserID, id); s != dbo4remindius.StatusCompleted {
		t.Errorf("status = %q, want completed", s)
	}
	got, _ := GetReminder(userCtx(ctx, testUserID), reminderRequest(testSpaceID, id))
	if n := len(got.Data.History); n < 2 {
		t.Errorf("history entries = %d, want >= 2 (create + complete)", n)
	}
}

// AC: snooze-and-wake
func TestSnoozeAndWake(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	id := createReminder(t, ctx, testUserID, createReq("Bins", testUserID))

	if err := Snooze(userCtx(ctx, testUserID), reminderRequest(testSpaceID, id)); err != nil {
		t.Fatalf("Snooze failed: %v", err)
	}
	if s := getStatus(t, ctx, testUserID, id); s != dbo4remindius.StatusSnoozed {
		t.Fatalf("status = %q, want snoozed", s)
	}
	if err := Wake(userCtx(ctx, testUserID), reminderRequest(testSpaceID, id)); err != nil {
		t.Fatalf("Wake failed: %v", err)
	}
	if s := getStatus(t, ctx, testUserID, id); s != dbo4remindius.StatusActive {
		t.Errorf("status = %q, want active", s)
	}
}

// AC: decline-is-terminal + illegal-transition-rejected
func TestDecline_IsTerminal(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	id := createReminder(t, ctx, testUserID, createReq("Bins", testUserID))

	if err := Decline(userCtx(ctx, testUserID), reminderRequest(testSpaceID, id)); err != nil {
		t.Fatalf("Decline failed: %v", err)
	}
	if s := getStatus(t, ctx, testUserID, id); s != dbo4remindius.StatusDeclined {
		t.Fatalf("status = %q, want declined", s)
	}
	// Any transition out of a terminal state must be rejected.
	if err := MarkDone(userCtx(ctx, testUserID), reminderRequest(testSpaceID, id)); err == nil {
		t.Error("MarkDone on declined reminder should be rejected, got nil error")
	}
	if s := getStatus(t, ctx, testUserID, id); s != dbo4remindius.StatusDeclined {
		t.Errorf("status = %q after rejected transition, want declined", s)
	}
}

// AC: delegate-reassigns
func TestDelegate_Reassigns(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	id := createReminder(t, ctx, testUserID, createReq("Bins", "user2"))

	err := Delegate(userCtx(ctx, testUserID), dto4remindius.DelegateReminderRequest{
		ReminderRequest: reminderRequest(testSpaceID, id),
		AssignTo:        "user3",
	})
	if err != nil {
		t.Fatalf("Delegate failed: %v", err)
	}
	got, _ := GetReminder(userCtx(ctx, testUserID), reminderRequest(testSpaceID, id))
	if got.Data.AssignedTo != "user3" {
		t.Errorf("assignedTo = %q, want user3", got.Data.AssignedTo)
	}
	if got.Data.Status != dbo4remindius.StatusActive {
		t.Errorf("status = %q, want active (unchanged)", got.Data.Status)
	}
}

// AC: non-member-cannot-access
func TestNonMember_CannotAccess(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	id := createReminder(t, ctx, testUserID, createReq("Bins", testUserID))

	if _, err := GetReminder(userCtx(ctx, "stranger"), reminderRequest(testSpaceID, id)); err == nil {
		t.Error("non-member GetReminder should be denied, got nil error")
	}
}
