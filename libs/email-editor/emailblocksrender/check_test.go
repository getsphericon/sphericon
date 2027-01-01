package emailblocksrender_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocksrender"
	"github.com/getsphericon/sphericon/libs/liquid"
)

// refusedFields is what Check refused: every field it names, with its reasons.
func refusedFields(t *testing.T, err error) []emailblocksrender.Violation {
	t.Helper()
	refused, ok := errors.AsType[*emailblocksrender.ValidationError](err)
	require.Truef(t, ok, "want a *emailblocksrender.ValidationError, got %v", err)
	return refused.Fields
}

func namesOf(fields []emailblocksrender.Violation) []string {
	return lo.Map(fields, func(f emailblocksrender.Violation, _ int) string { return f.Path })
}

// requireRefusedAt is that err refuses exactly one field, named path, and returns it.
func requireRefusedAt(t *testing.T, err error, path string) emailblocksrender.Violation {
	t.Helper()
	got := refusedFields(t, err)
	require.Equal(t, []string{path}, namesOf(got))
	return got[0]
}

// requireRefused is that Check refuses the document for the reason, at the path.
func requireRefused(t *testing.T, tc refusal) {
	t.Helper()
	field := requireRefusedAt(t, emailblocksrender.Check([]byte(tc.doc), style), tc.path)
	assert.Contains(t, field.Reason, tc.reason)
}

// block is one block of a document, its content given as JSON.
type block struct {
	ID       string            `json:"id"`
	Type     string            `json:"type"`
	Props    map[string]any    `json:"props"`
	Content  []json.RawMessage `json:"content"`
	Children []block           `json:"children,omitempty"`
}

// inParagraph is a document of one paragraph, "p1", under a heading, "h1", holding the contents.
func inParagraph(contents ...string) []byte {
	raw := lo.Map(contents, func(content string, _ int) json.RawMessage { return json.RawMessage(content) })
	return lo.Must(json.Marshal([]block{{
		ID: "h1", Type: "heading", Props: map[string]any{"level": 1}, Content: []json.RawMessage{},
		Children: []block{{ID: "p1", Type: "paragraph", Props: map[string]any{}, Content: raw, Children: []block{}}},
	}}))
}

// refusal is a document Check refuses for one reason, at one place.
type refusal struct {
	name   string
	doc    string
	path   string
	reason string
}

