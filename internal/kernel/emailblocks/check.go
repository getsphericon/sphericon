package emailblocks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/bounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrInvalid is matched by every *InvalidError (errors.Is).
var ErrInvalid = errors.New("the email is invalid")

// InvalidError is a document or a style that Check refuses, with every violation it found.
type InvalidError struct {
	Violations []Violation
}

func (e *InvalidError) Error() string {
	parts := make([]string, len(e.Violations))
	for i, v := range e.Violations {
		parts[i] = v.Path + ": " + v.Reason
	}
	return strings.Join(parts, "\n")
}

// Is makes every *InvalidError match ErrInvalid.
func (e *InvalidError) Is(target error) bool { return target == ErrInvalid }

// Violation is one thing wrong with a document or a style.
type Violation struct {
	// Path is where it is, as a path into the write: doc[3].children[0].props.level, or
	// style.accentColor.
	Path string
	// Reason says what is wrong and what is allowed, in words an author or an agent can act on.
	Reason string
}

// Check holds a document (BlockNote's Block[] as JSON) and a style to the schema of the Email blocks,
// and returns an *InvalidError with every violation, or nil. It repairs nothing (ADR 0040). The
// document is held to its limits of size, depth and node count before anything else.
func Check(doc []byte, style Style) error {
	c := &checker{}
	c.document(doc)
	c.style(style)
	if len(c.violations) == 0 {
		return nil
	}
	return &InvalidError{Violations: c.violations}
}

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

// The keys each object of a document may have.
var (
	blockKeys    = []string{keyID, keyType, keyProps, keyContent, keyChildren}
	textKeys     = []string{keyType, keyText, keyStyles}
	linkKeys     = []string{keyType, keyHref, keyContent}
	variableKeys = []string{keyType, keyProps}
)

var (
	// liquidTags are the Liquid tags in a URL, which Liquid replaces at send.
	liquidTags = regexp.MustCompile(`\{\{[^{}]*\}\}|\{%[^{}]*%\}`)
	// liquidLead are the Liquid output tags a URL begins with.
	liquidLead = regexp.MustCompile(`^(\{\{[^{}]+\}\})+`)
	// schemePrefix is a URL's scheme with its colon.
	schemePrefix = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
	// unsafeInURL are the characters a URL is refused for outside a Liquid tag: white space and
	// control characters, which hide a scheme (java\tscript:), and those that would end the
	// attribute it is written into.
	unsafeInURL = regexp.MustCompile(`[\x00-\x20\x7f"<>]`)
	// unsafeInLiquid are those refused inside a Liquid tag, which keeps its spaces.
	unsafeInLiquid = regexp.MustCompile(`[\x00-\x1f\x7f"<>]`)

	hexColor   = regexp.MustCompile(bounds.HexColorPattern)
	fontFamily = regexp.MustCompile(bounds.FontFamilyPattern)
)

// schema is the schema Check holds documents to, indexed by name.
var schema = indexed(Schema())

type index struct {
	spec   Spec
	blocks map[string]BlockSpec
	inline map[string]InlineSpec
	styles map[string]StyleSpec
	colors map[string]Color
	// blockTypes, inlineTypes and styleNames are the names of the blocks, the inline content and
	// the styles, in the schema's order, as a reason lists them.
	blockTypes  []string
	inlineTypes []string
	styleNames  []string
}

func indexed(spec Spec) index {
	ix := index{
		spec:   spec,
		blocks: map[string]BlockSpec{},
		inline: map[string]InlineSpec{},
		styles: map[string]StyleSpec{},
		colors: map[string]Color{},
	}
	for _, b := range spec.Blocks {
		ix.blocks[b.Type] = b
		ix.blockTypes = append(ix.blockTypes, b.Type)
	}
	for _, in := range spec.Inline {
		ix.inline[in.Type] = in
		ix.inlineTypes = append(ix.inlineTypes, in.Type)
	}
	for _, s := range spec.Styles {
		ix.styles[s.Name] = s
		ix.styleNames = append(ix.styleNames, s.Name)
	}
	for _, c := range spec.Colors {
		ix.colors[c.Name] = c
	}
	return ix
}

