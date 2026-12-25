package condition

import (
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"slices"
	"strconv"
	"strings"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/kernel/bounds/conditionbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"

	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// An Event matcher's filter (ADR 0133) is a Condition of property tests only: the tests a Rule
// has for its triggering Event's properties, under and, or and not, naming no subject since they
// test the one Event the filter is about. It is two-valued: a property the Event lacks, or holds
// with another type, fails its test, so a not over it matches. It compiles once to one SQL/JSON
// path that Postgres runs on the object where it is (ADR 0180), and a Rule's property tests of its
// triggering Event compile through the same pieces (pathBuilder), so the two cannot disagree.

// filterGroup is a decoded group of a filter: its entries hold, all of them or any, and the result
// is negated when not is set. Its entries are nested groups and property tests, and nothing else:
// a test of the Contact or of its history has no value here.
type filterGroup struct {
	combinator conditiontree.Combinator
	not        bool
	entries    []filterNode
}

// filterNode is an entry of a filter's group: a nested group, a property test or a sent-by test.
type filterNode interface{ isFilterNode() }

// filterLeaf tests a property key, or the element itself when the key is omitted.
type filterLeaf struct {
	key  string
	test propertyTest
}

// sentByLeaf tests that the message a message's System event is about was sent by the Broadcast
// or the Automation id (ADR 0153, ADR 0180): the `broadcastId` or `automationId` the Event carries.
type sentByLeaf struct {
	sender conditiontree.Sender
	id     int64
}

func (filterGroup) isFilterNode() {}
func (filterLeaf) isFilterNode()  {}
func (sentByLeaf) isFilterNode()  {}

// leaves yields every test of the group, at any depth and under a negation too, in the tree's order,
// each with the path of its entry ("entry 0: entry 2: ") after prefix.
func (g filterGroup) leaves(prefix i18n.Text) iter.Seq2[i18n.Text, filterNode] {
	return func(yield func(i18n.Text, filterNode) bool) {
		for i, n := range g.entries {
			at := i18n.Concat(prefix, i18n.Msg(i18n.ConditionsEntry, map[string]any{i18n.ArgNumber: i}), i18n.Raw(": "))
			if sub, ok := n.(filterGroup); ok {
				for path, l := range sub.leaves(at) {
					if !yield(path, l) {
						return
					}
				}
				continue
			}
			if !yield(at, n) {
				return
			}
		}
	}
}

// decodeFilter reads a stored filter into its typed tree, refusing what it cannot read with the
// path of the entry ("entry 0: entry 2: …"), as decode does for the other places.
func decodeFilter(g conditiontree.Group) (filterGroup, error) {
	return decodeFilterOf(g, eventFilter)
}

// filterPlace is the vocabulary a property filter admits. An element filter may test the
// current element directly by omitting its key.
type filterPlace struct {
	kinds   []conditiontree.Kind
	tests   []conditiontree.TestKind
	element bool
}

var (
	eventFilter   = filterPlace{kinds: conditiontree.EventFilterKinds, tests: conditiontree.EventPropertyTests}
	lineFilter    = filterPlace{kinds: conditiontree.LineFilterKinds, tests: conditiontree.PropertyTests}
	elementFilter = filterPlace{kinds: conditiontree.ElementFilterKinds, tests: conditiontree.PropertyTests, element: true}
)

// decodeFilterOf is decodeFilter of a filter of a place that admits the entry kinds.
func decodeFilterOf(g conditiontree.Group, place filterPlace) (filterGroup, error) {
	if err := checkGroup(g); err != nil {
		return filterGroup{}, err
	}
	d := filterGroup{combinator: g.Combinator, not: g.Not, entries: make([]filterNode, 0, len(g.Entries))}
	for i, raw := range g.Entries {
		n, err := decodeFilterEntry(raw, place)
		if err != nil {
			return filterGroup{}, &labeledError{label: i18n.Msg(i18n.ConditionsEntry, map[string]any{i18n.ArgNumber: i}), err: err}
		}
		d.entries = append(d.entries, n)
	}
	return d, nil
}

// decodeFilterEntry reads an entries[] item of a filter by its `kind`: a nested group, a property
// test, which names no subject, or a sent-by test, the kinds the filter admits.
func decodeFilterEntry(raw json.RawMessage, place filterPlace) (filterNode, error) {
	var e entry
	if err := json.Unmarshal(raw, &e); err != nil {
		return nil, fmt.Errorf("malformed entry: %w", err)
	}
	if !slices.Contains(place.kinds, e.Kind) {
		return nil, fmt.Errorf("unknown entry kind %q", e.Kind)
	}
	if e.Kind == conditiontree.KindGroup {
		var g conditiontree.Group
		if err := json.Unmarshal(raw, &g); err != nil {
			return nil, fmt.Errorf("malformed group: %w", err)
		}
		return decodeFilterOf(g, place)
	}
	if e.Kind == conditiontree.KindSentBy {
		return decodeSentBy(raw)
	}
	if e.Of != nil {
		return nil, errors.New("a filter's property test names no subject")
	}
	key := lo.FromPtr(e.Key)
	if place.element {
		if e.Key != nil {
			if err := validation.MinLength(fieldname.Key, key, conditionbounds.ElementPropertyKeyMinLength); err != nil {
				return nil, err
			}
		}
	} else if err := CheckPropertyKey(key); err != nil {
		return nil, err
	}
	t, err := decodePropertyTest(e.Test, place.tests)
	if err != nil {
		return nil, err
	}
	return filterLeaf{key: key, test: t}, nil
}

// storedSentBy is a stored sent-by test: whether a Broadcast or an Automation sent the message, and
// its id as the contract carries it, a decimal string.
type storedSentBy struct {
	Sender conditiontree.Sender `json:"sender"`
	ID     string               `json:"id"`
}

// decodeSentBy reads a sent-by test, refusing a sender outside the contract and an id that is no
// key.
func decodeSentBy(raw json.RawMessage) (filterNode, error) {
	var t storedSentBy
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, fmt.Errorf("malformed sent-by test: %w", err)
	}
	if !slices.Contains(conditiontree.Senders, t.Sender) {
		return nil, fmt.Errorf("unknown sender %q", t.Sender)
	}
	id, err := strconv.ParseInt(t.ID, 10, 64)
	if err != nil {
		return nil, i18n.Error(i18n.ConditionsSentByNoId, map[string]any{"ID": t.ID})
	}
	return sentByLeaf{sender: t.Sender, id: id}, nil
}

