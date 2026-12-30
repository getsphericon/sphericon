package notifies

import (
	"encoding/json"
	"reflect"
	"strings"
	"unicode"
)

// MaxValue is how many characters of a value a Contact, an Event or a response supplied reach a
// Notice.
const MaxValue = 200

// Inert is a value a Contact, an Event or a response supplied, made safe to print in a Notice from
// the System sender (ADR 0125): cut at MaxValue characters, its line breaks and control characters
// turned into spaces so it cannot forge a line of the frame, and what a mail client would turn into
// a link (a scheme, an address, a host name) broken by a visible mark: `https[:]//evil[.]example`,
// `a[at]b[.]example`.
func Inert(value string) string {
	var plain []rune
	for _, r := range value {
		if len(plain) == MaxValue {
			break
		}
		if unicode.IsControl(r) || r == ' ' || r == ' ' {
			r = ' '
		}
		plain = append(plain, r)
	}
	var out strings.Builder
	for i, r := range plain {
		switch {
		case r == '@':
			out.WriteString("[at]")
		case r == ':' && i > 0 && unicode.IsLetter(plain[i-1]) && i+1 < len(plain) && !unicode.IsSpace(plain[i+1]):
			out.WriteString("[:]")
		case r == '.' && i > 0 && isAlnum(plain[i-1]) && i+1 < len(plain) && unicode.IsLetter(plain[i+1]):
			out.WriteString("[.]")
		default:
			out.WriteRune(r)
		}
	}
	return out.String()
}

func isAlnum(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// inertBindings is bindings with every text in it made Inert: the Contact's fields, the Event's
// action and properties, whatever a binding holds.
func inertBindings(v any) any {
	switch x := v.(type) {
	case string:
		return Inert(x)
	case json.Number:
		// A number stays one, for a template to compare and calculate with, and its digits form no link.
		// One longer than a value may be is cut as a text is.
		if len(x) <= MaxValue {
			return x
		}
		return Inert(x.String())
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = inertBindings(e)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = inertBindings(e)
		}
		return out
	default:
		// A text of its own type, as the Contact's email is, is a text to the template all the same.
		if text := reflect.ValueOf(v); text.Kind() == reflect.String {
			return Inert(text.String())
		}
		return v
	}
}
