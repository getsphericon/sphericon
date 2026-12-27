// Package condition is the Condition: the typed tree of tests on a Contact (the API
// contract's tree, ADR 0029, ADR 0054, ADR 0181), its validation and its compiler to a Contact
// predicate. A Segment is a named Condition and a Rule holds one; each place's tree admits its own
// leaves. A stored Condition is read once into the typed tree (decode, tree.go): groups with a
// combinator, a negation and their entries, whose leaves test a Contact attribute, the birthday, a
// Tag, Telegram and SMS reachability, an Engagement tracking consent, a Custom field, a count of the
// Contact's Events, in a Rule a property of the triggering Event or, in a Branch, the message a send
// Step sent to the Enrollment, each by a test typed by the value it reads (text, presence, number, moment or the last days). An Event matcher's filter is a tree of property tests
// alone, compiled to one SQL/JSON path (filter.go, ADR 0180), and a Rule's property tests run as the
// same path on the triggering Event's properties: no property test is evaluated in Go. What each
// place, leaf and test admits, and every operator, is the contract's vocabulary generated into
// package conditiontree (the filter's kinds are written there until the contract carries a
// filter); what an operator means is a switch over its values here. Everything else here works on
// that tree.
//
// A leaf is built from ent's generated predicates wherever one exists: the core
// attributes (contact.EmailEQ …) and Tags (contact.HasContactTagsWith). An event count is a
// correlated subquery of the Contact's Events, built with ent's SQL builder and the generated Event
// predicates, that stops reading at its bound. Every correlated subquery names the Workspace of the
// scope as well as the Contact, so the workspace_id-led index serves it in one descent. A count of opens or clicks can be unknown (ADR 0123): NULL for a Contact whose
// Destination on the Channel of the count is not tracked now, so Postgres carries it through AND, OR,
// NOT and WHERE by Kleene's rules and a Segment or a Rule reads it as no match. So can a Branch's
// test of the Enrollment's own message (ADR 0122), a boolean bound to the statement that is NULL
// unless the message went out tracked and is tracked still; every other leaf is meant two-valued. The one dynamic piece is a Custom field's key inside the
// custom_fields JSON column, which no generated predicate covers; it is addressed, after the key is
// checked, by a jsonpath filter of the field's type (ADR 0247), which is false on a missing key, a
// null and a value of another type where a cast would fail the query. A leaf may only name a core attribute, a Tag, an Event action, or a Custom field of the
// Workspace's catalogue (ADR 0006), and a number or moment test only a Custom field of its type.
package condition

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/contacttag"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/tagname"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// textField is the generated predicates of one core text attribute.
type textField struct {
	eq, neq, contains, beginsWith func(string) predicate.Contact
	null, notNull                 predicate.Contact
}

// textFieldOf is the generated predicates of the core text attribute a, or a refusal of an
// attribute outside the contract.
func textFieldOf(a conditiontree.Attribute) (textField, error) {
	switch a {
	case conditiontree.AttributeSubjectID:
		return textField{contact.SubjectIDEQ, contact.SubjectIDNEQ, contact.SubjectIDContainsFold, contact.SubjectIDHasPrefix, contact.SubjectIDIsNil(), contact.SubjectIDNotNil()}, nil
	case conditiontree.AttributeEmail:
		return textField{emailIs(contact.EmailEQ, noContact()), emailIs(contact.EmailNEQ, contact.EmailNotNil()), emailPart(sql.FieldContainsFold), emailPart(sql.FieldHasPrefix), contact.EmailIsNil(), contact.EmailNotNil()}, nil
	case conditiontree.AttributePhone:
		return textField{contact.PhoneEQ, contact.PhoneNEQ, contact.PhoneContainsFold, contact.PhoneHasPrefix, contact.PhoneIsNil(), contact.PhoneNotNil()}, nil
	case conditiontree.AttributeFirstName:
		return textField{contact.FirstNameEQ, contact.FirstNameNEQ, contact.FirstNameContainsFold, contact.FirstNameHasPrefix, contact.FirstNameIsNil(), contact.FirstNameNotNil()}, nil
	case conditiontree.AttributeLastName:
		return textField{contact.LastNameEQ, contact.LastNameNEQ, contact.LastNameContainsFold, contact.LastNameHasPrefix, contact.LastNameIsNil(), contact.LastNameNotNil()}, nil
	case conditiontree.AttributeTimeZone:
		return textField{contact.TimeZoneEQ, contact.TimeZoneNEQ, contact.TimeZoneContainsFold, contact.TimeZoneHasPrefix, contact.TimeZoneIsNil(), contact.TimeZoneNotNil()}, nil
	case conditiontree.AttributeCountry:
		return textField{contact.CountryEQ, contact.CountryNEQ, contact.CountryContainsFold, contact.CountryHasPrefix, contact.CountryIsNil(), contact.CountryNotNil()}, nil
	case conditiontree.AttributeLocale:
		return textField{contact.LocaleEQ, contact.LocaleNEQ, contact.LocaleContainsFold, contact.LocaleHasPrefix, contact.LocaleIsNil(), contact.LocaleNotNil()}, nil
	case conditiontree.AttributeCity:
		return textField{contact.CityEQ, contact.CityNEQ, contact.CityContainsFold, contact.CityHasPrefix, contact.CityIsNil(), contact.CityNotNil()}, nil
	}
	return textField{}, fmt.Errorf("unknown attribute %q", a)
}

// emailIs is the equality test of an address: the address a person typed is put in its Email case
// first, whichever form it is in (ADR 0244). No Contact stores an input that is no address, so it
// is equal to none: unparsable is the test's answer then (no Contact for equals, every Contact with
// an address for not-equals).
func emailIs(test func(emailaddress.Address) predicate.Contact, unparsable predicate.Contact) func(string) predicate.Contact {
	return func(raw string) predicate.Contact {
		address, err := emailaddress.Parse(raw)
		if err != nil {
			return unparsable
		}
		return test(address)
	}
}

// noContact matches no Contact.
func noContact() predicate.Contact {
	return predicate.Contact(func(s *sql.Selector) { s.Where(sql.False()) })
}

