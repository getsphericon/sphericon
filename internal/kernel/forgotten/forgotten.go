// Package forgotten finds what repeats a value an Erasure removes, an email address or a phone
// number, in a text or in an Event's properties of a person who stays (ADR 0021).
package forgotten

import (
	"net/url"
	"strings"

	"github.com/samber/lo"
)

// Values are what is to be forgotten.
type Values struct{ lowered []string }

// Of are the values to forget; an empty one is none.
func Of(values ...string) Values {
	return Values{lowered: lo.Map(lo.Compact(values), func(v string, _ int) string { return strings.ToLower(v) })}
}

// In reports whether text repeats one of the values, in any case, as it is or escaped in a link.
func (v Values) In(text string) bool {
	read := []string{text}
	// A text that is no valid escape is read as it is.
	if plain, err := url.PathUnescape(text); err == nil {
		read = append(read, plain)
	}
	return lo.SomeBy(read, func(t string) bool {
		t = strings.ToLower(t)
		return lo.SomeBy(v.lowered, func(value string) bool { return strings.Contains(t, value) })
	})
}

// Within reports whether a property repeats one of the values, in its name or in its value, at any
// depth: whether Without would take anything from properties.
func (v Values) Within(properties map[string]any) bool { return v.within(properties) }

// Without is properties less each one that repeats one of the values, in its name or in its value;
// an object keeps its other properties, and a list goes whole.
func (v Values) Without(properties map[string]any) map[string]any {
	kept := make(map[string]any, len(properties))
	for name, value := range properties {
		if v.In(name) {
			continue
		}
		if object, ok := value.(map[string]any); ok {
			kept[name] = v.Without(object)
			continue
		}
		if !v.within(value) {
			kept[name] = value
		}
	}
	return kept
}

// within reports whether value, at any depth, repeats one of the values.
func (v Values) within(value any) bool {
	switch value := value.(type) {
	case string:
		return v.In(value)
	case []any:
		return lo.SomeBy(value, v.within)
	case map[string]any:
		return lo.SomeBy(lo.Entries(value), func(e lo.Entry[string, any]) bool { return v.In(e.Key) || v.within(e.Value) })
	}
	return false
}
