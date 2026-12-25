package condition

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"slices"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/conditionbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// place is what the tree of one place admits (ADR 0181): the kinds of entry, the contract's union
// of the place's entries, so a Segment's tree takes no test of a Rule's triggering Event, and the
// sources its property tests read.
type place struct {
	kinds   []conditiontree.Kind
	sources []conditiontree.Source
}

var (
	segmentPlace = place{kinds: conditiontree.SegmentKinds}
	rulePlace    = place{kinds: conditiontree.RuleKinds, sources: conditiontree.RuleSources}
	branchPlace  = place{kinds: conditiontree.BranchKinds, sources: conditiontree.BranchSources}
	waitPlace    = place{kinds: conditiontree.WaitForEventKinds, sources: conditiontree.WaitForEventSources}
	// everyPlace admits the leaves of every place: the readers of what a stored Condition names
	// (decodeSkipping, NamedSenders) read a tree whatever place holds it.
	everyPlace = place{
		kinds:   lo.Union(conditiontree.SegmentKinds, conditiontree.RuleKinds, conditiontree.BranchKinds, conditiontree.WaitForEventKinds),
		sources: lo.Union(conditiontree.RuleSources, conditiontree.BranchSources, conditiontree.WaitForEventSources),
	}
)

// group is a decoded group of the tree: its entries hold, all of them or any, and the result is
// negated when not is set.
type group struct {
	combinator conditiontree.Combinator
	not        bool
	entries    []node
}

// node is an entry of a group: a nested group or one of the leaves below. Each compiles itself to a
// Contact predicate with what the compiler of the call holds.
type node interface {
	compile(ctx context.Context, c *compiler) (predicate.Contact, error)
}

// attributeLeaf tests a text attribute of the Contact, read by field, by a text or presence test.
type attributeLeaf struct {
	name  conditiontree.Attribute
	field textField
	test  test
}

// birthdayLeaf places the Contact's date of birth by a moment or a withinLast test.
type birthdayLeaf struct{ test test }

// tagLeaf tests whether the Contact has the Tag called name.
type tagLeaf struct {
	name string
	test presenceTest
}

// customFieldLeaf tests the Custom field key by a text, presence, number, moment or withinLast
// test. Whether the test fits the field's type is data, checked when the leaf compiles (fits).
type customFieldLeaf struct {
	key  string
	test test
}

// eventCountLeaf counts the Contact's Events of action: at least or at most times of them (count),
// over all time or within the last withinDays days (nil for all time), of the Events whose
// properties pass filter (nil for every one), compiled to path (ADR 0153, ADR 0180).
type eventCountLeaf struct {
	channels         []channels.Channel
	instanceActivity bool
	action           string
	count            eventCount
	times            int
	withinDays       *int
	filter           *conditiontree.EventFilter
	path             *Path
}

// stepMessageLeaf tests the message the send Step step sent to the Enrollment (ADR 0122): whether
// it was opened or clicked, read from the facts the Branch is given of the Enrollment's messages,
// unknown unless the message went out tracked and is tracked still.
type stepMessageLeaf struct {
	step       automationstep.ID
	engagement conditiontree.Engagement
}

// propertyLeaf tests the property key of the Event of, by a scalar or list test: the
// triggering Event, or the Event the Wait for event named name arrived on (ADR 0136), which the
// Enrollment keeps.
type propertyLeaf struct {
	of   conditiontree.Source
	name string
	key  string
	test propertyTest
}

// test is what a leaf asks of the value it reads, typed by that value: text, presence, number,
// moment or the last days.
type test interface{ isTest() }

// textTest compares a text value with value by op, which means on a Contact attribute and on a
// property of the triggering Event what its textOperator says. A number or boolean Custom field's
// eq and neq are text tests too, their operand read as the field's type (ADR 0247).
type textTest struct {
	op      conditiontree.TextOperator
	meaning textOperator
	value   string
}

// presenceTest asks whether a value is set (or a Tag had), or not.
type presenceTest struct{ set bool }

type booleanPropertyTest struct{ value bool }

// numberTest compares a number with value by op, as its comparison says.
type numberTest struct {
	op      conditiontree.NumberOperator
	meaning comparison
	value   float64
}