// emailPart is a test of a part of the stored address: a search term is raw text and no address by
// itself, so it is compared as a string.
func emailPart(test func(string, string) func(*sql.Selector)) func(string) predicate.Contact {
	return func(term string) predicate.Contact {
		return predicate.Contact(test(contact.FieldEmail, term))
	}
}

// boundError is a leaf's refusal of a bound of the contract (package bounds), whose text is the
// refusal's message: a Segment or a Rule reports the compiler's text as the detail of its own
// refusal, which a person reads.
type boundError struct{ refusal error }

func (e boundError) Error() string { return validation.MessageIn(i18n.English, e.refusal) }
func (e boundError) Unwrap() error { return e.refusal }

// Module compiles Conditions to Contact predicates. now is the Instance clock a relative date (in
// the last N days) counts back from.
type Module struct {
	now func() time.Time
	// source is where the Event and Order tests of a Segment's Condition may be read from sets
	// (WithSetsOf); nil reads none.
	source EventSets
	// tables are the sets WithSetsOf copied for one Condition, in the order its tests are met.
	tables []string
}

// New builds the module over the Instance clock.
func New(now func() time.Time) *Module { return &Module{now: now} }

// NewReadingSets is New for a module that reads the Event and Order tests of a Condition from the sets
// src answers (WithSetsOf), as the Analytics store does (ADR 0347); every other compile is New's.
func NewReadingSets(now func() time.Time, src EventSets) *Module {
	return &Module{now: now, source: src}
}

// sets is the sets a compiler of m reads from, nil when m holds none.
func (m *Module) sets() *setReads {
	if m.tables == nil {
		return nil
	}
	return &setReads{tables: m.tables}
}

// finished is err, or a refusal when the compiler read fewer sets than its module holds: they were
// made for another Condition.
func finished(c *compiler, err error) error {
	if err == nil && c.sets != nil && c.sets.next != len(c.sets.tables) {
		return errors.New("the sets answered do not belong to this Condition")
	}
	return err
}

// Compile turns a Segment's Condition into a Contact predicate, unknown (SQL NULL) for a Contact
// an engagement count is unknown for where the rest of the tree does not decide (ADR 0123). An
// empty group matches everyone (an empty negated group matches no one) — deliberate, so an empty
// Condition is never a silent "nobody". A relative date (in the last N days) counts back from the
// Instance clock's time.
func (m *Module) Compile(ctx context.Context, s *ent.Scoped, g conditiontree.Segment) (predicate.Contact, error) {
	c := &compiler{s: s, now: m.now(), sets: m.sets()}
	p, err := segmentGroup(ctx, c, g)
	return p, invalid(finished(c, err))
}

// segmentGroup compiles the Segment Condition g with read.
func segmentGroup(ctx context.Context, read *compiler, g conditiontree.Segment) (predicate.Contact, error) {
	tree, err := decode(g.Group, segmentPlace)
	if err != nil {
		return nil, err
	}
	return read.group(ctx, tree)
}

// RulePredicate compiles a Rule's Condition for the Workspace of s, with tests of the triggering
// Event's properties allowed. props, the properties of the Event that fired the Rule (whose row
// may not exist yet), are a JSON object bound to the query, and each such test is its SQL/JSON path
// on them (ADR 0180), so Postgres decides it with the rest of the tree. A key the Event lacks, or a
// value of another type, makes the leaf false. Any key is valid, so props may be nil to only
// validate.
func (m *Module) RulePredicate(ctx context.Context, s *ent.Scoped, g conditiontree.Rule, props map[string]any) (predicate.Contact, error) {
	trigger, err := propertiesDocument(props)
	if err != nil {
		return nil, invalid(fmt.Errorf("encode the triggering Event's properties: %w", err))
	}
	p, err := ruleGroup(ctx, &compiler{s: s, now: m.now(), trigger: trigger}, g)
	return p, invalid(err)
}

// LeftOut narrows a Contact query to the Contacts a Segment's Condition leaves out because an
// engagement count is unknown for them (ADR 0123): the Condition is unknown for them (Compile is
// NULL), and it would be known were every engagement count read as it stands. A Contact for whom
// only a test of another kind reads no value (a field it does not have) is not among them. A
// Condition that counts no engagement (CanBeUnknown) leaves nobody out.
func (m *Module) LeftOut(ctx context.Context, s *ent.Scoped, g conditiontree.Segment) (predicate.Contact, error) {
	v, err := m.leftOut(ctx, s, g)
	return v, invalid(err)
}

// leftOut is LeftOut, its refusals not yet marked ErrInvalid.
func (m *Module) leftOut(ctx context.Context, s *ent.Scoped, g conditiontree.Segment) (predicate.Contact, error) {
	tree, err := decode(g.Group, segmentPlace)
	if err != nil {
		return nil, err
	}
	if !tree.canBeUnknown() {
		return noContact(), nil
	}
	now := m.now()
	read := &compiler{s: s, now: now, sets: m.sets()}
	unknown, err := read.group(ctx, tree)
	if err := finished(read, err); err != nil {
		return nil, err
	}
	counted := read.counting()
	asCounted, err := counted.group(ctx, tree)
	if err := finished(counted, err); err != nil {
		return nil, err
	}
	return predicate.Contact(func(s *sql.Selector) {
		s.Where(sql.And(isNull(s, unknown), sql.Not(isNull(s, asCounted))))
	}), nil
}

// isNull is the predicate p is unknown (SQL NULL) for the row of s.
func isNull(s *sql.Selector, p predicate.Contact) *sql.Predicate {
	held := predicateOf(s, p)
	// raw sql: ent tests a column for NULL (sql.IsNull), not the value of a predicate.
	return sql.P(func(b *sql.Builder) {
		b.Join(held).WriteString(" IS NULL")
	})
}

