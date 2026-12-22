package analyticsstore

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// lineSQL is the predicate that the line filter f holds on the JSON line l.line, with its arguments.
// It is the second implementation of what the core compiles to an SQL/JSON path (ADR 0180), held to
// it by the corpus: a test of a key the line lacks, or holds with another type, fails whatever its
// operator, a group negates the result of its entries, and an empty group holds for every line. Every
// leaf is two-valued, so a negation over it holds. A filter it cannot read is errUnsupported, and the
// app answers the read from Postgres.
func lineSQL(f conditiontree.LineFilter) (string, []any, error) {
	var args []any
	holds, err := lineGroupSQL(f.Group, &args)
	return holds, args, err
}

func lineGroupSQL(g conditiontree.Group, args *[]any) (string, error) {
	join := " AND "
	switch g.Combinator {
	case conditiontree.And:
	case conditiontree.Or:
		join = " OR "
	default:
		return "", errUnsupported
	}
	parts := make([]string, 0, len(g.Entries))
	for _, raw := range g.Entries {
		var e struct {
			Kind conditiontree.Kind `json:"kind"`
			Key  *string            `json:"key"`
			Test json.RawMessage    `json:"test"`
		}
		if err := json.Unmarshal(raw, &e); err != nil {
			return "", errUnsupported
		}
		var part string
		var err error
		switch e.Kind {
		case conditiontree.KindGroup:
			var sub conditiontree.Group
			if err = json.Unmarshal(raw, &sub); err == nil {
				part, err = lineGroupSQL(sub, args)
			}
		case conditiontree.KindProperty:
			part, err = lineLeafSQL(e.Key, e.Test, args)
		default:
			err = errUnsupported
		}
		if err != nil {
			return "", errUnsupported
		}
		parts = append(parts, "("+part+")")
	}
	expr := "TRUE"
	if len(parts) > 0 {
		expr = strings.Join(parts, join)
	}
	if g.Not {
		return "NOT (" + expr + ")", nil
	}
	return expr, nil
}

// lineLeafSQL is a test of one key of the line, false when the line lacks the key or holds another
// type there.
func lineLeafSQL(key *string, raw json.RawMessage, args *[]any) (string, error) {
	if key == nil || !slices.ContainsFunc(conditiontree.LineKeys, func(k conditiontree.LineKey) bool { return string(k) == *key }) {
		return "", errUnsupported
	}
	// The key is one of the closed set of a line's, so it is written into the path.
	path := "'$." + *key + "'"
	typ := "json_type(l.line, " + path + ")"
	str := "json_extract_string(l.line, " + path + ")"
	var t struct {
		Kind     conditiontree.TestKind `json:"kind"`
		Operator string                 `json:"operator"`
		Value    json.RawMessage        `json:"value"`
	}
	if err := json.Unmarshal(raw, &t); err != nil {
		return "", errUnsupported
	}
	var expr string
	switch t.Kind {
	case conditiontree.TestPresence:
		switch conditiontree.PresenceOperator(t.Operator) {
		case conditiontree.PresenceSet:
			expr = typ + " = 'VARCHAR'"
		case conditiontree.PresenceNotSet:
			expr = typ + " = 'NULL'"
		default:
			return "", errUnsupported
		}
	case conditiontree.TestText:
		var value string
		if err := json.Unmarshal(t.Value, &value); err != nil {
			return "", errUnsupported
		}
		var compare string
		switch conditiontree.TextOperator(t.Operator) {
		case conditiontree.TextEq:
			compare = str + " = ?"
		case conditiontree.TextNeq:
			compare = str + " != ?"
		case conditiontree.TextContains:
			compare = "strpos(lower(" + str + "), lower(?)) > 0"
		case conditiontree.TextBeginsWith:
			compare = "starts_with(" + str + ", ?)"
		default:
			return "", errUnsupported
		}
		expr = typ + " = 'VARCHAR' AND " + compare
		*args = append(*args, value)
	case conditiontree.TestNumber:
		var value float64
		if err := json.Unmarshal(t.Value, &value); err != nil {
			return "", errUnsupported
		}
		var op string
		switch conditiontree.NumberOperator(t.Operator) {
		case conditiontree.NumberGt:
			op = ">"
		case conditiontree.NumberGte:
			op = ">="
		case conditiontree.NumberLt:
			op = "<"
		case conditiontree.NumberLte:
			op = "<="
		default:
			return "", errUnsupported
		}
		expr = fmt.Sprintf("%s IN ('BIGINT', 'UBIGINT', 'HUGEINT', 'DOUBLE') AND CAST(json_extract(l.line, %s) AS DOUBLE) %s ?", typ, path, op)
		*args = append(*args, value)
	default:
		return "", errUnsupported
	}
	return "COALESCE(" + expr + ", FALSE)", nil
}