// property is the property of a message's System event that holds the key of the sender.
func (l sentByLeaf) property() string {
	switch l.sender {
	case conditiontree.SenderBroadcast:
		return systemevent.BroadcastIDProperty
	case conditiontree.SenderAutomation:
		return systemevent.AutomationIDProperty
	}
	return ""
}

// checkSenders refuses a sent-by test, at any depth, in the filter of an action that is not a
// message's System event: no other Event carries what sent a message (ADR 0180).
func checkSenders(action string, g filterGroup) error {
	if slices.Contains(systemevent.MessageActions, action) {
		return nil
	}
	for at, n := range g.leaves(i18n.Raw("")) {
		if l, ok := n.(sentByLeaf); ok {
			id := i18n.ConditionsNotSentByBroadcast
			if l.sender == conditiontree.SenderAutomation {
				id = i18n.ConditionsNotSentByAutomation
			}
			return i18n.Error(id, map[string]any{"At": at, "Action": action})
		}
	}
	return nil
}

// checkLineKeys refuses a test of a key a line never keeps: it would save and match no Order.
func checkLineKeys(g filterGroup) error {
	for at, n := range g.leaves(i18n.Raw("")) {
		// decodeFilterOf admits no sent-by test in a line filter.
		if l, ok := n.(filterLeaf); ok {
			if _, known := closedset.Parse(l.key, conditiontree.LineKeys); !known {
				return i18n.Error(i18n.ConditionsNoLineKey, map[string]any{"At": at, i18n.ArgName: l.key})
			}
		}
	}
	return nil
}

// Path is a property filter compiled to one SQL/JSON path (ADR 0180), independent of the object it
// runs on: an Event's properties, an Order's line, the properties of the Event a Rule handles.
type Path struct {
	// Text is the path in filter form, strict $ ? (…). It holds the filter's structure and no key
	// or value of it.
	Text string
	// Vars is the path's variables, a JSON object: the keys and values the filter tests.
	Vars json.RawMessage
	// contains are the filter's contains tests, which the statement decides on the object and
	// hands the path as variables of their own (pathBuilder.contains).
	contains []containsTest
	// tree is the filter the path was compiled from, which JSONSQL renders for an engine that
	// runs no SQL/JSON path.
	tree filterGroup
}

