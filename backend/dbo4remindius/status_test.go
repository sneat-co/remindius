package dbo4remindius

import "testing"

func TestCanTransition(t *testing.T) {
	legal := []struct{ from, to ReminderStatus }{
		{StatusDraft, StatusActive},
		{StatusDraft, StatusCancelled},
		{StatusActive, StatusSnoozed},
		{StatusActive, StatusCompleted},
		{StatusActive, StatusDeclined},
		{StatusActive, StatusExpired},
		{StatusSnoozed, StatusActive},
		{StatusSnoozed, StatusCompleted},
	}
	for _, c := range legal {
		if !CanTransition(c.from, c.to) {
			t.Errorf("CanTransition(%q,%q) = false, want true", c.from, c.to)
		}
	}

	illegal := []struct{ from, to ReminderStatus }{
		{StatusCompleted, StatusActive},
		{StatusDeclined, StatusCompleted},
		{StatusCancelled, StatusActive},
		{StatusExpired, StatusActive},
		{StatusDraft, StatusCompleted},
		{StatusActive, StatusActive},
	}
	for _, c := range illegal {
		if CanTransition(c.from, c.to) {
			t.Errorf("CanTransition(%q,%q) = true, want false", c.from, c.to)
		}
	}
}

func TestIsTerminalStatus(t *testing.T) {
	for _, s := range []ReminderStatus{StatusCompleted, StatusCancelled, StatusDeclined, StatusExpired} {
		if !IsTerminalStatus(s) {
			t.Errorf("IsTerminalStatus(%q) = false, want true", s)
		}
	}
	for _, s := range []ReminderStatus{StatusDraft, StatusActive, StatusSnoozed} {
		if IsTerminalStatus(s) {
			t.Errorf("IsTerminalStatus(%q) = true, want false", s)
		}
	}
}

func TestIsKnownStatus(t *testing.T) {
	for _, status := range []ReminderStatus{
		StatusDraft,
		StatusActive,
		StatusSnoozed,
		StatusCompleted,
		StatusCancelled,
		StatusDeclined,
		StatusExpired,
	} {
		if !IsKnownStatus(status) {
			t.Errorf("IsKnownStatus(%q) = false", status)
		}
	}
	if IsKnownStatus("unknown") {
		t.Error("IsKnownStatus(unknown) = true")
	}
}