// compiler holds what one compilation needs: the Workspace's Custom field keys are
// loaded the first time a leaf names one.
type compiler struct {
	s   *ent.Scoped
	now time.Time
	// cat is what the compilers of one call read of the Workspace, shared by them (counting).
	cat *catalog
	// counted reads every engagement count as it stands, two-valued, as if every Destination
	// were tracked: what LeftOut compares the Condition with.
	counted bool
	// sets is what the compiler does with the port (EventSets); nil reads every test from Postgres.
	sets *setReads
	// trigger is the properties of the Event a Rule's tests of the triggering Event read, a JSON
	// object; nil in a Segment, whose tree holds no such test.
	trigger json.RawMessage
	// awaited is the properties of the Events the Enrollment's Wait for event Steps arrived on, by
	// each Step's name (ADR 0136), which a Branch's and a Wait for event's tests of the awaited
	// Event read; a name absent from it has no copy, and its tests fail.
	awaited map[string]map[string]any
	// http is the bodies the Enrollment's HTTP steps kept of their responses, by each Step's name
	// (ADR 0161), which a Branch's tests of an HTTP step's response read; a name absent from it has
	// no body kept, and its tests fail.
	http map[string]map[string]any
	// messages is what a Branch's tests of the Enrollment's own messages read, by the send Step
	// that sent each (ADR 0122); nil where none is read, as in a check, which reads them unknown.
	messages        map[automationstep.ID]SentMessage
	projectedFields json.RawMessage
	projectedTags   map[string]bool
}

// catalog is what compiling reads of the Workspace, each the first time a leaf needs it: the types
// of its Custom fields by key, its row (its time zone, its Engagement tracking default), and whether
// it has a Tag stored under a name.
type catalog struct {
	keys map[string]customfieldtype.Type
	ws   *ent.Workspace
	tags map[string]bool
}

// storedTag reports whether the Workspace has a Tag stored under exactly name (tags.Module.Stored),
// read once per name.
func (c *compiler) storedTag(ctx context.Context, name string) (bool, error) {
	cat := c.catalog()
	if exists, read := cat.tags[name]; read {
		return exists, nil
	}
	exists, err := tags.New().Stored(ctx, c.s, name)
	if err != nil {
		return false, fmt.Errorf("%w: %w", errStorage, err)
	}
	if cat.tags == nil {
		cat.tags = map[string]bool{}
	}
	cat.tags[name] = exists
	return exists, nil
}

// catalog is c's catalog, made on first use.
func (c *compiler) catalog() *catalog {
	if c.cat == nil {
		c.cat = &catalog{}
	}
	return c.cat
}

// counting is c reading every engagement count as it stands (compiler.counted), sharing what c
// read of the Workspace.
func (c *compiler) counting() *compiler {
	cc := *c
	cc.cat, cc.counted, cc.sets = c.catalog(), true, c.sets.rewound()
	return &cc
}

func (c *compiler) group(ctx context.Context, g group) (predicate.Contact, error) {
	preds := make([]predicate.Contact, 0, len(g.entries))
	for i, n := range g.entries {
		p, err := n.compile(ctx, c)
		if err != nil {
			return nil, under(err, fieldpath.Index(fieldname.Entries, i), i18n.Msg(i18n.ConditionsEntry, map[string]any{i18n.ArgNumber: i}))
		}
		preds = append(preds, p)
	}

	if len(preds) == 0 {
		if g.not {
			return noContact(), nil
		}
		return contact.And(), nil
	}

	p := contact.And(preds...)
	if g.combinator == conditiontree.Or {
		p = contact.Or(preds...)
	}
	if g.not {
		p = contact.Not(p)
	}
	return p, nil
}

// compile tests a text attribute of the Contact by a text or presence test, the ones decode
// reads for it.
func (l attributeLeaf) compile(_ context.Context, _ *compiler) (predicate.Contact, error) {
	switch t := l.test.(type) {
	case textTest:
		return t.meaning.contact(l.field, t.value), nil
	case presenceTest:
		return t.contact(l.field), nil
	default:
		return nil, fmt.Errorf("unsupported test %T for attribute %q", l.test, l.name)
	}
}

// compile places the Contact's date of birth: before or after a day, a date compared with a date in
// no time zone, or within the last days up to now, the tests decode reads for it.
func (l birthdayLeaf) compile(_ context.Context, c *compiler) (predicate.Contact, error) {
	switch t := l.test.(type) {
	case momentTest:
		return t.side.birthday(t.bound.Midnight()), nil
	case withinLastTest:
		since := c.since(t.days)
		return contact.And(contact.BirthdayGTE(since.UTC()), contact.BirthdayLTE(c.now.UTC())), nil
	default:
		return nil, fmt.Errorf("unsupported test %T for the birthday", l.test)
	}
}

// since is the start of a window of the last days up to now. A window reaching back past the first
// year starts there: no moment is older, and a cutoff before it would overflow a stored timestamp.
func (c *compiler) since(days int) time.Time {
	return windowStart(c.now, days)
}

// windowStart is the inclusive lower bound of a window of the last days up to at, counted on the
// calendar of at's time zone.
func windowStart(at time.Time, days int) time.Time {
	since := at.AddDate(0, 0, -days)
	if since.Year() < 1 {
		since = time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC)
	}
	return since
}

// compile is a test of one property of an Event: its SQL/JSON path, the one a filter compiles to
// (ADR 0180), on the properties of the Event its source names bound to the query: the triggering
// Event's, the copy of the Event the Wait for event arrived on (ADR 0136), or the body the HTTP step
// kept of its response (ADR 0161), an empty object when the Enrollment keeps none, so the test fails.
func (l propertyLeaf) compile(_ context.Context, c *compiler) (predicate.Contact, error) {
	b := newPathBuilder()
	path, err := b.path(b.property(l.key, l.test))
	if err != nil {
		return nil, err
	}
	doc := c.trigger
	switch l.of {
	case conditiontree.SourceAwaited:
		if doc, err = propertiesDocument(c.awaited[l.name]); err != nil {
			return nil, fmt.Errorf("encode the properties of the awaited event %q: %w", l.name, err)
		}
	case conditiontree.SourceHttp:
		if doc, err = propertiesDocument(c.http[l.name]); err != nil {
			return nil, fmt.Errorf("encode the response of the http step %q: %w", l.name, err)
		}
	case conditiontree.SourceTrigger:
	}
	on := Document(doc)
	return predicate.Contact(func(s *sql.Selector) { s.Where(path.On(on)) }), nil
}

