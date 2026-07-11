package dal4remindius

import (
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/record"
	"github.com/sneat-co/remindius/backend/const4remindius"
	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

// ReminderEntry is a reminder record with its ID and dalgo key.
type ReminderEntry = record.DataWithID[string, *dbo4remindius.ReminderDbo]

// NewReminderKey builds the key /spaces/{spaceID}/ext/remindius/reminders/{reminderID}.
func NewReminderKey(spaceID coretypes.SpaceID, reminderID string) *dal.Key {
	spaceModuleKey := dbo4spaceus.NewSpaceModuleKey(spaceID, const4remindius.ExtensionID)
	return dal.NewKeyWithParentAndID(spaceModuleKey, dbo4remindius.RemindersCollection, reminderID)
}

// NewReminderEntry builds an empty reminder entry for the given space & ID.
func NewReminderEntry(spaceID coretypes.SpaceID, reminderID string) (reminder ReminderEntry) {
	key := NewReminderKey(spaceID, reminderID)
	reminder.ID = reminderID
	reminder.FullID = fmt.Sprintf("%s:%s", spaceID, reminderID)
	reminder.Key = key
	reminder.Data = new(dbo4remindius.ReminderDbo)
	reminder.Record = dal.NewRecordWithData(key, reminder.Data)
	return
}
