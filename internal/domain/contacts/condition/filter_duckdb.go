package condition

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// The Analytics store (ADR 0347) keeps an Event's properties in DuckDB, which runs no SQL/JSON path
// (ADR 0180): it has no filter form of the path, so the store cannot run Path.Text. JSONSQL is the
// same filter as a DuckDB predicate, rendered from the tree the path was compiled from, so the
// meaning is decided here beside the path and the shared corpus (conditioncorpus) holds the two to
// one answer. Like the path, it is two-valued: a property the object lacks, holds as JSON null or
// holds with another type fails its test, so a negation over it holds.

// JSONSQL is the DuckDB predicate that the filter holds on object, an SQL expression of a JSON
// object (an Event's properties as text, or an element of a list), with the arguments its
// placeholders take in order. An object that is no object holds no property: every test fails there.
func (p Path) JSONSQL(object string) (sql string, args []any) {
	r := &jsonSQL{}
	return r.group(p.tree, object), r.args
}

type jsonSQL struct {
	args []any
	// lambdas numbers the variables of the lambdas the SQL opens, so a nested one never shadows.
	lambdas int
}

// bind returns the placeholder of v, an argument in the order the SQL is written.
func (r *jsonSQL) bind(v any) string {
	r.args = append(r.args, v)
	return "?"
}

func (r *jsonSQL) group(g filterGroup, object string) string {
	expr := "true"
	if len(g.entries) > 0 {
		parts := make([]string, len(g.entries))
		for i, n := range g.entries {
			parts[i] = "(" + r.node(n, object) + ")"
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

func (r *jsonSQL) node(n filterNode, object string) string {
	switch n := n.(type) {
	case filterGroup:
		return r.group(n, object)
	case filterLeaf:
		return r.leaf(object, n.key, n.test)
	case sentByLeaf:
		return r.leaf(object, n.property(), keyTest{id: n.id})
	}
	return "false"
}

// leaf is the test t of the property key of object, or of object itself for an element's own test
// (an empty key). The value is looked up as a list of none or one, so the object and the key are
// each read once and a key with any character in it is a key, not a path.
func (r *jsonSQL) leaf(object, key string, t propertyTest) string {
	if key == "" {
		return "COALESCE(" + r.test(object, t) + ", false)"
	}
	v := r.lambda("v")
	lookup := "map_extract(TRY_CAST(" + object + " AS MAP(VARCHAR, JSON)), " + r.bind(key) + ")"
	return "COALESCE(list_bool_or(list_transform(" + lookup + ", lambda " + v + ": COALESCE(" + r.test(v, t) + ", false))), false)"
}

// exactNumber is the DuckDB type a number is compared as: the Postgres path compares JSON numbers
// exactly, which a double does not past 2^53. It holds 20 whole digits and 18 decimals.
const exactNumber = "DECIMAL(38, 18)"

// number is the comparison of a JSON number (its text, scalar) with the test's bound, exact where both
// fit exactNumber and a double beyond it (a magnitude of 1e20 or more, where the path's exactness is
// not worth a wider type).
func (r *jsonSQL) number(scalar string, t numberTest) string {
	op := t.meaning.op
	exact := "TRY_CAST(" + scalar + " AS " + exactNumber + ") " + op + " TRY_CAST(" + r.bind(strconv.FormatFloat(t.value, 'f', -1, 64)) + " AS " + exactNumber + ")"
	return "COALESCE(" + exact + ", TRY_CAST(" + scalar + " AS DOUBLE) " + op + " " + r.bind(t.value) + ")"
}

func (r *jsonSQL) lambda(name string) string {
	r.lambdas++
	return name + strconv.Itoa(r.lambdas)
}

// jsonNumber is the type of a JSON number as json_type names it.
const jsonNumber = "json_type(%s) IN ('BIGINT', 'UBIGINT', 'DOUBLE')"

// test is the predicate that the JSON value v passes t. Each guards the value's type first.
func (r *jsonSQL) test(v string, t propertyTest) string {
	scalar := "(" + v + " ->> '$')"
	switch t := t.(type) {
	case textTest:
		var cmp string
		switch t.op {
		case conditiontree.TextEq:
			cmp = scalar + " = " + r.bind(t.value)
		case conditiontree.TextNeq:
			cmp = scalar + " <> " + r.bind(t.value)
		case conditiontree.TextContains:
			cmp = "strpos(lower(" + scalar + "), lower(" + r.bind(t.value) + ")) > 0"
		case conditiontree.TextBeginsWith:
			cmp = "starts_with(" + scalar + ", " + r.bind(t.value) + ")"
		default:
			return "false"
		}
		return "json_type(" + v + ") = 'VARCHAR' AND " + cmp
	case numberTest:
		return fmt.Sprintf(jsonNumber, v) + " AND " + r.number(scalar, t)
	case booleanPropertyTest:
		return "json_type(" + v + ") = 'BOOLEAN' AND " + scalar + " = " + r.bind(strconv.FormatBool(t.value))
	case presenceTest:
		if t.set {
			return "json_type(" + v + ") = 'VARCHAR'"
		}
		// A JSON null reaches the lambda as SQL NULL or as the JSON null, whichever DuckDB read it as.
		return "(" + v + " IS NULL OR json_type(" + v + ") = 'NULL')"
	case keyTest:
		// A key past 2^53 compares exactly, as the path binds it as an integer.
		return fmt.Sprintf(jsonNumber, v) + " AND TRY_CAST(" + scalar + " AS DECIMAL(38, 9)) = CAST(" + r.bind(t.id) + " AS DECIMAL(38, 9))"
	case listTest:
		e := r.lambda("e")
		elements := "CASE WHEN json_type(" + v + ") = 'ARRAY' THEN from_json(" + v + ", '[\"JSON\"]') END"
		return "COALESCE(list_bool_or(list_transform(" + elements + ", lambda " + e + ": " + r.group(t.filter, e) + ")), false)"
	}
	return "false"
}
