package problem_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/api/problem/mapping"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

func TestAPointerEscapesTheTildeAndTheSlashOfAKey(t *testing.T) {
	for name, tc := range map[string]struct{ field, want string }{
		"a key":            {"name", "/name"},
		"a slash":          {"a/b", "/a~1b"},
		"a tilde":          {"~", "/~0"},
		"a tilde and one":  {"~1", "/~01"},
		"a tilde, a slash": {"a~0/", "/a~00~1"},
		"cyrillic":         {"имя", "/имя"},
		"a dot":            {"x.y", "/x/y"},
		"keys and indexes": {"items[2].a/b", "/items/2/a~1b"},
	} {
		t.Run(name, func(t *testing.T) {
			err := &validation.FieldsError{Fields: []validation.FieldRefusal{{Name: tc.field, Messages: []string{"bad"}}}}
			_, body := problem.Of(t.Context(), err)
			assert.Equal(t, []string{tc.want}, lo.Map(body.Errors, func(f mapping.Field, _ int) string { return f.Pointer }))
		})
	}
}