// refusals are the reasons Check refuses a document for.
var refusals = []refusal{
	{
		"an unknown block",
		`[{"id":"b1","type":"paragraph","content":[]},{"id":"b2","type":"callout","content":[]}]`,
		"doc[1].type", `Must be one of "paragraph", "heading", "bulletListItem", "numberedListItem", "quote", "image", "divider", "button", got "callout".`,
	},
	{
		"a block without a type",
		`[{"id":"b1","content":[]}]`,
		"doc[0].type", "Missing: this is required.",
	},
	{
		"a block id that is not a string",
		`[{"id":7,"type":"paragraph"}]`,
		"doc[0].id", "Must be a string, got a number.",
	},
	{
		"an unknown inline content",
		string(inParagraph(`{"type":"mention","props":{}}`)),
		"doc[0].children[0].content[0].type", `Must be one of "text", "link", "variable", got "mention".`,
	},
	{
		"an unknown style",
		string(inParagraph(`{"type":"text","text":"x","styles":{"code":true}}`)),
		"doc[0].children[0].content[0].styles.code", `Unknown key "code". The keys here are "backgroundColor", "bold", "italic", "strike", "textColor", "underline".`,
	},
	{
		"a style set to false",
		string(inParagraph(`{"type":"text","text":"x","styles":{"bold":false}}`)),
		"doc[0].children[0].content[0].styles.bold", "Must be true, got false.",
	},
	{
		"a heading of level 4",
		`[{"id":"b1","type":"heading","props":{"level":4},"content":[]}]`,
		"doc[0].props.level", "Must be one of 1, 2, 3, got 4.",
	},
	{
		"a heading level as text",
		`[{"id":"b1","type":"heading","props":{"level":"2"},"content":[]}]`,
		"doc[0].props.level", "Must be a whole number, got a string.",
	},
	{
		"an alignment outside the four",
		`[{"id":"b1","type":"paragraph","props":{"textAlignment":"middle"},"content":[]}]`,
		"doc[0].props.textAlignment", `Must be one of "left", "center", "right", "justify", got "middle".`,
	},
	{
		"a button alignment outside the three",
		`[{"id":"b1","type":"button","props":{"text":"Go","url":"https://shop.test/","alignment":"justify"}}]`,
		"doc[0].props.alignment", `Must be one of "left", "center", "right", got "justify".`,
	},
	{
		"a block color outside the nine",
		`[{"id":"b1","type":"paragraph","props":{"textColor":"#ff0000"},"content":[]}]`,
		"doc[0].props.textColor", `Must be one of "default", "gray", "brown", "red", "orange", "yellow", "green", "blue", "purple", "pink", got "#ff0000".`,
	},
	{
		"a text color outside the nine",
		string(inParagraph(`{"type":"text","text":"x","styles":{"backgroundColor":"rgb(1, 2, 3)"}}`)),
		"doc[0].children[0].content[0].styles.backgroundColor", `Must be one of "default", "gray"`,
	},
	{
		"a prop the block does not have",
		`[{"id":"b1","type":"quote","props":{"textAlignment":"center"},"content":[]}]`,
		"doc[0].props.textAlignment", `Unknown key "textAlignment". The keys here are "backgroundColor", "textColor".`,
	},
	{
		"a javascript link",
		string(inParagraph(`{"type":"link","href":"JaVaScRiPt:alert(1)","content":[{"type":"text","text":"x","styles":{}}]}`)),
		"doc[0].children[0].content[0].href", `The address "JaVaScRiPt:alert(1)" must be an absolute URL starting with "https:", "http:", "mailto:", "tel:", or begin with a {{ variable }}.`,
	},
	{
		"a scheme hidden by a tab",
		string(inParagraph(`{"type":"link","href":"java\tscript:alert(1)","content":[]}`)),
		"doc[0].children[0].content[0].href", "holds a space, a control character",
	},
	{
		"a relative link",
		string(inParagraph(`{"type":"link","href":"/pricing","content":[]}`)),
		"doc[0].children[0].content[0].href", "must be an absolute URL",
	},
	{
		"a web link without a host",
		string(inParagraph(`{"type":"link","href":"https:pricing","content":[]}`)),
		"doc[0].children[0].content[0].href", "must be an absolute URL",
	},
	{
		"a javascript button",
		`[{"id":"b1","type":"button","props":{"text":"Go","url":"javascript:alert(1)"}}]`,
		"doc[0].props.url", "must be an absolute URL starting with",
	},
	{
		"a mailto image",
		`[{"id":"b1","type":"image","props":{"url":"mailto:a@shop.test"}}]`,
		"doc[0].props.url", `The image's address "mailto:a@shop.test" must be an absolute URL starting with "https:", "http:", or begin with a {{ variable }}.`,
	},
	{
		"a button without its address",
		`[{"id":"b1","type":"button","props":{"text":"Go"}}]`,
		"doc[0].props.url", "Missing: this is required.",
	},
	{
		"a button with an empty address",
		`[{"id":"b1","type":"button","props":{"text":"Go","url":""}}]`,
		"doc[0].props.url", "The address is empty: write the absolute URL it opens.",
	},
	{
		"a button without its text",
		`[{"id":"b1","type":"button","props":{"text":" ","url":"https://shop.test/"}}]`,
		"doc[0].props.text", "Must not be blank.",
	},
	{
		"a variable name that is not a Liquid name",
		string(inParagraph(`{"type":"variable","props":{"name":"first name"}}`)),
		"doc[0].children[0].content[0].props.name", `The variable's name "first name" is not a Liquid name`,
	},
	{
		"a variable without its props",
		string(inParagraph(`{"type":"variable"}`)),
		"doc[0].children[0].content[0].props", "Missing: this is required.",
	},
	{
		"a list start out of bounds",
		`[{"id":"b1","type":"numberedListItem","props":{"start":1e30},"content":[]}]`,
		"doc[0].props.start", "Must be at most 1073741824, got 1e30.",
	},
	{
		"a list start that is a fraction",
		`[{"id":"b1","type":"numberedListItem","props":{"start":1.5},"content":[]}]`,
		"doc[0].props.start", "Must be a whole number, got a number.",
	},
	{
		"an image width out of bounds",
		`[{"id":"b1","type":"image","props":{"url":"https://media.shop.test/a.png","previewWidth":1e30}}]`,
		"doc[0].props.previewWidth", "Must be at most 1073741824, got 1e30.",
	},
	{
		"an image width of nothing",
		`[{"id":"b1","type":"image","props":{"url":"https://media.shop.test/a.png","previewWidth":0}}]`,
		"doc[0].props.previewWidth", "Must be at least 1, got 0.",
	},
	{
		"content on a block without text",
		`[{"id":"b1","type":"divider","content":[]}]`,
		"doc[0].content", `Unknown key "content". The keys here are "children", "id", "props", "type".`,
	},
	{
		"a key a block does not have",
		`[{"id":"b1","type":"paragraph","attrs":{},"content":[]}]`,
		"doc[0].attrs", `Unknown key "attrs". The keys here are "children", "content", "id", "props", "type".`,
	},
	{
		"a link inside a link",
		string(inParagraph(`{"type":"link","href":"https://shop.test/","content":[{"type":"link","href":"https://shop.test/","content":[]}]}`)),
		"doc[0].children[0].content[0].content[0].type", `Must be "text", got "link".`,
	},
	{
		"an object for a document",
		`{"type":"doc","content":[]}`,
		"doc", "Must be an array, got an object.",
	},
	{
		"not JSON",
		`[{"type":"paragraph"`,
		"doc", "The document is not valid JSON",
	},
	{
		// JSON leaves a repeated key to the reader: one would take the first, another the last.
		"a key given twice",
		`[{"type":"heading","props":"","props":{}}]`,
		"doc", "The document is not valid JSON",
	},
}