// containsTest binds the answer for one property, or the matching text values from one list.
type containsTest struct {
	name    string
	key     string
	operand string
	list    string
}

// CompileEventFilter reads the filter of the Events of action, an Event matcher's or an event
// test's, refusing a tree it cannot read (an entry other than a group, a property test that names
// no subject or a sent-by test, a test a property does not take, a sent-by test of an action that
// is no message's System event), and compiles it to its path. An empty group holds for every
// object, an empty negated group for none.
func CompileEventFilter(action string, f conditiontree.EventFilter) (Path, error) {
	return compileEventFilter(action, f, nil)
}

// CompileSelectedEventFilter compiles an Event filter under its System action and Channel policy.
// Customer actions keep open property keys.
func CompileSelectedEventFilter(action string, selected []channels.Channel, f conditiontree.EventFilter) (Path, error) {
	var check func(filterGroup) error
	if capability, known := systemevent.ForAction(action); known {
		check = func(g filterGroup) error {
			return checkSystemFilter(g, capability, selected, "")
		}
	}
	return compileEventFilter(action, f, check)
}

func checkSystemFilter(g filterGroup, capability systemevent.Capability, selected []channels.Channel, path string) error {
	for i, node := range g.entries {
		at := path + fieldpath.Index(fieldname.Entries, i)
		switch n := node.(type) {
		case filterGroup:
			if err := checkSystemFilter(n, capability, selected, at+"."); err != nil {
				return err
			}
		case filterLeaf:
			kind := capability.FilterKind(n.key, selected)
			if kind == "" {
				return eventFieldError(validation.Nested(at, fieldname.Key),
					i18n.Msg(i18n.ConditionsPropertyUnavailable, map[string]any{i18n.ArgName: n.key}))
			}
			if !testFitsProperty(n.test, kind) {
				return eventFieldError(validation.Nested(at, fieldname.Test),
					i18n.Msg(i18n.ConditionsPropertyWrongTest, map[string]any{i18n.ArgName: n.key}))
			}
		case sentByLeaf:
			// checkSenders validates this typed reference for the action.
		}
	}
	return nil
}

func testFitsProperty(test propertyTest, kind string) bool {
	kinds := strings.Split(kind, "|")
	if slices.Contains(kinds, "json") {
		return true
	}
	switch test.(type) {
	case textTest, presenceTest:
		return slices.Contains(kinds, "string")
	case numberTest:
		return slices.Contains(kinds, "integer") || slices.Contains(kinds, "number")
	case booleanPropertyTest:
		return slices.Contains(kinds, "boolean")
	case listTest:
		return slices.Contains(kinds, "array")
	}
	return false
}

func compileEventFilter(action string, f conditiontree.EventFilter, check func(filterGroup) error) (Path, error) {
	tree, err := decodeFilter(f.Group)
	if err != nil {
		return Path{}, err
	}
	if err := checkSenders(action, tree); err != nil {
		return Path{}, err
	}
	if check != nil {
		if err := check(tree); err != nil {
			return Path{}, err
		}
	}
	return pathOf(tree)
}

// pathOf is the path of a decoded filter.
func pathOf(tree filterGroup) (Path, error) {
	b := newPathBuilder()
	p, err := b.path(b.group(tree))
	p.tree = tree
	return p, err
}

// CompileLineFilter reads the filter of the lines of an Order, an `order` test's (ADR 0162), refusing a
// tree it cannot read (an entry other than a group or a property test that names no subject), and
// compiles it to its path, which Postgres runs on each line.
func CompileLineFilter(f conditiontree.LineFilter) (Path, error) {
	tree, err := decodeFilterOf(f.Group, lineFilter)
	if err != nil {
		return Path{}, err
	}
	if err := checkLineKeys(tree); err != nil {
		return Path{}, err
	}
	return pathOf(tree)
}

