package emailblocksrender

import (
	"bytes"
	"cmp"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/samber/lo"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocksrenderbounds"
)

// Violation identifies a problem at a path in the document or style.
type Violation struct {
	Path   string
	Reason string
}

// ValidationError lists every problem in document order, then style order.
type ValidationError struct{ Fields []Violation }

func (v *ValidationError) Error() string {
	return fmt.Sprintf("email blocks: %d validation failures", len(v.Fields))
}

func (v *ValidationError) add(path, reason string) {
	v.Fields = append(v.Fields, Violation{Path: path, Reason: reason})
}

// Check holds a document (BlockNote's Block[] as JSON) and a style to their JSON Schemas (schema.go)
// and returns a *ValidationError naming every violation at its path in the write
// (doc[3].children[0].props.level, style.accentColor) with the reason in words, or nil. It repairs
// nothing (ADR 0040). The document is held to its limits of size, depth and node count before the
// schema: a document over one is refused for that alone.
func Check(doc []byte, style emailblocks.Style) error {
	refused := &ValidationError{}
	checkDocument(doc, "doc", refused)
	checkStyle(style, "style", refused)
	return orNil(refused)
}

// CheckDocument holds a document of Email blocks that is not a message's (the Brand kit's footer) to
// the same schema and limits as Check, naming each violation under root (footer[0].type) instead of
// under doc.
func CheckDocument(doc []byte, root string) error {
	refused := &ValidationError{}
	checkDocument(doc, root, refused)
	return orNil(refused)
}

// CheckStyle validates a style on its own. Errors are relative to root, so
// "style" reports style.accentColor and an empty root reports accentColor.
func CheckStyle(style emailblocks.Style, root string) error {
	refused := &ValidationError{}
	checkStyle(style, root, refused)
	return orNil(refused)
}

// orNil is a refusal as an error: nil when it names no field.
func orNil(refused *ValidationError) error {
	if len(refused.Fields) == 0 {
		return nil
	}
	return refused
}

// checkStyle adds the style's violations under root.
func checkStyle(style emailblocks.Style, root string, refused *ValidationError) {
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(mustJSON(style)))
	if err != nil {
		panic(fmt.Sprintf("emailblocks: a style is always JSON: %v", err))
	}
	addViolations(refused, value, root, compiled().style.Validate(value))
}

// checkDocument adds the violations of a document to refused, each at root and its path into it.
func checkDocument(doc []byte, root string, refused *ValidationError) {
	// The size is counted on the bytes, before they are decoded: a JSON Schema has no word for it.
	if len(doc) > maxBytes {
		refused.add(root, fmt.Sprintf("The document is %d bytes and the limit is %d.", len(doc), maxBytes))
		return
	}
	// JSON leaves a key given twice in an object to the reader: the schema holds the last value,
	// while Render's decoder reads every one into its field and fails on one of the wrong type.
	// jsontext refuses such a document, and one that is not UTF-8, as RFC 7493 has it, so there
	// is one reading of it.
	if _, err := jsontext.NewDecoder(bytes.NewReader(doc)).ReadValue(); err != nil {
		refused.add(root, fmt.Sprintf("The document is not valid JSON: %s.", err.Error()))
		return
	}
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(doc))
	if err != nil {
		refused.add(root, fmt.Sprintf("The document is not valid JSON: %s.", err.Error()))
		return
	}
	if path, reason, over := overLimit(value, root); over {
		refused.add(path, reason)
		return
	}
	addViolations(refused, value, root, compiled().document.Validate(value))
}

// overLimit finds the first place a decoded document passes its depth or its node count, which a
// JSON Schema cannot count; it is walked before the schema, so the schema never walks more than an
// email holds. A node is a block or an inline content: an object of the document's array, or of a
// "children" or "content" array under one, each a level deeper than the object holding it.
func overLimit(doc any, root string) (path, reason string, over bool) {
	nodes := 0
	var walk func(items any, path string, depth int) (string, string, bool)
	walk = func(items any, path string, depth int) (string, string, bool) {
		list, ok := items.([]any)
		if !ok {
			return "", "", false
		}
		for i, item := range list {
			at := path + "[" + strconv.Itoa(i) + "]"
			if depth > maxDepth {
				return at, fmt.Sprintf("The document nests deeper than %d levels here, the limit.", maxDepth), true
			}
			nodes++
			if nodes > maxNodes {
				return root, fmt.Sprintf("The document has more than %d blocks and inline content in all, the limit.", maxNodes), true
			}
			node, ok := item.(map[string]any)
			if !ok {
				continue
			}
			for _, key := range []string{keyChildren, keyContent} {
				if path, reason, over := walk(node[key], at+"."+key, depth+1); over {
					return path, reason, true
				}
			}
		}
		return "", "", false
	}
	return walk(doc, root, 1)
}

