package emailblocks_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/emailblocks"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
)

// used is what a document holds: its block types, inline content types and styles.
type used struct {
	blocks, inline, styles []string
}

type goldenBlock struct {
	Type     string         `json:"type"`
	Content  []goldenInline `json:"content"`
	Children []goldenBlock  `json:"children"`
}

type goldenInline struct {
	Type    string         `json:"type"`
	Styles  map[string]any `json:"styles"`
	Content []goldenInline `json:"content"`
}

func (u *used) addBlocks(blocks []goldenBlock) {
	for _, b := range blocks {
		u.blocks = append(u.blocks, b.Type)
		u.addInline(b.Content)
		u.addBlocks(b.Children)
	}
}

func (u *used) addInline(content []goldenInline) {
	for _, in := range content {
		u.inline = append(u.inline, in.Type)
		for name := range in.Styles {
			u.styles = append(u.styles, name)
		}
		u.addInline(in.Content)
	}
}

// nested reports whether some block of the document has a child.
func nested(blocks []goldenBlock) bool {
	return slices.ContainsFunc(blocks, func(b goldenBlock) bool { return len(b.Children) > 0 })
}

// The golden document is where a new Email block is first rendered: one the schema has and the
// golden document lacks would ship unrendered and unread.
func TestTheGoldenDocumentHoldsEveryTypeOfTheSchema(t *testing.T) {
	doc := readGolden(t)
	var blocks []goldenBlock
	require.NoError(t, json.Unmarshal(doc, &blocks))
	var u used
	u.addBlocks(blocks)
	spec := emailblocks.Schema()

	assert.ElementsMatch(t, lo.Map(spec.Blocks, func(b emailblocks.BlockSpec, _ int) string { return b.Type }), lo.Uniq(u.blocks))
	assert.ElementsMatch(t, lo.Map(spec.Inline, func(in emailblocks.InlineSpec, _ int) string { return in.Type }), lo.Uniq(u.inline))
	assert.ElementsMatch(t, lo.Map(spec.Styles, func(s emailblocks.StyleSpec, _ int) string { return s.Name }), lo.Uniq(u.styles))
	assert.True(t, nested(blocks), "the golden document has a block with a child")
}

func TestTheGoldenDocumentPassesTheCheck(t *testing.T) {
	doc := readGolden(t)

	err := emailblocks.Check(doc, style)

	require.NoError(t, err)
}

// The preview text is the body's preheader as the lint reads it: hidden, first, and no hidden text
// of the message.
func TestThePreviewTextIsTheBodysPreheader(t *testing.T) {
	doc := readGolden(t)
	body, err := emailblocks.Render(doc, style, "Our spring sale starts today")
	require.NoError(t, err)

	report := emailrender.Lint(emailrender.Message{Subject: "Spring", Body: body})
	require.NoError(t, report.Error)
	codes := lo.Map(report.Warnings, func(f emailrender.Finding, _ int) emailrender.Code { return f.Code })
	assert.NotContains(t, codes, emailrender.CodeHiddenText)
	text := emailrender.FinalHTMLToText(body)
	assert.NotContains(t, text, "Our spring sale starts today", "the preheader is left out of the text part")
	assert.Contains(t, text, "Welcome to Acme")
}

func TestABodyWithoutPreviewTextHasNoHiddenElement(t *testing.T) {
	body, err := emailblocks.Render([]byte(`[{"type":"paragraph","content":[{"type":"text","text":"Hello","styles":{}}]}]`), style, "")
	require.NoError(t, err)

	assert.NotContains(t, body, "display:none")
}
