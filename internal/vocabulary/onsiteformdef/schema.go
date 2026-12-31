package onsiteformdef

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	spec "github.com/google/jsonschema-go/jsonschema"
	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
)

const (
	labelProperty   = "label"
	stepMaxBlocks   = 50
	headingBlock    = "Heading"
	textBlock       = "Text"
	emailBlock      = "Email"
	firstNameBlock  = "FirstName"
	permissionBlock = "Permission"
	buttonBlock     = "Button"
	imageBlock      = "Image"
	urlButtonBlock  = "UrlButton"
	closeBlock      = "CloseButton"
	checkInboxBlock = "CheckInbox"
	objectType      = "object"
	stringType      = "string"
)

// BlockURLMaxLength is the most characters the url of an Image or a Url button holds. The tracker
// reads it from the file tools/onsiteformgen writes, so its URL check keeps no count of its own.
const BlockURLMaxLength = 2048

// targetKind is what the url of a block that holds one leads to.
type targetKind int

const (
	noTarget targetKind = iota
	linkTarget
	imageTarget
)

// blockSchema describes a Form block: the props it supports, the steps it can appear on and what
// the publication checks ask of it.
type blockSchema struct {
	single bool
	// missing refuses a form without this block; empty for a block a form may lack.
	missing    Reason
	target     targetKind
	name       string
	properties map[string]*spec.Schema
	capture    bool
	success    bool
	// conditional is a block the visitor does not always see, so a step cannot hold it alone.
	conditional bool
}

func blocks() []blockSchema {
	text := &spec.Schema{Type: stringType, MaxLength: new(2000), Pattern: `\S`}
	label := &spec.Schema{Type: stringType, MaxLength: new(200), Pattern: `\S`}
	url := &spec.Schema{Type: stringType, MaxLength: new(BlockURLMaxLength)}
	return []blockSchema{
		{name: headingBlock, properties: map[string]*spec.Schema{"text": label}, capture: true, success: true},
		{name: textBlock, properties: map[string]*spec.Schema{"text": text}, capture: true, success: true},
		{name: emailBlock, single: true, missing: ReasonEmailField, properties: map[string]*spec.Schema{labelProperty: label}, capture: true},
		{name: firstNameBlock, single: true, properties: map[string]*spec.Schema{labelProperty: label}, capture: true},
		{name: permissionBlock, single: true, properties: map[string]*spec.Schema{labelProperty: text}, capture: true},
		{name: buttonBlock, single: true, missing: ReasonSubmitButton, properties: map[string]*spec.Schema{
			labelProperty: label, "action": {Const: new(any("submit"))},
		}, capture: true},
		{name: imageBlock, target: imageTarget, properties: map[string]*spec.Schema{"url": url, "alt": label}, capture: true, success: true},
		{name: urlButtonBlock, target: linkTarget, properties: map[string]*spec.Schema{"url": url, labelProperty: label}, capture: true, success: true},
		{name: closeBlock, properties: map[string]*spec.Schema{labelProperty: label}, capture: true, success: true},
		{name: checkInboxBlock, conditional: true, properties: map[string]*spec.Schema{"text": text}, success: true},
	}
}

func blocksByName(defs []blockSchema) map[string]blockSchema {
	byName := make(map[string]blockSchema, len(defs))
	for _, def := range defs {
		byName[def.name] = def
	}
	return byName
}

// Schema derives the JSON Schema for Puck Data from the allowed Form blocks.
func Schema() *spec.Schema {
	defs := blocks()
	capture := stepSchema(defs, func(block blockSchema) bool { return block.capture })
	success := stepSchema(defs, func(block blockSchema) bool { return block.success })
	capture.MinItems = new(1)
	color := &spec.Schema{Type: stringType, Pattern: "^#[0-9a-fA-F]{6}$"}
	theme := closed(map[string]*spec.Schema{
		"background": color, "text": color, "accent": color, "accentText": color,
	})
	root := closed(map[string]*spec.Schema{
		"props": closed(map[string]*spec.Schema{"theme": theme, string(StepCapture): capture, string(StepSuccess): success}),
	})
	schema := closed(map[string]*spec.Schema{
		"root": root, "content": {Type: "array", MaxItems: new(0)},
	})
	schema.Schema = "https://json-schema.org/draft/2020-12/schema"
	// Puck may include an empty legacy zones object when it serializes a document with root slots.
	schema.Properties["zones"] = closed(nil)
	return schema
}

func closed(properties map[string]*spec.Schema) *spec.Schema {
	required := make([]string, 0, len(properties))
	for key := range properties {
		required = append(required, key)
	}
	// Deterministic order makes the generated schema and its diagnostics stable.
	slices.Sort(required)
	return &spec.Schema{
		Type: objectType, Properties: properties, Required: required,
		AdditionalProperties: &spec.Schema{Not: &spec.Schema{}},
	}
}

