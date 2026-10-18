package facade4remindius

import (
	"fmt"
	"strings"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/remindius/backend/const4remindius"
	"github.com/sneat-co/remindius/backend/dal4remindius"
	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/remindius/backend/dto4remindius"
	dal4spaceus "github.com/sneat-co/sneat-core-modules/spaceus/dal4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/strongo/random"
	"github.com/strongo/strongoapp/with"
)

var randomID = random.ID

// CreateReminder creates a new reminder/responsibility in the request's space.
// Space membership and the transaction are enforced by dal4spaceus.CreateSpaceItem.
func CreateReminder(ctx facade.ContextWithUser, request dto4remindius.CreateReminderRequest) (response dto4remindius.CreateReminderResponse, err error) {
	request.Title = strings.TrimSpace(request.Title)
	if err = request.Validate(); err != nil {
		return
	}
	err = dal4spaceus.CreateSpaceItem(ctx, request.SpaceRequest, const4remindius.ExtensionID, new(dbo4remindius.RemindiusSpaceDbo),
		func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *dal4spaceus.ModuleSpaceWorkerParams[*dbo4remindius.RemindiusSpaceDbo]) (err error) {
			if err = params.GetRecords(ctx, tx); err != nil {
				return
			}

			// Generate a reminder ID unique within the space.
			var reminderID string
			for attempt := 0; ; attempt++ {
				reminderID = randomID(12)
				if _, found := params.SpaceModuleEntry.Data.Reminders[reminderID]; !found {
					break
				}
				if attempt > 1000 {
					return fmt.Errorf("too many attempts to generate a random reminder ID")
				}
			}

			userID := ctx.User().GetUserID()
			now := time.Now()

			assignedTo := strings.TrimSpace(request.AssignedTo)
			if assignedTo == "" {
				assignedTo = userID
			}
			priority := request.Priority
			if priority == "" {
				priority = dbo4remindius.PriorityNormal
			}
			sourceProduct := request.SourceProduct
			if sourceProduct == "" {
				sourceProduct = "manual"
			}

			reminderDbo := dbo4remindius.ReminderDbo{
				ReminderBase: dbo4remindius.ReminderBase{
					Title:           request.Title,
					Description:     strings.TrimSpace(request.Description),
					Status:          dbo4remindius.StatusActive,
					Priority:        priority,
					AssignedTo:      assignedTo,
					Due:             normalizeDue(request.Due),
					SourceProduct:   sourceProduct,
					SourceEntityRef: request.SourceEntityRef,
				},
				WithModified: dbmodels.WithModified{
					CreatedFields: with.CreatedFields{
						CreatedAtField: with.CreatedAtField{CreatedAt: now},
						CreatedByField: with.CreatedByField{CreatedBy: userID},
					},
					UpdatedFields: with.UpdatedFields{UpdatedAt: now, UpdatedBy: userID},
				},
				WithUserIDs:  dbmodels.WithUserIDs{UserIDs: []string{userID}},
				WithSpaceIDs: dbmodels.WithSpaceIDs{SpaceIDs: []coretypes.SpaceID{request.SpaceID}},
				Observers:    request.Observers,
				History: []dbo4remindius.HistoryEntry{
					{At: now, By: userID, From: dbo4remindius.StatusDraft, To: dbo4remindius.StatusActive},
				},
			}
			if err = reminderDbo.Validate(); err != nil {
				return fmt.Errorf("formed reminder record is not valid: %w", err)
			}

			reminderKey := dal4remindius.NewReminderKey(request.SpaceID, reminderID)
			if err = tx.Insert(ctx, record.NewRecordWithData(reminderKey, &reminderDbo)); err != nil {
				return fmt.Errorf("failed to insert reminder record: %w", err)
			}

			brief := &dbo4remindius.ReminderBrief{
				Title:      reminderDbo.Title,
				Status:     reminderDbo.Status,
				AssignedTo: reminderDbo.AssignedTo,
			}
			if params.SpaceModuleEntry.Data.Reminders == nil {
				params.SpaceModuleEntry.Data.Reminders = make(dbo4remindius.ReminderBriefs, 1)
			}
			params.SpaceModuleEntry.Data.Reminders[reminderID] = brief

			if params.SpaceModuleEntry.Record.Exists() {
				params.SpaceModuleUpdates = append(params.SpaceModuleUpdates,
					update.ByFieldPath([]string{"reminders", reminderID}, brief))
				params.SpaceModuleEntry.Record.MarkAsChanged()
			} else {
				params.SpaceModuleEntry.Data.CreatedAt = now
				params.SpaceModuleEntry.Data.CreatedBy = userID
				if err = tx.Insert(ctx, params.SpaceModuleEntry.Record); err != nil {
					return fmt.Errorf("failed to insert remindius space module record: %w", err)
				}
			}

			response.ID = reminderID
			return nil
		},
	)
	return
}

// normalizeDue trims the due spec and collapses an all-empty spec to nil.
func normalizeDue(due *dbo4remindius.DueSpec) *dbo4remindius.DueSpec {
	if due == nil {
		return nil
	}
	due.Date = strings.TrimSpace(due.Date)
	due.Time = strings.TrimSpace(due.Time)
	due.HappeningID = strings.TrimSpace(due.HappeningID)
	due.Text = strings.TrimSpace(due.Text)
	if due.IsEmpty() {
		return nil
	}
	return due
}
