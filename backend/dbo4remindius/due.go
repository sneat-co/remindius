package dbo4remindius

import (
	"time"

	"github.com/sneat-co/sneat-go-core/validate"
	"github.com/strongo/validation"
)

// dateLayout is Calendarius's ISO date format (YYYY-MM-DD).
const dateLayout = "2006-01-02"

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

// IsPastDate reports whether the due Date is a valid ISO date strictly before
// the day of now. Text-only ("Friday morning") or dateless dues are never past
// (nothing to compute). Time-of-day is ignored — expiry is day-granular.
func (v *DueSpec) IsPastDate(now time.Time) bool {
	if v == nil || v.Date == "" {
		return false
	}
	d, err := time.Parse(dateLayout, v.Date)
	if err != nil {
		return false
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return d.Before(today)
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
