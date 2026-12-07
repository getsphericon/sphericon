package emailblocks_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/emailblocks"
	"github.com/getsphericon/sphericon/internal/kernel/liquid"
)

// violations is what Check refused, or nil.
func violations(t *testing.T, err error) []emailblocks.Violation {
	t.Helper()
	invalid, ok := errors.AsType[*emailblocks.InvalidError](err)
	require.Truef(t, ok, "want an *InvalidError, got %v", err)
	return invalid.Violations
}

// inParagraph is a document of one paragraph, "p1", under a heading, "h1", holding content.
func inParagraph(content string) []byte {
	return []byte(`[{"id":"h1","type":"heading","props":{"level":1},"content":[],"children":[` +
		`{"id":"p1","type":"paragraph","props":{},"content":[` + content + `],"children":[]}]}]`)
}

// refusal is a document Check refuses for one reason, at one place.
type refusal struct {
	name    string
	doc     string
	path    string
	blockID string
	reason  string
}

// refusals are the reasons Check refuses a document for.
var refusals = []refusal{
	{
		"an unknown block",
		`[{"id":"b1","type":"paragraph","content":[]},{"id":"b2","type":"callout","content":[]}]`,
		"doc[1].type", "b2", `Unknown block type "callout". Use one of "paragraph", "heading"`,
	},
	{
		"an unknown inline content",
		string(inParagraph(`{"type":"mention","props":{}}`)),
		"doc[0].children[0].content[0].type", "p1", `Unknown inline content type "mention" here. Use one of "text", "link", "variable"`,
	},
	{
		"an unknown style",
		string(inParagraph(`{"type":"text","text":"x","styles":{"code":true}}`)),
		"doc[0].children[0].content[0].styles.code", "p1", `Unknown style "code". Use one of "bold"`,
	},
	{
		"a heading of level 4",
		`[{"id":"b1","type":"heading","props":{"level":4},"content":[]}]`,
		"doc[0].props.level", "b1", `The prop "level" must be one of 1, 2, 3, got 4.`,
	},
	{
		"a heading level as text",
		`[{"id":"b1","type":"heading","props":{"level":"2"},"content":[]}]`,
		"doc[0].props.level", "b1", `The prop "level" must be a number, got "2".`,
	},
	{
		"an alignment outside the four",
		`[{"id":"b1","type":"paragraph","props":{"textAlignment":"middle"},"content":[]}]`,
		"doc[0].props.textAlignment", "b1", `must be one of "left", "center", "right", "justify", got "middle"`,
	},
	{
		"a button alignment outside the three",
		`[{"id":"b1","type":"button","props":{"text":"Go","url":"https://shop.test/","alignment":"justify"}}]`,
		"doc[0].props.alignment", "b1", `must be one of "left", "center", "right", got "justify"`,
	},
	{
		"a block color outside the nine",
		`[{"id":"b1","type":"paragraph","props":{"textColor":"#ff0000"},"content":[]}]`,
		"doc[0].props.textColor", "b1", `must be one of "default", "gray", "brown", "red", "orange", "yellow", "green", "blue", "purple", "pink", got "#ff0000"`,
	},
	{
		"a text color outside the nine",
		string(inParagraph(`{"type":"text","text":"x","styles":{"backgroundColor":"rgb(1, 2, 3)"}}`)),
		"doc[0].children[0].content[0].styles.backgroundColor", "p1", `The style "backgroundColor" must be one of "default", "gray"`,
	},
	{
		"a prop the block does not have",
		`[{"id":"b1","type":"quote","props":{"textAlignment":"center"},"content":[]}]`,
		"doc[0].props.textAlignment", "b1", `A quote block has no prop "textAlignment". Its props are "backgroundColor", "textColor".`,
	},
	{
		"a javascript link",
		string(inParagraph(`{"type":"link","href":"JaVaScRiPt:alert(1)","content":[{"type":"text","text":"x","styles":{}}]}`)),
		"doc[0].children[0].content[0].href", "p1", `must be an absolute URL starting with "https:", "http:", "mailto:", "tel:"`,
	},
	{
		"a scheme hidden by a tab",
		string(inParagraph(`{"type":"link","href":"java\tscript:alert(1)","content":[]}`)),
		"doc[0].children[0].content[0].href", "p1", "holds a space, a control character",
	},
	{
		"a relative link",
		string(inParagraph(`{"type":"link","href":"/pricing","content":[]}`)),
		"doc[0].children[0].content[0].href", "p1", "must be an absolute URL",
	},
	{
		"a web link without a host",
		string(inParagraph(`{"type":"link","href":"https:pricing","content":[]}`)),
		"doc[0].children[0].content[0].href", "p1", "must be an absolute URL",
	},
	{
		"a javascript button",
		`[{"id":"b1","type":"button","props":{"text":"Go","url":"javascript:alert(1)"}}]`,
		"doc[0].props.url", "b1", "must be an absolute URL starting with",
	},
	{
		"a mailto image",
		`[{"id":"b1","type":"image","props":{"url":"mailto:a@shop.test"}}]`,
		"doc[0].props.url", "b1", `An image's address "mailto:a@shop.test" must be an absolute URL starting with "https:", "http:"`,
	},
	{
		"a button without its address",
		`[{"id":"b1","type":"button","props":{"text":"Go"}}]`,
		"doc[0].props.url", "b1", `A button block needs its "url", not empty.`,
	},
	{
		"a button without its text",
		`[{"id":"b1","type":"button","props":{"text":" ","url":"https://shop.test/"}}]`,
		"doc[0].props.text", "b1", `A button block needs its "text", not empty.`,
	},
	{
		"a variable name that is not a Liquid name",
		string(inParagraph(`{"type":"variable","props":{"name":"first name"}}`)),
		"doc[0].children[0].content[0].props.name", "p1", "is not a Liquid name",
	},
	{
		"a variable without its name",
		string(inParagraph(`{"type":"variable"}`)),
		"doc[0].children[0].content[0].props.name", "p1", `A variable needs its "name", not empty.`,
	},
	{
		"a list start out of bounds",
		`[{"id":"b1","type":"numberedListItem","props":{"start":1e30},"content":[]}]`,
		"doc[0].props.start", "b1", `The prop "start" must be a whole number from 1 to 1073741824, got 1e30.`,
	},
	{
		"an image width out of bounds",
		`[{"id":"b1","type":"image","props":{"url":"https://media.shop.test/a.png","previewWidth":1e30}}]`,
		"doc[0].props.previewWidth", "b1", `The prop "previewWidth" must be a number from 1 to 1073741824, got 1e30.`,
	},
	{
		"an image width of nothing",
		`[{"id":"b1","type":"image","props":{"url":"https://media.shop.test/a.png","previewWidth":0}}]`,
		"doc[0].props.previewWidth", "b1", `must be a number from 1 to`,
	},
	{
		"content on a block without text",
		`[{"id":"b1","type":"divider","content":[]}]`,
		"doc[0].content", "b1", "A divider block has no content",
	},
	{
		"a key a block does not have",
		`[{"id":"b1","type":"paragraph","attrs":{},"content":[]}]`,
		"doc[0].attrs", "b1", `A block has no "attrs".`,
	},
	{
		"a link inside a link",
		string(inParagraph(`{"type":"link","href":"https://shop.test/","content":[{"type":"link","href":"https://shop.test/","content":[]}]}`)),
		"doc[0].children[0].content[0].content[0].type", "p1", `Use one of "text".`,
	},
	{
		"a container-shaped document",
		`{"type":"doc","content":[]}`,
		"doc", "", "The document must be an array of blocks",
	},
	{
		"not JSON",
		`[{"type":"paragraph"`,
		"doc", "", "The document is not valid JSON",
	},
}