// momentTest places a moment before or after a calendar day, which is whole on both sides: bound is
// the date whose start splits time, the day itself for before and the next one for after.
type momentTest struct {
	op    conditiontree.MomentOperator
	side  side
	bound localcalendar.Date
}

// withinLastTest asks for a moment in the window that reaches days back from now.
type withinLastTest struct{ days int }

func (textTest) isTest()       {}
func (presenceTest) isTest()   {}
func (numberTest) isTest()     {}
func (momentTest) isTest()     {}
func (withinLastTest) isTest() {}

// leaves yields every leaf of the group, at any depth and under a negation too.
func (g group) leaves() iter.Seq[node] {
	return func(yield func(node) bool) {
		for _, n := range g.entries {
			if sub, ok := n.(group); ok {
				for l := range sub.leaves() {
					if !yield(l) {
						return
					}
				}
				continue
			}
			if !yield(n) {
				return
			}
		}
	}
}

// decode reads a stored Condition of the place p into the typed tree, refusing what it cannot
// read with the path of the entry ("entry 0: entry 2: …") and what it cannot read there. What a
// place, a leaf or a test admits is the contract's vocabulary (package conditiontree), and a group
// without its entries is refused, never read as the empty group that matches every Contact. It
// reads the tree alone: whether a named Custom field exists, and whether its test fits the field's
// type, are the compiler's checks.
func decode(g conditiontree.Group, p place) (group, error) {
	if err := checkGroup(g); err != nil {
		return group{}, err
	}
	d := group{combinator: g.Combinator, not: g.Not, entries: make([]node, 0, len(g.Entries))}
	for i, raw := range g.Entries {
		n, err := decodeEntry(raw, p, func(sub conditiontree.Group) (node, error) { return decode(sub, p) })
		if err != nil {
			return group{}, under(err, fieldpath.Index(fieldname.Entries, i), i18n.Msg(i18n.ConditionsEntry, map[string]any{i18n.ArgNumber: i}))
		}
		d.entries = append(d.entries, n)
	}
	return d, nil
}

// checkGroup refuses a group whose kind or combinator is unknown, and one without its entries,
// which is never read as the empty group that matches every Contact.
func checkGroup(g conditiontree.Group) error {
	if g.Kind != conditiontree.KindGroup {
		return fmt.Errorf("unknown group kind %q", g.Kind)
	}
	if !slices.Contains(conditiontree.Combinators, g.Combinator) {
		return fmt.Errorf("unknown combinator %q", g.Combinator)
	}
	if g.Entries == nil {
		return errors.New("group entries are required")
	}
	return nil
}

// decodeSkipping is the stored Condition as the readers of what it names see it: an entry decode
// refuses tests nothing and is left out, so one bad entry does not hide the others. It reads the
// leaves of every place.
func decodeSkipping(g conditiontree.Group) group {
	d := group{combinator: g.Combinator, not: g.Not, entries: make([]node, 0, len(g.Entries))}
	for _, raw := range g.Entries {
		n, err := decodeEntry(raw, everyPlace, func(sub conditiontree.Group) (node, error) { return decodeSkipping(sub), nil })
		if err != nil {
			continue
		}
		d.entries = append(d.entries, n)
	}
	return d
}

// AwaitedReference identifies the name a property test reads and the field naming it.
type AwaitedReference struct {
	Name  string
	Field string
}

// AwaitedReferences locates the awaited sources in a Condition so a save can report an
// ineligible reference at its entry. A malformed entry names no source.
func AwaitedReferences(g conditiontree.Group) []AwaitedReference {
	var refs []AwaitedReference
	walkPropertySources(g, "", func(leaf propertyLeaf, at string) {
		if leaf.of == conditiontree.SourceAwaited {
			field := validation.Nested(at, validation.Nested(fieldname.Of, fieldname.Name))
			refs = append(refs, AwaitedReference{Name: leaf.name, Field: field})
		}
	})
	return refs
}

// walkPropertySources visits valid property leaves with their stored entry paths,
// including leaves under a negation. A malformed entry contributes no source.
func walkPropertySources(g conditiontree.Group, prefix string, visit func(propertyLeaf, string)) {
	for i, raw := range g.Entries {
		at := prefix + fieldpath.Index(fieldname.Entries, i)
		n, err := decodeEntry(raw, everyPlace, func(sub conditiontree.Group) (node, error) {
			walkPropertySources(sub, at+".", visit)
			return nil, nil
		})
		if leaf, ok := n.(propertyLeaf); err == nil && ok {
			visit(leaf, at)
		}
	}
}

