package notify4remindius

import (
	"reflect"
	"testing"
)

func TestIsKnownChannel(t *testing.T) {
	if !isKnownChannel(ChannelTelegram) {
		t.Errorf("expected telegram to be known")
	}
	if isKnownChannel("unknown-channel") {
		t.Errorf("expected unknown-channel to not be known")
	}
}

func TestChannelPolicy_Normalized(t *testing.T) {
	p := ChannelPolicy{
		Channels: []ChannelPref{
			{Channel: "unknown", Enabled: true},
			{Channel: ChannelEmail, Enabled: false},
			{Channel: ChannelEmail, Enabled: true}, // duplicate
		},
	}
	norm := p.Normalized()
	if len(norm.Channels) != len(KnownChannels) {
		t.Fatalf("expected %d channels, got %d", len(KnownChannels), len(norm.Channels))
	}
	if norm.Channels[0].Channel != ChannelEmail || norm.Channels[0].Enabled {
		t.Errorf("expected first channel to be disabled email, got %+v", norm.Channels[0])
	}
}

func TestChannelPolicy_Default(t *testing.T) {
	def := DefaultChannelPolicy()
	if len(def.Channels) != len(KnownChannels) {
		t.Fatalf("expected %d channels, got %d", len(KnownChannels), len(def.Channels))
	}
	for _, pref := range def.Channels {
		if !pref.Enabled {
			t.Errorf("expected channel %s to be enabled", pref.Channel)
		}
	}
}

func TestChannelPolicy_Reorder(t *testing.T) {
	p := DefaultChannelPolicy()
	reordered := p.Reorder([]Channel{ChannelInApp, ChannelEmail})
	expectedOrder := []Channel{ChannelInApp, ChannelEmail, ChannelTelegram}
	for i, exp := range expectedOrder {
		if reordered.Channels[i].Channel != exp {
			t.Errorf("at index %d expected %s, got %s", i, exp, reordered.Channels[i].Channel)
		}
	}
	// Test duplicate channel in order slice
	reordered2 := p.Reorder([]Channel{ChannelEmail, ChannelEmail})
	if reordered2.Channels[0].Channel != ChannelEmail {
		t.Errorf("expected email first")
	}
	// Reorder with unknown channel in order
	reordered3 := p.Reorder([]Channel{"unknown", ChannelTelegram})
	if reordered3.Channels[0].Channel != ChannelTelegram {
		t.Errorf("expected telegram first")
	}
	_ = reflect.TypeOf(p)
}