// Each refusal names where it is, as a path into the document, and says what is allowed in words
// a person reads: the editor's Preview shows them.
func TestCheckRefusesWithThePathAndTheReason(t *testing.T) {
	for _, tc := range refusals {
		t.Run(tc.name, func(t *testing.T) { requireRefused(t, tc) })
	}
}

// Every violation is named, in the document's order and then the style's.
func TestCheckReturnsEveryViolation(t *testing.T) {
	doc := []byte(`[{"id":"b1","type":"heading","props":{"level":5},"content":[]},
		{"id":"b2","type":"paragraph","props":{},"content":[{"type":"variable","props":{"name":"a | safe"}}]},
		{"id":"b3","type":"paragraph","props":{"textColor":"teal"}},
		{"id":"b4","type":"paragraph"},{"id":"b5","type":"paragraph"},{"id":"b6","type":"paragraph"},
		{"id":"b7","type":"paragraph"},{"id":"b8","type":"paragraph"},{"id":"b9","type":"paragraph"},
		{"id":"b10","type":"paragraph"},{"id":"b11","type":"heading","props":{"level":0}}]`)

	err := emailblocksrender.Check(doc, emailblocks.Style{
		BackgroundColor: "white", TextColor: "#111827", AccentColor: "#2563eb", ButtonTextColor: "#ffffff",
		HeadingFont: "Arial", BodyFont: "Arial", ButtonRadius: 99,
	})

	got := refusedFields(t, err)
	assert.Equal(t, []string{
		"doc[0].props.level", "doc[1].content[0].props.name", "doc[2].props.textColor", "doc[10].props.level",
		"style.backgroundColor", "style.buttonRadius",
	}, namesOf(got))
}

// A style is held to the rules of the default values it is copied from, whether it comes with
// a document (Check, its fields under "style.") or alone (CheckStyle, as a default style holds its
// fields: each under its own name).
func TestCheckRefusesAStyleOutsideTheDefaultStylesRules(t *testing.T) {
	for name, check := range map[string]struct {
		prefix string
		call   func(emailblocks.Style) error
	}{
		"with a document":        {"style.", func(s emailblocks.Style) error { return emailblocksrender.Check([]byte(`[]`), s) }},
		"alone":                  {"", func(s emailblocks.Style) error { return emailblocksrender.CheckStyle(s, "") }},
		"message without blocks": {"style.", func(s emailblocks.Style) error { return emailblocksrender.CheckStyle(s, "style") }},
	} {
		for _, tc := range styleRefusals {
			t.Run(name+"/"+tc.name, func(t *testing.T) {
				s := style
				tc.style(&s)

				field := requireRefusedAt(t, check.call(s), check.prefix+tc.field)

				assert.Equal(t, tc.reason, field.Reason)
			})
		}
	}
}

func TestCheckStyleTakesTheDefaultStyle(t *testing.T) {
	err := emailblocksrender.CheckStyle(style, "")

	require.NoError(t, err)
}

// fontReason is the refusal of a font that is not a CSS font-family list of web-safe families.
const fontReason = `A font is a CSS font-family list of web-safe families, such as "Arial, Helvetica, sans-serif": letters, digits, spaces, commas and hyphens`

