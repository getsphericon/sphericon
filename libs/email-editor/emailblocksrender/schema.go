package emailblocksrender

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"

	"github.com/getsphericon/sphericon/libs/email-editor/emailblocksrenderbounds"
)

// The schema of the Email blocks (ADR 0218), as the one JSON Schema (draft 2020-12) of a document
// and the one of a message's style: the blocks, inline content and styles the editor's BlockNote
// schema is made of, with the props BlockNote 0.59.0 stores for each and the values a prop may take.
// Check validates a write by these schemas, and Describe gives the same ones to whoever writes, so
// the two cannot drift; Render reads the same names. A change of the pinned BlockNote version that
// changes a prop shows here first, in the golden document's test.

// The names of the blocks, inline content and styles the render singles out.
const (
	blockParagraph  = "paragraph"
	blockHeading    = "heading"
	blockBullet     = "bulletListItem"
	blockNumbered   = "numberedListItem"
	blockQuote      = "quote"
	blockImage      = "image"
	blockDivider    = "divider"
	blockButton     = "button"
	inlineText      = "text"
	inlineLink      = "link"
	inlineVariable  = "variable"
	defaultColor    = "default"
	alignLeft       = "left"
	styleBold       = "bold"
	styleItalic     = "italic"
	styleUnderline  = "underline"
	styleStrike     = "strike"
	styleTextColor  = "textColor"
	styleBackground = "backgroundColor"
)

// The keys of the objects of a document.
const (
	keyID       = "id"
	keyType     = "type"
	keyProps    = "props"
	keyContent  = "content"
	keyChildren = "children"
	keyText     = "text"
	keyStyles   = "styles"
	keyHref     = "href"
)

// The props of a variable.
const (
	propName     = "name"
	propFallback = "fallback"
)

// The formats of the string props a JSON Schema has no word for: Check registers each
// (formats.go), and Describe explains them in the props' descriptions and the rules.
const (
	// formatLinkURL is the address of a link or a button: an absolute URL of one of linkSchemes,
	// or one that begins with a Liquid output tag ({{ cta_url }}). It is written into the HTML as
	// it is, so Liquid in it runs at send.
	formatLinkURL = "link-url"
	// formatImageURL is the address of an image: an absolute URL of one of imageSchemes, or one that
	// begins with a Liquid output tag. Empty is an image not chosen yet, which renders nothing.
	formatImageURL = "image-url"
	// formatVariableName is the name of a variable: a Liquid variable, variableNamePattern.
	formatVariableName = "variable-name"
	// formatVariableFallback is the text a variable shows a recipient who has no value, written into
	// a Liquid string.
	formatVariableFallback = "variable-fallback"
	// formatEmailText is a text of the document: it holds no Liquid (ADR 0391).
	formatEmailText = "email-text"
)

// notBlank is the pattern of a string prop the block cannot do without, though BlockNote's default
// for it is empty: a button's text.
const notBlank = `\S`

// The URL schemes a link, a button and an image may use.
var (
	linkSchemes  = []string{"https", "http", "mailto", "tel"}
	imageSchemes = []string{"https", "http"}
)

// The names of the definitions of the document's schema.
const (
	defBlock      = "block"
	defInline     = "inline"
	defLinkInline = "link.inline"
	defStyles     = "styles"
)

// The JSON types of the schemas.
const (
	jsonString  = "string"
	jsonNumber  = "number"
	jsonInteger = "integer"
	jsonBoolean = "boolean"
	jsonObject  = "object"
	jsonArray   = "array"
)

const jsonSchemaDialect = "https://json-schema.org/draft/2020-12/schema"

// maxListStart and maxImageWidth bound a list's start and an image's width in pixels.
const (
	maxListStart  = 1 << 30
	maxImageWidth = 1 << 30
)

// Color is one of BlockNote's named colors with its default values, the ones an email shows: the
// light ones, since an email is light only.
type Color struct {
	Name       string
	Text       string
	Background string
}

