package config

import (
	"fmt"
	"slices"
	"strings"
)

// oneOf sets dst to text when text is one of allowed, and is an error naming them otherwise: a
// variable of a closed set refuses a typo instead of falling back to a default.
func oneOf[T ~string](dst *T, text string, allowed ...T) error {
	if v := T(text); slices.Contains(allowed, v) {
		*dst = v
		return nil
	}
	quoted := make([]string, len(allowed))
	for i, a := range allowed {
		quoted[i] = fmt.Sprintf("%q", a)
	}
	return fmt.Errorf("must be %s, got %q", strings.Join(quoted, " or "), text)
}