// entry is a stored entries[] item: a nested group or a leaf, as its `kind` says, with the fields
// of every kind of leaf. Channel is an engagementTracking leaf's TrackingChannel or a channelState
// leaf's StateChannel; Operator is a Tag leaf's HasOperator, a channelState leaf's
// ChannelStateOperator or an event leaf's EventCountOperator.
type entry struct {
	Kind       conditiontree.Kind           `json:"kind"`
	Attribute  conditiontree.Attribute      `json:"attribute"`
	Channel    string                       `json:"channel"`
	Name       string                       `json:"name"`
	Operator   string                       `json:"operator"`
	States     []conditiontree.ChannelState `json:"states"`
	Key        *string                      `json:"key"`
	Of         *source                      `json:"of"`
	Test       json.RawMessage              `json:"test"`
	Selection  eventCountSelection          `json:"selection"`
	Times      *int                         `json:"times"`
	WithinDays *int                         `json:"withinDays"`
	Filter     *conditiontree.EventFilter   `json:"filter"`
	Step       automationstep.ID            `json:"step"`
	Engagement conditiontree.Engagement     `json:"engagement"`
}

// source is a property test's `of`: whose properties it reads, by its `kind`, and the name of the
// Wait for event whose arrival an `awaited` source reads or of the HTTP step whose response an
// `http` source reads.
type source struct {
	Kind conditiontree.Source `json:"kind"`
	Name string               `json:"name"`
}

// storedTest is a leaf's stored `test`, with the fields of every kind of test. Value is a text
// test's string or a number test's number; Operator is the operator of the test's kind.
type storedTest struct {
	Kind     conditiontree.TestKind `json:"kind"`
	Operator string                 `json:"operator"`
	Value    json.RawMessage        `json:"value"`
	Day      *string                `json:"day"`
	Days     *int                   `json:"days"`
	Filter   *conditiontree.Group   `json:"filter"`
}

// decodeEntry reads an entries[] item by its `kind`: a nested group, which sub reads, or a leaf
// the place p admits.
func decodeEntry(raw json.RawMessage, p place, sub func(conditiontree.Group) (node, error)) (node, error) {
	var e entry
	if err := json.Unmarshal(raw, &e); err != nil {
		return nil, fmt.Errorf("malformed entry: %w", err)
	}
	if !slices.Contains(p.kinds, e.Kind) {
		return nil, fmt.Errorf("unknown entry kind %q", e.Kind)
	}
	switch e.Kind {
	case conditiontree.KindGroup:
		var g conditiontree.Group
		if err := json.Unmarshal(raw, &g); err != nil {
			return nil, fmt.Errorf("malformed group: %w", err)
		}
		return sub(g)
	case conditiontree.KindAttribute:
		field, err := textFieldOf(e.Attribute)
		if err != nil {
			return nil, err
		}
		t, err := decodeTest(e.Test, conditiontree.AttributeTests)
		if err != nil {
			return nil, err
		}
		return attributeLeaf{name: e.Attribute, field: field, test: t}, nil
	case conditiontree.KindBirthday:
		t, err := decodeTest(e.Test, conditiontree.BirthdayTests)
		if err != nil {
			return nil, err
		}
		return birthdayLeaf{test: t}, nil
	case conditiontree.KindTag:
		has, err := hasOrNot(e.Operator)
		if err != nil {
			return nil, err
		}
		name := strings.TrimSpace(e.Name)
		if name == "" {
			return nil, i18n.Error(i18n.ConditionsTagNameRequired, nil)
		}
		return tagLeaf{name: name, test: has}, nil
	case conditiontree.KindChannelState:
		return decodeChannelState(e)
	case conditiontree.KindEngagementTracking:
		return decodeEngagementTracking(e)
	case conditiontree.KindCustomField:
		if e.Key == nil || *e.Key == "" {
			return nil, i18n.Error(i18n.ConditionsCustomFieldKeyRequired, nil)
		}
		t, err := decodeTest(e.Test, conditiontree.CustomFieldTests)
		if err != nil {
			return nil, err
		}
		return customFieldLeaf{key: *e.Key, test: t}, nil
	case conditiontree.KindEvent:
		return decodeEvent(e)
	case conditiontree.KindOrder:
		return decodeOrder(e)
	case conditiontree.KindProperty:
		return decodeProperty(e, p.sources)
	case conditiontree.KindStepMessage:
		return decodeStepMessage(e)
	case conditiontree.KindSentBy:
		// A sent-by test is an Event filter's alone (decodeFilterEntry): no place's tree admits it.
	}
	return nil, fmt.Errorf("unknown entry kind %q", e.Kind)
}