// colors are BlockNote's named colors with their values (COLORS_DEFAULT of @blocknote/core 0.59.0).
var colors = []Color{
	{Name: "gray", Text: "#676767", Background: "#e8e8e8"},
	{Name: "brown", Text: "#7b5540", Background: "#f1e5df"},
	{Name: "red", Text: "#994a37", Background: "#ffdfd6"},
	{Name: "orange", Text: "#8f5509", Background: "#fbe3cd"},
	{Name: "yellow", Text: "#796300", Background: "#f0e8cb"},
	{Name: "green", Text: "#48722d", Background: "#ddeed4"},
	{Name: "blue", Text: "#006d9a", Background: "#cfedff"},
	{Name: "purple", Text: "#6f549a", Background: "#ece2ff"},
	{Name: "pink", Text: "#904873", Background: "#fddeee"},
}

// colorNamed is each named color by its name.
var colorNamed = func() map[string]Color {
	byName := make(map[string]Color, len(colors))
	for _, c := range colors {
		byName[c.Name] = c
	}
	return byName
}()

// property is one property of an object schema, in the order the schema lists it.
type property struct {
	name   string
	schema *jsonschema.Schema
}

// documentSchema is the JSON Schema of a document: an array of blocks.
func documentSchema() *jsonschema.Schema {
	colorValues := make([]any, 0, 1+len(colors))
	colorValues = append(colorValues, defaultColor)
	for _, c := range colors {
		colorValues = append(colorValues, c.Name)
	}
	textColor := property{"textColor", enum(jsonString, defaultColor, colorValues...)}
	backgroundColor := property{"backgroundColor", enum(jsonString, defaultColor, colorValues...)}
	textAlignment := property{"textAlignment", enum(jsonString, alignLeft, alignLeft, "center", "right", "justify")}
	defs := map[string]*jsonschema.Schema{}
	// A block's text says whether it holds inline content; its required props are those it cannot
	// do without, though BlockNote's default for them is empty (a button's text and address).
	blocks := []struct {
		name     string
		text     bool
		required []string
		props    []property
	}{
		{blockParagraph, true, nil, []property{backgroundColor, textColor, textAlignment}},
		{blockHeading, true, nil, []property{backgroundColor, textColor, textAlignment, {"level", enum(jsonInteger, 1, 1, 2, 3)}}},
		{blockBullet, true, nil, []property{backgroundColor, textColor, textAlignment}},
		{blockNumbered, true, nil, []property{backgroundColor, textColor, textAlignment, {"start", between(jsonInteger, 1, maxListStart)}}},
		{blockQuote, true, nil, []property{backgroundColor, textColor}},
		{blockImage, false, nil, []property{
			textAlignment,
			backgroundColor,
			{"name", withDefault(emailText(), "")},
			{"url", withDefault(&jsonschema.Schema{Type: jsonString, Format: formatImageURL, Description: urlDescription(formatImageURL)}, "")},
			{"caption", withDefault(emailText(), "")},
			// Stored images can carry showPreview. The editor now omits it and always shows the image.
			{"showPreview", withDefault(&jsonschema.Schema{Type: jsonBoolean}, true)},
			{"previewWidth", between(jsonNumber, 1, maxImageWidth)},
		}},
		{blockDivider, false, nil, nil},
		{blockButton, false, []string{"text", "url"}, []property{
			{"text", &jsonschema.Schema{Type: jsonString, Pattern: notBlank, Format: formatEmailText, Description: "The button's text, not blank."}},
			{"url", &jsonschema.Schema{Type: jsonString, Format: formatLinkURL, Description: urlDescription(formatLinkURL)}},
			{"alignment", enum(jsonString, "center", alignLeft, "center", "right")},
		}},
	}
	blockTypes := make([]string, len(blocks))
	for i, b := range blocks {
		blockTypes[i] = b.name
		defs[defBlock+"."+b.name] = blockSchema(b.name, b.text, b.required, b.props)
	}
	defs[defBlock] = discriminated(defBlock, blockTypes)

	defs[defInline+"."+inlineText] = object([]string{keyType, keyText},
		property{keyType, constant(inlineText)},
		property{keyText, emailText()},
		property{keyStyles, ref(defStyles)})
	defs[defInline+"."+inlineLink] = object([]string{keyType, keyHref, keyContent},
		property{keyType, constant(inlineLink)},
		property{keyHref, &jsonschema.Schema{Type: jsonString, Format: formatLinkURL, Description: urlDescription(formatLinkURL)}},
		property{keyContent, &jsonschema.Schema{Type: jsonArray, Items: ref(defLinkInline)}})
	defs[defInline+"."+inlineVariable] = object([]string{keyType, keyProps},
		property{keyType, constant(inlineVariable)},
		property{keyProps, object([]string{propName},
			property{propName, &jsonschema.Schema{
				Type: jsonString, Format: formatVariableName,
				Description: "A Liquid variable: a name such as first_name or a dotted path such as event.action, letters, digits, _ and - only.",
			}},
			property{propFallback, withDefault(&jsonschema.Schema{
				Type: jsonString, Format: formatVariableFallback, MaxLength: new(emailblocksrenderbounds.VariableFallbackMaxLength),
				Description: "What a recipient who has no value reads, such as there; empty shows nothing. No double quote, backslash, brace or line break.",
			}, "")})})
	defs[defInline] = discriminated(defInline, []string{inlineText, inlineLink, inlineVariable})
	// A link holds text only: no link inside a link, no variable in its text.
	defs[defLinkInline] = discriminated(defInline, []string{inlineText})

	set := func() *jsonschema.Schema { return &jsonschema.Schema{Type: jsonBoolean, Const: new(any(true))} }
	defs[defStyles] = object(nil,
		property{styleBold, set()},
		property{styleItalic, set()},
		property{styleUnderline, set()},
		property{styleStrike, set()},
		property{styleTextColor, &jsonschema.Schema{Type: jsonString, Enum: colorValues}},
		property{styleBackground, &jsonschema.Schema{Type: jsonString, Enum: colorValues}})

	return &jsonschema.Schema{
		Schema:      jsonSchemaDialect,
		Title:       "Email document",
		Description: "BlockNote's Block[] restricted to the Email blocks (ADR 0218).",
		Type:        jsonArray,
		Items:       ref(defBlock),
		Defs:        defs,
	}
}

