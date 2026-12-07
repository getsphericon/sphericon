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
	"github.com/getsphericon/sphericon/internal/kernel/emaildoc"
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
	// BlockID is the id of the block it is in, for the editor to point at; empty outside a block
	// or for a block without an id.
	BlockID string
	// Reason says what is wrong and what is allowed, in words an author or an agent can act on.
	Reason string
}

// Check holds a document (BlockNote's Block[] as JSON) and a style to the schema of the Email blocks,
// and returns an *InvalidError with every violation, or nil. It repairs nothing (ADR 0040). The
// document is held to the size, depth and node-count limits of the document module before
// anything else.
func Check(doc []byte, style Style) error {
	c := newChecker()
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
	}
	for _, in := range spec.Inline {
		ix.inline[in.Type] = in
	}
	for _, s := range spec.Styles {
		ix.styles[s.Name] = s
	}
	for _, c := range spec.Colors {
		ix.colors[c.Name] = c
	}
	return ix
}

type checker struct {
	limits     emaildoc.Limits
	violations []Violation
	nodes      int
	// full is set once the document holds more nodes than the limit: the walk stops there.
	full bool
}

func newChecker() *checker { return &checker{limits: emaildoc.DefaultLimits()} }

func (c *checker) addf(path, blockID, format string, args ...any) {
	c.violations = append(c.violations, Violation{Path: path, BlockID: blockID, Reason: fmt.Sprintf(format, args...)})
}

// count counts a node of the document against the limit, and answers whether the walk goes on.
func (c *checker) count() bool {
	if c.full {
		return false
	}
	c.nodes++
	if c.nodes > c.limits.MaxNodes {
		c.full = true
		c.addf("doc", "", "The document has more than %d blocks and inline content in all, the limit.", c.limits.MaxNodes)
		return false
	}
	return true
}

// deep says whether a node at depth is past the depth limit, and reports it once there.
func (c *checker) deep(path, blockID string, depth int) bool {
	if depth <= c.limits.MaxDepth {
		return false
	}
	c.addf(path, blockID, "The document nests deeper than %d levels here, the limit.", c.limits.MaxDepth)
	return true
}

func (c *checker) document(doc []byte) {
	if len(doc) > c.limits.MaxBytes {
		c.addf("doc", "", "The document is %d bytes and the limit is %d.", len(doc), c.limits.MaxBytes)
		return
	}
	decoder := json.NewDecoder(bytes.NewReader(doc))
	decoder.UseNumber()
	var root any
	if err := decoder.Decode(&root); err != nil {
		c.addf("doc", "", "The document is not valid JSON: %s.", err.Error())
		return
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		c.addf("doc", "", "The document is not valid JSON: there is more after its closing bracket.")
		return
	}
	blocks, ok := root.([]any)
	if !ok {
		c.addf("doc", "", `The document must be an array of blocks, like [{"type":"paragraph","content":[{"type":"text","text":"Hello","styles":{}}]}], got %s.`, show(root))
		return
	}
	c.blocks(blocks, "doc", "", 1)
}

func (c *checker) blocks(blocks []any, path, parentID string, depth int) {
	for i, value := range blocks {
		c.block(value, fmt.Sprintf("%s[%d]", path, i), parentID, depth)
	}
}

func (c *checker) block(value any, path, parentID string, depth int) {
	if c.deep(path, parentID, depth) || !c.count() {
		return
	}
	block, ok := value.(map[string]any)
	if !ok {
		c.addf(path, parentID, `A block must be an object like {"type":"paragraph","content":[...]}, got %s.`, show(value))
		return
	}
	id, ok := block["id"].(string)
	if raw, has := block["id"]; has && !ok {
		c.addf(path+".id", parentID, "A block's id must be a string, got %s.", show(raw))
	}
	c.unknownKeys(block, blockKeys, path, id, "A block")
	name, ok := block["type"].(string)
	spec, known := schema.blocks[name]
	switch {
	case !ok:
		c.addf(path+".type", id, "A block needs a type, one of %s.", quoted(blockTypes()))
	case !known:
		c.addf(path+".type", id, "Unknown block type %s. Use one of %s.", show(name), quoted(blockTypes()))
	default:
		c.props(block["props"], spec.Props, path+".props", id, fmt.Sprintf("A %s block", name))
		c.content(block, spec, path, id, depth)
	}
	if raw, has := block["children"]; has {
		children, ok := raw.([]any)
		if !ok {
			c.addf(path+".children", id, "A block's children must be an array of blocks, got %s.", show(raw))
			return
		}
		c.blocks(children, path+".children", id, depth+1)
	}
}

func (c *checker) content(block map[string]any, spec BlockSpec, path, id string, depth int) {
	raw, has := block["content"]
	if spec.Content == ContentNone {
		if has {
			c.addf(path+".content", id, "A %s block has no content: its text and address are props.", spec.Type)
		}
		return
	}
	if !has {
		return
	}
	items, ok := raw.([]any)
	if !ok {
		c.addf(path+".content", id, "A %s block's content must be an array of inline content, got %s.", spec.Type, show(raw))
		return
	}
	for i, item := range items {
		c.inline(item, fmt.Sprintf("%s.content[%d]", path, i), id, depth+1, false)
	}
}

