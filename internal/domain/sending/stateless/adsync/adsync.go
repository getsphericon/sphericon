// Package adsync decides which call an Ad audience is due (ADR 0402).
package adsync

import "time"

// Every is how often a list is replaced, so that nobody stays in it longer than a day after leaving.
const Every = 22 * time.Hour

// Within is how long a list that the platform replaces in steps is read before the next one is sent. A
// platform may take a day to take the list in and only then lets the people who left be removed, which the
// next list would put off.
const Within = 48 * time.Hour

// Step is the call a job makes.
type Step int

const (
	// Replace sends the list.
	Replace Step = iota
	// Read reads the state of a list the platform is processing.
	Read
	// Delete deletes the list at the platform.
	Delete
	// Find sends an empty list, which names or deletes a list the app does not know the id of.
	Find
	// Forget removes an audience that has no list at the platform.
	Forget
)

// Audience is what the decision reads of an Ad audience.
type Audience struct {
	// Removed is a turned-off audience, whose list is to be deleted.
	Removed bool
	// Missing is an audience the platform no longer has, whose list may still be there.
	Missing bool
	// Named is whether the app knows the platform's id of the list.
	Named bool
	// Unanswered is whether a list may stand at the platform that no answer named.
	Unanswered bool
	// Processing is whether the platform still processes the last list sent.
	Processing bool
	// Underway is whether the platform still has a step of the replacement to be made.
	Underway bool
	// SentAt is when the last list was sent, nil when none was.
	SentAt *time.Time
}

// Next is the call due for the audience at now.
func (a Audience) Next(now time.Time) Step {
	switch {
	case (a.Removed || a.Missing) && a.Named:
		return Delete
	case (a.Removed || a.Missing) && a.Unanswered:
		return Find
	case a.Removed || a.Missing:
		return Forget
	case a.Processing && a.SentAt != nil && now.Before(a.SentAt.Add(a.patience())):
		return Read
	}
	return Replace
}

// patience is how long after a list was sent the platform's state is read before another is sent.
func (a Audience) patience() time.Duration {
	if a.Underway {
		return Within
	}
	return Every
}