// decodeStepMessage reads a `stepMessage` leaf: the send Step it names, and whether it asks for an
// open or a click. Whether the Step is a send Step of the version that can come before the Branch
// is the save's check, which knows the version's Steps.
func decodeStepMessage(e entry) (node, error) {
	if e.Step.IsZero() {
		return nil, i18n.Error(i18n.ConditionsSendStepRequired, nil)
	}
	if !slices.Contains(conditiontree.Engagements, e.Engagement) {
		return nil, fmt.Errorf("unknown engagement %q", e.Engagement)
	}
	return stepMessageLeaf{step: e.Step, engagement: e.Engagement}, nil
}

// decodeProperty reads a property test of one of the sources its place's property tests read. An
// `awaited` source names its Wait for event; whether one of that name can come before the Step
// holding the test is the save's check, which knows the version's Steps.
func decodeProperty(e entry, sources []conditiontree.Source) (node, error) {
	if e.Of == nil || !slices.Contains(sources, e.Of.Kind) {
		return nil, i18n.Error(i18n.ConditionsPropertyNoEvent, nil)
	}
	var name string
	switch e.Of.Kind {
	case conditiontree.SourceAwaited:
		if name = e.Of.Name; name == "" {
			return nil, i18n.Error(i18n.ConditionsAwaitedNoWait, nil)
		}
	case conditiontree.SourceHttp:
		if name = e.Of.Name; name == "" {
			return nil, i18n.Error(i18n.ConditionsHttpNoStep, nil)
		}
	case conditiontree.SourceTrigger:
	}
	key := lo.FromPtr(e.Key)
	if err := CheckPropertyKey(key); err != nil {
		return nil, err
	}
	tests := conditiontree.EventPropertyTests
	if e.Of.Kind == conditiontree.SourceHttp {
		tests = conditiontree.PropertyTests
	}
	t, err := decodePropertyTest(e.Test, tests)
	if err != nil {
		return nil, err
	}
	return propertyLeaf{of: e.Of.Kind, name: name, key: key, test: t}, nil
}

// CheckPropertyKey checks the form of the key of an Event property: property keys have no
// catalogue, so a key is checked for form only (ADR 0133), here, for a filter's tests and for an
// Automation's Enrollment key (ADR 0165) alike.
func CheckPropertyKey(key string) error {
	if key == "" {
		return i18n.Error(i18n.ConditionsPropertyKeyRequired, nil)
	}
	return nil
}

// decodePropertyTest reads a property test, whatever its subject.
func decodePropertyTest(raw json.RawMessage, kinds []conditiontree.TestKind) (propertyTest, error) {
	t, err := decodeTest(raw, kinds)
	if err != nil {
		return nil, err
	}
	pt, ok := t.(propertyTest)
	if !ok {
		return nil, fmt.Errorf("unsupported test %T for a property", t)
	}
	return pt, nil
}

// hasOrNot is the presence test of a Tag leaf: has or doesNotHave.
func hasOrNot(raw string) (presenceTest, error) {
	op, err := parseMember(raw, conditiontree.HasOperators, "operator")
	if err != nil {
		return presenceTest{}, err
	}
	switch op {
	case conditiontree.Has:
		return presenceTest{set: true}, nil
	case conditiontree.DoesNotHave:
		return presenceTest{set: false}, nil
	}
	return presenceTest{}, fmt.Errorf("unknown operator %q", raw)
}

// parseMember reads raw as a member of a closed set the contract lists, or refuses it naming what
// it was read as.
func parseMember[T ~string](raw string, members []T, what string) (T, error) {
	member, ok := closedset.Parse(raw, members)
	if !ok {
		return member, fmt.Errorf("unknown %s %q", what, raw)
	}
	return member, nil
}

