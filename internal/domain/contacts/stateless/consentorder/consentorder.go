// Package consentorder holds the rules that order consent (ADR 0154, ADR 0077, ADR 0270): which of
// two Consent observations is later, which of two Confirmations is stronger, and whether an opt-out
// takes over the one standing. It decides from its arguments alone; the modules that keep the
// stamps, the Confirmations and the opt-outs read the facts, call it and apply the result.
package consentorder

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// Occurrence is when a Consent observation occurred: the provider's time where it gives one, else
// when the Instance received it, or the time an import states. An observation a bot numbered (a
// Telegram update) also carries the bot and its number, which order two observations of that bot.
type Occurrence struct {
	At time.Time
	// IntegrationID is the Integration whose sequence numbered the observation, 0 when none did.
	IntegrationID int64
	// Sequence is the observation's number in that sequence (Telegram's update_id).
	Sequence int64
}

// At is an Occurrence known only by its time.
func At(t time.Time) Occurrence { return Occurrence{At: t} }

// Later reports whether the observation that occurred as o may replace the state standing set, nil
// when nothing has set it: when nothing has, or o occurred later. Within one bot the later is the
// higher number; otherwise the later time, and of two of the same moment the refusal wins, so a tie
// leaves an opt-out standing.
func Later(o Occurrence, standing *Occurrence, refusal bool) bool {
	switch {
	case standing == nil:
		return true
	case o.IntegrationID != 0 && o.Sequence != 0 && o.IntegrationID == standing.IntegrationID && standing.Sequence != 0:
		return o.Sequence > standing.Sequence
	case o.At.After(standing.At):
		return true
	case o.At.Equal(standing.At):
		return refusal
	default:
		return false
	}
}

// strength ranks how a Confirmation was obtained, the strongest highest (ADR 0077): the person
// clicking the double opt-in link, the person texting START, consent an API client or an import
// collected with its evidence, and last a prior basis an admin asserted when confirmed opt-in was
// turned on, and below it the one that followed its Contact to a new address (ADR 0274).
var strength = map[provenance.Confirmation]int{
	provenance.Carried:              0,
	provenance.Grandfathered:        1,
	provenance.ImportedConfirmation: 2,
	provenance.Keyword:              3,
	provenance.DoubleOptIn:          4,
}

// Stronger reports whether a Confirmation obtained as a is stronger evidence than one obtained as
// b: only a stronger one replaces a Confirmation that stands, so the evidence on record is the best
// the Workspace has.
func Stronger(a, b provenance.Confirmation) bool {
	return strength[a] > strength[b]
}

// TakesOver reports whether a later opt-out of a Sending source takes over the `via` of the one
// standing (ADR 0270, amended by ADR 0277): the person refused in their own hand, so an opt-out an
// API token recorded gives its `via` to a later one by any other route, and no opt-out takes over
// another. standing and incoming are the `via` of each.
func TakesOver(standing, incoming unsubscribevia.Via) bool {
	return standing == unsubscribevia.API && incoming != unsubscribevia.API
}
