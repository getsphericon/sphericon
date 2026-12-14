package emailblocksrender_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/emailblocksrender"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailblocks"
)

var georgia = emailblocks.Style{
	BackgroundColor: "#fefefe", TextColor: "#123456", AccentColor: "#2563eb", ButtonTextColor: "#ffffff",
	HeadingFont: "Georgia, serif", BodyFont: "Georgia, serif", ButtonRadius: 4,
}

const georgiaCell = `<tr><td style="padding:0 24px;font-family:Georgia, serif;color:#123456;font-size:16px;line-height:1.5">`

// Paragraphs added to a render are rows of it, ordinary paragraphs in the style of its own rows.
func TestAppendParagraphsAddsRowsInTheBodysOwnStyle(t *testing.T) {
	body, err := emailblocksrender.Render([]byte(`[{"type":"paragraph","content":[{"type":"text","text":"Hi","styles":{}}]}]`), georgia, "")
	require.NoError(t, err)

	got := emailblocksrender.AppendParagraphs(body, "First", "<b>Second</b>")

	assert.Equal(t, 3, strings.Count(got, georgiaCell))
	assert.Contains(t, got, georgiaCell+`<p style="margin:0 0 12px">First</p></td></tr>`)
	assert.Contains(t, got, georgiaCell+`<p style="margin:0 0 12px"><b>Second</b></p></td></tr>`)
	assert.Less(t, strings.Index(got, "Hi"), strings.Index(got, "First"))
	assert.Less(t, strings.Index(got, "First"), strings.Index(got, "Second"))
	assert.Less(t, strings.Index(got, "Second"), strings.Index(got, "</body>"), "inside the message")
}

// A body that is no render of the renderer has no row to take a style from: the paragraphs follow it.
func TestAppendParagraphsAfterABodyOfNoRows(t *testing.T) {
	got := emailblocksrender.AppendParagraphs("<p>Hi</p>", "Line")

	assert.Equal(t, `<p>Hi</p><p style="margin:0 0 12px">Line</p>`, got)
}

func TestAppendParagraphsOfNothingIsTheBody(t *testing.T) {
	assert.Equal(t, "<p>Hi</p>", emailblocksrender.AppendParagraphs("<p>Hi</p>"))
}

// A document checked under another root names its violations under it.
func TestCheckDocumentNamesViolationsUnderTheRoot(t *testing.T) {
	err := emailblocksrender.CheckDocument([]byte(`[{"type":"heading","props":{"level":4}}]`), "footer")

	requireRefusedAt(t, err, "footer[0].props.level")
	require.NoError(t, emailblocksrender.CheckDocument([]byte(`[{"type":"paragraph"}]`), "footer"))
}
