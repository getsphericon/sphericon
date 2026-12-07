package emailblocks

import (
	"regexp"
	"slices"
)

// The schema of the Email blocks (ADR 0218): the blocks, inline content and styles the editor's
// BlockNote schema is made of, with the props BlockNote 0.57.1 stores for each and the values a
// prop may take. Check holds a document to it, Render reads the same names, and the JSON Schema an
// agent is given is written from it, so the three cannot drift. A change of the pinned BlockNote
// version that changes a prop shows here first, in the golden document's test.

// PropType is the JSON type of a prop's value.
type PropType string

// The JSON types a prop or a style takes.
const (
	TypeString  PropType = "string"
	TypeNumber  PropType = "number"
	TypeBoolean PropType = "boolean"
)

// Format is a rule on a string prop beyond its type.
type Format string

// The formats of the string props.
const (
	// FormatNone is any string.
	FormatNone Format = ""
	// FormatLinkURL is the address of a link or a button: an absolute URL of one of LinkSchemes,
	// or one that begins with a Liquid output tag ({{ cta_url }}). It is written into the HTML as
	// it is, so Liquid in it runs at send.
	FormatLinkURL Format = "link-url"
	// FormatImageURL is the address of an image: an absolute URL of one of ImageSchemes, or one that
	// begins with a Liquid output tag. Empty is an image not chosen yet, which renders nothing.
	FormatImageURL Format = "image-url"
	// FormatVariableName is the name of a variable: a Liquid variable, VariableNamePattern.
	FormatVariableName Format = "variable-name"
)

// Content is what a block holds besides its props and children.
type Content string

// The contents of a block.
const (
	// ContentInline is a block of text: its `content` is an array of inline content.
	ContentInline Content = "inline"
	// ContentNone is a block without text (image, divider, button): it has no `content`.
	ContentNone Content = "none"
)

// Prop is one prop of a block or of an inline content.
type Prop struct {
	Name string
	Type PropType
	// Default is the value BlockNote gives the prop when it is absent; nil for a prop it leaves
	// out until it is set (a list's start, an image's width).
	Default any
	// Values are the values the prop may take; empty allows any value of Type, within Format and
	// Minimum.
	Values []any
	// Format is the rule on a string prop's value.
	Format Format
	// Minimum and Maximum bound a number prop, when Values is empty; a zero Maximum is no bound.
	Minimum float64
	Maximum float64
	// Integer holds a number prop to whole numbers.
	Integer bool
	// Required is a prop the block cannot do without: present, and for a string not blank, though
	// BlockNote's default is empty (a button's text and address, a variable's name).
	Required bool
}

// BlockSpec is one Email block.
type BlockSpec struct {
	Type    string
	Content Content
	Props   []Prop
}

// InlineSpec is one inline content. Its shape is BlockNote's: a "text" is
// {"type":"text","text":<string>,"styles":<styles>}, a "link" is
// {"type":"link","href":<FormatLinkURL>,"content":[<text>...]}, and a custom inline content (the
// variable) is {"type":<type>,"props":<Props>}.
type InlineSpec struct {
	Type  string
	Props []Prop
}

// StyleSpec is one style of styled text, a key of its `styles`: a boolean style is set as true,
// a string style holds one of Values.
type StyleSpec struct {
	Name   string
	Type   PropType
	Values []any
}

// Color is one of BlockNote's named colors with its default values, the ones an email shows: the
// light ones, since an email is light only.
type Color struct {
	Name       string
	Text       string
	Background string
}

// Spec is the whole schema.
type Spec struct {
	Blocks  []BlockSpec
	Inline  []InlineSpec
	Styles  []StyleSpec
	Colors  []Color
	Schemes Schemes
}

// Schemes are the URL schemes a link, a button and an image may use.
type Schemes struct {
	Link  []string
	Image []string
}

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

// VariableNamePattern is a variable's name: a Liquid variable, a name or a dotted path of names
// (first_name, event.action, awaited.signup.action), each name the ASCII part of a Liquid
// identifier. A name is written into the body as Liquid code ({{ name }}), so nothing else, not a
// space, a filter or a brace, may be in it.
const VariableNamePattern = `^[A-Za-z_][A-Za-z0-9_-]*(\.[A-Za-z_][A-Za-z0-9_-]*)*$`

var variableName = regexp.MustCompile(VariableNamePattern)

