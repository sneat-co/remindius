package dbo4remindius

// ReminderStatus is the lifecycle status of a Reminder/Responsibility.
// See spec/features/remindius/responsibility-core (the state machine).
type ReminderStatus = string

const (
	StatusDraft     ReminderStatus = "draft"
	StatusActive    ReminderStatus = "active"
	StatusSnoozed   ReminderStatus = "snoozed"
	StatusCompleted ReminderStatus = "completed"
	StatusCancelled ReminderStatus = "cancelled"
	StatusDeclined  ReminderStatus = "declined"
	StatusExpired   ReminderStatus = "expired"
)

// IsKnownStatus reports whether v is a recognised reminder status.
func IsKnownStatus(v string) bool {
	switch v {
	case StatusDraft, StatusActive, StatusSnoozed, StatusCompleted,
		StatusCancelled, StatusDeclined, StatusExpired:
		return true
	}
	return false
}

// IsTerminalStatus reports whether no transition is allowed out of v.
func IsTerminalStatus(v ReminderStatus) bool {
	switch v {
	case StatusCompleted, StatusCancelled, StatusDeclined, StatusExpired:
		return true
	}
	return false
}

// allowedTransitions is the legal (from → to) map (responsibility-core#REQ:transitions).
var allowedTransitions = map[ReminderStatus][]ReminderStatus{
	StatusDraft:     {StatusActive, StatusCancelled},
	StatusActive:    {StatusSnoozed, StatusCompleted, StatusDeclined, StatusCancelled, StatusExpired},
	StatusSnoozed:   {StatusActive, StatusCompleted, StatusDeclined, StatusCancelled, StatusExpired},
	StatusCompleted: {},
	StatusCancelled: {},
	StatusDeclined:  {},
	StatusExpired:   {},
}

// CanTransition reports whether the (from → to) status change is legal.
func CanTransition(from, to ReminderStatus) bool {
	for _, allowed := range allowedTransitions[from] {
		if allowed == to {
			return true
		}
	}
	return false
}
