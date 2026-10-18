package facade4remindius

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/remindius/backend/dto4remindius"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-go-core/facade"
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

func TestCancel(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	id := createReminder(t, ctx, testUserID, createReq("Cancel me", testUserID))

	if err := Cancel(userCtx(ctx, testUserID), reminderRequest(testSpaceID, id)); err != nil {
		t.Fatalf("Cancel failed: %v", err)
	}
	if s := getStatus(t, ctx, testUserID, id); s != dbo4remindius.StatusCancelled {
		t.Errorf("status = %q, want cancelled", s)
	}
}

func TestCreateReminder_SecondItemAndOptions(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	id1 := createReminder(t, ctx, testUserID, createReq("First", testUserID))
	if id1 == "" {
		t.Fatal("empty first id")
	}

	// Create second reminder in same space (hits SpaceModuleEntry.Record.Exists() branch)
	req2 := createReq("Second", testUserID)
	req2.Priority = dbo4remindius.PriorityHigh
	req2.SourceProduct = "custom"
	req2.Due = &dbo4remindius.DueSpec{Text: "   "} // all empty -> normalizeDue returns nil
	id2 := createReminder(t, ctx, testUserID, req2)
	if id2 == "" {
		t.Fatal("empty second id")
	}

	got2, err := GetReminder(userCtx(ctx, testUserID), reminderRequest(testSpaceID, id2))
	if err != nil {
		t.Fatalf("failed to get second reminder: %v", err)
	}
	if got2.Data.Due != nil {
		t.Errorf("expected nil due for empty due spec, got %+v", got2.Data.Due)
	}
	if got2.Data.Priority != dbo4remindius.PriorityHigh {
		t.Errorf("expected PriorityHigh, got %s", got2.Data.Priority)
	}
	if got2.Data.SourceProduct != "custom" {
		t.Errorf("expected custom source product, got %s", got2.Data.SourceProduct)
	}

	// Validation error
	_, err = CreateReminder(userCtx(ctx, testUserID), dto4remindius.CreateReminderRequest{})
	if err == nil {
		t.Error("expected error for invalid CreateReminderRequest")
	}
}

func TestDelegate_Errors(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	id := createReminder(t, ctx, testUserID, createReq("Bins", testUserID))

	// Invalid request
	err := Delegate(userCtx(ctx, testUserID), dto4remindius.DelegateReminderRequest{})
	if err == nil {
		t.Error("expected error for invalid delegate request")
	}

	// Delegate declined (terminal) reminder
	if err = Decline(userCtx(ctx, testUserID), reminderRequest(testSpaceID, id)); err != nil {
		t.Fatalf("Decline failed: %v", err)
	}
	err = Delegate(userCtx(ctx, testUserID), dto4remindius.DelegateReminderRequest{
		ReminderRequest: reminderRequest(testSpaceID, id),
		AssignTo:        "user2",
	})
	if err == nil {
		t.Error("expected error delegating declined reminder")
	}
}

func TestExpireIfOverdue_EdgeCases(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
	tomorrow := now.AddDate(0, 0, 1).Format("2006-01-02")

	// Invalid request
	_, err := ExpireIfOverdue(userCtx(ctx, testUserID), dto4remindius.ReminderRequest{}, now)
	if err == nil {
		t.Error("expected validation error")
	}

	// Missing reminder
	_, err = ExpireIfOverdue(userCtx(ctx, testUserID), reminderRequest(testSpaceID, "missing"), now)
	if err == nil {
		t.Error("expected error for missing reminder")
	}

	// Future reminder -> not overdue
	reqFuture := createReq("Future", testUserID)
	reqFuture.Due = &dbo4remindius.DueSpec{Date: tomorrow}
	futureID := createReminder(t, ctx, testUserID, reqFuture)
	exp, err := ExpireIfOverdue(userCtx(ctx, testUserID), reminderRequest(testSpaceID, futureID), now)
	if err != nil || exp {
		t.Errorf("expected not expired, got %v, err: %v", exp, err)
	}

	// Overdue reminder -> expires
	reqOverdue := createReq("Overdue", testUserID)
	reqOverdue.Due = &dbo4remindius.DueSpec{Date: yesterday}
	overdueID := createReminder(t, ctx, testUserID, reqOverdue)
	exp, err = ExpireIfOverdue(userCtx(ctx, testUserID), reminderRequest(testSpaceID, overdueID), now)
	if err != nil || !exp {
		t.Errorf("expected expired, got %v, err: %v", exp, err)
	}

	// Already expired (terminal) -> not applicable
	exp, err = ExpireIfOverdue(userCtx(ctx, testUserID), reminderRequest(testSpaceID, overdueID), now)
	if err != nil || exp {
		t.Errorf("expected not expired for terminal reminder, got %v, err: %v", exp, err)
	}
}

