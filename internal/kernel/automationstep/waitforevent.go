package automationstep

import (
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/conditiontree"
	"github.com/getsphericon/sphericon/internal/kernel/eventmatcher"
)

// WaitForEvent holds the Enrollment until what it Awaits arrives or TimeoutSeconds pass from when
// it reached the Step (ADR 0124), then sends it down Arrived or TimedOut, or down Unknown when it
// awaits an open or a click it cannot know of (AwaitedMessage). Its paths rejoin at the Step after
// it. Name is the key later Steps read the Event it arrived on by (ADR 0136): it belongs to one Step
// id across every version of the Automation.
type WaitForEvent struct {
	Name           string
	TimeoutSeconds int
	Awaits         Awaits
	Arrived        Path
	TimedOut       Path
	Unknown        *Path
}

// Awaits is what a Wait for event waits for, one type per kind: AwaitedEvent and AwaitedMessage. A
// new kind is an arm
// of the contract's WaitForEventAwaits, whose discriminator generates its AwaitsKind
// (awaits_gen.go); it adds its type and its line in awaitsDecoders, and a type switch over Awaits
// that misses it fails the lint (gochecksumtype).
//
//sumtype:decl
type Awaits interface {
	AwaitsKind() AwaitsKind
	// stored is what is awaited as a version stores it.
	stored() Awaits
}

// AwaitedEvent waits for an Event one of Matchers matches (ADR 0124, ADR 0180): of the matcher's
// action, its properties passing the matcher's filter. Condition, when set, must hold for the
// Contact, on its live data and the Event the Enrollment began with, when that Event is handled:
// false and unknown leave the Enrollment waiting.
type AwaitedEvent struct {
	Matchers  []eventmatcher.Matcher      `json:"matchers"`
	Condition *conditiontree.WaitForEvent `json:"condition,omitempty"`
}

func (AwaitedEvent) AwaitsKind() AwaitsKind { return AwaitsEvent }

// stored trims each matcher's action, as an Event matcher's action is stored.
func (a AwaitedEvent) stored() Awaits {
	matchers := make([]eventmatcher.Matcher, len(a.Matchers))
	for i, m := range a.Matchers {
		matchers[i] = eventmatcher.Matcher{Action: strings.TrimSpace(m.Action), Filter: m.Filter}
	}
	return AwaitedEvent{Matchers: matchers, Condition: a.Condition}
}

// AwaitedMessage waits for an open or a click (Engagement) of the message the send Step of the id
// Step sent to the Enrollment, with the meaning a Branch's test of that message has (ADR 0122).
type AwaitedMessage struct {
	Step       ID                       `json:"step"`
	Engagement conditiontree.Engagement `json:"engagement"`
}

func (AwaitedMessage) AwaitsKind() AwaitsKind { return AwaitsMessage }

func (a AwaitedMessage) stored() Awaits { return a }

// Matchers are the Event matchers the Wait for event waits for: none when it waits for an open or
// a click, or for nothing yet (a request not checked).
func (w WaitForEvent) Matchers() []eventmatcher.Matcher {
	e, _ := w.Awaits.(AwaitedEvent)
	return e.Matchers
}

// Actions are the Event actions the Wait for event's matchers name, each once, in their order.
func (w WaitForEvent) Actions() []string {
	var out []string
	for _, m := range w.Matchers() {
		if !slices.Contains(out, m.Action) {
			out = append(out, m.Action)
		}
	}
	return out
}

// Condition is the Condition of a Wait for event on an Event, nil for none and for one on an open
// or a click.
func (w WaitForEvent) Condition() *conditiontree.WaitForEvent {
	e, _ := w.Awaits.(AwaitedEvent)
	return e.Condition
}

// Message is the open or click of a message the Wait for event waits for, false when it waits for
// an Event (or nothing yet). Only one on an Event keeps a copy of what it arrived on (ADR 0136).
func (w WaitForEvent) Message() (AwaitedMessage, bool) {
	m, ok := w.Awaits.(AwaitedMessage)
	return m, ok
}

// The places of a Wait for event's paths in its Step's document, which are its fields.
const (
	placeArrived  = "arrived"
	placeTimedOut = "timedOut"
	placeUnknown  = "unknown"
)

func (WaitForEvent) Kind() Kind { return KindWaitForEvent }

// Stored is the Wait for event with what it awaits in its stored form: the walker stores the Steps
// of its paths (Rewrite).
func (w WaitForEvent) Stored() Payload {
	if w.Awaits != nil {
		w.Awaits = w.Awaits.stored()
	}
	return w
}