// schemas are the document's and the style's JSON Schemas, compiled for Check, and each as JSON by
// its resource name, for the words of a refusal.
type schemas struct {
	document, style *jsonschema.Schema
	json            map[string]any
}

// The resource names the schemas are compiled under.
const (
	documentResource = "email-document.json"
	styleResource    = "email-style.json"
)

// compiled are the schemas, built and compiled once from values fixed at compile time: a failure is
// a bug of this package, and panics at the first Check.
var compiled = sync.OnceValue(func() schemas {
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	// A format is an annotation in draft 2020-12 unless the validator asserts it.
	c.AssertFormat()
	for _, f := range formats {
		c.RegisterFormat(f)
	}
	decoded := map[string]any{documentResource: mustDecode(agentSchema().Document), styleResource: mustDecode(agentSchema().Style)}
	for name, schema := range decoded {
		if err := c.AddResource(name, schema); err != nil {
			panic(fmt.Sprintf("emailblocks: %s: %v", name, err))
		}
	}
	return schemas{document: c.MustCompile(documentResource), style: c.MustCompile(styleResource), json: decoded}
})

func mustDecode(schema json.RawMessage) any {
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(schema))
	if err != nil {
		panic(fmt.Sprintf("emailblocks: a schema is not JSON: %v", err))
	}
	return value
}

// violation is one thing a schema refused: where it is, as the keys and indexes into the value,
// and why, in words.
type violation struct {
	at     []string
	reason string
}

// addViolations adds what a schema refused of value to refused, each under root and its path into
// value, in the order of the value: a list's items by their index, an object's keys by name. Only
// the deepest failures are kept, the ones that say what to fix; the library reports the object's
// keys in no fixed order.
func addViolations(refused *ValidationError, value any, root string, err error) {
	if err == nil {
		return
	}
	failure, ok := errors.AsType[*jsonschema.ValidationError](err)
	if !ok {
		panic(fmt.Sprintf("emailblocks: the validator failed: %v", err))
	}
	var found []violation
	var walk func(*jsonschema.ValidationError)
	walk = func(e *jsonschema.ValidationError) {
		for _, cause := range e.Causes {
			walk(cause)
		}
		if len(e.Causes) == 0 {
			found = append(found, violationsOf(e, value)...)
		}
	}
	walk(failure)
	slices.SortStableFunc(found, func(a, b violation) int { return compareLocations(a.at, b.at) })
	for _, v := range found {
		refused.add(pathOf(root, value, v.at), v.reason)
	}
}

// violationsOf words one failure of the schema. A missing key and a key the object may not have are
// each placed at the key, so a person is pointed at the very field.
func violationsOf(e *jsonschema.ValidationError, value any) []violation {
	at := e.InstanceLocation
	switch k := e.ErrorKind.(type) {
	case *kind.Required:
		out := make([]violation, len(k.Missing))
		for i, key := range k.Missing {
			out[i] = violation{at: append(slices.Clip(at), key), reason: "Missing: this is required."}
		}
		return out
	case *kind.AdditionalProperties:
		allowed := quoted(allowedKeys(e.SchemaURL))
		out := make([]violation, len(k.Properties))
		for i, key := range k.Properties {
			out[i] = violation{at: append(slices.Clip(at), key), reason: fmt.Sprintf("Unknown key %s. The keys here are %s.", show(key), allowed)}
		}
		return out
	}
	return []violation{{at: at, reason: reasonOf(e.ErrorKind, valueAt(value, at))}}
}

// patternReasons word the patterns of the schemas, which a person cannot be expected to read.
var patternReasons = map[string]string{
	emailblocksrenderbounds.HexColorPattern: "A color is written #rrggbb, got %s.",
	emailblocksrenderbounds.FontFamilyPattern: `A font is a CSS font-family list of web-safe families, such as "Arial, Helvetica, sans-serif": ` +
		"letters, digits, spaces, commas and hyphens, got %s.",
	notBlank: "Must not be blank.",
}