func TestGetReminder_ValidationError(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	_, err := GetReminder(userCtx(ctx, testUserID), dto4remindius.ReminderRequest{})
	if err == nil {
		t.Error("expected error for empty reminder request")
	}
}

func TestApplyTransition_ValidationError(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	err := MarkDone(userCtx(ctx, testUserID), dto4remindius.ReminderRequest{})
	if err == nil {
		t.Error("expected error for empty reminder request")
	}
}

func TestCreateReminder_AssignedToSelf(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	id := createReminder(t, ctx, testUserID, createReq("Self", ""))
	got, _ := GetReminder(userCtx(ctx, testUserID), reminderRequest(testSpaceID, id))
	if got.Data.AssignedTo != testUserID {
		t.Errorf("want assignedTo %q, got %q", testUserID, got.Data.AssignedTo)
	}
}

func TestExpireIfOverdue_TransitionError(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testSpaceID, testUserID)
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
	req := createReq("Overdue", testUserID)
	req.Due = &dbo4remindius.DueSpec{Date: yesterday}
	id := createReminder(t, ctx, testUserID, req)

	callCount := 0
	failingCtx := facade.WithSneatDBProvider(ctx, func(c context.Context) (dal.DB, error) {
		callCount++
		if callCount > 1 {
			return nil, errors.New("db error on transition")
		}
		return db, nil
	})
	exp, err := ExpireIfOverdue(userCtx(failingCtx, testUserID), reminderRequest(testSpaceID, id), now)
	if err == nil || exp {
		t.Errorf("expected error, got exp=%v, err=%v", exp, err)
	}
}

type customFailingTxDB struct {
	dal.DB
	corruptSpaceUserIDs bool
	failInsertRecord    bool
	failInsertModule    bool
	failSetReminder     bool
	corruptTitle        bool
}

type customFailingTx struct {
	dal.ReadwriteTransaction
	cfg customFailingTxDB
}

func (t customFailingTx) Get(ctx context.Context, record record.Record) error {
	err := t.ReadwriteTransaction.Get(ctx, record)
	if err == nil && t.cfg.corruptTitle {
		if r, ok := record.Data().(*dbo4remindius.ReminderDbo); ok {
			r.Title = ""
		}
	}
	return err
}

func (t customFailingTx) GetMulti(ctx context.Context, records []record.Record) error {
	err := t.ReadwriteTransaction.GetMulti(ctx, records)
	if err == nil && t.cfg.corruptSpaceUserIDs {
		for _, rec := range records {
			if space, ok := rec.Data().(*dbo4spaceus.SpaceDbo); ok {
				space.UserIDs = nil
			}
		}
	}
	return err
}

func (t customFailingTx) Insert(ctx context.Context, record record.Record, options ...dal.InsertOption) error {
	if t.cfg.failInsertRecord && record.Key().Collection() == dbo4remindius.RemindersCollection {
		return errors.New("failed to insert reminder record")
	}
	if t.cfg.failInsertModule && record.Key().Collection() == "ext" {
		return errors.New("failed to insert remindius space module record")
	}
	return t.ReadwriteTransaction.Insert(ctx, record, options...)
}

func (t customFailingTx) Set(ctx context.Context, record record.Record) error {
	if t.cfg.failSetReminder && record.Key().Collection() == dbo4remindius.RemindersCollection {
		return errors.New("failed to write reminder record")
	}
	return t.ReadwriteTransaction.Set(ctx, record)
}

