package liquidhtml_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/liquidhtml"
)

// tokens are every piece Walk visits in source.
func tokens(source string) []liquidhtml.Token {
	var out []liquidhtml.Token
	liquidhtml.Parse(source).Walk(func(t liquidhtml.Token) { out = append(out, t) })
	return out
}

// text is a run of text.
func text(s string) liquidhtml.Token {
	return liquidhtml.Token{Kind: liquidhtml.Text, Text: s}
}

// A comment that may be markup is read once, however many openers it holds: none of them begins
// another reading inside it.
func TestACommentIsReadOnce(t *testing.T) {
	cases := []struct {
		name, source string
		want         []liquidhtml.Token
	}{
		{"a bogus comment holding a merge tag", `<?{{ x }}>`, []liquidhtml.Token{text(` {{ x }}>`)}},
		{"a bad end tag holding a merge tag", `</ {{ x }}>`, []liquidhtml.Token{text(` {{ x }}>`)}},
		{"openers a merge tag stands between", `<!--{{x}}<!--{{x}}`, []liquidhtml.Token{text(` --{{x}} --{{x}}`)}},
		{"conditional openers", `<!--[<!--[`, []liquidhtml.Token{text(` --[ --[`)}},
		{"downlevel openers", `<![<![`, []liquidhtml.Token{text(` [ [`)}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := tokens(c.source)

			assert.Equal(t, c.want, got)
		})
	}
}

// A text shaped like a placeholder is the author's own: it stands for no merge tag, written as is
// or with character references.
func TestATextShapedLikeAPlaceholderStaysAsWritten(t *testing.T) {
	got := tokens(`{{ a }}<a href="zzlqaaaaaaaaaaaaaaaaaaaaaaaaaan0qlzz or zzlqaaaaaaaaaaaaaaaaaaaaaaaaaan&#48;qlzz zzlq0qlzz">`)

	assert.Equal(t, []liquidhtml.Token{
		text(`{{ a }}`),
		{Kind: liquidhtml.StartTag, Name: "a", Attrs: []liquidhtml.Attr{{
			Name:  "href",
			Value: "zzlqaaaaaaaaaaaaaaaaaaaaaaaaaan0qlzz or zzlqaaaaaaaaaaaaaaaaaaaaaaaaaan0qlzz zzlq0qlzz",
		}}},
	}, got)
}

// Whatever the source, the reading ends, and what it visits stays in proportion to the source.
func FuzzWalkEnds(f *testing.F) {
	for _, source := range []string{
		`<p>hi</p><?{{ x }}>`,
		`</ {{ x }}>`,
		`<!--{{x}}<!--{{x}}<!--[<![`,
		`{% if a %}<a title="{% endif %}<b c='<d {{e}}'>"`,
		`{{ '<a {{ "<b>" }}>' | safe }}`,
		`<style><!-- </style>{% if a %}</style>{% endif %}<style>`,
	} {
		f.Add(source)
	}
	f.Fuzz(func(t *testing.T, source string) {
		got := tokens(source)

		assert.LessOrEqual(t, len(got), 4*len(source))
	})
}