func (c *checker) inline(value any, path, id string, depth int, inLink bool) {
	if c.deep(path, id, depth) || !c.count() {
		return
	}
	item, ok := value.(map[string]any)
	if !ok {
		c.addf(path, id, `Inline content must be an object like {"type":"text","text":"Hello","styles":{}}, got %s.`, show(value))
		return
	}
	name, _ := item["type"].(string)
	allowed := inlineTypes()
	if inLink {
		allowed = []string{inlineText}
	}
	if !slices.Contains(allowed, name) {
		c.addf(path+".type", id, "Unknown inline content type %s here. Use one of %s.", show(item["type"]), quoted(allowed))
		return
	}
	switch name {
	case inlineText:
		c.unknownKeys(item, textKeys, path, id, "A text")
		if _, ok := item["text"].(string); !ok {
			c.addf(path+".text", id, "A text needs its text, a string, got %s.", show(item["text"]))
		}
		c.styles(item["styles"], path+".styles", id)
	case inlineLink:
		c.unknownKeys(item, linkKeys, path, id, "A link")
		href, ok := item["href"].(string)
		if !ok {
			c.addf(path+".href", id, "A link needs its href, the address it opens, got %s.", show(item["href"]))
		} else {
			c.url(href, FormatLinkURL, path+".href", id)
		}
		content, ok := item["content"].([]any)
		if !ok {
			c.addf(path+".content", id, "A link's content must be an array of text, got %s.", show(item["content"]))
			return
		}
		for i, text := range content {
			c.inline(text, fmt.Sprintf("%s.content[%d]", path, i), id, depth+1, true)
		}
	case inlineVariable:
		c.unknownKeys(item, variableKeys, path, id, "A variable")
		c.props(item["props"], schema.inline[inlineVariable].Props, path+".props", id, "A variable")
	}
}

func (c *checker) styles(raw any, path, id string) {
	if raw == nil {
		return
	}
	styles, ok := raw.(map[string]any)
	if !ok {
		c.addf(path, id, `Styles must be an object like {"bold":true,"textColor":"red"}, got %s.`, show(raw))
		return
	}
	for _, name := range slices.Sorted(maps.Keys(styles)) {
		spec, known := schema.styles[name]
		if !known {
			c.addf(path+"."+clip(name), id, "Unknown style %s. Use one of %s.", show(name), quoted(styleNames()))
			continue
		}
		if !slices.ContainsFunc(spec.Values, func(v any) bool { return sameValue(v, styles[name]) }) {
			c.addf(path+"."+name, id, "The style %q must be %s, got %s.", name, oneOf(spec.Values), show(styles[name]))
		}
	}
}

