// Package jsonvalue reads documents as the JSON values they encode to, the way a jsonb column holds
// them (ADR 0169): key order and spacing, which jsonb does not keep, make no difference, and a NUL
// character, which it cannot store, is found however it is spelled.
package jsonvalue

import (
	"bytes"
	"encoding/json"
	"reflect"
)

// Same reports whether a and b encode to the same JSON value, whatever the order of their keys,
// a raw document's included. A value that does not round-trip through JSON is never the same: in
// doubt, a change.
func Same(a, b any) bool {
	x, okA := decoded(a)
	y, okB := decoded(b)
	return okA && okB && reflect.DeepEqual(x, y)
}

// decoded is v as the generic value its JSON decodes to, false when v does not round-trip.
func decoded(v any) (any, bool) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, false
	}
	var out any
	err = json.Unmarshal(raw, &out)
	return out, err == nil
}

// HoldsNUL reports whether a JSON document holds a NUL byte or the escape \u0000, in a key or a
// value at any depth. A backslash pairs with the character after it, so the text \\u0000 (an
// escaped backslash, then u0000) is not an escape.
func HoldsNUL(doc []byte) bool {
	for i := 0; i < len(doc); i++ {
		switch doc[i] {
		case 0:
			return true
		case '\\':
			if bytes.HasPrefix(doc[i+1:], []byte("u0000")) {
				return true
			}
			i++ // the escaped character, so a pair of backslashes is skipped as one
		}
	}
	return false
}

// DeeperThan reports whether the objects and arrays of a JSON document nest more than limit deep. It
// reads the brackets outside strings and checks nothing else of the document.
func DeeperThan(doc []byte, limit int) bool {
	depth, quoted := 0, false
	for i := 0; i < len(doc); i++ {
		switch c := doc[i]; {
		case quoted && c == '\\':
			i++ // the escaped character, which may be a quote
		case c == '"':
			quoted = !quoted
		case quoted:
		case c == '{' || c == '[':
			depth++
			if depth > limit {
				return true
			}
		case c == '}' || c == ']':
			depth--
		}
	}
	return false
}