// Schema returns the schema of the Email blocks. Every call builds a new value, so a caller may
// change what it gets.
func Schema() Spec {
	colorValues := append([]any{defaultColor}, colorNames()...)
	textColor := Prop{Name: "textColor", Type: TypeString, Default: defaultColor, Values: colorValues}
	backgroundColor := Prop{Name: "backgroundColor", Type: TypeString, Default: defaultColor, Values: colorValues}
	textAlignment := Prop{
		Name: "textAlignment", Type: TypeString, Default: alignLeft,
		Values: []any{alignLeft, "center", "right", "justify"},
	}
	text := []Prop{backgroundColor, textColor, textAlignment}
	return Spec{
		Blocks: []BlockSpec{
			{Type: blockParagraph, Content: ContentInline, Props: slices.Clone(text)},
			{Type: blockHeading, Content: ContentInline, Props: append(slices.Clone(text),
				Prop{Name: "level", Type: TypeNumber, Default: 1, Values: []any{1, 2, 3}})},
			{Type: blockBullet, Content: ContentInline, Props: slices.Clone(text)},
			{Type: blockNumbered, Content: ContentInline, Props: append(slices.Clone(text),
				Prop{Name: "start", Type: TypeNumber, Minimum: 1, Maximum: 1 << 30, Integer: true})},
			{Type: blockQuote, Content: ContentInline, Props: []Prop{backgroundColor, textColor}},
			{Type: blockImage, Content: ContentNone, Props: []Prop{
				textAlignment,
				backgroundColor,
				{Name: "name", Type: TypeString, Default: ""},
				{Name: "url", Type: TypeString, Default: "", Format: FormatImageURL},
				{Name: "caption", Type: TypeString, Default: ""},
				{Name: "showPreview", Type: TypeBoolean, Default: true},
				{Name: "previewWidth", Type: TypeNumber, Minimum: 1, Maximum: 1 << 30},
			}},
			{Type: blockDivider, Content: ContentNone},
			{Type: blockButton, Content: ContentNone, Props: []Prop{
				{Name: "text", Type: TypeString, Default: "", Required: true},
				{Name: "url", Type: TypeString, Default: "", Format: FormatLinkURL, Required: true},
				{Name: "alignment", Type: TypeString, Default: "center", Values: []any{alignLeft, "center", "right"}},
			}},
		},
		Inline: []InlineSpec{
			{Type: inlineText},
			{Type: inlineLink},
			{Type: inlineVariable, Props: []Prop{{Name: "name", Type: TypeString, Default: "", Format: FormatVariableName, Required: true}}},
		},
		Styles: []StyleSpec{
			{Name: styleBold, Type: TypeBoolean, Values: []any{true}},
			{Name: styleItalic, Type: TypeBoolean, Values: []any{true}},
			{Name: styleUnderline, Type: TypeBoolean, Values: []any{true}},
			{Name: styleStrike, Type: TypeBoolean, Values: []any{true}},
			{Name: styleTextColor, Type: TypeString, Values: colorValues},
			{Name: styleBackground, Type: TypeString, Values: colorValues},
		},
		Colors:  colors(),
		Schemes: Schemes{Link: []string{"https", "http", "mailto", "tel"}, Image: []string{"https", "http"}},
	}
}

// colors are BlockNote's named colors with their values (COLORS_DEFAULT of @blocknote/core 0.57.1).
func colors() []Color {
	return []Color{
		{Name: "gray", Text: "#9b9a97", Background: "#ebeced"},
		{Name: "brown", Text: "#64473a", Background: "#e9e5e3"},
		{Name: "red", Text: "#e03e3e", Background: "#fbe4e4"},
		{Name: "orange", Text: "#d9730d", Background: "#f6e9d9"},
		{Name: "yellow", Text: "#dfab01", Background: "#fbf3db"},
		{Name: "green", Text: "#4d6461", Background: "#ddedea"},
		{Name: "blue", Text: "#0b6e99", Background: "#ddebf1"},
		{Name: "purple", Text: "#6940a5", Background: "#eae4f2"},
		{Name: "pink", Text: "#ad1a72", Background: "#f4dfeb"},
	}
}

func colorNames() []any {
	all := colors()
	names := make([]any, len(all))
	for i, c := range all {
		names[i] = c.Name
	}
	return names
}