type checker struct {
	violations []Violation
	nodes      int
	// full is set once the document holds more nodes than the limit: the walk stops there.
	full bool
}

func (c *checker) addf(path, format string, args ...any) {
	c.violations = append(c.violations, Violation{Path: path, Reason: fmt.Sprintf(format, args...)})
}

// count counts a node of the document against the limit, and answers whether the walk goes on.
func (c *checker) count() bool {
	if c.full {
		return false
	}
	c.nodes++
	if c.nodes > maxNodes {
		c.full = true
		c.addf(fieldname.Doc, "The document has more than %d blocks and inline content in all, the limit.", maxNodes)
		return false
	}
	return true
}

// deep says whether a node at depth is past the depth limit, and reports it once there.
func (c *checker) deep(path string, depth int) bool {
	if depth <= maxDepth {
		return false
	}
	c.addf(path, "The document nests deeper than %d levels here, the limit.", maxDepth)
	return true
}

func (c *checker) document(doc []byte) {
	if len(doc) > maxBytes {
		c.addf(fieldname.Doc, "The document is %d bytes and the limit is %d.", len(doc), maxBytes)
		return
	}
	decoder := json.NewDecoder(bytes.NewReader(doc))
	decoder.UseNumber()
	var root any
	if err := decoder.Decode(&root); err != nil {
		c.addf(fieldname.Doc, "The document is not valid JSON: %s.", err.Error())
		return
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		c.addf(fieldname.Doc, "The document is not valid JSON: there is more after its closing bracket.")
		return
	}
	blocks, ok := root.([]any)
	if !ok {
		c.addf(fieldname.Doc, `The document must be an array of blocks, like [{"type":"paragraph","content":[{"type":"text","text":"Hello","styles":{}}]}], got %s.`, show(root))
		return
	}
	c.blocks(blocks, fieldname.Doc, 1)
}

func (c *checker) blocks(blocks []any, path string, depth int) {
	for i, value := range blocks {
		c.block(value, validation.Index(path, i), depth)
	}
}

func (c *checker) block(value any, path string, depth int) {
	if c.deep(path, depth) || !c.count() {
		return
	}
	block, ok := value.(map[string]any)
	if !ok {
		c.addf(path, `A block must be an object like {"type":"paragraph","content":[...]}, got %s.`, show(value))
		return
	}
	if raw, has := block[keyID]; has && !isString(raw) {
		c.addf(validation.Nested(path, keyID), "A block's id must be a string, got %s.", show(raw))
	}
	c.unknownKeys(block, blockKeys, path, "A block")
	name, ok := block[keyType].(string)
	spec, known := schema.blocks[name]
	switch {
	case !ok:
		c.addf(validation.Nested(path, keyType), "A block needs a type, one of %s.", quoted(schema.blockTypes))
	case !known:
		c.addf(validation.Nested(path, keyType), "Unknown block type %s. Use one of %s.", show(name), quoted(schema.blockTypes))
	default:
		c.props(block[keyProps], spec.Props, validation.Nested(path, keyProps), fmt.Sprintf("A %s block", name))
		c.content(block, spec, path, depth)
	}
	if raw, has := block[keyChildren]; has {
		children, ok := raw.([]any)
		if !ok {
			c.addf(validation.Nested(path, keyChildren), "A block's children must be an array of blocks, got %s.", show(raw))
			return
		}
		c.blocks(children, validation.Nested(path, keyChildren), depth+1)
	}
}

func (c *checker) content(block map[string]any, spec BlockSpec, path string, depth int) {
	raw, has := block[keyContent]
	if spec.Content == ContentNone {
		if has {
			c.addf(validation.Nested(path, keyContent), "A %s block has no content: its text and address are props.", spec.Type)
		}
		return
	}
	if !has {
		return
	}
	items, ok := raw.([]any)
	if !ok {
		c.addf(validation.Nested(path, keyContent), "A %s block's content must be an array of inline content, got %s.", spec.Type, show(raw))
		return
	}
	for i, item := range items {
		c.inline(item, validation.Index(validation.Nested(path, keyContent), i), depth+1, false)
	}
}