// blockSchema is a block of the type: its id, type, props, children and, on a block of text, its
// content of inline content. A block with a prop it cannot do without requires its props.
func blockSchema(name string, text bool, requiredProps []string, props []property) *jsonschema.Schema {
	propsSchema := object(requiredProps, props...)
	required := []string{keyType}
	if len(requiredProps) > 0 {
		required = append(required, keyProps)
	}
	properties := []property{
		{keyID, &jsonschema.Schema{Type: jsonString}},
		{keyType, constant(name)},
		{keyProps, propsSchema},
	}
	if text {
		properties = append(properties, property{keyContent, &jsonschema.Schema{Type: jsonArray, Items: ref(defInline)}})
	}
	properties = append(properties, property{keyChildren, &jsonschema.Schema{Type: jsonArray, Items: ref(defBlock)}})
	return object(required, properties...)
}

// discriminated is an object of one of the types, each held to its own definition, def.<type>.
// Its type is checked first and alone, so an object of an unknown type is refused once, for its
// type, and one of a known type only by its own definition: the standard if/then of a tagged union,
// where a oneOf would refuse it once for every type it is not.
func discriminated(def string, types []string) *jsonschema.Schema {
	values := make([]any, len(types))
	for i, t := range types {
		values[i] = t
	}
	s := &jsonschema.Schema{
		Type:       jsonObject,
		Required:   []string{keyType},
		Properties: map[string]*jsonschema.Schema{keyType: {Enum: values}},
	}
	for _, t := range types {
		s.AllOf = append(s.AllOf, &jsonschema.Schema{
			If:   &jsonschema.Schema{Required: []string{keyType}, Properties: map[string]*jsonschema.Schema{keyType: constant(t)}},
			Then: ref(def + "." + t),
		})
	}
	return s
}

