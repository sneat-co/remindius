package dal4remindius

import (
	"context"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

func TestExpireReminderRecord(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Now()

	seed := func(id, status string) {
		entry := NewReminderEntry("spaceA", id)
		entry.Data.Status = status
		entry.Data.Title = id
		entry.Data.AssignedTo = "x"
		entry.Data.SpaceIDs = []coretypes.SpaceID{"spaceA"}
		entry.Data.UserIDs = []string{"x"}
		if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
			return tx.Set(ctx, entry.Record)
		}); err != nil {
			t.Fatalf("seed %s: %v", id, err)
		}
	}

	// active → expired
	seed("active", dbo4remindius.StatusActive)
	expired, err := ExpireReminderRecord(ctx, db, NewReminderEntry("spaceA", "active"), "sys", now)
	if err != nil {
		t.Fatalf("expire active: %v", err)
	}
	if !expired {
		t.Error("active reminder should expire")
	}
	got := NewReminderEntry("spaceA", "active")
	if err = GetReminderByID(ctx, db, got); err != nil {
		t.Fatalf("read back: %v", err)
	}
	if got.Data.Status != dbo4remindius.StatusExpired {
		t.Errorf("status = %q, want expired", got.Data.Status)
	}
	if n := len(got.Data.History); n < 1 {
		t.Errorf("expected a history entry for the expiry, got %d", n)
	}

	// completed (terminal) → unchanged
	seed("done", dbo4remindius.StatusCompleted)
	changed, err := ExpireReminderRecord(ctx, db, NewReminderEntry("spaceA", "done"), "sys", now)
	if err != nil {
		t.Fatalf("expire done: %v", err)
	}
	if changed {
		t.Error("completed reminder should NOT change")
	}

	// non-existent record → error
	_, err = ExpireReminderRecord(ctx, db, NewReminderEntry("spaceA", "non-existent"), "sys", now)
	if err == nil {
		t.Error("expected error for non-existent reminder")
	}
}