func (c *checker) inline(value any, path string, depth int, inLink bool) {
	if c.deep(path, depth) || !c.count() {
		return
	}
	item, ok := value.(map[string]any)
	if !ok {
		c.addf(path, `Inline content must be an object like {"type":"text","text":"Hello","styles":{}}, got %s.`, show(value))
		return
	}
	name, _ := item[keyType].(string)
	allowed := schema.inlineTypes
	if inLink {
		allowed = []string{inlineText}
	}
	if !slices.Contains(allowed, name) {
		c.addf(validation.Nested(path, keyType), "Unknown inline content type %s here. Use one of %s.", show(item[keyType]), quoted(allowed))
		return
	}
	switch name {
	case inlineText:
		c.unknownKeys(item, textKeys, path, "A text")
		if _, ok := item[keyText].(string); !ok {
			c.addf(validation.Nested(path, keyText), "A text needs its text, a string, got %s.", show(item[keyText]))
		}
		c.styles(item[keyStyles], validation.Nested(path, keyStyles))
	case inlineLink:
		c.unknownKeys(item, linkKeys, path, "A link")
		href, ok := item[keyHref].(string)
		if !ok {
			c.addf(validation.Nested(path, keyHref), "A link needs its href, the address it opens, got %s.", show(item[keyHref]))
		} else {
			c.url(href, FormatLinkURL, validation.Nested(path, keyHref))
		}
		content, ok := item[keyContent].([]any)
		if !ok {
			c.addf(validation.Nested(path, keyContent), "A link's content must be an array of text, got %s.", show(item[keyContent]))
			return
		}
		for i, text := range content {
			c.inline(text, validation.Index(validation.Nested(path, keyContent), i), depth+1, true)
		}
	case inlineVariable:
		c.unknownKeys(item, variableKeys, path, "A variable")
		c.props(item[keyProps], schema.inline[inlineVariable].Props, validation.Nested(path, keyProps), "A variable")
	}
}

func (c *checker) styles(raw any, path string) {
	if raw == nil {
		return
	}
	styles, ok := raw.(map[string]any)
	if !ok {
		c.addf(path, `Styles must be an object like {"bold":true,"textColor":"red"}, got %s.`, show(raw))
		return
	}
	for _, name := range slices.Sorted(maps.Keys(styles)) {
		spec, known := schema.styles[name]
		if !known {
			c.addf(validation.Nested(path, clip(name)), "Unknown style %s. Use one of %s.", show(name), quoted(schema.styleNames))
			continue
		}
		if !slices.ContainsFunc(spec.Values, func(v any) bool { return sameValue(v, styles[name]) }) {
			c.addf(validation.Nested(path, name), "The style %q must be %s, got %s.", name, oneOf(spec.Values), show(styles[name]))
		}
	}
}