// presenceOf is the presence test of a value: set or notSet.
func presenceOf(raw string) (presenceTest, error) {
	op, err := parseMember(raw, conditiontree.PresenceOperators, "presence operator")
	if err != nil {
		return presenceTest{}, err
	}
	switch op {
	case conditiontree.PresenceSet:
		return presenceTest{set: true}, nil
	case conditiontree.PresenceNotSet:
		return presenceTest{set: false}, nil
	}
	return presenceTest{}, fmt.Errorf("unknown presence operator %q", raw)
}

// decodeTest reads a leaf's test, refusing one whose `kind` is not among the kinds the leaf takes.
func decodeTest(raw json.RawMessage, kinds []conditiontree.TestKind) (test, error) {
	var t storedTest
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, fmt.Errorf("malformed test: %w", err)
	}
	if !slices.Contains(kinds, t.Kind) {
		return nil, fmt.Errorf("unknown test kind %q", t.Kind)
	}
	switch t.Kind {
	case conditiontree.TestList:
		if t.Filter == nil {
			return nil, i18n.Error(i18n.ConditionsListNeedsFilter, nil)
		}
		group, err := decodeFilterOf(*t.Filter, elementFilter)
		if err != nil {
			return nil, under(err, fieldname.Filter, i18n.Msg(i18n.ConditionsFilter, nil))
		}
		return listTest{filter: group}, nil
	case conditiontree.TestText:
		var value string
		if err := json.Unmarshal(t.Value, &value); err != nil {
			return nil, fmt.Errorf("text test value: %w", err)
		}
		op, err := parseMember(t.Operator, conditiontree.TextOperators, "text operator")
		if err != nil {
			return nil, err
		}
		meaning, err := textOperatorOf(op)
		if err != nil {
			return nil, err
		}
		return textTest{op: op, meaning: meaning, value: value}, nil
	case conditiontree.TestBoolean:
		boolOp, err := parseMember(t.Operator, conditiontree.BooleanPropertyOperators, "boolean property operator")
		if err != nil {
			return nil, err
		}
		switch boolOp {
		case conditiontree.BooleanIsTrue:
			return booleanPropertyTest{value: true}, nil
		case conditiontree.BooleanIsFalse:
			return booleanPropertyTest{value: false}, nil
		}
		return nil, fmt.Errorf("unknown boolean property operator %q", t.Operator)
	case conditiontree.TestNumber:
		var value float64
		if err := json.Unmarshal(t.Value, &value); err != nil {
			return nil, fmt.Errorf("number test value: %w", err)
		}
		op, err := parseMember(t.Operator, conditiontree.NumberOperators, "number operator")
		if err != nil {
			return nil, err
		}
		meaning, err := comparisonOf(op)
		if err != nil {
			return nil, err
		}
		return numberTest{op: op, meaning: meaning, value: value}, nil
	case conditiontree.TestMoment:
		op, err := parseMember(t.Operator, conditiontree.MomentOperators, "moment operator")
		if err != nil {
			return nil, err
		}
		s, err := sideOf(op)
		if err != nil {
			return nil, err
		}
		if t.Day == nil {
			return nil, i18n.Error(i18n.ConditionsDayRequired, nil)
		}
		day, err := time.Parse(time.DateOnly, *t.Day)
		if err != nil {
			return nil, i18n.Error(i18n.ConditionsDayInvalid, map[string]any{"Day": *t.Day})
		}
		bound := localcalendar.DateOf(day).AddDays(s.daysToBound)
		return momentTest{op: op, side: s, bound: bound}, nil
	case conditiontree.TestWithinLast:
		if t.Days == nil {
			return nil, i18n.Error(i18n.ConditionsDaysRequired, nil)
		}
		if err := validation.Min(fieldname.Days, *t.Days, conditionbounds.WithinDaysMin); err != nil {
			return nil, boundError{err}
		}
		return withinLastTest{days: *t.Days}, nil
	case conditiontree.TestPresence:
		return presenceOf(t.Operator)
	}
	return nil, fmt.Errorf("unknown test kind %q", t.Kind)
}

