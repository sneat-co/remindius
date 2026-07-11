package dal4remindius

import (
	"context"
	"reflect"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

// ReminderRef identifies a reminder by its owning space and id.
type ReminderRef struct {
	SpaceID    coretypes.SpaceID
	ReminderID string
}

// ListDueReminderRefs returns active/snoozed reminders across ALL spaces whose
// due date is on or before `now` (day-granular), via a collection-group query
// over every `reminders` subcollection. `limit` caps the batch. Status and due
// are filtered in Go so the query stays index-free.
func ListDueReminderRefs(ctx context.Context, db dal.ReadSession, now time.Time, limit int) ([]ReminderRef, error) {
	today := now.Format("2006-01-02")
	q := dal.From(dal.NewRootCollectionRef(dbo4remindius.RemindersCollection, "")).
		NewQuery().
		Limit(limit).
		SelectIntoRecord(func() dal.Record {
			// SetError(nil) marks the record ready: dalgo2memory reads record data
			// before retrieval, and would otherwise panic on access.
			return dal.NewRecordWithData(
				dal.NewIncompleteKey(dbo4remindius.RemindersCollection, reflect.String, nil),
				new(dbo4remindius.ReminderDbo),
			).SetError(nil)
		})
	records, err := dal.ExecuteQueryAndReadAllToRecords(ctx, q, db)
	if err != nil {
		return nil, err
	}
	refs := make([]ReminderRef, 0, len(records))
	for _, rec := range records {
		dbo, _ := rec.Data().(*dbo4remindius.ReminderDbo)
		if dbo == nil {
			continue
		}
		if dbo.Status != dbo4remindius.StatusActive && dbo.Status != dbo4remindius.StatusSnoozed {
			continue
		}
		if dbo.Due == nil || dbo.Due.Date == "" || dbo.Due.Date > today {
			continue
		}
		// spaceID from the DBO's SpaceIDs (set at creation) — robust across
		// Firestore (which preserves the full doc path) and the in-memory adapter
		// (which flattens collection-group keys to the leaf). reminderID from the
		// key's leaf id.
		reminderID, _ := rec.Key().ID.(string)
		if reminderID == "" || len(dbo.SpaceIDs) == 0 {
			continue
		}
		refs = append(refs, ReminderRef{SpaceID: dbo.SpaceIDs[0], ReminderID: reminderID})
	}
	return refs, nil
}
