package notify4remindius

import (
	"context"
	"errors"
	"fmt"
)

// ErrNoChannel is returned when none of the policy's enabled channels can reach
// the recipient (no linked Telegram chat, no email, in-app disabled, …).
var ErrNoChannel = errors.New("notify4remindius: no enabled channel can reach the recipient")

// MessageSender delivers a nudge over a concrete channel. A channel adapter
// (wired in sneat-go) implements it; the core module only depends on this port.
// In-app "delivery" is a no-op in Deliver (the reminder already surfaces in the
// app), so it is not part of the port.
type MessageSender interface {
	SendTelegram(ctx context.Context, target Target, nudge Nudge) error
	SendEmail(ctx context.Context, email string, nudge Nudge) error
}

// Recipient is the resolved set of addresses for a responsible person. Telegram
// is non-nil when they have a linked chat; Email is their address. Which
// channels are actually attempted is governed by the ChannelPolicy.
type Recipient struct {
	Telegram *Target
	Email    string
}

// Has reports whether the recipient can be reached on channel c.
func (r Recipient) Has(c Channel) bool {
	switch c {
	case ChannelTelegram:
		return r.Telegram != nil
	case ChannelEmail:
		return r.Email != ""
	case ChannelInApp:
		return true // the reminder is always visible in the app
	default:
		return false
	}
}

type unwiredSender struct{}

func (unwiredSender) SendTelegram(context.Context, Target, Nudge) error {
	return errUnwired
}
func (unwiredSender) SendEmail(context.Context, string, Nudge) error {
	return errUnwired
}

var errUnwired = errors.New("notify4remindius: no sender wired (call SetSender at startup)")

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

// Deliver sends the nudge over the recipient's channels, trying each ENABLED
// channel in the policy's priority order and stopping at the first success.
// A channel the recipient can't be reached on is skipped. Returns the channel
// actually used, or ErrNoChannel if none applied.
func Deliver(ctx context.Context, policy ChannelPolicy, r Recipient, nudge Nudge) (channel string, err error) {
	var lastErr error
	attempted := false
	for _, ch := range policy.EnabledChannels() {
		if !r.Has(ch) {
			continue
		}
		attempted = true
		if e := sendVia(ctx, ch, r, nudge); e == nil {
			return ch, nil
		} else {
			lastErr = e
		}
	}
	if !attempted {
		return "", ErrNoChannel
	}
	return "", lastErr
}

func sendVia(ctx context.Context, ch Channel, r Recipient, nudge Nudge) error {
	switch ch {
	case ChannelTelegram:
		return Sender().SendTelegram(ctx, *r.Telegram, nudge)
	case ChannelEmail:
		return Sender().SendEmail(ctx, r.Email, nudge)
	case ChannelInApp:
		return nil // no-op: the reminder already surfaces in the app
	default:
		return fmt.Errorf("notify4remindius: unknown channel %q", ch)
	}
}