// Forks are arrived, timed out, then unknown when the Wait for event has it.
func (w WaitForEvent) Forks() []PlacedPath {
	out := []PlacedPath{{Place: placeArrived, Path: w.Arrived}, {Place: placeTimedOut, Path: w.TimedOut}}
	if w.Unknown != nil {
		out = append(out, PlacedPath{Place: placeUnknown, Path: *w.Unknown})
	}
	return out
}

func (w WaitForEvent) WithForks(paths []Path) Fork {
	w.Arrived, w.TimedOut = paths[0], paths[1]
	if w.Unknown != nil {
		unknown := paths[2]
		w.Unknown = &unknown
	}
	return w
}

// awaitsDecoders read the fields of each kind of what is awaited, refusing any field the kind does
// not hold.
var awaitsDecoders = map[AwaitsKind]func([]byte) (Awaits, error){
	AwaitsEvent:   decodeAwaitsAs[AwaitedEvent],
	AwaitsMessage: decodeAwaitsAs[AwaitedMessage],
}

func decodeAwaitsAs[A Awaits](b []byte) (Awaits, error) {
	var a A
	if err := decodeClosed(b, &a); err != nil {
		return nil, err
	}
	return a, nil
}

// waitForEventJSON is a Wait for event as it is stored: what it awaits is an object with its kind
// beside the kind's fields.
type waitForEventJSON struct {
	Name           string          `json:"name"`
	TimeoutSeconds int             `json:"timeoutSeconds"`
	Awaits         json.RawMessage `json:"awaits"`
	Arrived        Path            `json:"arrived"`
	TimedOut       Path            `json:"timedOut"`
	Unknown        *Path           `json:"unknown,omitempty"`
}

// MarshalJSON writes the Wait for event with the kind of what it awaits beside that kind's fields.
func (w WaitForEvent) MarshalJSON() ([]byte, error) {
	if w.Awaits == nil {
		return nil, errors.New("automationstep: a wait for event that awaits nothing")
	}
	awaits, err := tagged(w.Awaits, map[string]any{"kind": w.Awaits.AwaitsKind()})
	if err != nil {
		return nil, err
	}
	stored := waitForEventJSON{
		Name: w.Name, TimeoutSeconds: w.TimeoutSeconds, Awaits: awaits, Arrived: emptied(w.Arrived), TimedOut: emptied(w.TimedOut),
	}
	if w.Unknown != nil {
		stored.Unknown = new(emptied(*w.Unknown))
	}
	return json.Marshal(stored)
}

// emptied is the path with no Steps written as an empty list, which a path stores.
func emptied(p Path) Path {
	if p.Steps == nil {
		p.Steps = []Step{}
	}
	return p
}

// UnmarshalJSON reads a Wait for event written by MarshalJSON. A kind nobody knows, and a field the
// Wait for event or what it awaits does not hold, are errors: the stored payload is closed.
func (w *WaitForEvent) UnmarshalJSON(b []byte) error {
	var raw waitForEventJSON
	if err := decodeClosed(b, &raw); err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw.Awaits, &fields); err != nil {
		return fmt.Errorf("awaits: %w", err)
	}
	a, err := untagged(fields, "awaits", "kind", awaitsDecoders)
	if err != nil {
		return err
	}
	*w = WaitForEvent{Name: raw.Name, TimeoutSeconds: raw.TimeoutSeconds, Awaits: a, Arrived: raw.Arrived, TimedOut: raw.TimedOut, Unknown: raw.Unknown}
	return nil
}

// WaitsForEvents yields each Wait for event of the tree with its Step, in the walker's order (All),
// as a copy the caller may read.
func WaitsForEvents(p Path) iter.Seq2[*Step, *WaitForEvent] {
	return func(yield func(*Step, *WaitForEvent) bool) {
		for _, st := range All(p) {
			w, ok := st.Payload.(WaitForEvent)
			if ok && !yield(st, &w) {
				return
			}
		}
	}
}

// Named is a Step whose name later Steps read what it kept by: a Wait for event, read as
// `awaited.<name>` (ADR 0136), or an HTTP step, read as `http.<name>` (ADR 0161). A name belongs to
// one Step id of the Automation, whatever its kind.
type Named interface {
	Payload
	// StepName is the Step's name.
	StepName() string
}

func (w WaitForEvent) StepName() string { return w.Name }
func (p HTTP) StepName() string         { return p.Name }

// NamedSteps yields each named Step of the tree with its payload, in the walker's order (All).
func NamedSteps(p Path) iter.Seq2[*Step, Named] {
	return func(yield func(*Step, Named) bool) {
		for _, st := range All(p) {
			n, ok := st.Payload.(Named)
			if ok && !yield(st, n) {
				return
			}
		}
	}
}
