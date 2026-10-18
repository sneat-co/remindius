package dal4remindius

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

func TestListDueReminderRefs(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
	tomorrow := now.AddDate(0, 0, 1).Format("2006-01-02")

	// seed writes a reminder whose DBO SpaceIDs matches its key's space.
	seed := func(spaceID coretypes.SpaceID, id, status, dueDate string) {
		seedWithSpaceIDs(t, ctx, db, spaceID, id, status, dueDate, []coretypes.SpaceID{spaceID})
	}

	seed("spaceA", "overdue", dbo4remindius.StatusActive, yesterday)
	seed("spaceA", "duetoday", dbo4remindius.StatusActive, now.Format("2006-01-02"))
	seed("spaceA", "future", dbo4remindius.StatusActive, tomorrow)
	seed("spaceA", "undated", dbo4remindius.StatusActive, "")
	seed("spaceB", "overdueB", dbo4remindius.StatusSnoozed, yesterday)
	seed("spaceA", "done-overdue", dbo4remindius.StatusCompleted, yesterday) // terminal, excluded
	// Same reminder id under two different spaces must NOT collide, and each must
	// resolve to its own space from the key chain (dalgo >= v0.62.12).
	seed("spaceA", "shared", dbo4remindius.StatusActive, yesterday)
	seed("spaceB", "shared", dbo4remindius.StatusActive, yesterday)
	// The space id is read from the KEY, not the DBO field: seed a reminder in
	// spaceB whose DBO SpaceIDs deliberately (and wrongly) points at spaceA.
	seedWithSpaceIDs(t, ctx, db, "spaceB", "keywins", dbo4remindius.StatusActive, yesterday,
		[]coretypes.SpaceID{"spaceA"})

	refs, err := ListDueReminderRefs(ctx, db, now, 100)
	if err != nil {
		t.Fatalf("ListDueReminderRefs: %v", err)
	}
	// Track (space, id) pairs so same-id-different-space entries stay distinct.
	got := map[string]bool{}
	for _, r := range refs {
		got[string(r.SpaceID)+"/"+r.ReminderID] = true
	}

	for _, want := range []string{
		"spaceA/overdue", "spaceA/duetoday", "spaceB/overdueB",
		"spaceA/shared", "spaceB/shared", // both, no collision
		"spaceB/keywins", // key wins over the wrong DBO SpaceIDs
	} {
		if !got[want] {
			t.Errorf("expected due reminder %q, missing from %v", want, got)
		}
	}
	if got["spaceA/keywins"] {
		t.Errorf("keywins must resolve to spaceB (from key), not spaceA (stale DBO field)")
	}
	for _, excluded := range []string{
		"spaceA/future", "spaceA/undated", "spaceA/done-overdue",
	} {
		if got[excluded] {
			t.Errorf("%s should NOT be listed as due", excluded)
		}
	}
}

func seedWithSpaceIDs(t *testing.T, ctx context.Context, db dal.DB, spaceID coretypes.SpaceID, id, status, dueDate string, spaceIDs []coretypes.SpaceID) {
	t.Helper()
	dbo := &dbo4remindius.ReminderDbo{
		ReminderBase: dbo4remindius.ReminderBase{Title: id, Status: status, AssignedTo: "someone"},
	}
	dbo.SpaceIDs = spaceIDs
	dbo.UserIDs = []string{"someone"}
	if dueDate != "" {
		dbo.Due = &dbo4remindius.DueSpec{Date: dueDate}
	}
	key := NewReminderKey(spaceID, id)
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(ctx, record.NewRecordWithData(key, dbo))
	}); err != nil {
		t.Fatalf("seed %s: %v", id, err)
	}
}

func TestSpaceIDFromReminderKey(t *testing.T) {
	if got := spaceIDFromReminderKey(nil); got != "" {
		t.Errorf("expected empty spaceID for nil key, got %q", got)
	}
	rootKey := record.NewKeyWithID("collection", "id")
	if got := spaceIDFromReminderKey(rootKey); got != "" {
		t.Errorf("expected empty spaceID for root key, got %q", got)
	}
	childKey := record.NewKeyWithParentAndID(rootKey, "sub", "id2")
	if got := spaceIDFromReminderKey(childKey); got != "" {
		t.Errorf("expected empty spaceID for 2-level key, got %q", got)
	}
	validKey := NewReminderKey("myspace1", "r1")
	if got := spaceIDFromReminderKey(validKey); got != "myspace1" {
		t.Errorf("expected 'myspace1', got %q", got)
	}
}

type mockReadSession struct {
	dal.ReadSession
	err     error
	records []record.Record
}

func (m mockReadSession) ExecuteQueryToRecordsReader(_ context.Context, _ dal.Query) (dal.RecordsReader, error) {
	if m.err != nil {
		return nil, m.err
	}
	return dal.NewRecordsReader(m.records), nil
}

func TestListDueReminderRefs_EdgeCases(t *testing.T) {
	ctx := context.Background()

	// 1. Query error
	mockErr := errors.New("query error")
	sessErr := mockReadSession{err: mockErr}
	_, err := ListDueReminderRefs(ctx, sessErr, time.Now(), 10)
	if !errors.Is(err, mockErr) {
		t.Errorf("expected mockErr, got %v", err)
	}

	// 2. Non-ReminderDbo record and key without parent space
	sessRecords := mockReadSession{
		records: []record.Record{
			record.NewRecordWithData(record.NewKeyWithID("reminders", "not-dbo"), "just-a-string"),
			record.NewRecordWithData(record.NewKeyWithID("reminders", "no-parent"), &dbo4remindius.ReminderDbo{
				ReminderBase: dbo4remindius.ReminderBase{
					Status: dbo4remindius.StatusActive,
					Due:    &dbo4remindius.DueSpec{Date: "2020-01-01"},
				},
			}),
		},
	}
	refs, err := ListDueReminderRefs(ctx, sessRecords, time.Now(), 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(refs) != 0 {
		t.Errorf("expected 0 refs, got %d", len(refs))
	}
}
