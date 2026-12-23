package liquid_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/libs/liquid"
)

type address string

// The error of a render says what failed and where, and not the value: it is kept as the failure
// of a message after its recipient is erased (ADR 0021).
func TestAnErrorDoesNotQuoteTheValue(t *testing.T) {
	bindings := map[string]any{"email": "ann@example.com", "typed": address("ann@example.com")}
	for tmpl, want := range map[string]string{
		`{{ email | date: "%Y" }}`:     `Liquid error: a value is not of the type it is used as in {{ email | date: "%Y" }}`,
		`{{ "abc" | slice: email }}`:   `Liquid error: a value is not of the type it is used as in {{ "abc" | slice: email }}`,
		`{{ "abc" | slice: typed }}`:   `Liquid error: a value is not of the type it is used as in {{ "abc" | slice: typed }}`,
		`{{ 10 | divided_by: email }}`: `Liquid error: filter "divided_by" cannot take a value it is given in {{ 10 | divided_by: email }}`,
	} {
		t.Run(tmpl, func(t *testing.T) {
			_, err := liquid.Render(tmpl, bindings)
			require.Error(t, err)
			assert.Equal(t, want, err.Error())
		})
	}
}

// An error with no value in it keeps the library's words, which tell an author what to fix.
func TestAnErrorOfTheTemplateKeepsItsWords(t *testing.T) {
	for tmpl, want := range map[string]string{
		`{{ email | shout }}`:               `undefined filter "shout"`,
		`{{ 5 | divided_by: 0 }}`:           "division by zero",
		`{{ email | truncate: 1, "x", 3 }}`: "wrong number of arguments (given 3, expected 2)",
	} {
		t.Run(tmpl, func(t *testing.T) {
			_, err := liquid.Render(tmpl, map[string]any{"email": "ann@example.com"})
			assert.ErrorContains(t, err, want)
		})
	}
}
