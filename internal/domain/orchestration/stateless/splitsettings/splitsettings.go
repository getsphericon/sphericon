// Package splitsettings is what the settings of a Split test are after a write (ADR 0152): the
// defaults its writer leaves out, and what a change of the Winner metric does to the test duration.
package splitsettings

import (
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/vocabulary/winnermetric"
)

// The settings a Split test takes while its writer names none. The contract answers them, so the
// frontend states none of its own.
const (
	DefaultTestShare = 20
	DefaultMetric    = winnermetric.ClickRate
)

// DefaultHours is the test duration a Split test takes while its writer names none: revenue comes
// later than a click.
func DefaultHours(metric winnermetric.Metric) int {
	switch metric {
	case winnermetric.ClickRate:
		return 4
	case winnermetric.RevenuePerRecipient:
		return 24
	}
	return 0 // no metric the column holds
}

// Settings are the settings of a Broadcast, each nil while it is not set.
type Settings struct {
	TestShare    *int
	WinnerMetric *winnermetric.Metric
	// TestDuration is in hours.
	TestDuration *int
}

// metric is the Winner metric s picks by.
func (s Settings) metric() winnermetric.Metric {
	if s.WinnerMetric == nil {
		return DefaultMetric
	}
	return *s.WinnerMetric
}

// Patch is an edit of the settings: a field that keeps leaves the stored value, a clear takes the
// default.
type Patch struct {
	TestShare    patch.Field[int]
	WinnerMetric patch.Field[winnermetric.Metric]
	TestDuration patch.Field[int]
}

// Over is the stored settings with the patch applied. A duration was set for the metric it was set
// with, so a change of the metric that says nothing of the duration takes the new metric's default.
func (p Patch) Over(stored Settings) Settings {
	next := Settings{
		TestShare:    p.TestShare.Over(stored.TestShare),
		WinnerMetric: p.WinnerMetric.Over(stored.WinnerMetric),
		TestDuration: p.TestDuration.Over(stored.TestDuration),
	}
	if p.TestDuration.IsKeep() && next.metric() != stored.metric() {
		next.TestDuration = nil
	}
	return next
}

// Filled is the settings of a Broadcast of the given number of Variants: those of a Split test take
// the defaults where unset, and one Variant keeps what it has.
func (s Settings) Filled(variants int) Settings {
	if variants < 2 {
		return s
	}
	metric := s.metric()
	s.WinnerMetric = &metric
	if s.TestShare == nil {
		s.TestShare = new(DefaultTestShare)
	}
	if s.TestDuration == nil {
		s.TestDuration = new(DefaultHours(metric))
	}
	return s
}
