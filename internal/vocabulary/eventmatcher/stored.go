package eventmatcher

import (
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Normalized is the matcher in its stored form: its action trimmed, its Channels sorted, each once.
func (m Matcher) Normalized() Matcher {
	m.Action = strings.TrimSpace(m.Action)
	m.Channels = slices.Clone(m.Channels)
	slices.Sort(m.Channels)
	m.Channels = slices.Compact(m.Channels)
	return m
}

// SelectedChannels are the Channels the matcher selects: its own, or with none every Channel its
// System action applies to.
func (m Matcher) SelectedChannels() []channels.Channel {
	if len(m.Channels) > 0 {
		return m.Channels
	}
	capability, _ := systemevent.ForAction(m.Action)
	return capability.ApplicableChannels()
}

// Frozen records the applicable Channels on the matcher, so a Channel the action gains later is not
// selected by a matcher saved before it.
func (m Matcher) Frozen() Matcher {
	m.Kind = m.Selection().Kind
	m.Channels = m.SelectedChannels()
	return m
}
