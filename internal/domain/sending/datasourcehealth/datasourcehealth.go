// Package datasourcehealth classifies activity and issues observed across a service's connections.
package datasourcehealth

import (
	"time"
)

// LastActivity is the latest known sync or callback delivery.
func LastActivity(sync, delivery *time.Time) *time.Time {
	if delivery == nil || (sync != nil && sync.After(*delivery)) {
		return sync
	}
	return delivery
}

// Totals keeps enablement and health separate: what is off may still ask for a Member.
type Totals struct {
	ConnectionCount int32
	EnabledCount    int32
	AttentionCount  int32
	// NeedsSetupCount is how many of them wait for their setup; the caller counts them.
	NeedsSetupCount int32
	Disabled        bool
	LastActivityAt  *time.Time
}

func (s *Totals) Add(enabled, needsAttention bool, activity *time.Time) {
	s.ConnectionCount++
	if enabled {
		s.EnabledCount++
	}
	if needsAttention {
		s.AttentionCount++
	}
	s.Disabled = s.EnabledCount == 0
	s.LastActivityAt = LastActivity(s.LastActivityAt, activity)
}
