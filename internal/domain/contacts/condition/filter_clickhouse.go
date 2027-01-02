package condition

import (
	"strconv"
	"strings"

	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// PROTOTYPE (#4619): the filter of a Path as a ClickHouse predicate, in two forms, for properties kept
// as text and as the JSON type. Like the path it is two-valued.

// ClickHouseText is the predicate that the filter holds on object, an expression of a JSON object kept
// as text (String), with the arguments of its placeholders in order.
func (p Path) ClickHouseText(object string) (string, []any) {
	r := &clickHouseSQL{}
	return r.group(p.tree, object, r.textLeaf), r.args
}

// ClickHouseJSON is ClickHouseText for a column of the JSON type. ok is false for a test the type cannot
// answer: it does not keep a null apart from a missing key.
func (p Path) ClickHouseJSON(column string) (sql string, args []any, ok bool) {
	r := &clickHouseSQL{}
	sql = r.group(p.tree, column, r.jsonLeaf)
	return sql, r.args, !r.unanswerable
}

type clickHouseSQL struct {
	args         []any
	lambdas      int
	unanswerable bool
}

func (r *clickHouseSQL) bind(v any) string {
	r.args = append(r.args, v)
	return "?"
}

func (r *clickHouseSQL) lambda() string {
	r.lambdas++
	return "e" + strconv.Itoa(r.lambdas)
}

type clickHouseLeaf func(object, key string, t propertyTest) string

func (r *clickHouseSQL) group(g filterGroup, object string, leaf clickHouseLeaf) string {
	expr := "true"
	if len(g.entries) > 0 {
		parts := make([]string, len(g.entries))
		for i, n := range g.entries {
			switch n := n.(type) {
			case filterGroup:
				parts[i] = "(" + r.group(n, object, leaf) + ")"
			case filterLeaf:
				parts[i] = "(" + leaf(object, n.key, n.test) + ")"
			case sentByLeaf:
				parts[i] = "(" + leaf(object, n.property(), keyTest{id: n.id}) + ")"
			default:
				parts[i] = "false"
			}
		}
		join := " AND "
		if g.combinator == conditiontree.Or {
			join = " OR "
		}
		expr = strings.Join(parts, join)
	}
	if g.not {
		return "NOT (" + expr + ")"
	}
	return expr
}

func text(op conditiontree.TextOperator, value, operand string) string {
	switch op {
	case conditiontree.TextEq:
		return value + " = " + operand
	case conditiontree.TextNeq:
		return value + " != " + operand
	case conditiontree.TextContains:
		return "position(lowerUTF8(" + value + "), lowerUTF8(" + operand + ")) > 0"
	case conditiontree.TextBeginsWith:
		return "startsWith(" + value + ", " + operand + ")"
	}
	return "false"
}

// textLeaf is a test of the key of a JSON text, or of the text itself for an element's own test.
func (r *clickHouseSQL) textLeaf(object, key string, t propertyTest) string {
	at := func(f string) string {
		if key == "" {
			return f + "(" + object + ")"
		}
		return f + "(" + object + ", " + r.bind(key) + ")"
	}
	number := func(op string, value float64, literal string) string {
		// Exact where both fit 20 whole digits and 18 decimals, as Postgres compares, a double beyond it.
		return at("JSONType") + " IN ('Int64', 'UInt64', 'Double') AND ifNull(toDecimal128OrNull(" + at("JSONExtractRaw") + ", 18) " + op +
			" toDecimal128OrNull(" + r.bind(literal) + ", 18), " + at("JSONExtractFloat") + " " + op + " " + r.bind(value) + ")"
	}
	switch t := t.(type) {
	case textTest:
		return at("JSONType") + " = 'String' AND " + text(t.op, at("JSONExtractString"), r.bind(t.value))
	case numberTest:
		return number(t.meaning.op, t.value, strconv.FormatFloat(t.value, 'f', -1, 64))
	case keyTest:
		return number("=", float64(t.id), strconv.FormatInt(t.id, 10))
	case booleanPropertyTest:
		return at("JSONType") + " = 'Bool' AND " + at("JSONExtractBool") + " = " + r.bind(t.value)
	case presenceTest:
		if t.set {
			return at("JSONType") + " = 'String'"
		}
		// A missing key has the type Null too.
		if key == "" {
			return at("JSONType") + " = 'Null'"
		}
		return at("JSONHas") + " AND " + at("JSONType") + " = 'Null'"
	case listTest:
		list := at("JSONExtractArrayRaw")
		e := r.lambda()
		// The arguments of the lambda come before the list's in the text.
		n := len(r.args)
		holds := r.group(t.filter, e, r.textLeaf)
		if key != "" {
			r.args = append(append(append([]any{}, r.args[:n-1]...), r.args[n:]...), r.args[n-1])
		}
		return "arrayExists(" + e + " -> " + holds + ", " + list + ")"
	}
	return "false"
}

// jsonLeaf is a test of a path of a JSON column, read as the typed subcolumn of the path.
func (r *clickHouseSQL) jsonLeaf(object, key string, t propertyTest) string {
	path := object + ".`" + strings.NewReplacer("`", "\\`", "\\", "\\\\", ".", "%2E").Replace(key) + "`"
	number := func(op string, literal string, value float64) string {
		return "ifNull(" + path + ".:Int64 " + op + " toDecimal128OrNull(" + r.bind(literal) + ", 18), false) OR ifNull(" + path + ".:Float64 " + op + " " + r.bind(value) + ", false)"
	}
	switch t := t.(type) {
	case textTest:
		return "ifNull(" + text(t.op, path+".:String", r.bind(t.value)) + ", false)"
	case numberTest:
		return number(t.meaning.op, strconv.FormatFloat(t.value, 'f', -1, 64), t.value)
	case keyTest:
		return number("=", strconv.FormatInt(t.id, 10), float64(t.id))
	case booleanPropertyTest:
		return "ifNull(" + path + ".:Bool = " + r.bind(t.value) + ", false)"
	case presenceTest:
		if t.set {
			return path + ".:String IS NOT NULL"
		}
	case listTest:
		// Only a list of texts, tested for its elements themselves.
		if len(t.filter.entries) == 1 && !t.filter.not {
			if l, ok := t.filter.entries[0].(filterLeaf); ok && l.key == "" {
				if inner, ok := l.test.(textTest); ok {
					e := r.lambda()
					return "arrayExists(" + e + " -> ifNull(" + text(inner.op, e, r.bind(inner.value)) + ", false), " + path + ".:`Array(Nullable(String))`)"
				}
			}
		}
	}
	r.unanswerable = true
	return "false"
}
