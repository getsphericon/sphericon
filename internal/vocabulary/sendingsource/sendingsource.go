// Package sendingsource is the Sending source (GLOSSARY), the unit a Destination opts out of: a kind
// (`everything`, `broadcasts`, `automation`) and, for `automation`, the Automation's id. It is the
// one place a source is built, read from its stored columns, and written and parsed as text. The
// text form (`everything`, `broadcasts`, `automation:<id>`) is kept only where text is the format,
// the signed unsubscribe link's claim and the CSV export's and import's opted-out scopes, and is
// parsed into a Source at once. It is a leaf, so the ent schema types its kind column with it.
package sendingsource

import (
	"errors"
	"strconv"
	"strings"

	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
)

// Kind is what a Sending source is: every message of the Workspace on a Channel, all Broadcasts,
// or one Automation.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new kind is added by adding
// its constant, then following the lint errors.
type Kind string

const (
	// KindEverything is the reserved scope of a person who leaves entirely; never the source of a
	// send.
	KindEverything Kind = "everything"
	// KindBroadcasts is the one scope every Broadcast shares.
	KindBroadcasts Kind = "broadcasts"
	// KindAutomation is the scope of one Automation, named by its id.
	KindAutomation Kind = "automation"
)

var order = closedset.Order[Kind]{KindEverything: 0, KindBroadcasts: 1, KindAutomation: 2}

// Values is every kind, as an ent enum column takes them.
func (Kind) Values() []string { return order.Values() }

// ErrInvalid refuses a Sending source that is none of `everything`, `broadcasts` and an
// Automation: a text other than `everything`, `broadcasts` and `automation:<id>`, or a stored kind
// without its Automation or with one it does not take.
var ErrInvalid = errors.New("sendingsource: invalid Sending source")

// Source is a Sending source. Its zero value is no source (a transactional message carries none);
// every other is built by Everything, Broadcasts, Automation, Parse or Of. It is comparable, so two
// sources are the same when they are ==.
type Source struct {
	kind         Kind
	automationID int64
}

// Everything is the reserved `everything` scope.
func Everything() Source { return Source{kind: KindEverything} }

// Broadcasts is the scope all Broadcasts share.
func Broadcasts() Source { return Source{kind: KindBroadcasts} }

// Automation is the scope of the Automation id.
func Automation(id int64) Source { return Source{kind: KindAutomation, automationID: id} }

// Kind is what the source is; "" for the zero Source.
func (s Source) Kind() Kind { return s.kind }

// AutomationID is the Automation of an `automation` source, and false for any other.
func (s Source) AutomationID() (int64, bool) {
	return s.automationID, s.kind == KindAutomation
}

// AutomationRef is the stored form's Automation reference: the id of an `automation` source, nil
// for any other.
func (s Source) AutomationRef() *int64 {
	if s.kind != KindAutomation {
		return nil
	}
	id := s.automationID
	return &id
}

// IsZero reports the zero Source: no source.
func (s Source) IsZero() bool { return s == Source{} }

// Required refuses the zero Source with ErrInvalid where a source must be named, as an opt-out's.
func Required(s Source) error {
	if s.IsZero() {
		return ErrInvalid
	}
	return nil
}

// Of is the source a row stores as its kind and its Automation reference, or ErrInvalid when the
// reference is missing on `automation`, set on another kind, or the kind is none of the three.
func Of(kind Kind, automationID *int64) (Source, error) {
	switch kind {
	case KindAutomation:
		if automationID == nil || *automationID <= 0 {
			return Source{}, ErrInvalid
		}
		return Automation(*automationID), nil
	case KindEverything, KindBroadcasts:
		if automationID != nil {
			return Source{}, ErrInvalid
		}
		return Source{kind: kind}, nil
	}
	return Source{}, ErrInvalid
}

// automationPrefix starts the text form of an `automation` source.
const automationPrefix = string(KindAutomation) + ":"

// Parse reads the text form of a source: `everything`, `broadcasts` or `automation:<id>`, the id a
// positive integer; anything else is ErrInvalid.
func Parse(text string) (Source, error) {
	switch Kind(text) {
	case KindEverything, KindBroadcasts:
		return Source{kind: Kind(text)}, nil
	case KindAutomation:
	}
	rest, ok := strings.CutPrefix(text, automationPrefix)
	if !ok {
		return Source{}, ErrInvalid
	}
	id, err := strconv.ParseInt(rest, 10, 64)
	if err != nil || id <= 0 || strconv.FormatInt(id, 10) != rest {
		return Source{}, ErrInvalid
	}
	return Automation(id), nil
}

// String is the text form of the source, which Parse reads back; "" for the zero Source.
func (s Source) String() string {
	if s.kind == KindAutomation {
		return automationPrefix + strconv.FormatInt(s.automationID, 10)
	}
	return string(s.kind)
}

// MarshalText writes the text form, which a stored document keeps (a Rule's Record opt-out); the
// zero Source is "".
func (s Source) MarshalText() ([]byte, error) { return []byte(s.String()), nil }

// UnmarshalText reads the text form (Parse); "" is the zero Source, which a document that names none
// holds, and any other text that is no source is ErrInvalid.
func (s *Source) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		*s = Source{}
		return nil
	}
	parsed, err := Parse(string(text))
	if err != nil {
		return err
	}
	*s = parsed
	return nil
}