// On is the SQL predicate that the path holds on target, which writes the JSON object the filter
// is about (a column, or Document). A missing object (SQL NULL) is read as the empty one, and one
// that is no object holds no property: every test fails there, so a negation over it holds.
func (p Path) On(target func(b *sql.Builder)) *sql.Predicate {
	// raw sql: ent has no SQL/JSON path predicate. The path and its variables are bound arguments,
	// run in silent mode; a NULL target is the empty object, and the outer COALESCE keeps the
	// predicate decided whatever the path yields.
	return sql.P(func(b *sql.Builder) {
		b.WriteString("COALESCE(jsonb_path_exists(COALESCE(")
		target(b)
		b.WriteString(", '{}'::jsonb), ").Arg(p.Text).WriteString("::jsonpath, ")
		p.vars(b, target)
		b.WriteString(", true), false)")
	})
}

// vars binds the keys and operands and the result of each contains test. A test of a top-level
// property binds a boolean, and a test of an element binds the list's matching text values.
// Both use strpos on lowercase text so the operand is a literal substring.
func (p Path) vars(b *sql.Builder, target func(b *sql.Builder)) {
	if len(p.contains) == 0 {
		b.Arg(string(p.Vars)).WriteString("::jsonb")
		return
	}
	b.WriteString("(").Arg(string(p.Vars)).WriteString("::jsonb || jsonb_build_object(")
	for i, c := range p.contains {
		if i > 0 {
			b.WriteString(", ")
		}
		b.Arg(c.name).WriteString("::text, ")
		if c.list != "" {
			c.elementMatches(b, target)
			continue
		}
		b.WriteString("COALESCE(strpos(lower(")
		target(b)
		b.WriteString(" ->> ").Arg(c.key).WriteString("::text), lower(").Arg(c.operand).WriteString("::text)) > 0, false)")
	}
	b.WriteString("))")
}

// elementMatches binds the exact text values that pass contains on this list. The path compares
// each candidate's own value with those values, keeping all tests on the same element.
func (c containsTest) elementMatches(b *sql.Builder, target func(*sql.Builder)) {
	// raw sql: ent has no JSON array expansion or literal JSONPath substring test.
	b.WriteString("(SELECT COALESCE(jsonb_agg(DISTINCT matched.value), '[]'::jsonb) FROM (SELECT ")
	if c.key == "" {
		b.WriteString("item.element")
	} else {
		b.WriteString("item.element -> ").Arg(c.key).WriteString("::text")
	}
	b.WriteString(" AS value FROM jsonb_array_elements(CASE WHEN jsonb_typeof(")
	target(b)
	b.WriteString(" -> ").Arg(c.list).WriteString("::text) = 'array' THEN ")
	target(b)
	b.WriteString(" -> ").Arg(c.list).WriteString("::text ELSE '[]'::jsonb END) AS item(element)) AS matched")
	b.WriteString(" WHERE jsonb_typeof(matched.value) = 'string'")
	b.WriteString(" AND strpos(lower(matched.value #>> '{}'), lower(").Arg(c.operand).WriteString("::text)) > 0)")
}

// Document is the target of a path that is a JSON object given with the query, bound as one of
// its arguments: the properties of the Event a Rule handles, which may have no row yet.
func Document(doc json.RawMessage) func(b *sql.Builder) {
	return func(b *sql.Builder) {
		b.Arg(string(doc)).WriteString("::jsonb")
	}
}

// pathBuilder binds the keys and values a path tests and the results of its contains tests.
// elementList is the enclosing list key while compiling an element filter.
type pathBuilder struct {
	vars        map[string]any
	tests       []containsTest
	elementList string
}

func newPathBuilder() *pathBuilder { return &pathBuilder{vars: map[string]any{}} }

// bind makes v a variable of the path and returns its name.
func (b *pathBuilder) bind(v any) string {
	name := "v" + strconv.Itoa(len(b.vars))
	b.vars[name] = v
	return "$" + name
}

// contains compares the current value with the result of a contains test supplied by Path.vars.
func (b *pathBuilder) contains(key, operand string) string {
	name := "c" + strconv.Itoa(len(b.tests))
	b.tests = append(b.tests, containsTest{name: name, key: key, operand: operand, list: b.elementList})
	if b.elementList != "" {
		return "@ == $" + name + "[*]"
	}
	return "$" + name + " == true"
}

// always is a predicate every object holds, which an empty group is: the path has no true literal.
const always = "exists(@)"

