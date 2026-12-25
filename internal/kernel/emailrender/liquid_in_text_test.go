package emailrender_test

import (
	"encoding/json"
	"html"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// paragraphOf is a document of one paragraph holding text.
func paragraphOf(t *testing.T, text string) json.RawMessage {
	t.Helper()
	doc, err := json.Marshal([]map[string]any{textBlock("paragraph", text)})
	require.NoError(t, err)
	return doc
}

func textBlock(kind, text string) map[string]any {
	return map[string]any{"type": kind, "content": []map[string]any{{"type": "text", "text": text, "styles": map[string]any{}}}}
}

// sentText is the body a recipient with these bindings is sent for a saved body.
func sentText(t *testing.T, body string, bindings map[string]any) string {
	t.Helper()
	sent, err := emailrender.RenderEmail("News", body, bindings)
	require.NoError(t, err)
	return html.UnescapeString(sent.HTML)
}

// Liquid typed in a text works as it does in a subject: a quote, `<` and `>` in a tag reach the
// engine as written.
func TestLiquidInATextRendersAsWritten(t *testing.T) {
	for name, tc := range map[string]struct {
		text          string
		with, without map[string]any
		wantWith      string
		wantWithout   string
	}{
		"a default in double quotes": {
			`Hi {{ first_name | default: "you" }}!`,
			map[string]any{"first_name": "Ann"}, map[string]any{},
			"Hi Ann!", "Hi you!",
		},
		"a default in single quotes": {
			`Hi {{ first_name | default: 'you' }}!`,
			map[string]any{"first_name": "Ann"}, map[string]any{},
			"Hi Ann!", "Hi you!",
		},
		"a comparison with a string": {
			`x{% if first_name == "Ann" %}A{% endif %}y`,
			map[string]any{"first_name": "Ann"}, map[string]any{},
			"xAy", "xy",
		},
		"a greater than": {
			`x{% if a > 1 %}A{% endif %}y`,
			map[string]any{"a": 2}, map[string]any{},
			"xAy", "xy",
		},
		"a line break inside a tag": {
			"x{% if a\n> 1 %}A{% endif %}y {{ a\n| default: 0 }}",
			map[string]any{"a": 2}, map[string]any{},
			"xAy 2", "xy 0",
		},
	} {
		t.Run(name, func(t *testing.T) {
			body, err := emailrender.Build(emailrender.Written{Style: testStyle, Doc: paragraphOf(t, tc.text)})

			require.NoError(t, err)
			with := sentText(t, body, tc.with)
			assert.Contains(t, with, ">"+tc.wantWith+"</p>")
			without := sentText(t, body, tc.without)
			assert.Contains(t, without, ">"+tc.wantWithout+"</p>")
		})
	}
}

// taggedDocument holds tag in every text a document has, between a marker of each.
func taggedDocument(t *testing.T, tag string) json.RawMessage {
	t.Helper()
	doc, err := json.Marshal([]map[string]any{
		textBlock("heading", "H "+tag),
		textBlock("bulletListItem", "L "+tag),
		textBlock("quote", "Q "+tag),
		{"type": "paragraph", "content": []map[string]any{{"type": "link", "href": "https://acme-shop.io/sale", "content": []map[string]any{
			{"type": "text", "text": "A " + tag, "styles": map[string]any{}},
		}}}},
		{"type": "button", "props": map[string]any{"text": "B " + tag, "url": "https://acme-shop.io/buy"}},
		{"type": "image", "props": map[string]any{"url": "https://media.acme-shop.io/a.png", "name": "Alt " + tag, "caption": "C " + tag}},
	})
	require.NoError(t, err)
	return doc
}

func TestLiquidWorksInEveryTextOfADocument(t *testing.T) {
	const tag = `{{ a | default: "<x> & more" }}{% if a > 1 %}!{% endif %}`
	body, err := emailrender.Build(emailrender.Written{PreviewText: "P " + tag, Style: testStyle, Doc: taggedDocument(t, tag)})
	require.NoError(t, err)

	sent, err := emailrender.RenderEmail("News", body, map[string]any{})
	require.NoError(t, err)

	const written = `&lt;x&gt; &amp; more`
	for _, want := range []string{
		"P " + written, "H " + written + "</h1>", "L " + written + "</li>", "Q " + written + "</blockquote>",
		"A " + written + "</a>", "B " + written + "</a>", `alt="Alt ` + written + `"`, "C " + written + "</p>",
	} {
		assert.Contains(t, sent.HTML, want)
	}
}

// A value never adds markup, through a filter too.
func TestAValueInATextIsEscapedThroughDefault(t *testing.T) {
	const tag = `{{ a | default: "none" }}`
	body, err := emailrender.Build(emailrender.Written{Style: testStyle, Doc: taggedDocument(t, tag)})
	require.NoError(t, err)

	sent, err := emailrender.RenderEmail("News", body, map[string]any{"a": `"><script>alert(1)</script>`})

	require.NoError(t, err)
	assert.NotContains(t, sent.HTML, "<script>")
	assert.Contains(t, sent.HTML, `alt="Alt &#34;&gt;&lt;script&gt;alert(1)&lt;/script&gt;"`)
}

// What is not inside a tag is escaped, also where Liquid writes it as it stands.
func TestMarkupTypedAsTextIsWrittenEscaped(t *testing.T) {
	for name, text := range map[string]string{
		"text":                 `<script>`,
		"a raw block":          `{% raw %}<script>{% endraw %}`,
		"a condition":          `{% if true %}<script>{% endif %}`,
		"a loop":               `{% for i in (1..1) %}<script>{% endfor %}`,
		"a capture":            `{% capture c %}<script>{% endcapture %}{{ c }}`,
		"an unclosed output":   `{{ <script>`,
		"an unclosed tag":      `{% if <script>`,
		"an output in a raw":   `{% raw %}{{ "<script>" }}{% endraw %}`,
		"a tag in a raw":       `{% raw %}{% if "<script>" %}{% endraw %}`,
		"a cycle's value":      `{% for i in (1..1) %}{% cycle "<script>" %}{% endfor %}`,
		"a tag over an output": `{% if true %}a{% endif {{ "%}<script>" }}`,
		"a raw over an output": `{% if true %}{% endif {{ "%}{% raw %}" }}{{ "<script>" }}{% endraw %}`,
		"no name in a tag":     `{% <script> %}`,
	} {
		t.Run(name, func(t *testing.T) {
			body, err := emailrender.Build(emailrender.Written{Style: testStyle, Doc: paragraphOf(t, text)})

			require.NoError(t, err)
			sent, err := emailrender.RenderEmail("News", body, map[string]any{})
			require.NoError(t, err)
			lower := strings.ToLower(sent.HTML)
			assert.NotContains(t, lower, "<script")
		})
	}
}

// A raw block may open in one text and close in another: what stands between is written as typed.
func TestARawBlockAcrossTextsWritesItsTagsAsText(t *testing.T) {
	doc, err := json.Marshal([]map[string]any{
		textBlock("paragraph", `{% raw %}`),
		textBlock("paragraph", `{{ "<script>" }} {{ name }}`),
		textBlock("paragraph", `{% endraw %}{{ name | default: "you" }}`),
	})
	require.NoError(t, err)

	body, err := emailrender.Build(emailrender.Written{Style: testStyle, Doc: doc})
	require.NoError(t, err)

	sent, err := emailrender.RenderEmail("News", body, map[string]any{})
	require.NoError(t, err)
	assert.NotContains(t, sent.HTML, "<script")
	read := html.UnescapeString(sent.HTML)
	assert.Contains(t, read, `{{ "<script>" }} {{ name }}`)
	assert.Contains(t, read, ">you</p>")
}

// A syntax error is refused, the engine's reason naming what the author wrote.
func TestABrokenTagIsRefusedNamingWhatWasWritten(t *testing.T) {
	for name, tc := range map[string]struct{ text, named string }{
		"a pipe with no filter":      {`{{ name | default: "you" | }}`, `name | default: "you" |`},
		"markup in an output":        {"{{ <b>\n| <i> }}", `<b> | <i>`},
		"a quote left open":          {`{{ name | default: "you }}`, `name | default: "you`},
		"a quote left open in a tag": {`{% if name == "x %}a{% endif %}`, `name == "x`},
		"a closing in a string":      {`{{ name | default: "}}" }}`, `name | default: "`},
		"a tag inside an output":     {"{{ x\n{% raw %} }}", `x {% raw %}`},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := emailrender.Build(emailrender.Written{Style: testStyle, Doc: paragraphOf(t, tc.text)})

			require.ErrorIs(t, err, emailrender.ErrInvalidContent)
			assert.ErrorContains(t, err, tc.named)
		})
	}
}

