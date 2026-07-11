package facade4remindius

import (
	"fmt"

	"github.com/sneat-co/remindius/backend/dto4remindius"
	"github.com/sneat-co/remindius/backend/notify4remindius"
	"github.com/sneat-co/sneat-go-core/facade"
)

// HandleNudgeAction applies the action a responsible person tapped on a Telegram
// nudge (Mark done / Snooze) to their reminder. The context carries the tapping
// user (a space member), so it goes through the normal membership-enforcing
// lifecycle facades.
func HandleNudgeAction(ctx facade.ContextWithUser, request dto4remindius.ReminderRequest, action string) error {
	switch action {
	case notify4remindius.ActionMarkDone:
		return MarkDone(ctx, request)
	case notify4remindius.ActionSnooze:
		return Snooze(ctx, request)
	default:
		return fmt.Errorf("unknown nudge action %q", action)
	}
}