// styleSchema is the JSON Schema of a message's style: the caller's default style fields, held to the
// contract's bounds of their values.
func styleSchema() *jsonschema.Schema {
	color := func(what string) *jsonschema.Schema {
		return &jsonschema.Schema{Type: jsonString, Pattern: emailblocksrenderbounds.HexColorPattern, Description: what + ", #rrggbb."}
	}
	font := func(what string) *jsonschema.Schema {
		return &jsonschema.Schema{
			Type: jsonString, Pattern: emailblocksrenderbounds.FontFamilyPattern, MaxLength: new(emailblocksrenderbounds.FontFamilyMaxLength),
			Description: what + `: a CSS font-family list of web-safe families, such as "Arial, Helvetica, sans-serif".`,
		}
	}
	radius := between(jsonInteger, emailblocksrenderbounds.MessageStyleButtonRadiusMin, emailblocksrenderbounds.MessageStyleButtonRadiusMax)
	radius.Description = "The corner radius of a button, in pixels."
	properties := []property{
		{"backgroundColor", color("The color behind the message")},
		{"textColor", color("The color of text")},
		{"accentColor", color("The color of buttons and links")},
		{"buttonTextColor", color("The color of a button's text")},
		{"headingFont", font("The font of headings")},
		{"bodyFont", font("The font of body text")},
		{"buttonRadius", radius},
	}
	required := make([]string, len(properties))
	for i, p := range properties {
		required[i] = p.name
	}
	s := object(required, properties...)
	s.Schema = jsonSchemaDialect
	s.Title = "Message style"
	return s
}

func urlDescription(format string) string {
	if format == formatImageURL {
		return fmt.Sprintf("An absolute URL starting with %s, or one that begins with a Liquid output tag; empty is an image not chosen yet.",
			strings.Join(prefixed(imageSchemes), ", "))
	}
	return fmt.Sprintf("An absolute URL starting with %s, or one that begins with a Liquid output tag such as {{ cta_url }}.",
		strings.Join(prefixed(linkSchemes), ", "))
}

// emailText is the schema of a text of the document.
func emailText() *jsonschema.Schema {
	return &jsonschema.Schema{Type: jsonString, Format: formatEmailText}
}

// object is the schema of a JSON object with these properties, in this order, and no others.
func object(required []string, properties ...property) *jsonschema.Schema {
	s := &jsonschema.Schema{
		Type:       jsonObject,
		Properties: map[string]*jsonschema.Schema{},
		Required:   required,
		// The false schema, which the library writes as false.
		AdditionalProperties: &jsonschema.Schema{Not: &jsonschema.Schema{}},
	}
	for _, p := range properties {
		s.Properties[p.name] = p.schema
		s.PropertyOrder = append(s.PropertyOrder, p.name)
	}
	return s
}

// enum is a value of the type, one of values, def when it is absent.
func enum(typ string, def any, values ...any) *jsonschema.Schema {
	return withDefault(&jsonschema.Schema{Type: typ, Enum: values}, def)
}

// between is a number of the type from lo to hi.
func between(typ string, lo, hi float64) *jsonschema.Schema {
	return &jsonschema.Schema{Type: typ, Minimum: new(lo), Maximum: new(hi)}
}

func constant(value string) *jsonschema.Schema { return &jsonschema.Schema{Const: new(any(value))} }

func ref(def string) *jsonschema.Schema { return &jsonschema.Schema{Ref: "#/$defs/" + def} }

// withDefault sets the value BlockNote gives the prop when it is absent.
func withDefault(s *jsonschema.Schema, value any) *jsonschema.Schema {
	s.Default = mustJSON(value)
	return s
}

// mustJSON writes a value built here of strings, numbers, booleans, lists and maps, which cannot
// fail.
func mustJSON(v any) json.RawMessage {
	out, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return out
}

func prefixed(schemes []string) []string {
	out := make([]string, len(schemes))
	for i, s := range schemes {
		out[i] = s + ":"
	}
	return out
}