// Each refusal names where it is, as a path into the document and the id of its block, and says
// what is allowed.
func TestCheckRefusesWithThePathAndTheReason(t *testing.T) {
	for _, tc := range refusals {
		t.Run(tc.name, func(t *testing.T) {
			err := emailblocks.Check([]byte(tc.doc), style)

			require.ErrorIs(t, err, emailblocks.ErrInvalid)
			got := violations(t, err)
			require.Equal(t, []string{tc.path}, lo.Map(got, func(v emailblocks.Violation, _ int) string { return v.Path }))
			assert.Equal(t, tc.blockID, got[0].BlockID)
			assert.Contains(t, got[0].Reason, tc.reason)
		})
	}
}

func TestCheckReturnsEveryViolation(t *testing.T) {
	doc := []byte(`[{"id":"b1","type":"heading","props":{"level":5},"content":[]},` +
		`{"id":"b2","type":"paragraph","props":{},"content":[{"type":"variable","props":{"name":"a | safe"}}]}]`)

	err := emailblocks.Check(doc, emailblocks.Style{
		BackgroundColor: "white", TextColor: "#111827", AccentColor: "#2563eb", ButtonTextColor: "#ffffff",
		HeadingFont: "Arial", BodyFont: "Arial", ButtonRadius: 99,
	})

	got := violations(t, err)
	assert.Equal(t, []string{"doc[0].props.level", "doc[1].content[0].props.name", "style.backgroundColor", "style.buttonRadius"},
		lo.Map(got, func(v emailblocks.Violation, _ int) string { return v.Path }))
}

