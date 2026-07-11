package dto4remindius

import (
	"strings"

	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/strongo/validation"
)

// ReminderRequest identifies a single reminder within a space.
type ReminderRequest struct {
	dto4spaceus.SpaceRequest
	ReminderID string `json:"reminderID"`
}

// Validate returns an error if the request is not valid.
func (v ReminderRequest) Validate() error {
	if err := v.SpaceRequest.Validate(); err != nil {
		return err
	}
	if strings.TrimSpace(v.ReminderID) == "" {
		return validation.NewErrRequestIsMissingRequiredField("reminderID")
	}
	return nil
}

// CreateReminderRequest creates a new reminder/responsibility in a space.
type CreateReminderRequest struct {
	dto4spaceus.SpaceRequest
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`

	// AssignedTo is the responsible person; defaults to the creating user.
	AssignedTo string `json:"assignedTo,omitempty"`

	// Due references when it's due — a Calendarius date and/or happening.
	Due *dbo4remindius.DueSpec `json:"due,omitempty"`

	// Priority defaults to "normal" when empty.
	Priority        dbo4remindius.Priority `json:"priority,omitempty"`
	SourceProduct   string                 `json:"sourceProduct,omitempty"`
	SourceEntityRef string                 `json:"sourceEntityRef,omitempty"`
	Observers       []string               `json:"observers,omitempty"`
}

// Validate returns an error if the request is not valid.
func (v CreateReminderRequest) Validate() error {
	if err := v.SpaceRequest.Validate(); err != nil {
		return err
	}
	if strings.TrimSpace(v.Title) == "" {
		return validation.NewErrRequestIsMissingRequiredField("title")
	}
	return nil
}

// CreateReminderResponse returns the new reminder's ID.
type CreateReminderResponse struct {
	ID string `json:"id"`
}

// DelegateReminderRequest reassigns a reminder to another person.
type DelegateReminderRequest struct {
	ReminderRequest
	AssignTo string `json:"assignTo"`
}

// Validate returns an error if the request is not valid.
func (v DelegateReminderRequest) Validate() error {
	if err := v.ReminderRequest.Validate(); err != nil {
		return err
	}
	if strings.TrimSpace(v.AssignTo) == "" {
		return validation.NewErrRequestIsMissingRequiredField("assignTo")
	}
	return nil
}
