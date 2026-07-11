package notify4remindius

import (
	"context"
	"fmt"
)

// MessageSender delivers a nudge to a target. A channel adapter (Telegram,
// email, …) implements it; sneat-go wires the real one at startup via SetSender.
type MessageSender interface {
	SendNudge(ctx context.Context, target Target, nudge Nudge) error
}

type unwiredSender struct{}

func (unwiredSender) SendNudge(context.Context, Target, Nudge) error {
	return fmt.Errorf("notify4remindius: no sender wired (call SetSender at startup)")
}

var sender MessageSender = unwiredSender{}

// SetSender installs the delivery adapter (called once at startup). Panics on nil.
func SetSender(s MessageSender) {
	if s == nil {
		panic("notify4remindius.SetSender: sender is nil")
	}
	sender = s
}

// Sender returns the installed delivery adapter.
func Sender() MessageSender { return sender }
