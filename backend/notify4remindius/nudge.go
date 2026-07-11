// Package notify4remindius composes gentle reminder "nudges" and defines the
// channel-agnostic delivery port. The core module stays free of any bot
// framework: it builds the message + actions, and a channel adapter (e.g. a
// Telegram sender wired in sneat-go) renders and delivers them. Mirrors the
// notify4debtus port pattern.
package notify4remindius

import (
	"fmt"

	"github.com/sneat-co/remindius/backend/dbo4remindius"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

// The bot callback command path, the callback query params, and the action
// identifiers embedded in a nudge button's callback data:
// remind_nudge?space=<spaceID>&reminder=<reminderID>&action=done|snooze
const (
	CallbackPath   = "remind_nudge"
	ParamSpace     = "space"
	ParamReminder  = "reminder"
	ParamAction    = "action"
	ActionMarkDone = "done"
	ActionSnooze   = "snooze"
)

// NudgeAction is a single inline action on a nudge (label + callback payload).
type NudgeAction struct {
	Label        string
	CallbackData string
}

// Nudge is a channel-agnostic gentle reminder: a message plus its actions. A
// channel adapter turns it into a Telegram message with inline buttons, an
// email, etc.
type Nudge struct {
	Text    string
	Actions []NudgeAction
}

// Target identifies where to deliver a nudge (a bot + chat).
type Target struct {
	BotID  string
	ChatID int64
}

// BuildNudge composes a gentle nudge for a reminder: a kind, non-nagging message
// and the Mark done / Snooze actions (omitted when the reminder is terminal).
func BuildNudge(reminderID string, r *dbo4remindius.ReminderDbo) Nudge {
	var due string
	if r.Due != nil {
		switch {
		case r.Due.Date != "":
			due = " · due " + r.Due.Date
		case r.Due.Text != "":
			due = " · due " + r.Due.Text
		}
	}
	text := fmt.Sprintf("⏰ Gentle reminder: <b>%s</b>%s", r.Title, due)
	if r.Description != "" {
		text += "\n" + r.Description
	}

	var spaceID coretypes.SpaceID
	if len(r.SpaceIDs) > 0 {
		spaceID = r.SpaceIDs[0]
	}
	nudge := Nudge{Text: text}
	if !dbo4remindius.IsTerminalStatus(r.Status) {
		nudge.Actions = []NudgeAction{
			{Label: "✅ Mark done", CallbackData: callbackData(spaceID, reminderID, ActionMarkDone)},
			{Label: "😴 Snooze", CallbackData: callbackData(spaceID, reminderID, ActionSnooze)},
		}
	}
	return nudge
}

func callbackData(spaceID coretypes.SpaceID, reminderID, action string) string {
	return fmt.Sprintf("%s?%s=%s&%s=%s&%s=%s",
		CallbackPath, ParamSpace, spaceID, ParamReminder, reminderID, ParamAction, action)
}