// props checks a props object against its specs.
func (c *checker) props(raw any, specs []Prop, path, owner string) {
	props, ok := raw.(map[string]any)
	if raw != nil && !ok {
		c.addf(path, "Props must be an object, got %s.", show(raw))
		return
	}
	for _, spec := range specs {
		value, has := props[spec.Name]
		text, isString := value.(string)
		if spec.Required && (!has || isString && strings.TrimSpace(text) == "") {
			c.addf(validation.Nested(path, spec.Name), "%s needs its %q, not empty.", owner, spec.Name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(props)) {
		spec, known := findProp(specs, name)
		if !known {
			c.addf(validation.Nested(path, clip(name)), "%s has no prop %s. Its props are %s.", owner, show(name), propNames(specs))
			continue
		}
		if text, isString := props[name].(string); spec.Required && isString && strings.TrimSpace(text) == "" {
			continue
		}
		c.prop(spec, props[name], validation.Nested(path, name))
	}
}

func (c *checker) prop(spec Prop, value any, path string) {
	switch spec.Type {
	case TypeString:
		s, ok := value.(string)
		if !ok {
			c.addf(path, "The prop %q must be a string, got %s.", spec.Name, show(value))
			return
		}
		c.format(spec, s, path)
	case TypeBoolean:
		if _, ok := value.(bool); !ok {
			c.addf(path, "The prop %q must be true or false, got %s.", spec.Name, show(value))
			return
		}
	case TypeNumber:
		n, ok := value.(json.Number)
		f, err := n.Float64()
		if !ok || err != nil {
			c.addf(path, "The prop %q must be a number, got %s.", spec.Name, show(value))
			return
		}
		outside := f < spec.Minimum || spec.Maximum > 0 && f > spec.Maximum
		if len(spec.Values) == 0 && (outside || spec.Integer && f != math.Trunc(f)) {
			c.addf(path, "The prop %q must be %s from %v to %v, got %s.", spec.Name, numberKind(spec), decimal(spec.Minimum), decimal(spec.Maximum), show(value))
			return
		}
	}
	if len(spec.Values) > 0 && !slices.ContainsFunc(spec.Values, func(v any) bool { return sameValue(v, value) }) {
		c.addf(path, "The prop %q must be %s, got %s.", spec.Name, oneOf(spec.Values), show(value))
	}
}

func (c *checker) format(spec Prop, value, path string) {
	switch spec.Format {
	case FormatNone:
	case FormatLinkURL, FormatImageURL:
		c.url(value, spec.Format, path)
	case FormatVariableName:
		if !variableName.MatchString(value) {
			c.addf(path, "The variable's name %s is not a Liquid name: write a name such as first_name or a dotted path such as event.action, letters, digits, _ and - only.", show(value))
		}
	}
}

// url holds the address of a link, a button or an image to an absolute URL of an allowed scheme,
// or to one that begins with a Liquid output tag. An image's may be empty: an image not chosen yet.
func (c *checker) url(value string, format Format, path string) {
	schemes := schema.spec.Schemes.Link
	what := "a link's or a button's address"
	if format == FormatImageURL {
		schemes, what = schema.spec.Schemes.Image, "an image's address"
		if value == "" {
			return
		}
	}
	if value == "" {
		c.addf(path, "%s is empty: write the absolute URL it opens.", capitalized(what))
		return
	}
	plain := liquidTags.ReplaceAllString(value, "x")
	inside := strings.Join(liquidTags.FindAllString(value, -1), "")
	if unsafeInURL.MatchString(plain) || unsafeInLiquid.MatchString(inside) {
		c.addf(path, "%s %s holds a space, a control character, a quote or an angle bracket; write the URL without any.", capitalized(what), show(value))
		return
	}
	if !allowedAddress(value, plain, schemes) {
		c.addf(path, "%s %s must be an absolute URL starting with %s, or begin with a {{ variable }}.", capitalized(what), show(value), quoted(prefixed(schemes)))
	}
}

// allowedAddress says whether an address, plain with its Liquid tags replaced, is an absolute URL of
// one of schemes. An address that begins with Liquid (a variable of the whole URL, or of its start)
// is known only at send; whatever scheme follows the tags is still held to the list.
func allowedAddress(value, plain string, schemes []string) bool {
	if rest := liquidLead.ReplaceAllString(value, ""); rest != value {
		scheme := strings.ToLower(strings.TrimSuffix(schemePrefix.FindString(rest), ":"))
		return scheme == "" || slices.Contains(schemes, scheme)
	}
	scheme := strings.ToLower(strings.TrimSuffix(schemePrefix.FindString(plain), ":"))
	parsed, err := url.Parse(plain)
	webWithoutHost := (scheme == "http" || scheme == "https") && (err != nil || parsed.Host == "")
	return slices.Contains(schemes, scheme) && !webWithoutHost
}

func (c *checker) unknownKeys(object map[string]any, allowed []string, path, owner string) {
	for _, key := range slices.Sorted(maps.Keys(object)) {
		if !slices.Contains(allowed, key) {
			c.addf(validation.Nested(path, clip(key)), "%s has no %s. It has only %s.", owner, show(key), quoted(allowed))
		}
	}
}

// style holds a message's style to the rules of the Brand kit's values it is copied from.
func (c *checker) style(style Style) {
	for _, color := range []struct{ field, value string }{
		{fieldname.BackgroundColor, style.BackgroundColor},
		{fieldname.TextColor, style.TextColor},
		{fieldname.AccentColor, style.AccentColor},
		{fieldname.ButtonTextColor, style.ButtonTextColor},
	} {
		if !hexColor.MatchString(color.value) {
			c.addf(validation.Nested(fieldname.Style, color.field), "A color is written #rrggbb, got %s.", show(color.value))
		}
	}
	for _, font := range []struct{ field, value string }{
		{fieldname.HeadingFont, style.HeadingFont},
		{fieldname.BodyFont, style.BodyFont},
	} {
		if len(font.value) > bounds.FontFamilyMaxLength || !fontFamily.MatchString(font.value) {
			c.addf(validation.Nested(fieldname.Style, font.field), "A font is a CSS font-family list of web-safe families, such as \"Arial, Helvetica, sans-serif\": letters, digits, spaces, commas and hyphens, at most %d characters, got %s.", bounds.FontFamilyMaxLength, show(font.value))
		}
	}
	if style.ButtonRadius < bounds.BrandKitButtonRadiusMin || style.ButtonRadius > bounds.BrandKitButtonRadiusMax {
		c.addf(validation.Nested(fieldname.Style, fieldname.ButtonRadius), "The button radius is from %d to %d pixels, got %d.", bounds.BrandKitButtonRadiusMin, bounds.BrandKitButtonRadiusMax, style.ButtonRadius)
	}
}

// isString says whether a value of a document is a string.
func isString(value any) bool {
	_, ok := value.(string)
	return ok
}

func findProp(specs []Prop, name string) (Prop, bool) {
	i := slices.IndexFunc(specs, func(p Prop) bool { return p.Name == name })
	if i < 0 {
		return Prop{}, false
	}
	return specs[i], true
}

// sameValue compares a value of the schema with one of a document, numbers by their value.
func sameValue(want, got any) bool {
	n, ok := got.(json.Number)
	if !ok {
		return want == got
	}
	f, err := n.Float64()
	w, isInt := want.(int)
	return err == nil && isInt && f == float64(w)
}

func propNames(specs []Prop) string {
	if len(specs) == 0 {
		return "none"
	}
	names := make([]string, len(specs))
	for i, p := range specs {
		names[i] = p.Name
	}
	return quoted(names)
}

func decimal(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

func numberKind(spec Prop) string {
	if spec.Integer {
		return "a whole number"
	}
	return "a number"
}

func oneOf(values []any) string {
	if len(values) == 1 {
		return show(values[0])
	}
	shown := make([]string, len(values))
	for i, v := range values {
		shown[i] = show(v)
	}
	return "one of " + strings.Join(shown, ", ")
}

func quoted(names []string) string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = fmt.Sprintf("%q", n)
	}
	return strings.Join(out, ", ")
}

func prefixed(schemes []string) []string {
	out := make([]string, len(schemes))
	for i, s := range schemes {
		out[i] = s + ":"
	}
	return out
}

func capitalized(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// clip cuts a name of the document short for a path, so a huge key cannot flood it.
func clip(name string) string {
	const limit = 60
	if len(name) > limit {
		return name[:limit] + "..."
	}
	return name
}

// show prints a JSON value for a reason, cut short so a huge value cannot flood it.
func show(value any) string {
	text, err := json.Marshal(value)
	if err != nil {
		return "a value that is not JSON"
	}
	const limit = 60
	if len(text) > limit {
		return string(text[:limit]) + "..."
	}
	return string(text)
}
