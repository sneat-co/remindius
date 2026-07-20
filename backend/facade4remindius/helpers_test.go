package facade4remindius

import (
	"context"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/remindius/backend/dto4remindius"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

const testSpaceID = coretypes.SpaceID("space1")
const testUserID = "user1"

// newTestDBWithSpace builds an in-memory dalgo DB seeded with a single Space
// (members = userIDs) and installs it through the current core test fixture.
// The fixture restores the injected DB getter during t.Cleanup; tests must not
// depend on the removed facade.WithSneatDB context helper.
func newTestDBWithSpace(t *testing.T, spaceID coretypes.SpaceID, userIDs ...string) (context.Context, dal.DB) {
	t.Helper()
	db := sneatcoretesting.SetupMemoryDB(t)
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
	ctx := context.Background()
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Insert(ctx, space.Record)
	}); err != nil {
		t.Fatalf("failed to seed space: %v", err)
	}
	return context.Background(), db
}

func userCtx(ctx context.Context, userID string) facade.ContextWithUser {
	return facade.NewContextWithUserID(ctx, userID)
}

func reminderRequest(spaceID coretypes.SpaceID, reminderID string) dto4remindius.ReminderRequest {
	return dto4remindius.ReminderRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: spaceID},
		ReminderID:   reminderID,
	}
}

// createReminder is a test helper that creates a reminder and returns its ID.
func createReminder(t *testing.T, ctx context.Context, actor string, req dto4remindius.CreateReminderRequest) string {
	t.Helper()
	resp, err := CreateReminder(userCtx(ctx, actor), req)
	if err != nil {
		t.Fatalf("CreateReminder failed: %v", err)
	}
	if resp.ID == "" {
		t.Fatal("CreateReminder returned empty ID")
	}
	return resp.ID
}