// propertiesDocument is an Event's properties as the JSON object a property test reads, the empty
// object for none: never NULL, which no jsonb parameter may be.
func propertiesDocument(props map[string]any) (json.RawMessage, error) {
	if props == nil {
		props = map[string]any{}
	}
	return json.Marshal(props)
}

// location is the Workspace time zone, in which a datetime Custom field's value without an offset
// (ADR 0087) and a moment test's day (ADR 0206) are read; it is loaded the first time a test needs it.
func (c *compiler) location(ctx context.Context) (*time.Location, error) {
	ws, err := c.workspace(ctx)
	if err != nil {
		return nil, err
	}
	loc, err := timezone.Location(ws.Timezone)
	if err != nil {
		return nil, fmt.Errorf("workspace time zone: %w", err)
	}
	return loc, nil
}

// workspace is the Workspace row, loaded the first time a leaf needs one of its settings.
func (c *compiler) workspace(ctx context.Context) (*ent.Workspace, error) {
	cat := c.catalog()
	if cat.ws != nil {
		return cat.ws, nil
	}
	ws, err := c.s.Workspace(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: load workspace: %w", errStorage, err)
	}
	cat.ws = ws
	return ws, nil
}

// target writes the JSON value a jsonpath filter reads, from the custom_fields column and key.
type target func(b *sql.Builder, document func(*sql.Builder), key string)

// asIs is the value of key as it is.
func asIs(b *sql.Builder, document func(*sql.Builder), key string) {
	document(b)
	b.WriteString(" -> ").Arg(key).WriteString("::text")
}

// asMoment is the value of key as text with a trailing Z written +00:00. jsonpath's datetime()
// reads an offset as ±hh[:mm] on the older Postgres majors this runs on (14 among them), so a Z,
// as JavaScript and RFC 3339 write UTC, would make a moment no moment. A value of another type
// becomes its text, which is no date-time; a missing key stays NULL. Only an upper-case Z is
// UTC, as customfieldtype.IsDatetime reads it.
func asMoment(b *sql.Builder, document func(*sql.Builder), key string) {
	b.WriteString("to_jsonb(regexp_replace(")
	document(b)
	b.WriteString(" ->> ").Arg(key).
		WriteString("::text, 'Z$', '+00:00'))")
}

// isoMoment is the jsonpath test that @ (read by asMoment) has one of the ISO forms a datetime
// Custom field reads (customfieldtype.IsDatetime): a date-time with an offset, one without and a bare
// date, whose fraction of a second has 1 to 9 digits. jsonpath's datetime() alone also reads forms
// that are no ISO date, such as a space between the date and the time.
const isoMoment = `@ like_regex "^[0-9]{4}-[0-9]{2}-[0-9]{2}(T[0-9]{2}:[0-9]{2}:[0-9]{2}(\\.[0-9]{1,9})?([+-][0-9]{2}:[0-9]{2})?)?$"`

// readAsMoment is filter on a value the field's type reads: every datetime test of a Custom field
// holds only for what contacts.TypeReads reads, so a value is read by all of them or by none.
func readAsMoment(filter string) string {
	return "(" + isoMoment + ") && (" + filter + ")"
}

// jsonPath is the jsonpath filter holding for the value of key in the custom_fields column, read by
// at, with vars bound to its $names. In strict mode a list is not unwrapped, and a value of another
// type, a string that is no date or a missing key makes it false.
func (c *compiler) jsonPath(key string, at target, filter string, vars map[string]any) (predicate.Contact, error) {
	operands, err := json.Marshal(vars)
	if err != nil {
		return nil, fmt.Errorf("encode operands: %w", err)
	}
	// ent's JSON comparisons (sqljson.ValueGT …) cast the value, which fails the whole query on one
	// Contact's value of another type; a path in silent mode is false there instead (Path.On). A
	// missing key or column reads as the empty object, on which the filter is false, not NULL, so a
	// negated group holds for it as for a Rule's property test.
	path := Path{Text: "strict $ ? (" + filter + ")", Vars: operands}
	return predicate.Contact(func(s *sql.Selector) {
		column := s.C(contact.FieldCustomFields)
		doc := func(b *sql.Builder) { b.WriteString(column) }
		if c.projectedFields != nil {
			doc = func(b *sql.Builder) { b.Arg(string(c.projectedFields)).WriteString("::jsonb") }
		}
		s.Where(path.On(func(b *sql.Builder) { at(b, doc, key) }))
	}), nil
}

// eventCount is what one operator of a count leaf means: the least times it takes, and whether it
// bounds the count from above (at most) or from below (at least).
type eventCount struct {
	least  int
	atMost bool
}

// operator is the contract's operator c was read from.
func (c eventCount) operator() conditiontree.EventCountOperator {
	if c.atMost {
		return conditiontree.AtMost
	}
	return conditiontree.AtLeast
}

// eventCountOf is what op means, or a refusal of an operator outside the contract.
func eventCountOf(raw string) (eventCount, error) {
	op, ok := closedset.Parse(raw, conditiontree.EventCountOperators)
	if !ok {
		return eventCount{}, fmt.Errorf("unsupported operator %q for event leaf", raw)
	}
	switch op {
	case conditiontree.AtLeast:
		return eventCount{least: 1}, nil
	case conditiontree.AtMost:
		return eventCount{least: 0, atMost: true}, nil
	}
	return eventCount{}, fmt.Errorf("unsupported operator %q for event leaf", op)
}

// holds is the test that rows, a correlated subquery of the Contact's matching rows, holds at least
// (or at most) bound of them. It stops reading at the bound: at least N reads at most N rows, and at
// most N is the negation of at least N+1.
func (c eventCount) holds(rows *sql.Selector, bound int) *sql.Predicate {
	if c.atMost {
		return sql.Not(atLeast(rows, bound+1))
	}
	return atLeast(rows, bound)
}

// sum is the test of a sum the correlated subquery selected selects (an Order's net revenue) against
// bound. A sum cannot stop early, so it reads every row. Without a GROUP BY the sum is one row even
// over no rows, so HAVING decides alone.
func (c eventCount) sum(selected *sql.Selector, aggregate string, bound any) *sql.Predicate {
	if c.atMost {
		return sql.NotExists(selected.Having(sql.GT(aggregate, bound)))
	}
	return sql.Exists(selected.Having(sql.GTE(aggregate, bound)))
}

