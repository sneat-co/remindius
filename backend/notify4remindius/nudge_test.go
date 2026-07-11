package notify4remindius

import (
	"context"
	"strings"
	"testing"

	"github.com/sneat-co/remindius/backend/dbo4remindius"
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

type captureSender struct {
	target Target
	nudge  Nudge
}

func (c *captureSender) SendNudge(_ context.Context, target Target, nudge Nudge) error {
	c.target, c.nudge = target, nudge
	return nil
}

func TestSenderWiring(t *testing.T) {
	// Unwired sender errors by default.
	if err := Sender().SendNudge(context.Background(), Target{}, Nudge{}); err == nil {
		t.Error("unwired sender should return an error")
	}

	cap := &captureSender{}
	SetSender(cap)
	t.Cleanup(func() { sender = unwiredSender{} })

	if err := Sender().SendNudge(context.Background(), Target{BotID: "b", ChatID: 42}, Nudge{Text: "hi"}); err != nil {
		t.Fatalf("SendNudge failed: %v", err)
	}
	if cap.target.ChatID != 42 || cap.nudge.Text != "hi" {
		t.Errorf("adapter did not receive the nudge: %+v / %+v", cap.target, cap.nudge)
	}
}
