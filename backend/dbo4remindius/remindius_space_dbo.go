package dbo4remindius

import (
	"fmt"

	"github.com/strongo/strongoapp/with"
	"github.com/strongo/validation"
)

// ReminderBriefs maps reminderID → brief.
type ReminderBriefs = map[string]*ReminderBrief

// RemindiusSpaceDbo is the per-space module record at
// /spaces/{spaceID}/ext/remindius. It holds a brief of every reminder for
// cheap listing; the full record lives in the reminders sub-collection.
type RemindiusSpaceDbo struct {
	with.CreatedFields
	Reminders ReminderBriefs `json:"reminders,omitempty" firestore:"reminders,omitempty"`
}

// Validate returns an error if the space-module record is not valid.
func (v RemindiusSpaceDbo) Validate() error {
	for id, brief := range v.Reminders {
		if err := brief.Validate(); err != nil {
			return validation.NewErrBadRecordFieldValue("reminders",
				fmt.Sprintf("invalid brief reminderID=%s: %v", id, err))
		}
	}
	if err := v.CreatedFields.Validate(); err != nil {
		return err
	}
	return nil
}