// styleRefusals are styles Check refuses for one field.
var styleRefusals = []struct {
	name   string
	style  func(*emailblocks.Style)
	field  string
	reason string
}{
	{"a color by name", func(s *emailblocks.Style) { s.AccentColor = "blue" }, "accentColor", `A color is written #rrggbb, got "blue".`},
	{"a short hex color", func(s *emailblocks.Style) { s.TextColor = "#fff" }, "textColor", `A color is written #rrggbb, got "#fff".`},
	{"an empty color", func(s *emailblocks.Style) { s.ButtonTextColor = "" }, "buttonTextColor", `A color is written #rrggbb, got "".`},
	{"a font with a quote", func(s *emailblocks.Style) { s.HeadingFont = `"Comic Sans", cursive` }, "headingFont", fontReason + `, got "\"Comic Sans\", cursive".`},
	{"a font that ends the style", func(s *emailblocks.Style) { s.BodyFont = "Arial;background:url(x)" }, "bodyFont", fontReason + `, got "Arial;background:url(x)".`},
	{"a font too long", func(s *emailblocks.Style) { s.BodyFont = strings.Repeat("Arial, ", 40) + "serif" }, "bodyFont", "Must be at most 200 characters, got 285."},
	{"a negative radius", func(s *emailblocks.Style) { s.ButtonRadius = -1 }, "buttonRadius", "Must be at least 0, got -1."},
	{"a radius over the bound", func(s *emailblocks.Style) { s.ButtonRadius = 33 }, "buttonRadius", "Must be at most 32, got 33."},
}

// A document is held to its limits: its size, its depth and its count of nodes.
func TestCheckHoldsTheDocumentToTheLimits(t *testing.T) {
	paragraph := `{"type":"paragraph","content":[{"type":"text","text":"x","styles":{}}]}`
	nestedDoc := func(depth int) string {
		type nested struct {
			Type     string   `json:"type"`
			Children []nested `json:"children"`
		}
		doc := []nested{}
		for range depth {
			doc = []nested{{Type: "paragraph", Children: doc}}
		}
		return string(lo.Must(json.Marshal(doc)))
	}
	cases := []refusal{
		{"too large", string(placed(t, textPlaces["a text"].doc, strings.Repeat("a", 300<<10))), "doc", "bytes and the limit is"},
		{"too deep", nestedDoc(30), "doc" + strings.Repeat("[0].children", 24) + "[0]", "nests deeper than 24 levels"},
		{"too many nodes", "[" + strings.Repeat(paragraph+",", 1600) + paragraph + "]", "doc", "more than 3000 blocks and inline content"},
		{"absurdly deep JSON", strings.Repeat("[", 100000), "doc", "not valid JSON"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { requireRefused(t, tc) })
	}
}

// A document as the editor stores it may leave out what BlockNote fills in: an id, props, content
// and children.
func TestCheckTakesTheDefaultsBlockNoteFillsIn(t *testing.T) {
	err := emailblocksrender.Check([]byte(`[{"type":"paragraph"},{"type":"heading","content":[{"type":"text","text":"Hi"}]},{"type":"divider"}]`), style)

	require.NoError(t, err)
}

// A link or a button may hold Liquid, which runs at send: in its query, or as its whole address.
func TestCheckTakesLiquidInAnAddress(t *testing.T) {
	doc := inParagraph(`{"type":"link","href":"https://shop.test/?ref={{ email | url_encode }}","content":[]}`,
		`{"type":"link","href":"{{ cta_url }}","content":[]}`, `{"type":"link","href":"mailto:help@shop.test","content":[]}`,
		`{"type":"variable","props":{"name":"event.properties.plan-name"}}`)

	err := emailblocksrender.Check(doc, style)

	require.NoError(t, err)
}

// A variable's name is one the Liquid engine reads as a variable.
func TestAVariableNameTheCheckTakesIsOneLiquidReads(t *testing.T) {
	for _, name := range []string{"first_name", "event.action", "awaited.signup.action", "event.properties.plan-name", "_x"} {
		t.Run(name, func(t *testing.T) {
			doc := inParagraph(string(lo.Must(json.Marshal(map[string]any{"type": "variable", "props": map[string]any{"name": name}}))))
			require.NoError(t, emailblocksrender.Check(doc, style))

			out, err := liquid.Render("{{ "+name+" }}", map[string]any{})

			require.NoError(t, err)
			assert.Empty(t, out)
		})
	}
}