// under is err as the refusal of what field holds: a refusal of fields is nested under field, and the
// text of any other is prefixed with label.
func under(err error, field string, label i18n.Text) error {
	if fields, ok := errors.AsType[*validation.FieldsError](err); ok {
		return fields.Under(field)
	}
	return &labeledError{label: label, err: err}
}

// labeledError is an error prefixed with the place it is about, which its words keep in the reader's
// language.
type labeledError struct {
	label i18n.Text
	err   error
}

func (e *labeledError) Error() string                    { return e.label.In(i18n.English) + ": " + e.err.Error() }
func (e *labeledError) Unwrap() error                    { return e.err }
func (e *labeledError) MessageIn(l i18n.Language) string { return e.Parts().In(l) }
func (e *labeledError) Parts() i18n.Text {
	return i18n.Concat(e.label, i18n.Raw(": "), validation.TextOf(e.err))
}

func eventFieldError(path string, message i18n.Text) *validation.FieldsError {
	refusal := &validation.FieldsError{Summary: message}
	refusal.Add(path, i18n.ID{}, message)
	return refusal
}

type eventCountSelection struct {
	Kind     eventmatcher.SelectionKind `json:"kind"`
	Action   string                     `json:"action"`
	Channels []channels.Channel         `json:"channels"`
}

func (s eventCountSelection) validate() error {
	if strings.TrimSpace(s.Action) == "" {
		return i18n.Error(i18n.ConditionsActionRequired, nil)
	}
	// Channels is nil unless the selection is a System one: an empty set is no absent one.
	if s.Channels != nil && s.Kind != eventmatcher.SelectionSystem || !eventmatcher.Selection(s).Valid(systemevent.UseCount) {
		switch s.Kind {
		case eventmatcher.SelectionCustomer:
			return i18n.Error(i18n.ConditionsCustomerAction, nil)
		case eventmatcher.SelectionInstanceActivity:
			return i18n.Error(i18n.ConditionsInstanceActivity, nil)
		case eventmatcher.SelectionSystem:
			return i18n.Error(i18n.ConditionsActionNoCount, map[string]any{"Action": s.Action})
		default:
			return fmt.Errorf("unknown event selection kind %q", s.Kind)
		}
	}
	if s.Kind == eventmatcher.SelectionSystem {
		capability, _ := systemevent.ForAction(s.Action)
		if s.Channels == nil || (len(s.Channels) == 0 && len(capability.ChannelUses) != 0) {
			return i18n.Error(i18n.ConditionsChannelSetRequired, nil)
		}
		for i, channel := range s.Channels {
			if slices.Contains(s.Channels[:i], channel) {
				return i18n.Error(i18n.ConditionsDuplicateChannel, map[string]any{i18n.ArgName: channel})
			}
		}
	}
	return nil
}

// decodeEvent reads an `event` leaf: a count of the Contact's Events of one action.
func decodeEvent(l entry) (node, error) {
	if err := l.Selection.validate(); err != nil {
		return nil, eventFieldError(fieldname.Selection, validation.TextOf(err))
	}
	action := strings.TrimSpace(l.Selection.Action)
	count, err := eventCountOf(l.Operator)
	if err != nil {
		return nil, err
	}
	if l.Times == nil {
		return nil, i18n.Error(i18n.ConditionsTimesRequired, nil)
	}
	times := *l.Times
	if err := validation.Min(fieldname.Times, times, conditionbounds.EventTimesMin); err != nil {
		return nil, boundError{err}
	}
	if times < count.least {
		return nil, i18n.Error(i18n.ConditionsTimesLeast, map[string]any{"Operator": l.Operator, "Least": count.least, "Times": times})
	}
	if err := checkWindow(l.WithinDays); err != nil {
		return nil, err
	}
	leaf := eventCountLeaf{action: action, channels: l.Selection.Channels, instanceActivity: l.Selection.Kind == eventmatcher.SelectionInstanceActivity, count: count, times: times, withinDays: l.WithinDays}
	if l.Filter != nil {
		path, err := CompileSelectedEventFilter(action, l.Selection.Channels, *l.Filter)
		if err != nil {
			return nil, under(err, fieldname.Filter, i18n.Msg(i18n.ConditionsFilter, nil))
		}
		leaf.filter, leaf.path = l.Filter, &path
	}
	return leaf, nil
}
