package dal4remindius

import (
	"context"
	"testing"
	"time"

	"github.com/dal-go/dalgo/adapters/dalgo2memory"
	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

func TestListDueReminderRefs(t *testing.T) {
	ctx := context.Background()
	db := dalgo2memory.NewDB()
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
	tomorrow := now.AddDate(0, 0, 1).Format("2006-01-02")

	seed := func(spaceID coretypes.SpaceID, id, status, dueDate string) {
		dbo := &dbo4remindius.ReminderDbo{
			ReminderBase: dbo4remindius.ReminderBase{Title: id, Status: status, AssignedTo: "someone"},
		}
		dbo.SpaceIDs = []coretypes.SpaceID{spaceID}
		if dueDate != "" {
			dbo.Due = &dbo4remindius.DueSpec{Date: dueDate}
		}
		key := NewReminderKey(spaceID, id)
		if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
			return tx.Set(ctx, dal.NewRecordWithData(key, dbo))
		}); err != nil {
			t.Fatalf("seed %s: %v", id, err)
		}
	}

	seed("spaceA", "overdue", dbo4remindius.StatusActive, yesterday)
	seed("spaceA", "duetoday", dbo4remindius.StatusActive, now.Format("2006-01-02"))
	seed("spaceA", "future", dbo4remindius.StatusActive, tomorrow)
	seed("spaceA", "undated", dbo4remindius.StatusActive, "")
	seed("spaceB", "overdueB", dbo4remindius.StatusSnoozed, yesterday)
	seed("spaceA", "done-overdue", dbo4remindius.StatusCompleted, yesterday) // terminal, excluded

	refs, err := ListDueReminderRefs(ctx, db, now, 100)
	if err != nil {
		t.Fatalf("ListDueReminderRefs: %v", err)
	}
	got := map[string]coretypes.SpaceID{}
	for _, r := range refs {
		got[r.ReminderID] = r.SpaceID
	}

	if got["overdue"] != "spaceA" {
		t.Errorf("overdue should be due in spaceA, got %q", got["overdue"])
	}
	if got["duetoday"] != "spaceA" {
		t.Errorf("duetoday should be due in spaceA, got %q", got["duetoday"])
	}
	if got["overdueB"] != "spaceB" {
		t.Errorf("overdueB should be due in spaceB, got %q", got["overdueB"])
	}
	for _, excluded := range []string{"future", "undated", "done-overdue"} {
		if _, ok := got[excluded]; ok {
			t.Errorf("%s should NOT be listed as due", excluded)
		}
	}
}
