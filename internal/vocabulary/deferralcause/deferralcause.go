// Package deferralcause names what a Deferral waits for (GLOSSARY: Deferral, ADR 0178): the one
// closed list of causes, which the contracts' DeferralCause carries. It is a leaf, so an ent schema
// can type a column with it. The first four are per source, the last two per recipient.
package deferralcause

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Cause is what a Deferral waits for, and what paces the rest of a sending Broadcast. Each surface
// maps it to its own enum once, in its converter.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new cause is added by adding
// its constant, then following the lint errors, which name order below among the tables and
// switches that do not list it.
type Cause string

const (
	// ProviderLimit: the Integration's Provider limit (ADR 0023).
	ProviderLimit Cause = "provider_limit"
	// SendCap: the Workspace's Send cap (ADR 0067).
	SendCap Cause = "send_cap"
	// SlowDown: the provider asked to slow down, answering "too fast" or "quota exceeded"; only a
	// Deferral names it.
	SlowDown Cause = "provider"
	// NotAnswering: the provider does not answer, or its calls are paused because it did not (ADR
	// 0351); only a Deferral names it.
	NotAnswering Cause = "provider_not_answering"
	// SendingWindow: a marketing SMS outside the recipient's Sending window (ADR 0134).
	SendingWindow Cause = "sending_window"
	// FrequencyCap: an Automation's send over its Destination's Frequency cap (ADR 0137, 0178).
	FrequencyCap Cause = "frequency_cap"
)

// order is every cause, the per-source ones first.
var order = closedset.Order[Cause]{ProviderLimit: 0, SendCap: 1, SlowDown: 2, NotAnswering: 3, SendingWindow: 4, FrequencyCap: 5}

// All is every cause, in the order of the closed list.
func All() []Cause { return order.Members() }

// Values is every cause, as an ent enum column takes them.
func (Cause) Values() []string { return order.Values() }