// group is the predicate of a filter's group, on the object @ the filter is about.
func (b *pathBuilder) group(g filterGroup) string {
	expr := always
	if len(g.entries) > 0 {
		parts := make([]string, 0, len(g.entries))
		for _, n := range g.entries {
			parts = append(parts, "("+b.node(n)+")")
		}
		join := " && "
		if g.combinator == conditiontree.Or {
			join = " || "
		}
		expr = strings.Join(parts, join)
	}
	if g.not {
		return "!(" + expr + ")"
	}
	return expr
}

// node is the predicate of an entry of a filter's group.
func (b *pathBuilder) node(n filterNode) string {
	switch n := n.(type) {
	case filterGroup:
		return b.group(n)
	case filterLeaf:
		if n.key == "" {
			return n.test.path(b, "")
		}
		return b.property(n.key, n.test)
	case sentByLeaf:
		return b.property(n.property(), keyTest{id: n.id})
	}
	return "!" + always
}

// listTest applies one scalar filter to each element of the array at the property key.
type listTest struct{ filter filterGroup }

func (listTest) isTest() {}

func (t listTest) path(b *pathBuilder, key string) string {
	b.elementList = key
	expr := b.group(t.filter)
	b.elementList = ""
	return `@.type() == "array" && exists(@[*] ? (` + expr + "))"
}

// keyTest holds for a JSON number that is the key id: the `broadcastId` or `automationId` a
// message's System event carries. It is bound as an integer, so a key past 2^53 compares exactly.
type keyTest struct{ id int64 }

func (keyTest) isTest() {}

func (t keyTest) path(b *pathBuilder, _ string) string {
	return `@.type() == "number" && @ == ` + b.bind(t.id)
}

// property is the predicate that the object @ holds the property key and that its value passes t.
// The key is matched among the object's keys, so it is a variable too; a key the object lacks
// matches none and the test fails, never unknown. Each test guards the value's type before it
// compares, so a value of another type fails it rather than leave it unknown, which a negation
// would keep. An object @ that is no object (JSON null, a list) holds no property: the guard
// before keyvalue, which fails on it, keeps the test false there rather than unknown.
func (b *pathBuilder) property(key string, t propertyTest) string {
	return `@.type() == "object" && exists(@.keyvalue() ? (@.key == ` + b.bind(key) + ").value ? (" + t.path(b, key) + "))"
}

// path is the path of the filter predicate expr, with the variables bound so far. In strict mode
// a list is not unwrapped, so a list that holds a matching value is no match.
func (b *pathBuilder) path(expr string) (Path, error) {
	vars, err := json.Marshal(b.vars)
	if err != nil {
		return Path{}, fmt.Errorf("encode path variables: %w", err)
	}
	return Path{Text: "strict $ ? (" + expr + ")", Vars: vars, contains: b.tests}, nil
}

// Definitions is what an Event matcher's filter names in the Workspace's catalogue (ADR 0133): the
// Tags and the Custom fields whose names its tests compare the Event's own property with.
type Definitions struct {
	Tags         []string
	CustomFields []string
	Forms        []string
}

// NamedDefinitions is what the filter of a matcher on action names (Definitions): the value of each
// eq and neq test, at any depth, of the property of action that holds a definition's name, the
// `tag` of contact.tagged and contact.untagged and the `customFieldKey` of contact.field_changed. A contains or
// beginsWith test names a pattern, not a definition. A filter that does not read names nothing.
func NamedDefinitions(action string, f conditiontree.EventFilter) Definitions {
	tree, err := decodeFilter(f.Group)
	if err != nil {
		return Definitions{}
	}
	return definitionsOf(action, tree)
}

// definitionsOf is NamedDefinitions of a decoded filter.
func definitionsOf(action string, tree filterGroup) Definitions {
	var d Definitions
	switch action {
	case systemevent.ContactTagged, systemevent.ContactUntagged:
		d.Tags = namesOf(tree, "tag")
	case systemevent.ContactFieldChanged:
		d.CustomFields = namesOf(tree, "customFieldKey")
	case systemevent.OnsiteFormSubmitted:
		d.Forms = namesOf(tree, "formId")
	}
	return d
}

// namesOf is the values the filter's eq and neq tests of the property key compare it with, each
// once, in the order they first appear.
func namesOf(tree filterGroup, key string) []string {
	var names []string
	for _, n := range tree.leaves(i18n.Raw("")) {
		l, ok := n.(filterLeaf)
		if !ok || l.key != key {
			continue
		}
		t, ok := l.test.(textTest)
		if ok && (t.op == conditiontree.TextEq || t.op == conditiontree.TextNeq) && !slices.Contains(names, t.value) {
			names = append(names, t.value)
		}
	}
	return names
}