// atLeast is the test that rows holds n rows or more, reading at most n of them: EXISTS for one, and
// a count of the first n for more.
func atLeast(rows *sql.Selector, n int) *sql.Predicate {
	switch {
	case n <= 0:
		// An order count may ask for at least 0, which every Contact holds.
		return sql.Not(sql.False())
	case n == 1:
		return sql.Exists(rows)
	}
	rows.Limit(n)
	// raw sql: ent compares a column with a value, not a scalar subquery; and an alias given to rows
	// (Selector.As) would rename its own table in the predicates it renders late (a filter's path).
	return sql.P(func(b *sql.Builder) {
		b.WriteString("(SELECT COUNT(*) FROM (").Join(rows).WriteString(") AS bounded) >= ").Arg(n)
	})
}

// compile is the subject performed `action` at least (or at most) times times, over all time or
// within the last withinDays days, counting only the Events that pass the leaf's filter. Events attach to a Contact by the stable contact_id, so
// anonymous events stitched onto it at Identify are counted here (ADR 0002), and the count is
// correlated on it, so an anonymous Event (a NULL contact_id) is in no Contact's count. A count of
// opens or clicks is unknown, in either direction, for a Contact whose Destination on the Channel
// of the count is not tracked now (ADR 0123): its Engagement tracking consent, else the
// Workspace's default; a Contact with no Destination there keeps the count.
func (l eventCountLeaf) compile(ctx context.Context, c *compiler) (predicate.Contact, error) {
	named := filterNames(l)
	for _, name := range named.Tags {
		exists, err := c.storedTag(ctx, name)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, eventFieldError(fieldname.Filter, i18n.Msg(i18n.ConditionsUnknownTag, map[string]any{i18n.ArgName: name}))
		}
	}
	for _, key := range named.CustomFields {
		if _, err := c.customFieldType(ctx, key); err != nil {
			if errors.Is(err, errStorage) {
				return nil, err
			}
			return nil, eventFieldError(fieldname.Filter, validation.TextOf(err))
		}
	}
	test := EventSetTest{
		Action: l.action, Channels: l.channels, InstanceActivity: l.instanceActivity,
		Operator: l.count.operator(), Times: l.times, Filter: l.filter, path: l.path,
	}
	if l.withinDays != nil {
		zone, err := c.location(ctx)
		if err != nil {
			return nil, err
		}
		test.Since = new(windowStart(c.now.In(zone), *l.withinDays))
	}
	engagement := events.IsEngagement(l.action)
	counted, fromSet, err := c.answered(SetTest{Event: &test})
	if err != nil {
		return nil, err
	}
	if !fromSet {
		if counted, err = c.eventHolds(test); err != nil {
			return nil, err
		}
	}
	if !engagement || c.counted {
		return predicate.Contact(func(s *sql.Selector) { s.Where(counted(s)) }), nil
	}
	workspace, err := c.workspace(ctx)
	if err != nil {
		return nil, err
	}
	dflt := workspace.EngagementTrackingDefault
	return predicate.Contact(func(s *sql.Selector) {
		unknowns := make([]*sql.Predicate, 0, len(l.channels))
		for _, channel := range l.channels {
			unknowns = append(unknowns, engagementtracking.UntrackedOf(s, channel, dflt))
		}
		unknown, holds := sql.Or(unknowns...), counted(s)
		// raw sql: ent has no CASE. The NULL stays inside the leaf, around the count's EXISTS (which
		// is never NULL), so the tree above carries it by Kleene's rules.
		s.Where(sql.P(func(b *sql.Builder) {
			b.WriteString("CASE WHEN ").Join(unknown).WriteString(" THEN NULL ELSE ").Join(holds).WriteString(" END")
		}))
	}), nil
}

// eventHolds is the test of t over the Contact s reads, two-valued: the correlated subquery of the
// Contact's Events, which stops reading at its bound.
func (c *compiler) eventHolds(t EventSetTest) (func(*sql.Selector) *sql.Predicate, error) {
	preds := []predicate.Event{event.Action(t.Action)}
	if t.InstanceActivity {
		// The Instance's natural ids are always in its own namespace.
		preds = append(preds, event.SourceIDHasPrefix(events.InstanceSourceIDPrefix(c.s.WorkspaceID())))
	}
	capability, _ := systemevent.ForAction(t.Action)
	if len(capability.ChannelUses) > 1 {
		preds = append(preds, events.OnChannel(t.Channels...))
	}
	if events.IsEngagement(t.Action) {
		// A machine open or click is in the log and in no count (ADR 0053).
		preds = append(preds, events.HumanOnly())
	}
	if t.Since != nil {
		preds = append(preds, event.OccurredAtGTE(*t.Since))
	}
	path, err := eventPath(t)
	if err != nil {
		return nil, err
	}
	if path != nil {
		// Only the Events whose properties pass the filter are counted (ADR 0153): its path runs
		// inside the count of the Contact's Events of the action, which the existing index serves.
		preds = append(preds, predicate.Event(path.Holds(event.FieldProperties)))
	}

	ws := c.s.WorkspaceID()
	count := eventCount{atMost: t.Operator == conditiontree.AtMost}
	return func(s *sql.Selector) *sql.Predicate {
		tbl := sql.Table(event.Table)
		matching := sql.Dialect(s.Dialect()).Select(tbl.C(event.FieldID)).From(tbl)
		// The Workspace leads the index, so the subquery reads it in one descent, not one a Workspace.
		matching.Where(sql.And(
			sql.EQ(matching.C(event.FieldWorkspaceID), ws),
			sql.ColumnsEQ(matching.C(event.FieldContactID), s.C(contact.FieldID)),
		))
		for _, p := range preds {
			p(matching)
		}
		return count.holds(matching, t.Times)
	}, nil
}

// eventPath is the filter of t compiled: the path its leaf compiled, or, for a test a source was
// asked, the one its Filter makes. nil when t has no filter.
func eventPath(t EventSetTest) (*Path, error) {
	if t.path != nil || t.Filter == nil {
		return t.path, nil
	}
	path, err := CompileSelectedEventFilter(t.Action, t.Channels, *t.Filter)
	if err != nil {
		return nil, &labeledError{label: i18n.Msg(i18n.ConditionsFilter, nil), err: err}
	}
	return &path, nil
}

