// Package bouncestop is the limit of a Broadcast's hold for its bounces (ADR 0269, ADR 0312).
package bouncestop

// The limits: the core's, the same in every install, and not configurable. A Broadcast is held once
// at least MinHardBounces of its messages bounced hard and they are at least MinHardBounceShare
// percent of what it has sent. Ten bounces keep a small send from being held for two dead addresses.
// Both are our choice, not a provider's figure.
const (
	MinHardBounces     = 10
	MinHardBounceShare = 5
)

// LimitReached says whether hard bounces out of sent messages reach the limits.
func LimitReached(hard, sent int) bool {
	return hard >= MinHardBounces && hard*100 >= sent*MinHardBounceShare
}
