package condition

import (
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
)

// The meaning of each operator of the contract (conditiontree), decided by a switch over its
// generated values: a value the contract adds and nothing here means fails the exhaustive lint,
// and a value outside the contract is refused.

// textOperator is what one operator of a text test means in the two places it is evaluated:
// contact compiles it to a predicate on a Contact attribute, path to the comparison of a property's
// value @, a string, in an SQL/JSON path (ADR 0180).
type textOperator struct {
	contact         func(f textField, want string) predicate.Contact
	path            func(b *pathBuilder, key, want string) string
	emptyOnNonempty conditiontree.Truth
}

// textOperatorOf is what op means, or a refusal of an operator outside the contract.
func textOperatorOf(op conditiontree.TextOperator) (textOperator, error) {
	switch op {
	case conditiontree.TextEq:
		return textOperator{
			emptyOnNonempty: conditiontree.TruthFalse,
			contact:         func(f textField, want string) predicate.Contact { return f.eq(want) },
			path:            func(b *pathBuilder, _, want string) string { return "@ == " + b.bind(want) },
		}, nil
	case conditiontree.TextNeq:
		return textOperator{
			emptyOnNonempty: conditiontree.TruthTrue,
			contact:         func(f textField, want string) predicate.Contact { return f.neq(want) },
			path:            func(b *pathBuilder, _, want string) string { return "@ != " + b.bind(want) },
		}, nil
	case conditiontree.TextContains:
		// A case-insensitive substring. The path has no operator for it that takes a variable
		// (like_regex takes its pattern only as a literal), so the statement decides it beside the
		// path and hands the path the answer (pathBuilder.contains).
		return textOperator{
			emptyOnNonempty: conditiontree.TruthTrue,
			contact:         func(f textField, want string) predicate.Contact { return f.contains(want) },
			path:            func(b *pathBuilder, key, want string) string { return b.contains(key, want) },
		}, nil
	case conditiontree.TextBeginsWith:
		return textOperator{
			emptyOnNonempty: conditiontree.TruthTrue,
			contact:         func(f textField, want string) predicate.Contact { return f.beginsWith(want) },
			path:            func(b *pathBuilder, _, want string) string { return "@ starts with " + b.bind(want) },
		}, nil
	}
	return textOperator{}, fmt.Errorf("unknown text operator %q", op)
}

// propertyTest is a test a property test takes (text, presence, number or an element filter), written as the
// predicate on the value @ of the property key in an SQL/JSON path. Each guards the value's type
// first.
type propertyTest interface {
	test
	path(b *pathBuilder, key string) string
}

// path holds for a string that compares with the test's value by its operator.
func (t textTest) path(b *pathBuilder, key string) string {
	return `@.type() == "string" && ` + t.meaning.path(b, key, t.value)
}

// path holds for a number that compares with the test's value by its operator.
func (t numberTest) path(b *pathBuilder, _ string) string {
	return `@.type() == "number" && @ ` + t.meaning.op + " " + b.bind(t.value)
}

func (booleanPropertyTest) isTest() {}

// path holds for a boolean value with the truth value the test asks for.
func (test booleanPropertyTest) path(b *pathBuilder, _ string) string {
	return `@.type() == "boolean" && @ == ` + b.bind(test.value)
}

// path is the presence test of a property the object holds: set is a string, not set is JSON
// null, as on a Contact attribute, whose value is text or null.
func (p presenceTest) path(*pathBuilder, string) string {
	if p.set {
		return `@.type() == "string"`
	}
	return `@.type() == "null"`
}

// contact is the presence test of a Contact's text attribute: set or null.
func (p presenceTest) contact(f textField) predicate.Contact {
	if p.set {
		return f.notNull
	}
	return f.null
}

// operator is the operator of a value's presence test, set or notSet: the one the table of what
// fits a Custom field (customFieldTests) is written in.
func (p presenceTest) operator() conditiontree.PresenceOperator {
	if p.set {
		return conditiontree.PresenceSet
	}
	return conditiontree.PresenceNotSet
}

// comparison is what one operator of a number test means: op is its comparison of a JSON number @
// with another in an SQL/JSON path, the value of a number Custom field and a number property alike.
type comparison struct {
	op string
}

// filter is the comparison of @ with the operand $v.
func (c comparison) filter() string { return "@ " + c.op + " $v" }

// comparisonOf is what op means, or a refusal of an operator outside the contract.
func comparisonOf(op conditiontree.NumberOperator) (comparison, error) {
	switch op {
	case conditiontree.NumberGt:
		return comparison{op: ">"}, nil
	case conditiontree.NumberGte:
		return comparison{op: ">="}, nil
	case conditiontree.NumberLt:
		return comparison{op: "<"}, nil
	case conditiontree.NumberLte:
		return comparison{op: "<="}, nil
	}
	return comparison{}, fmt.Errorf("unknown number operator %q", op)
}

