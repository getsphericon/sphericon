package emailblocksrender_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/emailblocksrender"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

const hostile = `<script>alert(1)</script><img src=x onerror=alert(1)>"'&`

// mustJSON encodes a document built in a test.
func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	out, err := json.Marshal(v)
	require.NoError(t, err)
	return out
}

// Text and attributes a Member or an agent writes are escaped, never markup: in a text, a caption,
// an image's name, a button's text and the preview text.
func TestHostileTextAndAttributesAreEscaped(t *testing.T) {
	doc := mustJSON(t, []map[string]any{
		{"type": "paragraph", "content": []map[string]any{{"type": "text", "text": hostile, "styles": map[string]any{"bold": true}}}},
		{"type": "image", "props": map[string]any{"url": "https://media.shop.test/a.png", "name": hostile, "caption": hostile}},
		{"type": "button", "props": map[string]any{"text": hostile, "url": "https://shop.test/"}},
	})

	body, err := emailblocksrender.Render(doc, style, hostile)

	require.NoError(t, err)
	assert.NotContains(t, body, "<script>")
	assert.NotContains(t, body, "<img src=x")
	assert.NotContains(t, body, `"'&`)
	assert.Contains(t, body, `&lt;script&gt;alert(1)&lt;/script&gt;&lt;img src=x onerror=alert(1)&gt;&#34;&#39;&amp;`)
}

// An address cannot leave its attribute, and a scheme that runs code is refused however it is
// written, in a link, a button and an image.
func TestHostileAddressesAreRefused(t *testing.T) {
	for _, address := range []string{
		`https://shop.test/"><script>alert(1)</script>`,
		`https://shop.test/" onclick="alert(1)`,
		"JaVaScRiPt:alert(1)",
		"java\tscript:alert(1)",
		" javascript:alert(1)",
		"data:text/html;base64,PHNjcmlwdD4=",
		`{{ "x" }}`,
		`{{ x }}"><script>`,
		"vbscript:msgbox(1)",
		"{{ x }}javascript:alert(1)",
		"{{ x }}{{ y }}data:text/html,x",
	} {
		t.Run(address, func(t *testing.T) {
			for name, doc := range map[string][]map[string]any{
				"link": {{"type": "paragraph", "content": []map[string]any{
					{"type": "link", "href": address, "content": []map[string]any{{"type": "text", "text": "go", "styles": map[string]any{}}}},
				}}},
				"button": {{"type": "button", "props": map[string]any{"text": "Go", "url": address}}},
				"image":  {{"type": "image", "props": map[string]any{"url": address}}},
			} {
				_, err := emailblocksrender.Render(mustJSON(t, doc), style, "")

				_, refused := errors.AsType[*validation.FieldsError](err)
				assert.Truef(t, refused, "%s %q: %v", name, address, err)
			}
		})
	}
}

// An address is written as it is, so that Liquid in it runs at send; around a Liquid tag, the
// characters that mean something in an attribute are escaped.
func TestAnAddressKeepsItsLiquid(t *testing.T) {
	doc := mustJSON(t, []map[string]any{
		{"type": "paragraph", "content": []map[string]any{
			{"type": "link", "href": "https://shop.test/?a=1&ref={{ email | url_encode }}&t={{ 'x' | append: y }}", "content": []map[string]any{}},
		}},
	})

	body, err := emailblocksrender.Render(doc, style, "")

	require.NoError(t, err)
	assert.Contains(t, body, `href="https://shop.test/?a=1&amp;ref={{ email | url_encode }}&amp;t={{ 'x' | append: y }}"`)
}

// A variable's name is Liquid code in the body, so only a name gets in: no filter, no tag.
func TestHostileVariableNamesAreRefused(t *testing.T) {
	for _, name := range []string{"x }}{% for a in b %}", "a | safe", "first name", `a"b`, "", "1abc", "a..b", "a.", "{{ a }}"} {
		t.Run(name, func(t *testing.T) {
			doc := mustJSON(t, []map[string]any{{"type": "paragraph", "content": []map[string]any{
				{"type": "variable", "props": map[string]any{"name": name}},
			}}})

			_, err := emailblocksrender.Render(doc, style, "")

			_, refused := errors.AsType[*validation.FieldsError](err)
			assert.Truef(t, refused, "%v", err)
		})
	}
}

// The document comes from an editor or an agent: whatever bytes arrive, Check neither panics nor
// answers with anything but nil or a *validation.FieldsError, and Render renders what Check takes.
func FuzzCheckRefusesCleanly(f *testing.F) {
	golden, err := os.ReadFile(filepath.Join("testdata", "golden.json"))
	require.NoError(f, err)
	f.Add(golden)
	f.Add([]byte(`[]`))
	f.Add([]byte(`[{"type":"heading","props":{"level":4}}]`))
	f.Add([]byte(`[`))

	f.Fuzz(func(t *testing.T, doc []byte) {
		checked := emailblocksrender.Check(doc, style)
		_, rendered := emailblocksrender.Render(doc, style, "preview")

		_, invalid := errors.AsType[*validation.FieldsError](checked)
		assert.True(t, checked == nil || invalid, "%q was refused with an error of no known kind: %v", doc, checked)
		assert.Equal(t, checked, rendered, "Render refuses what Check refuses, and renders what it takes")
	})
}
