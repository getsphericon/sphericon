package emailblocksrender_test

import (
	"flag"
	"html"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocksrender"
	"github.com/getsphericon/sphericon/libs/liquid"
)

var update = flag.Bool("update", false, "rewrite testdata/golden.html from the current render")

// style is a message's style as a default style gives it.
var style = emailblocks.Style{
	BackgroundColor: "#ffffff",
	TextColor:       "#111827",
	AccentColor:     "#2563eb",
	ButtonTextColor: "#ffffff",
	HeadingFont:     "Georgia, serif",
	BodyFont:        "Arial, Helvetica, sans-serif",
	ButtonRadius:    6,
}

func readGolden(t *testing.T) []byte {
	t.Helper()
	doc, err := os.ReadFile(filepath.Join("testdata", "golden.json"))
	require.NoError(t, err)
	return doc
}

// acceptGolden rewrites the golden HTML when the test runs with -update.
func acceptGolden(t *testing.T, path, body string) {
	t.Helper()
	if *update {
		require.NoError(t, os.WriteFile(path, []byte(body), 0o644))
	}
}

func TestTheGoldenDocumentRendersToItsFixture(t *testing.T) {
	doc := readGolden(t)

	body, err := emailblocksrender.Render(doc, style, "Our spring sale starts today")
	require.NoError(t, err)

	golden := filepath.Join("testdata", "golden.html")
	acceptGolden(t, golden, body)
	want, err := os.ReadFile(golden)
	require.NoError(t, err)
	require.Equal(t, string(want), body, "the render changed (rerun with -update to accept it, after reading it in a browser)")
}

// An image the editor never resized is shown there at its own size, never wider than the sheet
// (BlockNote's default), and the email shows it the same: at its own width, capped at the room it
// has. Word's renderer, which takes no CSS width, draws it at the room's width (ADR 0218). An image
// resized in the editor is that width in the email, never wider than the room it has.
func TestAnImageKeepsItsWidthInTheEmailCappedAtTheRoom(t *testing.T) {
	for name, tc := range map[string]struct {
		block string
		want  string
	}{
		"never resized": {
			`{"type":"image","props":{"url":"https://media.shop.test/logo.png","name":"Logo"}}`,
			`<img src="https://media.shop.test/logo.png" alt="Logo" width="552" style="display:block;width:auto;max-width:100%;height:auto;`,
		},
		"resized": {
			`{"type":"image","props":{"url":"https://media.shop.test/hero.png","name":"Hero","previewWidth":300}}`,
			`width="300" style="display:block;width:100%;max-width:300px;height:auto;`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			body, err := emailblocksrender.Render([]byte("["+tc.block+"]"), style, "")
			require.NoError(t, err)

			require.Contains(t, body, tc.want)
		})
	}
}

// A recipient who has the value reads it, one who has not reads the fallback, both escaped at send.
func TestAVariableWithAFallbackRendersTheValueOrTheFallback(t *testing.T) {
	doc := []byte(`[{"type":"paragraph","content":[{"type":"text","text":"Hi ","styles":{}},` +
		`{"type":"variable","props":{"name":"first_name","fallback":"<you> & O'Neil | % :"}}]}]`)
	body, err := emailblocksrender.Render(doc, style, "")
	require.NoError(t, err)

	named, err := liquid.RenderHTML(body, map[string]any{"first_name": "Ada <3"})
	require.NoError(t, err)
	unnamed, err := liquid.RenderHTML(body, map[string]any{})
	require.NoError(t, err)

	assert.Contains(t, named, "Hi Ada &lt;3</p>")
	assert.Contains(t, unnamed, "Hi &lt;you&gt; &amp; O&#39;Neil | % :</p>")
}

// Two texts side by side, or a text before a variable, make no tag: what was typed is what arrives.
func TestBracesOfAdjacentTextsReachTheRecipientAsTyped(t *testing.T) {
	doc := []byte(`[{"type":"paragraph","content":[` +
		`{"type":"text","text":"a {","styles":{}},{"type":"text","text":"{ first_name }} b {","styles":{}},` +
		`{"type":"variable","props":{"name":"first_name"}},{"type":"text","text":" {","styles":{}},` +
		`{"type":"text","text":"% if a %}","styles":{}}]}]`)
	body, err := emailblocksrender.Render(doc, style, "")
	require.NoError(t, err)

	sent, err := liquid.RenderHTML(body, map[string]any{"first_name": "Ada"})

	require.NoError(t, err)
	assert.Contains(t, html.UnescapeString(sent), ">a {{ first_name }} b {Ada {% if a %}</p>")
}
