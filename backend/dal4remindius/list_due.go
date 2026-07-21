package dal4remindius

import (
	"context"
	"reflect"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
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
		SelectIntoRecord(func() record.Record {
			// SetError(nil) marks the record ready: dalgo2memory reads record data
			// before retrieval, and would otherwise panic on access.
			return record.NewRecordWithData(
				record.NewIncompleteKey(dbo4remindius.RemindersCollection, reflect.String, nil),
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
		// spaceID and reminderID come straight from the result key chain
		// /spaces/{spaceID}/ext/remindius/reminders/{reminderID}. Both Firestore
		// and dalgo2memory (>= v0.62.12) preserve the full parent chain on
		// collection-group query results, so no DBO-field fallback is needed.
		key := rec.Key()
		reminderID, _ := key.ID.(string)
		spaceID := spaceIDFromReminderKey(key)
		if reminderID == "" || spaceID == "" {
			continue
		}
		refs = append(refs, ReminderRef{SpaceID: spaceID, ReminderID: reminderID})
	}
	return refs, nil
}

// spaceIDFromReminderKey extracts the owning space id from a reminder key
// /spaces/{spaceID}/ext/remindius/reminders/{reminderID}. It returns "" when the
// key does not carry the expected parent chain (e.g. a spaceless system record).
func spaceIDFromReminderKey(key *record.Key) coretypes.SpaceID {
	if key == nil {
		return ""
	}
	extKey := key.Parent() // ext/remindius
	if extKey == nil {
		return ""
	}
	spaceKey := extKey.Parent() // spaces/{spaceID}
	if spaceKey == nil {
		return ""
	}
	spaceID, _ := spaceKey.ID.(string)
	return coretypes.SpaceID(spaceID)
}
