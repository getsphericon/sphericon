package liquid_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/libs/liquid"
)

// written is the template of texts, one after another, as an HTMLWriter writes them.
func written(texts ...string) string {
	var w liquid.HTMLWriter
	var b strings.Builder
	for _, text := range texts {
		b.WriteString(w.Text(text, "\n"))
	}
	return b.String()
}

// Whatever is typed, what a render of it writes holds no markup: the author writes it only with the
// safe filter, and tablerow writes a table of its own.
func FuzzTypedTextNeverRendersAsMarkup(f *testing.F) {
	for _, seed := range [][2]string{
		{`<i>{{ a | default: "<x>" }}`, `{% if a > 1 %}<i>{% endif %}`},
		{`{% raw %}`, `{{ "<i>" }}{% if "<i>" %}{% endraw %}<i>`},
		{`{% raw %}{{ "}}{% endraw %}<i>`, `{% comment %}{% raw %}{% endcomment %}{{ "<i>" }}`},
		{"{{ x\n{% raw %} }}", `{{ "<i>" }}{% endraw %}`},
		{`{% for i in (1..2) %}{% cycle "<i>" %}{% endfor %}`, "{% <i> %}{{ <i>\n}}"},
		{`{%- raw -%}`, `{{- "<i>" -}}{%- endraw -%}`},
		{`{{ "{% raw %}" }}`, `{% assign x = "<i>" %}{{ x }}{% capture c %}<i>{% endcapture %}{{ c }}`},
		{`{% if true %}a{% endif {{ "%}<i>" }}`, `{{ "%}<i>" }}`},
		{`{% endif {{ "%}{% raw %}" }}`, `{{ "<i>" }}{% endraw %}`},
		{`{%`, `raw %}{{ "<i>" }}{% endraw %}`},
		{`{`, `% raw %}{{ "<i>" }}{% endraw %}`},
	} {
		f.Add(seed[0], seed[1])
	}
	f.Fuzz(func(t *testing.T, first, second string) {
		template := written(first, second)

		out, err := liquid.RenderHTML(template, map[string]any{"a": "<b>"})

		assert.False(t, out != "" && err != nil, "text or an error, never both")
		byAuthor := strings.Contains(first+second, "safe") || strings.Contains(first+second, "tablerow")
		markup := !byAuthor && strings.Contains(out, "<")
		assert.False(t, markup, "%q, %q wrote %q", first, second, out)
	})
}
