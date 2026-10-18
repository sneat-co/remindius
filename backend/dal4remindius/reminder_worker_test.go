package dal4remindius

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/remindius/backend/dto4remindius"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

func newTestDBWithSpace(t *testing.T, spaceID coretypes.SpaceID, userIDs ...string) (context.Context, dal.DB) {
	t.Helper()
	ctx, db := sneatcoretesting.SetupMemoryDB(t)
	now := time.Now()
	space := dbo4spaceus.NewSpaceEntry(spaceID)
	space.Data.Type = coretypes.SpaceTypeFamily
	space.Data.Title = "Test family space"
	space.Data.Status = dbmodels.StatusActive
	space.Data.CreatedAt = now
	space.Data.CreatedBy = "seed"
	space.Data.IncreaseVersion(now, "seed")
	space.Data.UserIDs = userIDs
	if err := space.Data.Validate(); err != nil {
		t.Fatalf("seed space invalid: %v", err)
	}
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Insert(ctx, space.Record)
	}); err != nil {
		t.Fatalf("failed to seed space: %v", err)
	}
	return ctx, db
}

func TestRunReminderWorker(t *testing.T) {
	const spaceID = coretypes.SpaceID("space1")
	const userID = "user1"
	const remID = "rem1"

	ctx, db := newTestDBWithSpace(t, spaceID, userID)
	uCtx := facade.NewContextWithUserID(ctx, userID)

	// Seed reminder
	remEntry := NewReminderEntry(spaceID, remID)
	remEntry.Data.Title = "Original Title"
	remEntry.Data.Status = dbo4remindius.StatusActive
	remEntry.Data.AssignedTo = userID
	remEntry.Data.SpaceIDs = []coretypes.SpaceID{spaceID}
	remEntry.Data.UserIDs = []string{userID}
	err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(ctx, remEntry.Record)
	})
	if err != nil {
		t.Fatalf("failed to seed reminder: %v", err)
	}

	req := dto4remindius.ReminderRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: spaceID},
		ReminderID:   remID,
	}

	// 1. Success with updates
	err = RunReminderWorker(uCtx, req, func(_ facade.ContextWithUser, _ dal.ReadwriteTransaction, params *ReminderWorkerParams) error {
		if params.Reminder.Data.Title != "Original Title" {
			t.Errorf("expected title 'Original Title', got %s", params.Reminder.Data.Title)
		}
		params.ReminderUpdates = []update.Update{
			update.ByFieldName("title", "Updated Title"),
		}
		return nil
	})
	if err != nil {
		t.Fatalf("RunReminderWorker failed: %v", err)
	}

	// Read back to check update
	checkEntry := NewReminderEntry(spaceID, remID)
	if err = GetReminderByID(ctx, db, checkEntry); err != nil {
		t.Fatalf("failed to get reminder: %v", err)
	}
	if checkEntry.Data.Title != "Updated Title" {
		t.Errorf("expected title 'Updated Title', got %s", checkEntry.Data.Title)
	}

	// 2. Success without updates
	err = RunReminderWorker(uCtx, req, func(_ facade.ContextWithUser, _ dal.ReadwriteTransaction, _ *ReminderWorkerParams) error {
		return nil
	})
	if err != nil {
		t.Fatalf("RunReminderWorker without updates failed: %v", err)
	}

	// 3. Worker returns error
	customErr := errors.New("custom worker error")
	err = RunReminderWorker(uCtx, req, func(_ facade.ContextWithUser, _ dal.ReadwriteTransaction, _ *ReminderWorkerParams) error {
		return customErr
	})
	if !errors.Is(err, customErr) {
		t.Errorf("expected customErr, got %v", err)
	}

	// 4. Missing reminder
	missingReq := dto4remindius.ReminderRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: spaceID},
		ReminderID:   "missing",
	}
	err = RunReminderWorker(uCtx, missingReq, func(_ facade.ContextWithUser, _ dal.ReadwriteTransaction, _ *ReminderWorkerParams) error {
		return nil
	})
	if err == nil {
		t.Error("expected error for missing reminder")
	}

	// 5. User not in space
	outsiderCtx := facade.NewContextWithUserID(ctx, "outsider")
	err = RunReminderWorker(outsiderCtx, req, func(_ facade.ContextWithUser, _ dal.ReadwriteTransaction, _ *ReminderWorkerParams) error {
		return nil
	})
	if err == nil {
		t.Error("expected error for outsider user")
	}

	// 6. Update failure
	err = RunReminderWorker(uCtx, req, func(_ facade.ContextWithUser, tx dal.ReadwriteTransaction, params *ReminderWorkerParams) error {
		_ = tx.Delete(uCtx, params.Reminder.Record.Key())
		params.ReminderUpdates = []update.Update{
			update.ByFieldName("title", "val"),
		}
		return nil
	})
	if err == nil {
		t.Error("expected error when updating deleted record")
	}
}
