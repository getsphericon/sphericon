// Package silence says what becomes of the silence of a provider towards one Connection's account
// (ADR 0327): whether what a send heard starts, continues or restarts one, whether it has lapsed,
// and whether the Owners are due to be told of it. Only a send says anything of it: what else calls
// the provider, a check or a read of the quota, can be answered while the sends hang (ADR 0351).
package silence

import "time"

const (
	// For is how long a provider is silent before the Owners are told.
	For = time.Hour
	// Lapse ends a silence nothing has waited for in so long: longer than a message being tried is
	// out of the put-off ones, three of the breaker's longest pauses.
	Lapse = 15 * time.Minute
	// WaitSlack is how long after the moment a send was put off until it still counts as waiting when
	// the Owners are told: its spread and the time its job takes to be picked up.
	WaitSlack = 3 * time.Minute
	// HeardEvery is how often a running silence is written again, so that the many sends of a pause
	// write once.
	HeardEvery = time.Minute
)

// Silence is a silence as it is stored. The zero value is none.
type Silence struct {
	// StartedAt is when it began, moved on by the time the executor could not be reached.
	StartedAt time.Time
	// HeardAt is when a send last heard of it, so HeardAt less StartedAt is how long the provider was
	// heard to be silent.
	HeardAt time.Time
	// WaitingUntil is the latest moment a send was put off until, zero when none was.
	WaitingUntil time.Time
	// Reported is that it lasted For and was published; Told that its Notice was issued.
	Reported, Told bool
}

// Hearing is what one send that was not answered heard.
type Hearing struct {
	// Paused is that the calls of the account are paused because the provider did not answer: what
	// starts a silence. A failed call alone only continues one.
	Paused bool
	// Unreached is that the executor was out of reach, which says nothing of the provider.
	Unreached bool
	// WaitingUntil is the moment the send was put off until, zero when nothing of it waits.
	WaitingUntil time.Time
}

// Move is what a Hearing does to a stored silence, the zero value nothing.
type Move struct {
	// Lapse ends the stored silence, which nothing has waited for any more.
	Lapse bool
	// Start begins one, heard and waited for as the Hearing says.
	Start bool
	// StartedAt is the start moved on, zero when it stays.
	StartedAt time.Time
	// HeardAt and WaitingUntil are the new values, zero where the stored one stays.
	HeardAt, WaitingUntil time.Time
}

// Running reports whether there is a silence.
func (s Silence) Running() bool { return !s.StartedAt.IsZero() }

// Lapsed reports whether nothing has waited for the silence for Lapse, counted from its start where
// nothing ever did.
func (s Silence) Lapsed(now time.Time) bool {
	last := s.WaitingUntil
	if last.IsZero() {
		last = s.StartedAt
	}
	return s.Running() && last.Before(now.Add(-Lapse))
}

// Due reports whether the Owners are to be told: the provider was heard to be silent for For and
// something waits for it now.
func (s Silence) Due(now time.Time) bool {
	return s.Running() && !s.Reported && s.HeardAt.Sub(s.StartedAt) >= For && !s.WaitingUntil.Before(now.Add(-WaitSlack))
}

// Hear is what h does to s at now.
func Hear(s Silence, h Hearing, now time.Time) Move {
	move := Move{Lapse: s.Lapsed(now)}
	if !s.Running() || move.Lapse {
		if h.Paused && !h.Unreached {
			move.Start, move.HeardAt, move.WaitingUntil = true, now, h.WaitingUntil
		}
		return move
	}
	if now.Sub(s.HeardAt) >= HeardEvery {
		move.HeardAt = now
		// The time since it was last heard passed with the executor out of reach: left out.
		if h.Unreached && !s.Reported {
			move.StartedAt = s.StartedAt.Add(now.Sub(s.HeardAt))
		}
	}
	if !h.WaitingUntil.IsZero() && (s.WaitingUntil.IsZero() || h.WaitingUntil.Sub(s.WaitingUntil) > HeardEvery) {
		move.WaitingUntil = h.WaitingUntil
	}
	return move
}