// props checks a props object against its specs.
func (c *checker) props(raw any, specs []Prop, path, id, owner string) {
	props, ok := raw.(map[string]any)
	if raw != nil && !ok {
		c.addf(path, id, "Props must be an object, got %s.", show(raw))
		return
	}
	for _, spec := range specs {
		value, has := props[spec.Name]
		text, isString := value.(string)
		if spec.Required && (!has || isString && strings.TrimSpace(text) == "") {
			c.addf(path+"."+spec.Name, id, "%s needs its %q, not empty.", owner, spec.Name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(props)) {
		spec, known := findProp(specs, name)
		if !known {
			c.addf(path+"."+clip(name), id, "%s has no prop %s. Its props are %s.", owner, show(name), propNames(specs))
			continue
		}
		if text, isString := props[name].(string); spec.Required && isString && strings.TrimSpace(text) == "" {
			continue
		}
		c.prop(spec, props[name], path+"."+name, id)
	}
}

func (c *checker) prop(spec Prop, value any, path, id string) {
	switch spec.Type {
	case TypeString:
		s, ok := value.(string)
		if !ok {
			c.addf(path, id, "The prop %q must be a string, got %s.", spec.Name, show(value))
			return
		}
		if spec.Format != FormatNone {
			c.format(spec, s, path, id)
			return
		}
	case TypeBoolean:
		if _, ok := value.(bool); !ok {
			c.addf(path, id, "The prop %q must be true or false, got %s.", spec.Name, show(value))
			return
		}
	case TypeNumber:
		n, ok := value.(json.Number)
		f, err := n.Float64()
		if !ok || err != nil {
			c.addf(path, id, "The prop %q must be a number, got %s.", spec.Name, show(value))
			return
		}
		outside := f < spec.Minimum || spec.Maximum > 0 && f > spec.Maximum
		if len(spec.Values) == 0 && (outside || spec.Integer && f != math.Trunc(f)) {
			c.addf(path, id, "The prop %q must be %s from %v to %v, got %s.", spec.Name, numberKind(spec), decimal(spec.Minimum), decimal(spec.Maximum), show(value))
			return
		}
	}
	if len(spec.Values) > 0 && !slices.ContainsFunc(spec.Values, func(v any) bool { return sameValue(v, value) }) {
		c.addf(path, id, "The prop %q must be %s, got %s.", spec.Name, oneOf(spec.Values), show(value))
	}
}

func (c *checker) format(spec Prop, value, path, id string) {
	switch spec.Format {
	case FormatNone:
	case FormatLinkURL, FormatImageURL:
		c.url(value, spec.Format, path, id)
	case FormatVariableName:
		if !variableName.MatchString(value) {
			c.addf(path, id, "The variable's name %s is not a Liquid name: write a name such as first_name or a dotted path such as event.action, letters, digits, _ and - only.", show(value))
		}
	}
}

// url holds the address of a link, a button or an image to an absolute URL of an allowed scheme,
// or to one that begins with a Liquid output tag. An image's may be empty: an image not chosen yet.
func (c *checker) url(value string, format Format, path, id string) {
	schemes := schema.spec.Schemes.Link
	what := "a link's or a button's address"
	if format == FormatImageURL {
		schemes, what = schema.spec.Schemes.Image, "an image's address"
		if value == "" {
			return
		}
	}
	if value == "" {
		c.addf(path, id, "%s is empty: write the absolute URL it opens.", capitalized(what))
		return
	}
	plain := liquidTags.ReplaceAllString(value, "x")
	inside := strings.Join(liquidTags.FindAllString(value, -1), "")
	if unsafeInURL.MatchString(plain) || unsafeInLiquid.MatchString(inside) {
		c.addf(path, id, "%s %s holds a space, a control character, a quote or an angle bracket; write the URL without any.", capitalized(what), show(value))
		return
	}
	// An address that begins with Liquid (a variable of the whole URL, or of its start) is known
	// only at send; whatever scheme follows the tags is still held to the list.
	if rest := liquidLead.ReplaceAllString(value, ""); rest != value {
		scheme := strings.ToLower(strings.TrimSuffix(schemePrefix.FindString(rest), ":"))
		if scheme != "" && !slices.Contains(schemes, scheme) {
			c.addf(path, id, "%s %s must be an absolute URL starting with %s, or begin with a {{ variable }}.", capitalized(what), show(value), quoted(prefixed(schemes)))
		}
		return
	}
	scheme := strings.ToLower(strings.TrimSuffix(schemePrefix.FindString(plain), ":"))
	parsed, err := url.Parse(plain)
	webWithoutHost := (scheme == "http" || scheme == "https") && (err != nil || parsed.Host == "")
	if !slices.Contains(schemes, scheme) || webWithoutHost {
		c.addf(path, id, "%s %s must be an absolute URL starting with %s, or begin with a {{ variable }}.", capitalized(what), show(value), quoted(prefixed(schemes)))
	}
}

func (c *checker) unknownKeys(object map[string]any, allowed []string, path, id, owner string) {
	for _, key := range slices.Sorted(maps.Keys(object)) {
		if !slices.Contains(allowed, key) {
			c.addf(path+"."+clip(key), id, "%s has no %s. It has only %s.", owner, show(key), quoted(allowed))
		}
	}
}

// style holds a message's style to the rules of the Brand kit's values it is copied from.
func (c *checker) style(style Style) {
	for _, color := range []struct{ field, value string }{
		{"backgroundColor", style.BackgroundColor},
		{"textColor", style.TextColor},
		{"accentColor", style.AccentColor},
		{"buttonTextColor", style.ButtonTextColor},
	} {
		if !hexColor.MatchString(color.value) {
			c.addf("style."+color.field, "", "A color is written #rrggbb, got %s.", show(color.value))
		}
	}
	for _, font := range []struct{ field, value string }{
		{"headingFont", style.HeadingFont},
		{"bodyFont", style.BodyFont},
	} {
		if len(font.value) > bounds.FontFamilyMaxLength || !fontFamily.MatchString(font.value) {
			c.addf("style."+font.field, "", "A font is a CSS font-family list of web-safe families, such as \"Arial, Helvetica, sans-serif\": letters, digits, spaces, commas and hyphens, at most %d characters, got %s.", bounds.FontFamilyMaxLength, show(font.value))
		}
	}
	if style.ButtonRadius < bounds.BrandKitButtonRadiusMin || style.ButtonRadius > bounds.BrandKitButtonRadiusMax {
		c.addf("style.buttonRadius", "", "The button radius is from %d to %d pixels, got %d.", bounds.BrandKitButtonRadiusMin, bounds.BrandKitButtonRadiusMax, style.ButtonRadius)
	}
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

func blockTypes() []string {
	out := make([]string, len(schema.spec.Blocks))
	for i, b := range schema.spec.Blocks {
		out[i] = b.Type
	}
	return out
}

func inlineTypes() []string {
	out := make([]string, len(schema.spec.Inline))
	for i, in := range schema.spec.Inline {
		out[i] = in.Type
	}
	return out
}

func styleNames() []string {
	out := make([]string, len(schema.spec.Styles))
	for i, s := range schema.spec.Styles {
		out[i] = s.Name
	}
	return out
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
