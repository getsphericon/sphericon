// Package sendingsource is the Sending source (GLOSSARY), the unit a Destination opts out of: a kind
// (`everything`, `broadcasts`, `automation`, `topic`) and, for `automation` and `topic`, the
// Automation's or the Topic's id. It is the one place a source is built, read from its stored
// columns, and written and parsed as text. The text form (`everything`, `broadcasts`,
// `automation:<id>`, `topic:<id>`) is kept only where text is the format,
// the sealed unsubscribe link's claim and the CSV export's and import's opted-out scopes, and is
// parsed into a Source at once. It is a leaf, so the ent schema types its kind column with it.
package sendingsource

import (
	"errors"
	"strconv"
	"strings"

	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
)

// Kind is what a Sending source is: every message of the Workspace on a Channel, all Broadcasts,
// one Automation, or one Topic (ADR 0276).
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
	// KindTopic is the scope of one Topic, named by its id: the subject several senders share.
	KindTopic Kind = "topic"
)

var order = closedset.Order[Kind]{KindEverything: 0, KindBroadcasts: 1, KindAutomation: 2, KindTopic: 3}

// Values is every kind, as an ent enum column takes them.
func (Kind) Values() []string { return order.Values() }

// ErrInvalid refuses a Sending source that is none of `everything`, `broadcasts`, an Automation and
// a Topic: a text other than `everything`, `broadcasts`, `automation:<id>` and `topic:<id>`, or a
// stored kind without its Automation or Topic or with one it does not take.
var ErrInvalid = errors.New("sendingsource: invalid Sending source")

// Source is a Sending source. Its zero value is no source (a transactional message carries none);
// every other is built by Everything, Broadcasts, Automation, Topic, Parse or Of. It is comparable,
// so two sources are the same when they are ==.
type Source struct {
	kind         Kind
	automationID int64
	topicID      int64
}

// Everything is the reserved `everything` scope.
func Everything() Source { return Source{kind: KindEverything} }

// Broadcasts is the scope all Broadcasts share.
func Broadcasts() Source { return Source{kind: KindBroadcasts} }

// Automation is the scope of the Automation id.
func Automation(id int64) Source { return Source{kind: KindAutomation, automationID: id} }

// Topic is the scope of the Topic id.
func Topic(id int64) Source { return Source{kind: KindTopic, topicID: id} }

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

// TopicID is the Topic of a `topic` source, and false for any other.
func (s Source) TopicID() (int64, bool) {
	return s.topicID, s.kind == KindTopic
}

// TopicRef is the stored form's Topic reference: the id of a `topic` source, nil for any other.
func (s Source) TopicRef() *int64 {
	if s.kind != KindTopic {
		return nil
	}
	id := s.topicID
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

// Of is the source a row stores as its kind and its Automation and Topic references, or ErrInvalid
// when the reference a kind needs is missing, one it does not take is set, or the kind is none of
// the four.
func Of(kind Kind, automationID, topicID *int64) (Source, error) {
	switch kind {
	case KindAutomation:
		if automationID == nil || *automationID <= 0 || topicID != nil {
			return Source{}, ErrInvalid
		}
		return Automation(*automationID), nil
	case KindTopic:
		if topicID == nil || *topicID <= 0 || automationID != nil {
			return Source{}, ErrInvalid
		}
		return Topic(*topicID), nil
	case KindEverything, KindBroadcasts:
		if automationID != nil || topicID != nil {
			return Source{}, ErrInvalid
		}
		return Source{kind: kind}, nil
	}
	return Source{}, ErrInvalid
}

// The text forms that start an `automation` and a `topic` source.
const (
	automationPrefix = string(KindAutomation) + ":"
	topicPrefix      = string(KindTopic) + ":"
)

// Parse reads the text form of a source: `everything`, `broadcasts`, `automation:<id>` or
// `topic:<id>`, the id a positive integer; anything else is ErrInvalid.
func Parse(text string) (Source, error) {
	switch Kind(text) {
	case KindEverything, KindBroadcasts:
		return Source{kind: Kind(text)}, nil
	case KindAutomation, KindTopic:
	}
	if rest, ok := strings.CutPrefix(text, automationPrefix); ok {
		id, ok := parseID(rest)
		if !ok {
			return Source{}, ErrInvalid
		}
		return Automation(id), nil
	}
	if rest, ok := strings.CutPrefix(text, topicPrefix); ok {
		id, ok := parseID(rest)
		if !ok {
			return Source{}, ErrInvalid
		}
		return Topic(id), nil
	}
	return Source{}, ErrInvalid
}

// parseID reads the id of a text form: a positive integer written in its canonical form.
func parseID(text string) (int64, bool) {
	id, err := strconv.ParseInt(text, 10, 64)
	if err != nil || id <= 0 || strconv.FormatInt(id, 10) != text {
		return 0, false
	}
	return id, true
}

// String is the text form of the source, which Parse reads back; "" for the zero Source.
func (s Source) String() string {
	switch s.kind {
	case KindAutomation:
		return automationPrefix + strconv.FormatInt(s.automationID, 10)
	case KindTopic:
		return topicPrefix + strconv.FormatInt(s.topicID, 10)
	case KindEverything, KindBroadcasts:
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

// ParseKind reads s as a Kind, the one way a stored or received string becomes one: ok is false for
// a value that names none.
func ParseKind(s string) (Kind, bool) { return order.Parse(s) }