// A style is held to the rules of the Brand kit's values it is copied from.
func TestCheckRefusesAStyleOutsideTheBrandKitsRules(t *testing.T) {
	for _, tc := range styleRefusals {
		t.Run(tc.name, func(t *testing.T) {
			s := style
			tc.style(&s)

			err := emailblocks.Check([]byte(`[]`), s)

			got := violations(t, err)
			assert.Equal(t, []string{tc.path}, lo.Map(got, func(v emailblocks.Violation, _ int) string { return v.Path }))
		})
	}
}

// styleRefusals are styles Check refuses for one field.
var styleRefusals = []struct {
	name  string
	style func(*emailblocks.Style)
	path  string
}{
	{"a color by name", func(s *emailblocks.Style) { s.AccentColor = "blue" }, "style.accentColor"},
	{"a short hex color", func(s *emailblocks.Style) { s.TextColor = "#fff" }, "style.textColor"},
	{"an empty color", func(s *emailblocks.Style) { s.ButtonTextColor = "" }, "style.buttonTextColor"},
	{"a font with a quote", func(s *emailblocks.Style) { s.HeadingFont = `"Comic Sans", cursive` }, "style.headingFont"},
	{"a font that ends the style", func(s *emailblocks.Style) { s.BodyFont = "Arial;background:url(x)" }, "style.bodyFont"},
	{"a font too long", func(s *emailblocks.Style) { s.BodyFont = strings.Repeat("Arial, ", 40) + "serif" }, "style.bodyFont"},
	{"a negative radius", func(s *emailblocks.Style) { s.ButtonRadius = -1 }, "style.buttonRadius"},
	{"a radius over the bound", func(s *emailblocks.Style) { s.ButtonRadius = 33 }, "style.buttonRadius"},
}

// The limits are the document module's: its size, its depth and its count of nodes.
func TestCheckHoldsTheDocumentToTheLimits(t *testing.T) {
	paragraph := `{"type":"paragraph","content":[{"type":"text","text":"x","styles":{}}]}`
	nestedDoc := func(depth int) string {
		return strings.Repeat(`[{"type":"paragraph","children":`, depth) + "[]" + strings.Repeat("}]", depth)
	}
	cases := []struct {
		name   string
		doc    string
		path   string
		reason string
	}{
		{"too large", `[{"type":"paragraph","content":[{"type":"text","text":"` + strings.Repeat("a", 300<<10) + `"}]}]`, "doc", "bytes and the limit is"},
		{"too deep", nestedDoc(30), "doc" + strings.Repeat("[0].children", 24) + "[0]", "nests deeper than 24 levels"},
		{"too many nodes", "[" + strings.Repeat(paragraph+",", 1600) + paragraph + "]", "doc", "more than 3000 blocks and inline content"},
		{"absurdly deep JSON", strings.Repeat("[", 100000), "doc", "not valid JSON"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := emailblocks.Check([]byte(tc.doc), style)

			got := violations(t, err)
			require.Equal(t, []string{tc.path}, lo.Map(got, func(v emailblocks.Violation, _ int) string { return v.Path }))
			assert.Contains(t, got[0].Reason, tc.reason)
		})
	}
}

// A document as the editor stores it may leave out what BlockNote fills in: an id, props, content
// and children.
func TestCheckTakesTheDefaultsBlockNoteFillsIn(t *testing.T) {
	err := emailblocks.Check([]byte(`[{"type":"paragraph"},{"type":"heading","content":[{"type":"text","text":"Hi"}]},{"type":"divider"}]`), style)

	require.NoError(t, err)
}

// A link or a button may hold Liquid, which runs at send: in its query, or as its whole address.
func TestCheckTakesLiquidInAnAddress(t *testing.T) {
	doc := inParagraph(`{"type":"link","href":"https://shop.test/?ref={{ email | url_encode }}","content":[]},` +
		`{"type":"link","href":"{{ cta_url }}","content":[]},{"type":"link","href":"mailto:help@shop.test","content":[]},` +
		`{"type":"variable","props":{"name":"event.properties.plan-name"}}`)

	err := emailblocks.Check(doc, style)

	require.NoError(t, err)
}

// A variable's name is one the Liquid engine reads as a variable.
func TestAVariableNameTheCheckTakesIsOneLiquidReads(t *testing.T) {
	for _, name := range []string{"first_name", "event.action", "awaited.signup.action", "event.properties.plan-name", "_x"} {
		t.Run(name, func(t *testing.T) {
			doc := inParagraph(`{"type":"variable","props":{"name":"` + name + `"}}`)
			require.NoError(t, emailblocks.Check(doc, style))

			out, err := liquid.Render("{{ "+name+" }}", map[string]any{})

			require.NoError(t, err)
			assert.Empty(t, out)
		})
	}
}
