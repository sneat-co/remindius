package dto4remindius

import (
	"testing"

	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

func validSpaceRequest() dto4spaceus.SpaceRequest {
	return dto4spaceus.SpaceRequest{SpaceID: coretypes.SpaceID("space1")}
}

func TestReminderRequestValidate(t *testing.T) {
	for _, tt := range []struct {
		name    string
		request ReminderRequest
		valid   bool
	}{
		{name: "valid", request: ReminderRequest{SpaceRequest: validSpaceRequest(), ReminderID: "r1"}, valid: true},
		{name: "missing space", request: ReminderRequest{ReminderID: "r1"}},
		{name: "missing reminder", request: ReminderRequest{SpaceRequest: validSpaceRequest(), ReminderID: " "}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			if (err == nil) != tt.valid {
				t.Fatalf("Validate() error = %v, valid %v", err, tt.valid)
			}
		})
	}
}

func TestCreateReminderRequestValidate(t *testing.T) {
	for _, tt := range []struct {
		name    string
		request CreateReminderRequest
		valid   bool
	}{
		{name: "valid", request: CreateReminderRequest{SpaceRequest: validSpaceRequest(), Title: "Pay rent"}, valid: true},
		{name: "missing space", request: CreateReminderRequest{Title: "Pay rent"}},
		{name: "missing title", request: CreateReminderRequest{SpaceRequest: validSpaceRequest(), Title: " "}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			if (err == nil) != tt.valid {
				t.Fatalf("Validate() error = %v, valid %v", err, tt.valid)
			}
		})
	}
}

func TestDelegateReminderRequestValidate(t *testing.T) {
	base := ReminderRequest{SpaceRequest: validSpaceRequest(), ReminderID: "r1"}
	for _, tt := range []struct {
		name    string
		request DelegateReminderRequest
		valid   bool
	}{
		{name: "valid", request: DelegateReminderRequest{ReminderRequest: base, AssignTo: "u2"}, valid: true},
		{name: "invalid reminder", request: DelegateReminderRequest{AssignTo: "u2"}},
		{name: "missing assignee", request: DelegateReminderRequest{ReminderRequest: base, AssignTo: " "}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			if (err == nil) != tt.valid {
				t.Fatalf("Validate() error = %v, valid %v", err, tt.valid)
			}
		})
	}
}
