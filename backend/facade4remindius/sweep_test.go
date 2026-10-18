package facade4remindius

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/remindius/backend/notify4remindius"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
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

func TestRunDueSweep(t *testing.T) {
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")

	req := createReq("Sweep me", "contact-bob")
	req.Due = &dbo4remindius.DueSpec{Date: yesterday}
	_ = createReminder(t, ctx, testUserID, req)

	sender := &captureNotifySender{}
	notify4remindius.SetSender(sender)

	resolverCalled := false
	SetRecipientResolver(func(context.Context, coretypes.SpaceID, string) (notify4remindius.Recipient, error) {
		resolverCalled = true
		return notify4remindius.Recipient{}, nil
	})
	t.Cleanup(func() { SetRecipientResolver(nil) })

	result, err := RunDueSweep(ctx, now)
	if err != nil {
		t.Fatalf("RunDueSweep failed: %v", err)
	}
	if !resolverCalled {
		t.Error("expected recipient resolver to be called")
	}
	if result.Due != 1 || result.Nudged != 1 || result.Expired != 1 {
		t.Errorf("unexpected result: %+v", result)
	}
}

func TestSweepDueReminders_Branches(t *testing.T) {
	now := time.Now()
	// 1. Missing DB in context
	failingCtx := facade.WithSneatDBProvider(context.Background(), func(ctx context.Context) (dal.DB, error) {
		return nil, errors.New("db provider failure")
	})
	_, err := SweepDueReminders(failingCtx, now, nil)
	if err == nil {
		t.Error("expected error for failing DB provider")
	}

	// 2. Resolve error and nil resolve
	ctx, _ := newTestDBWithSpace(t, testSpaceID, testUserID)
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")

	req := createReq("Resolve error item", "contact-bob")
	req.Due = &dbo4remindius.DueSpec{Date: yesterday}
	id := createReminder(t, ctx, testUserID, req)

	// Resolver returning error
	errResolve := func(context.Context, coretypes.SpaceID, string) (notify4remindius.Recipient, error) {
		return notify4remindius.Recipient{}, errors.New("cannot resolve")
	}
	result, err := SweepDueReminders(ctx, now, errResolve)
	if err != nil {
		t.Fatalf("SweepDueReminders failed: %v", err)
	}
	if result.Due != 1 {
		t.Errorf("Due = %d, want 1", result.Due)
	}

	// Nil resolver (in-app fallback) on active reminder
	reqActive := createReq("Nil resolve item", "contact-bob")
	reqActive.Due = &dbo4remindius.DueSpec{Date: now.Format("2006-01-02")}
	_ = createReminder(t, ctx, testUserID, reqActive)

	// Change first reminder to completed so it gets skipped in the loop
	_ = MarkDone(userCtx(ctx, testUserID), reminderRequest(testSpaceID, id))

	result, err = SweepDueReminders(ctx, now, nil)
	if err != nil {
		t.Fatalf("SweepDueReminders with nil resolver failed: %v", err)
	}
	if result.Nudged != 1 {
		t.Errorf("Nudged = %d, want 1", result.Nudged)
	}
}

type sweepFailingDB struct {
	dal.DB
	failGet           bool
	failTx            bool
	failList          bool
	mutateToCompleted bool
}

func (s sweepFailingDB) ExecuteQueryToRecordsReader(ctx context.Context, query dal.Query) (dal.RecordsReader, error) {
	if s.failList {
		return nil, errors.New("failed to list due")
	}
	return s.DB.ExecuteQueryToRecordsReader(ctx, query)
}

func (s sweepFailingDB) Get(ctx context.Context, record record.Record) error {
	if s.failGet {
		return errors.New("db get error")
	}
	err := s.DB.Get(ctx, record)
	if err == nil && s.mutateToCompleted {
		if dbo, ok := record.Data().(*dbo4remindius.ReminderDbo); ok {
			dbo.Status = dbo4remindius.StatusCompleted
		}
	}
	return err
}

func (s sweepFailingDB) RunReadwriteTransaction(ctx context.Context, f dal.RWTxWorker, options ...dal.TransactionOption) error {
	if s.failTx {
		return errors.New("db tx error")
	}
	return s.DB.RunReadwriteTransaction(ctx, f, options...)
}

type failingSender struct{}

func (failingSender) SendTelegram(context.Context, notify4remindius.Target, notify4remindius.Nudge) error {
	return errors.New("telegram failure")
}
func (failingSender) SendEmail(context.Context, string, notify4remindius.Nudge) error {
	return errors.New("email failure")
}

func TestSweepDueReminders_Errors(t *testing.T) {
	ctx, db := newTestDBWithSpace(t, testSpaceID, testUserID)
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")

	req := createReq("Fail item", "contact-bob")
	req.Due = &dbo4remindius.DueSpec{Date: yesterday}
	_ = createReminder(t, ctx, testUserID, req)

	// 1. ListDueReminderRefs fails
	listFailCtx := facade.WithSneatDB(ctx, sweepFailingDB{DB: db, failList: true})
	_, err := SweepDueReminders(listFailCtx, now, nil)
	if err == nil {
		t.Error("expected error when ListDueReminderRefs fails")
	}

	// 2. GetReminderByID fails
	getFailCtx := facade.WithSneatDB(ctx, sweepFailingDB{DB: db, failGet: true})
	res, err := SweepDueReminders(getFailCtx, now, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Nudged != 0 {
		t.Errorf("expected 0 nudged on get failure, got %d", res.Nudged)
	}

	// 3. Expire fails
	txFailCtx := facade.WithSneatDB(ctx, sweepFailingDB{DB: db, failTx: true})
	res, err = SweepDueReminders(txFailCtx, now, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Expired != 0 {
		t.Errorf("expected 0 expired on tx failure, got %d", res.Expired)
	}

	// 4. Deliver fails
	origChannels := notify4remindius.KnownChannels
	notify4remindius.KnownChannels = []notify4remindius.Channel{notify4remindius.ChannelTelegram}
	t.Cleanup(func() { notify4remindius.KnownChannels = origChannels })

	notify4remindius.SetSender(failingSender{})
	resolve := func(context.Context, coretypes.SpaceID, string) (notify4remindius.Recipient, error) {
		return notify4remindius.Recipient{Telegram: &notify4remindius.Target{BotID: "b", ChatID: 1}}, nil
	}

	res, err = SweepDueReminders(ctx, now, resolve)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Nudged != 0 {
		t.Errorf("expected 0 nudged when deliver fails, got %d", res.Nudged)
	}

	// 5. Status mutated to completed before sweep processing
	ctx5, db5 := newTestDBWithSpace(t, testSpaceID, testUserID)
	req5 := createReq("Mutate item", "contact-bob")
	req5.Due = &dbo4remindius.DueSpec{Date: yesterday}
	_ = createReminder(t, ctx5, testUserID, req5)

	mutateCtx := facade.WithSneatDB(ctx5, sweepFailingDB{DB: db5, mutateToCompleted: true})
	res, err = SweepDueReminders(mutateCtx, now, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Due != 1 {
		t.Errorf("expected 1 due, got %d", res.Due)
	}
	if res.Nudged != 0 {
		t.Errorf("expected 0 nudged when status mutated to completed, got %d", res.Nudged)
	}
}
