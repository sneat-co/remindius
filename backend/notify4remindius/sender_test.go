package notify4remindius

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type captureSender struct {
	telegram, email int
	failTelegram    bool
	lastEmail       string
}

func (c *captureSender) SendTelegram(context.Context, Target, Nudge) error {
	c.telegram++
	if c.failTelegram {
		return errors.New("telegram down")
	}
	return nil
}

func (c *captureSender) SendEmail(_ context.Context, email string, _ Nudge) error {
	c.email++
	c.lastEmail = email
	return nil
}

func withSender(t *testing.T) *captureSender {
	t.Helper()
	cap := &captureSender{}
	SetSender(cap)
	t.Cleanup(func() { sender = unwiredSender{} })
	return cap
}

func linked() Recipient    { return Recipient{Telegram: &Target{BotID: "b", ChatID: 42}, Email: "a@b.c"} }
func emailOnly() Recipient { return Recipient{Email: "a@b.c"} }

func TestDeliver_PrefersTelegramWhenLinked(t *testing.T) {
	cap := withSender(t)
	ch, err := Deliver(context.Background(), DefaultChannelPolicy(), linked(), Nudge{Text: "hi"})
	if err != nil || ch != ChannelTelegram {
		t.Fatalf("channel=%q err=%v, want telegram", ch, err)
	}
	if cap.telegram != 1 || cap.email != 0 {
		t.Errorf("telegram=%d email=%d, want 1/0", cap.telegram, cap.email)
	}
}

func TestDeliver_FallsBackToEmailWhenNoTelegram(t *testing.T) {
	cap := withSender(t)
	ch, err := Deliver(context.Background(), DefaultChannelPolicy(), emailOnly(), Nudge{})
	if err != nil || ch != ChannelEmail {
		t.Fatalf("channel=%q err=%v, want email", ch, err)
	}
	if cap.telegram != 0 || cap.email != 1 {
		t.Errorf("telegram=%d email=%d, want 0/1", cap.telegram, cap.email)
	}
}

func TestDeliver_FallsBackToEmailWhenTelegramFails(t *testing.T) {
	cap := withSender(t)
	cap.failTelegram = true
	ch, err := Deliver(context.Background(), DefaultChannelPolicy(), linked(), Nudge{})
	if err != nil || ch != ChannelEmail {
		t.Fatalf("channel=%q err=%v, want email fallback", ch, err)
	}
	if cap.telegram != 1 || cap.email != 1 {
		t.Errorf("telegram=%d email=%d, want 1/1", cap.telegram, cap.email)
	}
}

func TestDeliver_RespectsDisabledChannel(t *testing.T) {
	cap := withSender(t)
	policy := DefaultChannelPolicy().SetEnabled(ChannelTelegram, false)
	ch, err := Deliver(context.Background(), policy, linked(), Nudge{})
	if err != nil || ch != ChannelEmail {
		t.Fatalf("channel=%q err=%v, want email (telegram disabled)", ch, err)
	}
	if cap.telegram != 0 {
		t.Errorf("telegram attempted %d times, want 0 (disabled)", cap.telegram)
	}
}

func TestDeliver_RespectsReorder(t *testing.T) {
	cap := withSender(t)
	policy := DefaultChannelPolicy().Reorder([]Channel{ChannelEmail, ChannelTelegram})
	ch, err := Deliver(context.Background(), policy, linked(), Nudge{})
	if err != nil || ch != ChannelEmail {
		t.Fatalf("channel=%q err=%v, want email first after reorder", ch, err)
	}
	if cap.email != 1 || cap.telegram != 0 {
		t.Errorf("email=%d telegram=%d, want 1/0", cap.email, cap.telegram)
	}
}

func TestDeliver_InAppFallbackWhenNoOtherChannel(t *testing.T) {
	_ = withSender(t)
	// No telegram, no email → in-app (enabled by default) is the guaranteed fallback.
	ch, err := Deliver(context.Background(), DefaultChannelPolicy(), Recipient{}, Nudge{})
	if err != nil || ch != ChannelInApp {
		t.Fatalf("channel=%q err=%v, want in-app", ch, err)
	}
}

func TestDeliver_NoChannelWhenAllDisabledAndUnreachable(t *testing.T) {
	_ = withSender(t)
	policy := DefaultChannelPolicy().SetEnabled(ChannelInApp, false)
	if _, err := Deliver(context.Background(), policy, Recipient{}, Nudge{}); err != ErrNoChannel {
		t.Fatalf("err=%v, want ErrNoChannel", err)
	}
}

func TestChannelPolicy_EnabledChannels(t *testing.T) {
	if got := (ChannelPolicy{}).EnabledChannels(); len(got) != len(KnownChannels) {
		t.Errorf("empty policy enabled=%v, want all known", got)
	}
	got := DefaultChannelPolicy().SetEnabled(ChannelEmail, false).EnabledChannels()
	for _, c := range got {
		if c == ChannelEmail {
			t.Errorf("email should be disabled, got %v", got)
		}
	}
}

func TestUnwiredSender(t *testing.T) {
	u := unwiredSender{}
	if err := u.SendTelegram(context.Background(), Target{}, Nudge{}); !errors.Is(err, errUnwired) {
		t.Errorf("expected errUnwired, got %v", err)
	}
	if err := u.SendEmail(context.Background(), "a@b.c", Nudge{}); !errors.Is(err, errUnwired) {
		t.Errorf("expected errUnwired, got %v", err)
	}
}

func TestSetSender_NilPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("expected panic on nil sender")
		}
	}()
	SetSender(nil)
}

func TestSender(t *testing.T) {
	cap := withSender(t)
	if Sender() != cap {
		t.Errorf("expected Sender() to return cap")
	}
}

func TestRecipient_Has(t *testing.T) {
	r := Recipient{}
	if r.Has("unknown-channel") {
		t.Errorf("expected false for unknown channel")
	}
}

func TestDeliver_AllAttemptedFail(t *testing.T) {
	cap := withSender(t)
	cap.failTelegram = true
	policy := DefaultChannelPolicy().SetEnabled(ChannelEmail, false).SetEnabled(ChannelInApp, false)
	_, err := Deliver(context.Background(), policy, linked(), Nudge{})
	if err == nil || err.Error() != "telegram down" {
		t.Errorf("expected 'telegram down' error, got %v", err)
	}
}

func TestSendVia_UnknownChannel(t *testing.T) {
	err := sendVia(context.Background(), "unknown", Recipient{}, Nudge{})
	if err == nil || !strings.Contains(err.Error(), "unknown channel") {
		t.Errorf("expected unknown channel error, got %v", err)
	}
}
