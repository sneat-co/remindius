package notify4remindius

// Channel is a reminder delivery channel.
type Channel = string

const (
	ChannelTelegram Channel = "telegram"
	ChannelEmail    Channel = "email"
	ChannelInApp    Channel = "in-app"
)

// KnownChannels lists every supported channel in the default priority order
// (highest first). New channels (sms, push, …) are added here.
var KnownChannels = []Channel{ChannelTelegram, ChannelEmail, ChannelInApp}

func isKnownChannel(c Channel) bool {
	for _, k := range KnownChannels {
		if k == c {
			return true
		}
	}
	return false
}

// ChannelPref is one channel in a policy: its position in the slice is its
// priority (earlier = tried first) and Enabled toggles it on/off.
type ChannelPref struct {
	Channel Channel `json:"channel" firestore:"channel"`
	Enabled bool    `json:"enabled" firestore:"enabled"`
}

// ChannelPolicy is a user/space-configurable, ordered, toggleable list of
// channels. Reorder = reorder the slice; disable = set Enabled=false. An empty
// policy means "use the defaults".
type ChannelPolicy struct {
	Channels []ChannelPref `json:"channels,omitempty" firestore:"channels,omitempty"`
}

// DefaultChannelPolicy returns every known channel, enabled, in the default
// priority order.
func DefaultChannelPolicy() ChannelPolicy {
	prefs := make([]ChannelPref, len(KnownChannels))
	for i, c := range KnownChannels {
		prefs[i] = ChannelPref{Channel: c, Enabled: true}
	}
	return ChannelPolicy{Channels: prefs}
}

// Normalized returns a policy that lists every known channel exactly once:
// existing entries keep their order and Enabled flag; unknown entries are
// dropped; missing known channels are appended (enabled) in default order. This
// keeps forward compatibility when new channels are introduced.
func (p ChannelPolicy) Normalized() ChannelPolicy {
	seen := map[Channel]bool{}
	out := make([]ChannelPref, 0, len(KnownChannels))
	for _, pref := range p.Channels {
		if isKnownChannel(pref.Channel) && !seen[pref.Channel] {
			out = append(out, pref)
			seen[pref.Channel] = true
		}
	}
	for _, c := range KnownChannels {
		if !seen[c] {
			out = append(out, ChannelPref{Channel: c, Enabled: true})
		}
	}
	return ChannelPolicy{Channels: out}
}

// EnabledChannels returns the enabled channels in priority order. An empty
// policy yields the full default order.
func (p ChannelPolicy) EnabledChannels() []Channel {
	if len(p.Channels) == 0 {
		return append([]Channel(nil), KnownChannels...)
	}
	np := p.Normalized()
	out := make([]Channel, 0, len(np.Channels))
	for _, pref := range np.Channels {
		if pref.Enabled {
			out = append(out, pref.Channel)
		}
	}
	return out
}

// SetEnabled returns a copy of the (normalized) policy with channel c toggled.
func (p ChannelPolicy) SetEnabled(c Channel, enabled bool) ChannelPolicy {
	np := p.Normalized()
	for i := range np.Channels {
		if np.Channels[i].Channel == c {
			np.Channels[i].Enabled = enabled
		}
	}
	return np
}

// Reorder returns a copy of the policy reordered to the given channel order.
// Channels omitted from order keep their Enabled flag and are appended after,
// in their normalized order.
func (p ChannelPolicy) Reorder(order []Channel) ChannelPolicy {
	np := p.Normalized()
	byChannel := map[Channel]ChannelPref{}
	for _, pref := range np.Channels {
		byChannel[pref.Channel] = pref
	}
	out := make([]ChannelPref, 0, len(np.Channels))
	placed := map[Channel]bool{}
	for _, c := range order {
		if pref, ok := byChannel[c]; ok && !placed[c] {
			out = append(out, pref)
			placed[c] = true
		}
	}
	for _, pref := range np.Channels {
		if !placed[pref.Channel] {
			out = append(out, pref)
		}
	}
	return ChannelPolicy{Channels: out}
}