// An address is taken or refused as ../editor/sendableAddress.ts says on the same table.
func TestCheckTakesTheAddressesOfTheSharedTable(t *testing.T) {
	raw, err := os.ReadFile("testdata/addresses.json")
	require.NoError(t, err)
	var table struct {
		Cases []struct {
			Name    string `json:"name"`
			Kind    string `json:"kind"`
			Address string `json:"address"`
			OK      bool   `json:"ok"`
		} `json:"cases"`
	}
	require.NoError(t, json.Unmarshal(raw, &table))
	require.NotEmpty(t, table.Cases)
	for _, c := range table.Cases {
		t.Run(c.Name, func(t *testing.T) {
			err := emailblocksrender.Check(documentWithAddress(c.Kind, c.Address), style)

			assert.Equal(t, c.OK, err == nil, "refused as %v", err)
		})
	}
}

// documentWithAddress is a document of one link, or of one image, at the address.
func documentWithAddress(kind, address string) []byte {
	if kind == "image" {
		return lo.Must(json.Marshal([]map[string]any{{"id": "b1", "type": "image", "props": map[string]any{"url": address}}}))
	}
	return inParagraph(string(lo.Must(json.Marshal(map[string]any{"type": "link", "href": address, "content": []any{}}))))
}

// Every text of a document: where a variable is inserted instead of Liquid typed in (ADR 0391).
var textPlaces = map[string]struct{ doc, path string }{
	"a text":          {`[{"type":"paragraph","content":[{"type":"text","text":%s,"styles":{}}]}]`, "doc[0].content[0].text"},
	"a link's text":   {`[{"type":"paragraph","content":[{"type":"link","href":"https://shop.test","content":[{"type":"text","text":%s}]}]}]`, "doc[0].content[0].content[0].text"},
	"a button's text": {`[{"type":"button","props":{"text":%s,"url":"https://shop.test"}}]`, "doc[0].props.text"},
	"an image's alt":  {`[{"type":"image","props":{"name":%s,"url":"https://shop.test/a.png"}}]`, "doc[0].props.name"},
	"a caption":       {`[{"type":"image","props":{"caption":%s,"url":"https://shop.test/a.png"}}]`, "doc[0].props.caption"},
}

// placed is a document with the value, as a JSON string, at the place of template.
func placed(t *testing.T, template, value string) []byte {
	t.Helper()
	quoted, err := json.Marshal(value)
	require.NoError(t, err)
	return fmt.Appendf(nil, template, quoted)
}

func TestCheckRefusesLiquidTypedInAText(t *testing.T) {
	for name, place := range textPlaces {
		for _, typed := range []string{"Hi {{ first_name }}", "{% if a %}", "50 {{ off"} {
			t.Run(name+" "+typed, func(t *testing.T) {
				err := emailblocksrender.Check(placed(t, place.doc, typed), style)

				field := requireRefusedAt(t, err, place.path)
				assert.Contains(t, field.Reason, "insert a variable instead")
			})
		}
	}
}

func TestCheckTakesASingleBraceOrPercentInAText(t *testing.T) {
	for name, place := range textPlaces {
		t.Run(name, func(t *testing.T) {
			err := emailblocksrender.Check(placed(t, place.doc, "{ 50% off } {"), style)

			require.NoError(t, err)
		})
	}
}

// variableWith is a paragraph of one variable with the fallback.
const variableWith = `[{"type":"paragraph","content":[{"type":"variable","props":{"name":"first_name","fallback":%s}}]}]`

// A fallback is written into a Liquid string, where a backslash escapes what follows it.
func TestCheckRefusesAFallbackLiquidCannotWrite(t *testing.T) {
	for name, fallback := range map[string]string{
		"a double quote": `say "you"`, "an opening brace": "{you", "a closing brace": "you}",
		"a line feed": "a\nb", "a backslash": `C:\new`, "a carriage return": "a\rb", "too long": strings.Repeat("a", 201),
	} {
		t.Run(name, func(t *testing.T) {
			err := emailblocksrender.Check(placed(t, variableWith, fallback), style)

			requireRefusedAt(t, err, "doc[0].content[0].props.fallback")
		})
	}
}

// The editor offers a property by the same rule for a variable's name, so both hold to one file.
func TestCheckTakesTheVariableNamesTheEditorOffers(t *testing.T) {
	raw, err := os.ReadFile("testdata/variableNames.json")
	require.NoError(t, err)
	var cases []struct {
		Name  string `json:"name"`
		Valid bool   `json:"valid"`
	}
	require.NoError(t, json.Unmarshal(raw, &cases))

	for _, c := range cases {
		err := emailblocksrender.Check(placed(t, `[{"type":"paragraph","content":[{"type":"variable","props":{"name":%s}}]}]`, c.Name), style)

		assert.Equal(t, c.Valid, err == nil, "%q: %v", c.Name, err)
	}
}
