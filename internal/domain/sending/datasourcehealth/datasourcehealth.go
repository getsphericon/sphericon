// Package datasourcehealth classifies activity and issues observed across a service's connections.
package datasourcehealth

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/ordersubscription"
)

// StoreNeedsAttention reports whether this store has an authorization, subscription or processing problem.
func StoreNeedsAttention(authorizationAvailable bool, subscription ordersubscription.State, hasOrderConflict, hasFailedDelivery bool) bool {
	return !authorizationAvailable || subscription == ordersubscription.Registering ||
		subscription == ordersubscription.Releasing || hasOrderConflict || hasFailedDelivery
}

// LastActivity is the latest known sync or callback delivery.
func LastActivity(sync, delivery *time.Time) *time.Time {
	if delivery == nil || (sync != nil && sync.After(*delivery)) {
		return sync
	}
	return delivery
}

// Totals keeps enablement and health separate. Only a connection that is on can need attention.
type Totals struct {
	ConnectionCount int32
	EnabledCount    int32
	AttentionCount  int32
	Disabled        bool
	LastActivityAt  *time.Time
}

func (s *Totals) Add(enabled, needsAttention bool, activity *time.Time) {
	s.ConnectionCount++
	if enabled {
		s.EnabledCount++
		if needsAttention {
			s.AttentionCount++
		}
	}
	s.Disabled = s.EnabledCount == 0
	s.LastActivityAt = LastActivity(s.LastActivityAt, activity)
}
