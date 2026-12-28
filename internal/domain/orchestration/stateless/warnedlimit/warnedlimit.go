// Package warnedlimit is which maximum per 24 hours a person is warned of before a Broadcast goes
// out (ADR 0272, ADR 0406): one at most, the Workspace's Send cap or the Provider limit of the
// Connection it goes through.
package warnedlimit

import "time"

// Limit is the maximum warned of.
type Limit int

const (
	// None: no maximum is warned of.
	None Limit = iota
	// SendCap is the Workspace's Send cap.
	SendCap
	// ProviderLimit is the Provider limit of the Connection.
	ProviderLimit
)

// Ends are when each maximum by itself would have let the Broadcast out, zero for one that does not
// hold it back.
type Ends struct {
	SendCap, ProviderLimit time.Time
}

// Later is the one that ends the Broadcast later, the Send cap of two alike.
func Later(e Ends) Limit {
	switch {
	case e.ProviderLimit.After(e.SendCap):
		return ProviderLimit
	case !e.SendCap.IsZero():
		return SendCap
	}
	return None
}

// Review is what a review knows beside the Ends.
type Review struct {
	// OverSendCap says the Recipients alone are more than the Send cap lets Broadcasts send in a day.
	OverSendCap bool
	// ToStart says the Broadcast is still to start and not held: only such a one is judged against
	// the Provider limit.
	ToStart bool
	// StartsLater says the start it is judged at is after now.
	StartsLater bool
}

// InReview is what a review warns of: Later, where the Provider limit counts only for a Broadcast
// to start. A Broadcast within the Send cap's day that would start now is not warned of the Send cap,
// whatever counts against it just now, unless the Provider limit holds it back too. One to start later
// is, when what goes before it holds it back at that start.
func InReview(e Ends, r Review) Limit {
	if !r.ToStart {
		e.ProviderLimit = time.Time{}
	}
	plannedAhead := r.ToStart && r.StartsLater
	if !r.OverSendCap && !plannedAhead && e.ProviderLimit.IsZero() {
		return None
	}
	return Later(e)
}