// english words a failure this package has no words of its own for.
var english = message.NewPrinter(language.English)

// reasonOf words a failure of the value got.
func reasonOf(failure jsonschema.ErrorKind, got any) string {
	switch k := failure.(type) {
	case *kind.Type:
		return fmt.Sprintf("Must be %s, got %s.", strings.Join(lo.Map(k.Want, func(t string, _ int) string { return typeName(t) }), " or "), typeName(k.Got))
	case *kind.Enum:
		return fmt.Sprintf("Must be %s, got %s.", oneOf(k.Want), show(got))
	case *kind.Const:
		return fmt.Sprintf("Must be %s, got %s.", show(k.Want), show(got))
	case *kind.Minimum:
		return fmt.Sprintf("Must be at least %s, got %s.", k.Want.RatString(), show(got))
	case *kind.Maximum:
		return fmt.Sprintf("Must be at most %s, got %s.", k.Want.RatString(), show(got))
	case *kind.MaxLength:
		return fmt.Sprintf("Must be at most %d characters, got %d.", k.Want, k.Got)
	case *kind.Pattern:
		if reason, ok := patternReasons[k.Want]; ok {
			return strings.Replace(reason, "%s", show(k.Got), 1)
		}
	case *kind.Format:
		// The formats of formats.go word their own refusals.
		return k.Err.Error()
	}
	text := failure.LocalizedString(english)
	return strings.ToUpper(text[:1]) + text[1:] + "."
}

// typeName is a JSON type as a reason names it.
func typeName(t string) string {
	switch t {
	case jsonInteger:
		return "a whole number"
	case jsonBoolean:
		return "true or false"
	case jsonArray, jsonObject:
		return "an " + t
	}
	return "a " + t
}

// allowedKeys are the keys the object schema at the location (a resource's URL, # and a JSON
// pointer into it) may have.
func allowedKeys(schemaURL string) []string {
	resource, pointer, _ := strings.Cut(schemaURL, "#")
	var node any
	for name, schema := range compiled().json {
		if strings.HasSuffix(resource, "/"+name) {
			node = schema
		}
	}
	for token := range strings.SplitSeq(strings.TrimPrefix(pointer, "/"), "/") {
		object, ok := node.(map[string]any)
		if !ok || token == "" {
			break
		}
		node = object[strings.NewReplacer("~1", "/", "~0", "~").Replace(token)]
	}
	object, _ := node.(map[string]any)
	properties, _ := object["properties"].(map[string]any)
	return slices.Sorted(maps.Keys(properties))
}

// valueAt is the value at the location in value; nil where there is none.
func valueAt(value any, at []string) any {
	for _, token := range at {
		switch v := value.(type) {
		case map[string]any:
			value = v[token]
		case []any:
			i, err := strconv.Atoi(token)
			if err != nil || i < 0 || i >= len(v) {
				return nil
			}
			value = v[i]
		default:
			return nil
		}
	}
	return value
}

// pathOf is the location in value as a field of the write under root: an index of a list in
// brackets, a key of an object after a dot, a key cut short.
func pathOf(root string, value any, at []string) string {
	path := root
	for _, token := range at {
		if list, ok := value.([]any); ok {
			i, err := strconv.Atoi(token)
			if err == nil && i >= 0 && i < len(list) {
				path = path + "[" + strconv.Itoa(i) + "]"
				value = list[i]
				continue
			}
		}
		if path == "" {
			path = clip(token)
		} else {
			path = path + "." + clip(token)
		}
		object, _ := value.(map[string]any)
		value = object[token]
	}
	return path
}

// compareLocations orders two locations as the value holds them: indexes by number, keys by name.
func compareLocations(a, b []string) int {
	for i := range min(len(a), len(b)) {
		if c := compareTokens(a[i], b[i]); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(a), len(b))
}

func compareTokens(a, b string) int {
	x, xErr := strconv.Atoi(a)
	y, yErr := strconv.Atoi(b)
	if xErr == nil && yErr == nil {
		return cmp.Compare(x, y)
	}
	return cmp.Compare(a, b)
}

func oneOf(values []any) string {
	if len(values) == 1 {
		return show(values[0])
	}
	return "one of " + strings.Join(lo.Map(values, func(v any, _ int) string { return show(v) }), ", ")
}

func quoted(names []string) string {
	return strings.Join(lo.Map(names, func(n string, _ int) string { return strconv.Quote(n) }), ", ")
}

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