func stepSchema(blocks []blockSchema, allowed func(blockSchema) bool) *spec.Schema {
	types := make([]any, 0, len(blocks))
	items := closed(map[string]*spec.Schema{
		"type":  {Type: stringType},
		"props": {Type: objectType},
	})
	for _, block := range blocks {
		if !allowed(block) {
			continue
		}
		types = append(types, block.name)
		props := map[string]*spec.Schema{"id": {Type: stringType, Pattern: "^[a-zA-Z0-9_-]{1,128}$"}}
		maps.Copy(props, block.properties)
		items.AllOf = append(items.AllOf, &spec.Schema{
			If: &spec.Schema{Required: []string{"type"}, Properties: map[string]*spec.Schema{
				"type": {Const: new(any(block.name))},
			}},
			Then: &spec.Schema{Properties: map[string]*spec.Schema{"props": closed(props)}},
		})
	}
	items.Properties["type"].Enum = types
	return &spec.Schema{Type: "array", Items: items, MaxItems: new(stepMaxBlocks)}
}

var compiled = sync.OnceValue(func() *jsonschema.Schema {
	const name = "onsite-form.json"
	raw, err := json.Marshal(Schema())
	if err != nil {
		panic(err)
	}
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		panic(err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(name, value); err != nil {
		panic(err)
	}
	return compiler.MustCompile(name)
})

var markup = regexp.MustCompile(`<[A-Za-z/!?][^>]*>`)

// Reason is what is wrong with a form's document: the module that refuses it words it.
type Reason string

// The reasons Check gives.
const (
	ReasonDocument     Reason = "document"
	ReasonBlock        Reason = "block"
	ReasonBlockIDs     Reason = "block_ids"
	ReasonPlainText    Reason = "plain_text"
	ReasonURL          Reason = "url"
	ReasonOnce         Reason = "once"
	ReasonEmailField   Reason = "email_field"
	ReasonSubmitButton Reason = "submit_button"
	ReasonSuccess      Reason = "success"
)

// Issue points to a document field an author needs to fix before publishing.
type Issue struct {
	Path   string
	Reason Reason
}

// Check checks the block shape, controls, and text of the saved Puck document.
func (c Content) Check(requireSignup bool) (*Issue, error) {
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(c.raw))
	if err != nil {
		return &Issue{Reason: ReasonDocument}, nil //nolint:nilerr // Malformed draft JSON is an author validation issue.
	}
	if err := compiled().Validate(value); err != nil {
		failure, ok := errors.AsType[*jsonschema.ValidationError](err)
		if !ok {
			return nil, err
		}
		// A conditional block schema adds wrapper failures around the affected property.
		for len(failure.Causes) > 0 {
			failure = failure.Causes[0]
		}
		return &Issue{Path: fieldPath(failure.InstanceLocation), Reason: ReasonBlock}, nil
	}
	var doc document
	if err := json.Unmarshal(c.raw, &doc); err != nil {
		return nil, fmt.Errorf("read validated On-site form: %w", err)
	}
	return checkBlocks(doc, requireSignup), nil
}

func checkBlocks(doc document, requireSignup bool) *Issue {
	const capturePath = ".root.props." + string(StepCapture)
	const successPath = ".root.props." + string(StepSuccess)
	capture, success := doc.Root.Props.Capture, doc.Root.Props.Success
	ids := make(map[string]bool, len(capture)+len(success))
	controls := map[string]bool{}
	defs := blocks()
	byName := blocksByName(defs)
	for _, step := range []struct {
		path   string
		blocks []block
	}{{capturePath, capture}, {successPath, success}} {
		for i, block := range step.blocks {
			path := fieldpath.Index(step.path, i)
			if ids[block.Props.ID] {
				return &Issue{Path: path + ".props.id", Reason: ReasonBlockIDs}
			}
			ids[block.Props.ID] = true
			if markup.MatchString(block.Props.Label) || markup.MatchString(block.Props.Text) || markup.MatchString(block.Props.Alt) {
				return &Issue{Path: path + ".props", Reason: ReasonPlainText}
			}
			def := byName[block.Type]
			if def.target != noTarget && targetHost(block.Props.URL) == "" {
				return &Issue{Path: path + ".props.url", Reason: ReasonURL}
			}
			if def.single {
				if controls[block.Type] {
					return &Issue{Path: path, Reason: ReasonOnce}
				}
				controls[block.Type] = true
			}
		}
	}
	// Other formats also support informational notices without answer controls.
	if !requireSignup && len(controls) == 0 {
		return nil
	}
	for _, def := range defs {
		if def.missing != "" && !controls[def.name] {
			return &Issue{Path: capturePath, Reason: def.missing}
		}
	}
	if !slices.ContainsFunc(success, func(b block) bool { return !byName[b.Type].conditional }) {
		return &Issue{Path: successPath, Reason: ReasonSuccess}
	}
	return nil
}

func fieldPath(parts []string) string {
	var path strings.Builder
	for _, part := range parts {
		if _, err := strconv.Atoi(part); err == nil {
			fmt.Fprintf(&path, "[%s]", part)
		} else {
			path.WriteByte('.')
			path.WriteString(part)
		}
	}
	return path.String()
}
