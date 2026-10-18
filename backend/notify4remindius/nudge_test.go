package notify4remindius

import (
	"strings"
	"testing"

	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
)

func TestBuildNudge(t *testing.T) {
	r := &dbo4remindius.ReminderDbo{
		ReminderBase: dbo4remindius.ReminderBase{
			Title:       "Put the bins out",
			Description: "Green bin this week",
			Status:      dbo4remindius.StatusActive,
			Due:         &dbo4remindius.DueSpec{Text: "Friday morning"},
		},
	}
	n := BuildNudge("r123", r)

	if !strings.Contains(n.Text, "Put the bins out") {
		t.Errorf("text %q should mention the title", n.Text)
	}
	if !strings.Contains(n.Text, "Friday morning") {
		t.Errorf("text %q should mention the due", n.Text)
	}
	if len(n.Actions) != 2 {
		t.Fatalf("actions = %d, want 2 (done + snooze)", len(n.Actions))
	}
	if !strings.Contains(n.Actions[0].CallbackData, "reminder=r123") ||
		!strings.Contains(n.Actions[0].CallbackData, "action=done") {
		t.Errorf("mark-done callback = %q", n.Actions[0].CallbackData)
	}
	if !strings.Contains(n.Actions[1].CallbackData, "action=snooze") {
		t.Errorf("snooze callback = %q", n.Actions[1].CallbackData)
	}
}

func TestBuildNudge_TerminalHasNoActions(t *testing.T) {
	r := &dbo4remindius.ReminderDbo{
		ReminderBase: dbo4remindius.ReminderBase{Title: "Done thing", Status: dbo4remindius.StatusCompleted},
	}
	if n := BuildNudge("r1", r); len(n.Actions) != 0 {
		t.Errorf("terminal reminder should have no actions, got %d", len(n.Actions))
	}
}

func TestBuildNudge_DueDateAndNilDue(t *testing.T) {
	r1 := &dbo4remindius.ReminderDbo{
		ReminderBase: dbo4remindius.ReminderBase{
			Title:  "With due date",
			Status: dbo4remindius.StatusActive,
			Due:    &dbo4remindius.DueSpec{Date: "2026-12-31"},
		},
		WithSpaceIDs: dbmodels.WithSingleSpaceID(coretypes.SpaceID("sp1")),
	}
	n1 := BuildNudge("r1", r1)
	if !strings.Contains(n1.Text, "due 2026-12-31") {
		t.Errorf("expected due date in text, got: %s", n1.Text)
	}
	if !strings.Contains(n1.Actions[0].CallbackData, "space=sp1") {
		t.Errorf("expected space=sp1 in callback data, got: %s", n1.Actions[0].CallbackData)
	}

	r2 := &dbo4remindius.ReminderDbo{
		ReminderBase: dbo4remindius.ReminderBase{
			Title:  "No deadline",
			Status: dbo4remindius.StatusActive,
		},
	}
	n2 := BuildNudge("r2", r2)
	if strings.Contains(n2.Text, "due") {
		t.Errorf("unexpected due in text: %s", n2.Text)
	}
}