// A raw tag inside a comment opens no block, and Liquid typed after the comment runs.
func TestARawTagInACommentIsPartOfTheComment(t *testing.T) {
	text := `{% comment %}{% raw %}{% endcomment %}{{ name | default: "you" }}`

	body, err := emailrender.Build(emailrender.Written{Style: testStyle, Doc: paragraphOf(t, text)})

	require.NoError(t, err)
	sent := sentText(t, body, map[string]any{})
	assert.Contains(t, sent, ">you</p>")
}

// An output split between two styles is refused: it would otherwise be mailed as typed.
func TestAnOutputSplitByAStyleIsRefused(t *testing.T) {
	doc, err := json.Marshal([]map[string]any{{"type": "paragraph", "content": []map[string]any{
		{"type": "text", "text": `{{ name | default: `, "styles": map[string]any{}},
		{"type": "text", "text": `"you" }}`, "styles": map[string]any{"bold": true}},
	}}})
	require.NoError(t, err)

	_, err = emailrender.Build(emailrender.Written{Style: testStyle, Doc: doc})

	require.ErrorIs(t, err, emailrender.ErrInvalidContent)
}

// The lint and the host extraction read a body whose tags hold quotes, `<` and `>`, in text and in
// an attribute.
func TestLintAndHostsReadTagsWithQuotesAndAngleBrackets(t *testing.T) {
	const tag = `{{ a | default: "x > y <a href='https://literal-shop.io'>" }}`
	body, err := emailrender.Build(emailrender.Written{Style: testStyle, Doc: taggedDocument(t, tag+`{% if a > 1 %}!{% endif %}`)})
	require.NoError(t, err)

	report := emailrender.Lint(emailrender.Message{Subject: "News", Body: body, NoFooter: true})
	hosts := contenthosts.List(contenthosts.Of(contenthosts.Message{Channel: channels.Email, HTML: body}))

	require.NoError(t, report.Error)
	assert.Empty(t, report.Warnings)
	assert.ElementsMatch(t, []contenthosts.Host{
		{Host: "literal-shop.io", Uses: []contenthosts.Use{contenthosts.Link}},
		{Host: "media.acme-shop.io", Uses: []contenthosts.Use{contenthosts.Image}},
		{Host: "acme-shop.io", Uses: []contenthosts.Use{contenthosts.Link}},
	}, hosts)
}
