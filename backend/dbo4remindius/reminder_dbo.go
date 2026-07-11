package dbo4remindius

import (
	"fmt"
	"strings"
	"time"

	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/strongo/validation"
)

// RemindersCollection is the per-space reminders collection name:
// /spaces/{spaceID}/ext/remindius/reminders/{reminderID}
const RemindersCollection = "reminders"

// Priority of a reminder.
type Priority = string

const (
	PriorityLow    Priority = "low"
	PriorityNormal Priority = "normal"
	PriorityHigh   Priority = "high"
)

func isKnownPriority(v Priority) bool {
	switch v {
	case PriorityLow, PriorityNormal, PriorityHigh:
		return true
	}
	return false
}

// HistoryEntry records a single lifecycle change on a reminder.
type HistoryEntry struct {
	At   time.Time      `json:"at" firestore:"at"`
	By   string         `json:"by" firestore:"by"`
	From ReminderStatus `json:"from" firestore:"from"`
	To   ReminderStatus `json:"to" firestore:"to"`
	Note string         `json:"note,omitempty" firestore:"note,omitempty"`
}

// ReminderBase holds the intrinsic, editable fields of a reminder.
type ReminderBase struct {
	Title       string         `json:"title" firestore:"title"`
	Description string         `json:"description,omitempty" firestore:"description,omitempty"`
	Status      ReminderStatus `json:"status" firestore:"status"`
	Priority    Priority       `json:"priority,omitempty" firestore:"priority,omitempty"`

	// AssignedTo is the responsible person (a contact ID / handle); MAY differ
	// from CreatedBy.
	AssignedTo string `json:"assignedTo" firestore:"assignedTo"`

	// Due references when the reminder is due — a Calendarius date and/or
	// happening (see DueSpec). Nil for an undated responsibility. Remindius does
	// not own time primitives.
	Due *DueSpec `json:"due,omitempty" firestore:"due,omitempty"`

	// SourceProduct is the product that created/owns the responsibility
	// (manual, debtus, renewon, …); SourceEntityRef is its back-reference.
	SourceProduct   string `json:"sourceProduct,omitempty" firestore:"sourceProduct,omitempty"`
	SourceEntityRef string `json:"sourceEntityRef,omitempty" firestore:"sourceEntityRef,omitempty"`
}

// Validate returns an error if the base fields are not valid.
func (v ReminderBase) Validate() error {
	if strings.TrimSpace(v.Title) == "" {
		return validation.NewErrRecordIsMissingRequiredField("title")
	}
	if v.Status == "" {
		return validation.NewErrRecordIsMissingRequiredField("status")
	}
	if !IsKnownStatus(v.Status) {
		return validation.NewErrBadRecordFieldValue("status", "unknown value: "+v.Status)
	}
	if strings.TrimSpace(v.AssignedTo) == "" {
		return validation.NewErrRecordIsMissingRequiredField("assignedTo")
	}
	if v.Priority != "" && !isKnownPriority(v.Priority) {
		return validation.NewErrBadRecordFieldValue("priority", "unknown value: "+v.Priority)
	}
	if err := v.Due.Validate(); err != nil {
		return validation.NewErrBadRecordFieldValue("due", err.Error())
	}
	return nil
}

// ReminderDbo is the full per-space reminder/responsibility record.
type ReminderDbo struct {
	ReminderBase
	dbmodels.WithModified
	dbmodels.WithUserIDs
	dbmodels.WithSpaceIDs

	Observers []string       `json:"observers,omitempty" firestore:"observers,omitempty"`
	History   []HistoryEntry `json:"history,omitempty" firestore:"history,omitempty"`
}

// Validate returns an error if the reminder record is not valid.
func (v *ReminderDbo) Validate() error {
	if err := v.WithSpaceIDs.Validate(); err != nil {
		return err
	}
	if err := v.WithUserIDs.Validate(); err != nil {
		return err
	}
	if err := v.ReminderBase.Validate(); err != nil {
		return err
	}
	for i, h := range v.History {
		if !IsKnownStatus(h.To) {
			return validation.NewErrBadRecordFieldValue(
				fmt.Sprintf("history[%d].to", i), "unknown value: "+h.To)
		}
	}
	return nil
}

// ReminderBrief is the compact projection kept in the space-module record.
type ReminderBrief struct {
	Title      string         `json:"title" firestore:"title"`
	Status     ReminderStatus `json:"status" firestore:"status"`
	AssignedTo string         `json:"assignedTo,omitempty" firestore:"assignedTo,omitempty"`
}

// Validate returns an error if the brief is not valid.
func (v *ReminderBrief) Validate() error {
	if strings.TrimSpace(v.Title) == "" {
		return validation.NewErrRecordIsMissingRequiredField("title")
	}
	if !IsKnownStatus(v.Status) {
		return validation.NewErrBadRecordFieldValue("status", "unknown value: "+v.Status)
	}
	return nil
}
