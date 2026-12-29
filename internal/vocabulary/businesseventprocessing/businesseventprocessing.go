// Package businesseventprocessing names where a received Business event delivery stands: the processing of what a store connection sent. It is a leaf, so the ent schema types the column with it.
package businesseventprocessing

import (
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
)

// State is how far the processing of a Business event delivery has come.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type State string

const (
	// Pending is an event not yet applied.
	Pending State = "pending"
	// Applied is an event applied to its Order.
	Applied State = "applied"
	// Conflict is an event that conflicts with the stored Order.
	Conflict State = "conflict"
	// Invalid is an event that cannot be read.
	Invalid State = "invalid"
	// Ignored is a verified delivery with no effects.
	Ignored State = "ignored"
	// Failed is an event whose processing failed.
	Failed State = "failed"
	// Discarded is an event dropped without applying it: a failed one by a Member, a waiting or failed one by
	// the deletion of its Connection.
	Discarded State = "discarded"
)

var order = closedset.Order[State]{Pending: 0, Applied: 1, Conflict: 2, Invalid: 3, Failed: 4, Discarded: 5, Ignored: 6}

// Values is every State as a string, for the ent enum column typed with it.
func (State) Values() []string { return order.Values() }

// Operation is a safe activity record. Its position in the delivery is its stable identity.
type Operation struct {
	Kind           OperationKind
	Outcome        OperationOutcome
	Reason         *string    `json:",omitempty"`
	PropertiesAsOf *time.Time `json:",omitempty"`
	// LeftOut names what the claim of an accepted operation left out (ADR 0072): the names alone, never
	// a value that arrived.
	LeftOut []LeftOut `json:",omitempty"`
}

// LeftOut names what a claim of a person was written without: a core attribute whose trait was no
// valid value of it, or a phone that cannot be read. An alias key or a core attribute is named as
// the contracts name it.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type LeftOut string

const (
	LeftOutPhone     LeftOut = fieldname.Phone
	LeftOutAvatar    LeftOut = fieldname.Avatar
	LeftOutBirthday  LeftOut = fieldname.Birthday
	LeftOutCity      LeftOut = fieldname.City
	LeftOutCountry   LeftOut = fieldname.Country
	LeftOutFirstName LeftOut = fieldname.FirstName
	LeftOutLastName  LeftOut = fieldname.LastName
	LeftOutLocale    LeftOut = fieldname.Locale
	LeftOutTimeZone  LeftOut = fieldname.TimeZone
)

type OperationKind string

const (
	Identify OperationKind = "identify"
	Track    OperationKind = "track"
	Order    OperationKind = "order"
	Other    OperationKind = "other"
)

type OperationOutcome string

const (
	OperationPending   OperationOutcome = "pending"
	OperationAccepted  OperationOutcome = "accepted"
	OperationIgnored   OperationOutcome = "ignored"
	OperationRefused   OperationOutcome = "refused"
	OperationConflict  OperationOutcome = "conflict"
	OperationFailed    OperationOutcome = "failed"
	OperationDiscarded OperationOutcome = "discarded"
)

// Unfinished says the operation still needs a processing attempt: it has not run, or it failed.
func (o Operation) Unfinished() bool {
	return o.Outcome == OperationPending || o.Outcome == OperationFailed
}

// Plan starts an operation at Pending, except for an Order outside a stable account.
func Plan(kind OperationKind, allowOrder bool, ignoredReason string) Operation {
	result := Operation{Kind: kind, Outcome: OperationPending}
	if kind == Order && !allowOrder {
		result.Outcome = OperationRefused
	}
	if reason := safeReason(ignoredReason); reason != "" {
		result.Reason = &reason
	}
	return result
}

// safeReason keeps the adapter's diagnostic to one bounded line.
func safeReason(raw string) string {
	const maxReasonRunes = 120
	line := []rune(strings.Map(func(char rune) rune {
		if !unicode.IsPrint(char) {
			return ' '
		}
		return char
	}, strings.TrimSpace(raw)))
	return strings.TrimSpace(string(line[:min(len(line), maxReasonRunes)]))
}

// Next finds the first operation that still needs a processing attempt.
func Next(operations []Operation) int {
	return slices.IndexFunc(operations, Operation.Unfinished)
}

// IdentifyBefore returns the preceding identity operation in the supplied delivery prefix.
func IdentifyBefore(operations []Operation) int {
	for position, operation := range slices.Backward(operations) {
		if operation.Kind == Identify {
			return position
		}
	}
	return -1
}

// Outcome reduces operation diagnostics to the delivery's final state.
func Outcome(operations []Operation) State {
	outcome := Ignored
	for _, operation := range operations {
		switch operation.Outcome {
		case OperationPending, OperationIgnored, OperationFailed, OperationDiscarded:
			continue
		case OperationConflict:
			return Conflict
		case OperationRefused:
			outcome = Invalid
		case OperationAccepted:
			if outcome != Invalid {
				outcome = Applied
			}
		}
	}
	return outcome
}
