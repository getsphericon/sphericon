package liquid_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/libs/liquid"
)

func TestSplitNamesEachPiece(t *testing.T) {
	pieces := liquid.Split("Hi {{ name }}{%- if a -%}x{% endif %}{{ open")

	assert.Equal(t, []liquid.Piece{
		{Kind: liquid.Text, Source: "Hi "},
		{Kind: liquid.Output, Source: "{{ name }}"},
		{Kind: liquid.Tag, Source: "{%- if a -%}"},
		{Kind: liquid.Text, Source: "x"},
		{Kind: liquid.Tag, Source: "{% endif %}"},
		{Kind: liquid.Text, Source: "{{ open"},
	}, pieces)
}

// pieceFacts is what a Piece answers about itself.
type pieceFacts struct {
	Name                                  string
	TrimsBefore, TrimsAfter, WritesMarkup bool
	Nesting                               int
}

func factsOf(p liquid.Piece, _ int) pieceFacts {
	return pieceFacts{p.Name(), p.TrimsBefore(), p.TrimsAfter(), p.WritesMarkup(), p.Nesting()}
}

func TestAPieceSaysWhatItsTagDoes(t *testing.T) {
	for source, want := range map[string]pieceFacts{
		"text - | safe":       {},
		"{{ name }}":          {},
		"{{- if -}}":          {TrimsBefore: true, TrimsAfter: true},
		"{{ body | safe }}":   {WritesMarkup: true},
		"{{ body | safely }}": {},
		"{{}}":                {},
		"{{-}}":               {TrimsBefore: true, TrimsAfter: true},
		"{%- if a %}":         {Name: "if", TrimsBefore: true, Nesting: 1},
		"{% endif -%}":        {Name: "endif", TrimsAfter: true, Nesting: -1},
		"{% else %}":          {Name: "else"},
		"{% assign a = 1 %}":  {Name: "assign"},
		"{% # a note %}":      {},
	} {
		got := lo.Map(liquid.Split(source), factsOf)
		assert.Equal(t, []pieceFacts{want}, got, "%s", source)
	}
}

// Nesting knows the blocks the engine does: only a block renders with an end tag of its name.
func TestNestingAgreesWithTheEngine(t *testing.T) {
	for name, arguments := range map[string]string{
		"capture": "a", "case": "a", "comment": "", "for": "a in b", "if": "a", "raw": "", "tablerow": "a in b", "unless": "a",
		"assign": "a = 1", "cycle": "'a'",
	} {
		source := "{% " + name + " " + arguments + " %}{% end" + name + " %}"
		_, err := liquid.Render(source, nil)
		nesting := lo.Map(liquid.Split(source), func(p liquid.Piece, _ int) int { return p.Nesting() })
		want := map[bool][]int{true: {1, -1}, false: {0, 0}}[err == nil]
		assert.Equal(t, want, nesting, "%s: %v", name, err)
	}
}