// A datetime Custom field's value @ is a moment in one of two kinds, and each is compared only with
// a bound of its own kind: jsonpath refuses to compare a date or a date-time without an offset with
// one that has an offset (outside the _tz functions, which would read the session's zone), and
// silent mode does not hide that error. && stops at the kind test, so the comparison never meets
// the other kind; a value of neither kind (a time alone, text that is no date) matches no side.
const (
	// isZoned is a date-time with an offset, compared with a bound written as a moment.
	isZoned = `@.datetime().type() == "timestamp with time zone"`
	// isLocal is a date-time without an offset or a bare date (the start of that day): read in the
	// Workspace time zone (ADR 0087), so it is compared with the bound written as the wall-clock time
	// there. In the hour a daylight-saving change repeats, a value names the first of the two.
	isLocal = `(@.datetime().type() == "timestamp without time zone" || @.datetime().type() == "date")`
)

// momentLayout writes a bound of a moment test as jsonpath's datetime() reads a moment: RFC 3339
// with the offset written out, never "Z".
const momentLayout = "2006-01-02T15:04:05.999999-07:00"

// localLayout writes a bound without an offset, as the Workspace's clock names it (a moment test's is
// its date's 00:00, even where a daylight-saving change skips it), which jsonpath's datetime() reads as a timestamp without a time zone.
const localLayout = "2006-01-02T15:04:05.999999"

// eitherKind is the jsonpath filter that holds when @ is a moment with an offset and zoned holds,
// or a moment without one and local holds: the same test, against the bounds of each kind.
func eitherKind(zoned, local string) string {
	return "(" + isZoned + " && " + zoned + ") || (" + isLocal + " && " + local + ")"
}

// side is what one operator of a moment test means: before is strictly earlier than the bound,
// after is at or later. daysToBound is how many days after the test's day the bound begins: none for
// before and one for after, so the day itself is on neither side. filter is its jsonpath test of a
// datetime Custom field against the bound $at ($atLocal for a value without an offset), birthday
// its predicate on the Contact's date of birth.
type side struct {
	daysToBound int
	filter      string
	birthday    func(time.Time) predicate.Contact
}

// sideOf is what op means, or a refusal of an operator outside the contract.
func sideOf(op conditiontree.MomentOperator) (side, error) {
	switch op {
	case conditiontree.MomentBefore:
		return side{
			filter:   eitherKind("@.datetime() < $at.datetime()", "@.datetime() < $atLocal.datetime()"),
			birthday: contact.BirthdayLT,
		}, nil
	case conditiontree.MomentAfter:
		return side{
			daysToBound: 1,
			filter:      eitherKind("@.datetime() >= $at.datetime()", "@.datetime() >= $atLocal.datetime()"),
			birthday:    contact.BirthdayGTE,
		}, nil
	}
	return side{}, fmt.Errorf("unknown moment operator %q", op)
}

// window is the jsonpath filter of a withinLast test: a moment from $since up to $now, each bound
// written in both kinds.
var window = eitherKind(
	"@.datetime() >= $since.datetime() && @.datetime() <= $now.datetime()",
	"@.datetime() >= $sinceLocal.datetime() && @.datetime() <= $nowLocal.datetime()",
)

// Tests is what a Condition may ask of a Custom field of one type: per typed test, the operators
// it takes there (none: the type does not take the test), and whether it takes withinLast.
type Tests struct {
	Text       []conditiontree.TextOperator
	Number     []conditiontree.NumberOperator
	Moment     []conditiontree.MomentOperator
	Presence   []conditiontree.PresenceOperator
	WithinLast bool
}

// customFieldTests is what a Custom field leaf may ask of a field, by its type: the one table of
// what fits, which the API lists as each Custom field's conditionTests. A text test's contains is
// the membership of a JSON array, read from a string field; a number or boolean field's eq and neq
// take an operand written as text and read as the field's type (ADR 0247). No type takes notSet: a field not set is no test of its type.
var customFieldTests = map[customfieldtype.Type]Tests{
	customfieldtype.String: {
		Text:     []conditiontree.TextOperator{conditiontree.TextEq, conditiontree.TextNeq, conditiontree.TextContains},
		Presence: []conditiontree.PresenceOperator{conditiontree.PresenceSet},
	},
	customfieldtype.Bool: {
		Text:     []conditiontree.TextOperator{conditiontree.TextEq, conditiontree.TextNeq},
		Presence: []conditiontree.PresenceOperator{conditiontree.PresenceSet},
	},
	customfieldtype.Number: {
		Text:     []conditiontree.TextOperator{conditiontree.TextEq, conditiontree.TextNeq},
		Number:   conditiontree.NumberOperators,
		Presence: []conditiontree.PresenceOperator{conditiontree.PresenceSet},
	},
	customfieldtype.Datetime: {
		Moment:     conditiontree.MomentOperators,
		WithinLast: true,
		Presence:   []conditiontree.PresenceOperator{conditiontree.PresenceSet},
	},
}

// CustomFieldTests is what a Condition may ask of a Custom field of type t.
func CustomFieldTests(t customfieldtype.Type) Tests {
	return customFieldTests[t]
}