// SentMessage is what a Branch reads of the message a send Step sent to the Enrollment (ADR 0122):
// whether it is tracked (it went out tracked and its tracking was not withdrawn since, ADR 0120),
// and whether its first human open and click are stamped. A Step that sent the Enrollment no message
// (it was skipped, or the Enrollment never passed it) has none.
type SentMessage struct {
	Tracked, Opened, Clicked bool
}

// Stamped reports whether the engagement e is stamped on the message.
func (m SentMessage) Stamped(e conditiontree.Engagement) bool {
	switch e {
	case conditiontree.MessageOpened:
		return m.Opened
	case conditiontree.MessageClicked:
		return m.Clicked
	}
	return false
}

// compile is the test of the Enrollment's own message as a boolean bound to the statement: its
// stamp while the message is tracked, and NULL otherwise, so Postgres carries the unknown through the
// tree by Kleene's rules (ADR 0180). Read as counted, it is the stamp as it stands, as an engagement
// count is: known, whatever the tracking.
func (l stepMessageLeaf) compile(_ context.Context, c *compiler) (predicate.Contact, error) {
	msg := c.messages[l.step]
	var value any
	if msg.Tracked || c.counted {
		value = msg.Stamped(l.engagement)
	}
	return predicate.Contact(func(s *sql.Selector) {
		// raw sql: ent has no predicate of a bound value; the cast types a NULL as a boolean.
		s.Where(sql.P(func(b *sql.Builder) {
			b.WriteString("CAST(").Arg(value).WriteString(" AS boolean)")
		}))
	}), nil
}

// compile is the subject has (or lacks) the Tag. Evaluated live — membership is never
// materialized.
func (l tagLeaf) compile(_ context.Context, c *compiler) (predicate.Contact, error) {
	key := tagname.Key(l.name)
	if applies, hasProjection := c.projectedTags[key]; hasProjection {
		return func(s *sql.Selector) {
			// raw sql: ent has no constant predicate; a previewed Tag makes this test constant.
			s.Where(sql.ExprP("?", applies == l.test.set))
		}, nil
	}
	// Both tables are read by their Workspace, which leads their indexes.
	ws := c.s.WorkspaceID()
	has := contact.HasContactTagsWith(contacttag.WorkspaceID(ws), contacttag.HasTagWith(tag.WorkspaceID(ws), tag.NameKey(key)))
	return present(has, l.test), nil
}

// present is p, what a Contact has (a Tag), when the presence test
// asks for it, its negation when it asks for its absence.
func present(p predicate.Contact, t presenceTest) predicate.Contact {
	if t.set {
		return p
	}
	return contact.Not(p)
}

// compile is a test of one Custom field. The key must be in the Workspace's catalogue (ADR 0006)
// and the test must fit its type (fits). Every test compiles to a jsonpath filter on the stored
// value, read as the field's type (ADR 0247): the filter is false for a missing key, a JSON null
// and a value of another type, so a negated group is the exact complement of its test.
func (l customFieldLeaf) compile(ctx context.Context, c *compiler) (predicate.Contact, error) {
	t, err := c.customFieldType(ctx, l.key)
	if err != nil {
		return nil, err
	}
	if err := l.fits(t); err != nil {
		return nil, err
	}
	switch test := l.test.(type) {
	case numberTest:
		return c.jsonPath(l.key, asIs, `@.type() == "number" && `+test.meaning.filter(), map[string]any{"v": test.value})
	case momentTest:
		return c.customMoment(ctx, l.key, test)
	case withinLastTest:
		return c.customWindow(ctx, l.key, test)
	case presenceTest:
		return c.customSet(l.key, t)
	case textTest:
		return c.customText(l.key, t, test)
	}
	return nil, fmt.Errorf("unsupported test %T for custom field %q", l.test, l.key)
}

// customSet is the is-set test of a Custom field: it holds for a value the field's type reads
// (contacts.TypeReads), not for a missing key, a null or a value of another type.
func (c *compiler) customSet(key string, t customfieldtype.Type) (predicate.Contact, error) {
	kind, ok := contacts.ReadJSONType(t)
	if !ok {
		return nil, fmt.Errorf("custom field %q: no type %q", key, t)
	}
	switch t {
	case customfieldtype.Number, customfieldtype.Bool, customfieldtype.String:
		return c.jsonPath(key, asIs, `@.type() == "`+kind+`"`, map[string]any{})
	case customfieldtype.Datetime:
		return c.jsonPath(key, asMoment, readAsMoment("1 == 1"), map[string]any{})
	}
	return nil, fmt.Errorf("custom field %q: no type %q", key, t)
}

// customText is a text test of a Custom field of type t: eq and neq compare the value as the
// field's type reads it, the operand parsed as that type, and contains is membership of a JSON
// list (or equality with a string) of a string field.
func (c *compiler) customText(key string, t customfieldtype.Type, test textTest) (predicate.Contact, error) {
	switch test.op {
	case conditiontree.TextContains:
		return c.jsonPath(key, asIs,
			`(@.type() == "string" && @ == $v) || (@.type() == "array" && exists(@[*] ? (@ == $v)))`,
			map[string]any{"v": test.value})
	case conditiontree.TextEq:
		return c.customCompare(key, t, test, "==")
	case conditiontree.TextNeq:
		return c.customCompare(key, t, test, "!=")
	case conditiontree.TextBeginsWith:
	}
	return nil, i18n.Error(i18n.ConditionsFieldTakesNoTextTest, map[string]any{i18n.ArgName: key, "Type": t, "Operator": test.op})
}

// customCompare is eq or neq (compare) of a Custom field of type t, against the operand read as t.
func (c *compiler) customCompare(key string, t customfieldtype.Type, test textTest, compare string) (predicate.Contact, error) {
	operand, err := customOperand(key, t, test)
	if err != nil {
		return nil, err
	}
	kind, _ := contacts.ReadJSONType(t)
	return c.jsonPath(key, asIs, `@.type() == "`+kind+`" && @ `+compare+" $v", map[string]any{"v": operand})
}