func (db customFailingTxDB) RunReadwriteTransaction(ctx context.Context, f dal.RWTxWorker, options ...dal.TransactionOption) error {
	return db.DB.RunReadwriteTransaction(ctx, func(c context.Context, tx dal.ReadwriteTransaction) error {
		return f(c, customFailingTx{ReadwriteTransaction: tx, cfg: db})
	}, options...)
}

func TestApplyTransition_AndDelegate_Errors(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testSpaceID, testUserID)
	id := createReminder(t, ctx, testUserID, createReq("Valid", testUserID))

	// Corrupt title on Get -> Validate() fails in applyTransition
	corruptCtx := facade.WithSneatDB(ctx, customFailingTxDB{DB: db, corruptTitle: true})
	err := MarkDone(userCtx(corruptCtx, testUserID), reminderRequest(testSpaceID, id))
	if err == nil {
		t.Error("expected error when reminder invalid after transition")
	}

	// Corrupt title on Get -> Validate() fails in Delegate
	err = Delegate(userCtx(corruptCtx, testUserID), dto4remindius.DelegateReminderRequest{
		ReminderRequest: reminderRequest(testSpaceID, id),
		AssignTo:        "user2",
	})
	if err == nil {
		t.Error("expected error when reminder invalid after delegate")
	}

	// Set fails in applyTransition
	failSetCtx := facade.WithSneatDB(ctx, customFailingTxDB{DB: db, failSetReminder: true})
	err = MarkDone(userCtx(failSetCtx, testUserID), reminderRequest(testSpaceID, id))
	if err == nil {
		t.Error("expected error when tx.Set fails in transition")
	}

	// Set fails in Delegate
	err = Delegate(userCtx(failSetCtx, testUserID), dto4remindius.DelegateReminderRequest{
		ReminderRequest: reminderRequest(testSpaceID, id),
		AssignTo:        "user2",
	})
	if err == nil {
		t.Error("expected error when tx.Set fails in delegate")
	}
}

func TestCreateReminder_TxErrors(t *testing.T) {
	// 1. GetRecords fails
	ctx1, db1 := newTestDBWithSpace(t, testSpaceID, testUserID)
	failGetCtx := facade.WithSneatDB(ctx1, customFailingTxDB{DB: db1, corruptSpaceUserIDs: true})
	_, err := CreateReminder(userCtx(failGetCtx, testUserID), createReq("Test", testUserID))
	if err == nil {
		t.Error("expected error when GetRecords fails in CreateReminder")
	}

	// 2. Insert reminder fails
	ctx2, db2 := newTestDBWithSpace(t, testSpaceID, testUserID)
	failInsCtx := facade.WithSneatDB(ctx2, customFailingTxDB{DB: db2, failInsertRecord: true})
	_, err = CreateReminder(userCtx(failInsCtx, testUserID), createReq("Test", testUserID))
	if err == nil {
		t.Error("expected error when insert reminder fails in CreateReminder")
	}

	// 3. Insert space module fails
	ctx3, db3 := newTestDBWithSpace(t, testSpaceID, testUserID)
	failModCtx := facade.WithSneatDB(ctx3, customFailingTxDB{DB: db3, failInsertModule: true})
	_, err = CreateReminder(userCtx(failModCtx, testUserID), createReq("Test", testUserID))
	if err == nil {
		t.Error("expected error when insert space module fails in CreateReminder")
	}

	// 4. Too many attempts to generate random ID
	ctx4, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	origRandom := randomID
	randomID = func(int) string { return "collision" }
	t.Cleanup(func() { randomID = origRandom })

	// First create a reminder with ID "collision"
	id := createReminder(t, ctx4, testUserID, createReq("First", testUserID))
	if id != "collision" {
		t.Fatalf("expected collision id, got %s", id)
	}

	// Second create will loop and fail with too many attempts
	_, err = CreateReminder(userCtx(ctx4, testUserID), createReq("Second", testUserID))
	if err == nil {
		t.Error("expected error for too many attempts to generate random ID")
	}
}