// NamedSender is a Broadcast or an Automation a sent-by test names (ADR 0153): which sender, its key
// and the path of the test in its tree ("entry 0: filter: entry 1: "), which a refusal of an
// unknown one quotes.
type NamedSender struct {
	Sender conditiontree.Sender
	ID     int64
	Path   i18n.Text
}

// Missing is the refusal's message of a filter naming n when the Workspace does not have it: the
// path of the test and the id as the filter names it.
func (n NamedSender) Missing() i18n.Text {
	id := i18n.ReasonsNoSenderBroadcast
	if n.Sender == conditiontree.SenderAutomation {
		id = i18n.ReasonsNoSenderAutomation
	}
	return i18n.Msg(id, map[string]any{"At": n.Path, "ID": n.ID})
}

// NamedSenders is every Broadcast and Automation the sent-by tests of the Condition's event leaves
// name, at any depth, in the order they appear. It reads the tree of every place. A Condition that does not decode names none: its save
// is refused for that first.
func NamedSenders(g conditiontree.Group) []NamedSender {
	tree, err := decode(g, everyPlace)
	if err != nil {
		return nil
	}
	return namedSendersOf(tree, i18n.Raw(""))
}

// FilterSenders is every Broadcast and Automation the sent-by tests of an Event matcher's filter
// name, as NamedSenders.
func FilterSenders(f conditiontree.EventFilter) []NamedSender {
	tree, err := decodeFilter(f.Group)
	if err != nil {
		return nil
	}
	return filterSendersOf(tree, i18n.Raw(""))
}

func namedSendersOf(g group, path i18n.Text) []NamedSender {
	var named []NamedSender
	for i, n := range g.entries {
		at := i18n.Concat(path, i18n.Msg(i18n.ConditionsEntry, map[string]any{i18n.ArgNumber: i}), i18n.Raw(": "))
		switch n := n.(type) {
		case group:
			named = append(named, namedSendersOf(n, at)...)
		case eventCountLeaf:
			if n.path != nil {
				named = append(named, filterSendersOf(n.path.tree, i18n.Concat(at, i18n.Msg(i18n.ConditionsFilter, nil), i18n.Raw(": ")))...)
			}
		}
	}
	return named
}

func filterSendersOf(g filterGroup, path i18n.Text) []NamedSender {
	var named []NamedSender
	for at, n := range g.leaves(path) {
		if l, ok := n.(sentByLeaf); ok {
			named = append(named, NamedSender{Sender: l.sender, ID: l.id, Path: at})
		}
	}
	return named
}

// Holds is the selector predicate that the path holds on the JSON object in column of the table the
// selector reads: the properties of a stored Event.
func (p Path) Holds(column string) func(*sql.Selector) {
	return func(sel *sql.Selector) {
		sel.Where(p.On(func(b *sql.Builder) { b.Ident(sel.C(column)) }))
	}
}

// CheckRuleTriggerProperties validates the Condition's tests of the triggering Event
// against one selected System action and its Channels, including tests under negation.
func CheckRuleTriggerProperties(g conditiontree.Rule, action string, selected []channels.Channel) error {
	policy, known := systemevent.ForAction(action)
	if !known {
		return nil
	}
	refusal := &validation.FieldsError{Summary: i18n.Msg(i18n.ReasonsTriggerPropertyUnavailable, nil)}
	walkPropertySources(g.Group, "", func(leaf propertyLeaf, at string) {
		kind := policy.FilterKind(leaf.key, selected)
		if kind == "" {
			refusal.Add(validation.Nested(at, fieldname.Key), i18n.ID{},
				i18n.Msg(i18n.ReasonsPropertyUnavailable, map[string]any{"Key": leaf.key, "Action": action}))
		} else if !testFitsProperty(leaf.test, kind) {
			refusal.Add(validation.Nested(at, fieldname.Test), i18n.ID{},
				i18n.Msg(i18n.ReasonsPropertyWrongTest, map[string]any{"Key": leaf.key}))
		}
	})
	if len(refusal.Fields) == 0 {
		return nil
	}
	return refusal
}