// customOperand reads the operand of an eq or neq test as the type of the Custom field key: a
// number as a finite number, a boolean as true or false, a string as it is. An operand the type
// does not read is refused, naming the field, the test's operator and the operand, which tell two
// leaves on one key apart.
func customOperand(key string, t customfieldtype.Type, test textTest) (any, error) {
	raw := test.value
	switch t {
	case customfieldtype.Number:
		n, err := strconv.ParseFloat(raw, 64)
		if err == nil && !math.IsNaN(n) && !math.IsInf(n, 0) {
			return n, nil
		}
	case customfieldtype.Bool:
		if b, err := strconv.ParseBool(raw); err == nil && (raw == "true" || raw == "false") {
			return b, nil
		}
	case customfieldtype.String:
		return raw, nil
	case customfieldtype.Datetime:
	}
	return nil, i18n.Error(i18n.ConditionsFieldReadsNoOperand, map[string]any{i18n.ArgName: key, "Type": t, "Value": raw, "Operator": test.op})
}

// fits refuses the leaf's test on a Custom field of type t unless t takes the test and its operator
// (the one table, customFieldTests, which the API lists as each Custom field's conditionTests).
func (l customFieldLeaf) fits(t customfieldtype.Type) error {
	tests := customFieldTests[t]
	var kind conditiontree.TestKind
	var op string
	var takes bool
	switch test := l.test.(type) {
	case textTest:
		kind, op, takes = conditiontree.TestText, string(test.op), slices.Contains(tests.Text, test.op)
	case numberTest:
		kind, op, takes = conditiontree.TestNumber, string(test.op), slices.Contains(tests.Number, test.op)
	case momentTest:
		kind, op, takes = conditiontree.TestMoment, string(test.op), slices.Contains(tests.Moment, test.op)
	case withinLastTest:
		if !tests.WithinLast {
			return i18n.Error(i18n.ConditionsFieldTakesNoTest, map[string]any{i18n.ArgName: l.key, "Type": t, "Test": conditiontree.TestWithinLast})
		}
		return nil
	case presenceTest:
		kind, op, takes = conditiontree.TestPresence, string(test.operator()), slices.Contains(tests.Presence, test.operator())
	default:
		return fmt.Errorf("unsupported test %T for custom field %q", l.test, l.key)
	}
	if !takes {
		return i18n.Error(i18n.ConditionsFieldTakesNoTestOperator, map[string]any{i18n.ArgName: l.key, "Type": t, "Test": kind, "Operator": op})
	}
	return nil
}

// startOf is the moment the date begins in the Workspace time zone: where a daylight-saving change
// skips its midnight, the first moment after the gap.
func (c *compiler) startOf(ctx context.Context, d localcalendar.Date) (time.Time, error) {
	loc, err := c.location(ctx)
	if err != nil {
		return time.Time{}, err
	}
	return d.At(0, loc), nil
}

// customMoment places a datetime Custom field's moment: which side of a day it is on. A value with an
// offset is compared with the moment the bound's date begins, and one without, read on the
// Workspace's clock, with that date's 00:00, which a bare date of it equals.
func (c *compiler) customMoment(ctx context.Context, key string, t momentTest) (predicate.Contact, error) {
	at, err := c.startOf(ctx, t.bound)
	if err != nil {
		return nil, err
	}
	return c.jsonPath(key, asMoment, readAsMoment(t.side.filter), map[string]any{
		"at": at.UTC().Format(momentLayout), "atLocal": t.bound.Midnight().Format(localLayout),
	})
}

// customWindow places a datetime Custom field's moment within the last days up to now, so a moment
// still to come is not within.
func (c *compiler) customWindow(ctx context.Context, key string, t withinLastTest) (predicate.Contact, error) {
	loc, err := c.location(ctx)
	if err != nil {
		return nil, err
	}
	since := c.since(t.days)
	return c.jsonPath(key, asMoment, readAsMoment(window), map[string]any{
		"since": since.UTC().Format(momentLayout), "now": c.now.UTC().Format(momentLayout),
		"sinceLocal": since.In(loc).Format(localLayout), "nowLocal": c.now.In(loc).Format(localLayout),
	})
}

// ErrInvalid marks a Condition that does not compile (one that does not decode, or names what the
// Workspace has not, by a test its type does not take): its caller refuses it or fails what reads
// it, and a retry changes nothing. Any other error of the module is a failure to read, which a retry
// may fix. Its message is the refusal's, safe to show to the Condition's author.
var ErrInvalid = errors.New("condition: invalid")

// errStorage marks, inside the module, a failure to read what compiling needs, which invalid leaves
// unmarked.
var errStorage = errors.New("condition: storage")

// invalid marks err with ErrInvalid, its message kept, unless it is a failure to read (errStorage).
func invalid(err error) error {
	if err == nil || errors.Is(err, errStorage) {
		return err
	}
	return invalidError{err: err}
}

// invalidError is an error of a Condition that does not compile: it is ErrInvalid and reads as the
// error it wraps.
type invalidError struct{ err error }

func (e invalidError) Error() string      { return e.err.Error() }
func (e invalidError) Unwrap() error      { return e.err }
func (invalidError) Is(target error) bool { return target == ErrInvalid }

// customFieldType checks key against the Workspace's Custom field catalogue and returns its type.
func (c *compiler) customFieldType(ctx context.Context, key string) (customfieldtype.Type, error) {
	cat := c.catalog()
	if cat.keys == nil {
		var fields []struct {
			Key  string               `sql:"key"`
			Type customfieldtype.Type `sql:"type"`
		}
		err := c.s.CustomField().Query().Select(customfield.FieldKey, customfield.FieldType).Scan(ctx, &fields)
		if err != nil {
			return "", fmt.Errorf("%w: load custom fields: %w", errStorage, err)
		}
		cat.keys = make(map[string]customfieldtype.Type, len(fields))
		for _, f := range fields {
			cat.keys[f.Key] = f.Type
		}
	}
	t, ok := cat.keys[key]
	if !ok {
		return "", i18n.Error(i18n.ConditionsUnknownCustomField, map[string]any{i18n.ArgName: key})
	}
	return t, nil
}

