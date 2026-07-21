package dbo4remindius

import (
	"testing"
	"time"

	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/strongo/strongoapp/with"
)

func validReminderBase() ReminderBase {
	return ReminderBase{
		Title:      "Pay rent",
		Status:     StatusActive,
		Priority:   PriorityNormal,
		AssignedTo: "u1",
	}
}

func TestKnownPriority(t *testing.T) {
	for _, priority := range []Priority{PriorityLow, PriorityNormal, PriorityHigh} {
		if !isKnownPriority(priority) {
			t.Fatalf("isKnownPriority(%q) = false", priority)
		}
	}
	if isKnownPriority("urgent") {
		t.Fatal("isKnownPriority(urgent) = true")
	}
}

func TestReminderBaseValidate(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*ReminderBase)
		valid  bool
	}{
		{name: "valid", valid: true},
		{name: "missing title", mutate: func(v *ReminderBase) { v.Title = " " }},
		{name: "missing status", mutate: func(v *ReminderBase) { v.Status = "" }},
		{name: "unknown status", mutate: func(v *ReminderBase) { v.Status = "unknown" }},
		{name: "missing assignee", mutate: func(v *ReminderBase) { v.AssignedTo = " " }},
		{name: "unknown priority", mutate: func(v *ReminderBase) { v.Priority = "urgent" }},
		{name: "invalid due", mutate: func(v *ReminderBase) { v.Due = &DueSpec{Date: "bad"} }},
		{name: "empty priority and nil due", mutate: func(v *ReminderBase) { v.Priority = "" }, valid: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := validReminderBase()
			if tt.mutate != nil {
				tt.mutate(&v)
			}
			err := v.Validate()
			if (err == nil) != tt.valid {
				t.Fatalf("Validate() error = %v, valid %v", err, tt.valid)
			}
		})
	}
}

func validReminderDbo() ReminderDbo {
	return ReminderDbo{
		ReminderBase: validReminderBase(),
		WithSpaceIDs: dbmodels.WithSingleSpaceID(coretypes.SpaceID("space1")),
		WithUserIDs:  dbmodels.WithUserIDs{UserIDs: []string{"u1"}},
	}
}

func TestReminderDboValidate(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*ReminderDbo)
		valid  bool
	}{
		{name: "valid", valid: true},
		{name: "missing spaces", mutate: func(v *ReminderDbo) { v.SpaceIDs = nil }},
		{name: "missing users", mutate: func(v *ReminderDbo) { v.UserIDs = nil }},
		{name: "invalid base", mutate: func(v *ReminderDbo) { v.Title = "" }},
		{name: "valid history", mutate: func(v *ReminderDbo) {
			v.History = []HistoryEntry{{From: StatusDraft, To: StatusActive}}
		}, valid: true},
		{name: "invalid history", mutate: func(v *ReminderDbo) {
			v.History = []HistoryEntry{{To: "unknown"}}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := validReminderDbo()
			if tt.mutate != nil {
				tt.mutate(&v)
			}
			err := v.Validate()
			if (err == nil) != tt.valid {
				t.Fatalf("Validate() error = %v, valid %v", err, tt.valid)
			}
		})
	}
}

func TestReminderBriefValidate(t *testing.T) {
	for _, tt := range []struct {
		name  string
		brief ReminderBrief
		valid bool
	}{
		{name: "valid", brief: ReminderBrief{Title: "Pay rent", Status: StatusActive}, valid: true},
		{name: "missing title", brief: ReminderBrief{Status: StatusActive}},
		{name: "unknown status", brief: ReminderBrief{Title: "Pay rent", Status: "unknown"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.brief.Validate()
			if (err == nil) != tt.valid {
				t.Fatalf("Validate() error = %v, valid %v", err, tt.valid)
			}
		})
	}
}

func TestRemindiusSpaceDboValidate(t *testing.T) {
	validCreated := with.CreatedFields{
		CreatedAtField: with.CreatedAtField{CreatedAt: time.Now()},
		CreatedByField: with.CreatedByField{CreatedBy: "u1"},
	}
	for _, tt := range []struct {
		name  string
		dbo   RemindiusSpaceDbo
		valid bool
	}{
		{name: "valid", dbo: RemindiusSpaceDbo{
			CreatedFields: validCreated,
			Reminders: ReminderBriefs{
				"r1": {Title: "Pay rent", Status: StatusActive},
			},
		}, valid: true},
		{name: "invalid brief", dbo: RemindiusSpaceDbo{
			CreatedFields: validCreated,
			Reminders:     ReminderBriefs{"r1": {Status: StatusActive}},
		}},
		{name: "invalid created fields", dbo: RemindiusSpaceDbo{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.dbo.Validate()
			if (err == nil) != tt.valid {
				t.Fatalf("Validate() error = %v, valid %v", err, tt.valid)
			}
		})
	}
}
