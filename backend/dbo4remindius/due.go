package dbo4remindius

import (
	"github.com/sneat-co/sneat-go-core/validate"
	"github.com/strongo/validation"
)

// DueSpec is when a reminder is due. Remindius does NOT own time primitives:
// this references Calendarius. Date/Time use Calendarius's ISO conventions
// (YYYY-MM-DD, HH:MM — the same validators as calendarius' DateTime), and
// HappeningID references a Calendarius happening (event). Text is an optional
// human label (e.g. "Friday morning") for a loose, not-yet-scheduled due.
type DueSpec struct {
	Date        string `json:"date,omitempty" firestore:"date,omitempty"`
	Time        string `json:"time,omitempty" firestore:"time,omitempty"`
	HappeningID string `json:"happeningID,omitempty" firestore:"happeningID,omitempty"`
	Text        string `json:"text,omitempty" firestore:"text,omitempty"`
}

// IsEmpty reports whether the due spec carries no information.
func (v *DueSpec) IsEmpty() bool {
	return v == nil || (v.Date == "" && v.Time == "" && v.HappeningID == "" && v.Text == "")
}

// Validate returns an error if the due spec is not valid. A date/time, when
// present, must match Calendarius's format; a text-only (loose) due is allowed.
func (v *DueSpec) Validate() error {
	if v == nil {
		return nil
	}
	if v.Date != "" {
		if _, err := validate.DateString(v.Date); err != nil {
			return validation.NewErrBadRecordFieldValue("date", err.Error())
		}
	}
	if v.Time != "" {
		if err := validate.IsValidateTime(v.Time); err != nil {
			return validation.NewErrBadRecordFieldValue("time", err.Error())
		}
	}
	return nil
}