// FromDTO is a Condition of one place given as an API DTO: the API's typed tree is the stored shape
// (ADR 0169).
func FromDTO[P conditiontree.Place](group json.Marshaler) (P, error) {
	var g P
	b, err := group.MarshalJSON()
	if err == nil {
		err = json.Unmarshal(b, &g)
	}
	if err != nil {
		return g, fmt.Errorf("encode condition: %w", err)
	}
	return g, nil
}

// FromOptionalDTO is FromDTO for a condition the request may leave out: nil when it is absent.
func FromOptionalDTO[P conditiontree.Place, G any, M interface {
	*G
	json.Marshaler
}](opt interface{ Get() (G, bool) }) (*P, error) {
	group, ok := opt.Get()
	if !ok {
		return nil, nil
	}
	g, err := FromDTO[P](M(&group))
	if err != nil {
		return nil, err
	}
	return &g, nil
}

// FitsCustomFieldType reports whether every leaf of the group, at any depth, that tests the Custom
// field key would still compile were the field of type t (customFieldLeaf.fits). A malformed entry
// tests nothing.
func FitsCustomFieldType(g conditiontree.Group, key string, t customfieldtype.Type) bool {
	for n := range decodeSkipping(g).leaves() {
		if l, ok := n.(customFieldLeaf); ok && l.key == key && l.fits(t) != nil {
			return false
		}
	}
	return true
}

// NamesTag reports whether any leaf of the group, at any depth, tests the Tag called name, or
// names it in the filter of an event test (NamedDefinitions, ADR 0153). A malformed entry names
// nothing.
func NamesTag(g conditiontree.Group, name string) bool {
	for n := range decodeSkipping(g).leaves() {
		if l, ok := n.(tagLeaf); ok && tagname.Same(l.name, name) {
			return true
		}
		named := filterNames(n).Tags
		if slices.ContainsFunc(named, func(n string) bool { return tagname.Same(n, name) }) {
			return true
		}
	}
	return false
}

// HoldsCustomField reports whether the group holds the Custom field key against a retype to type
// t: a leaf tests it with a test a field of type t does not take (FitsCustomFieldType), or an event
// test's filter names it (NamesCustomField), which any retype would leave naming a field that is
// not there.
func HoldsCustomField(g conditiontree.Group, key string, t customfieldtype.Type) bool {
	return !FitsCustomFieldType(g, key, t) || NamesCustomField(g, key)
}

// NamesCustomField reports whether the filter of an event test of the group, at any depth, names
// the Custom field key (NamedDefinitions, ADR 0153): the `customFieldKey` of contact.field_changed. Such a
// Condition holds the field against any retype, the change that removes the field it names. A
// malformed entry names nothing.
func NamesCustomField(g conditiontree.Group, key string) bool {
	for n := range decodeSkipping(g).leaves() {
		if slices.Contains(filterNames(n).CustomFields, key) {
			return true
		}
	}
	return false
}

// filterNames is what the filter of an event test names in the Workspace's catalogue, nothing for
// another leaf or a test without a filter.
func filterNames(n node) Definitions {
	l, ok := n.(eventCountLeaf)
	if !ok || l.path == nil {
		return Definitions{}
	}
	return definitionsOf(l.action, l.path.tree)
}

// StepMessageTest is a test of the Enrollment's own message a Branch path's Condition holds (ADR
// 0122): the send Step whose message it reads, and whether it asks for an open or a click.
type StepMessageTest struct {
	Step       automationstep.ID
	Engagement conditiontree.Engagement
}

// StepMessageTests are the tests of the Enrollment's own messages the group holds, at any depth and
// under a negation too, in the tree's order: what a Branch reads of the Enrollment's messages, and
// what a save checks the version's Steps against. A malformed entry tests nothing.
func StepMessageTests(g conditiontree.Group) []StepMessageTest {
	var out []StepMessageTest
	for n := range decodeSkipping(g).leaves() {
		if l, ok := n.(stepMessageLeaf); ok {
			out = append(out, StepMessageTest{Step: l.step, Engagement: l.engagement})
		}
	}
	return out
}

// AwaitedNames are the names of the Wait for event Steps the group's tests of the awaited Event
// read (ADR 0136), at any depth and under a negation too, each once, in the tree's order: what a
// save checks against the Wait for event Steps that can come before the Step holding the group,
// and which of the Enrollment's copies the Step reads. A malformed entry names none.
func AwaitedNames(g conditiontree.Group) []string {
	return sourceNames(g, conditiontree.SourceAwaited)
}

// HTTPNames are the names of the HTTP steps the group's tests of an HTTP step's response read (ADR
// 0161), as AwaitedNames reads the Wait for event Steps' names: what a save checks against the HTTP
// steps that can come before the Branch holding the group, and which of the Enrollment's kept
// responses the Branch reads.
func HTTPNames(g conditiontree.Group) []string {
	return sourceNames(g, conditiontree.SourceHttp)
}

// sourceNames are the names the group's property tests of the source read, each once, in the
// tree's order, at any depth and under a negation too. A malformed entry names none.
func sourceNames(g conditiontree.Group, of conditiontree.Source) []string {
	var out []string
	walkPropertySources(g, "", func(leaf propertyLeaf, _ string) {
		if leaf.of == of && !slices.Contains(out, leaf.name) {
			out = append(out, leaf.name)
		}
	})
	return out
}

// CanBeUnknown reports whether the group can be unknown for a Contact (ADR 0181): it can when a
// leaf, at any depth and under a negation too, counts an open or a click, whose tracking a Contact
// may have refused, or tests the Enrollment's own message, which may have gone out untracked or never
// gone out (ADR 0122). A malformed entry counts nothing.
func CanBeUnknown(g conditiontree.Group) bool {
	return decodeSkipping(g).canBeUnknown()
}

// canBeUnknown is CanBeUnknown of a decoded tree.
func (g group) canBeUnknown() bool {
	for n := range g.leaves() {
		switch l := n.(type) {
		case eventCountLeaf:
			if events.IsEngagement(l.action) {
				return true
			}
		case stepMessageLeaf:
			return true
		}
	}
	return false
}
