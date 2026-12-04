package mcpserver

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"unicode"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	schemaRefPrefix = "#/components/schemas/"
	defsRefPrefix   = "#/$defs/"
	bodyArgument    = "body"
)

// parameter is an OpenAPI path/query/header parameter, exposed as a tool argument.
type parameter struct {
	name string
	in   string // path | query | header
}

// operation is one external-API operation projected as a tool.
type operation struct {
	tool       *mcp.Tool
	method     string
	path       string
	params     []parameter
	bodyFields map[string]bool     // top-level body properties exposed as arguments
	bodyWhole  bool                // the body is not an object: it is passed as the `body` argument
	response   *openapi3.SchemaRef // success schema, to mark untrusted fields in results
	hasBody    bool
	effect     effect
}

// Projection is the tool surface of an OpenAPI document: one tool per non-hidden operation, in a
// stable order. It depends on the document alone and nothing changes it once built, so the servers
// built from one (an Instance's, a test's) share it and bind only their own handlers.
type Projection struct{ ops []*operation }

// Project projects the OpenAPI document. Tool names come from `x-mcp.name` or, by default, the
// operation id in snake_case (`Contacts_list` -> `contacts_list`).
func Project(spec []byte) (*Projection, error) {
	ops, err := project(spec)
	if err != nil {
		return nil, fmt.Errorf("project MCP tools: %w", err)
	}
	return &Projection{ops: ops}, nil
}

func project(spec []byte) ([]*operation, error) {
	doc, err := openapi3.NewLoader().LoadFromData(spec)
	if err != nil {
		return nil, fmt.Errorf("parse OpenAPI document: %w", err)
	}
	schemas, err := componentSchemas(doc)
	if err != nil {
		return nil, err
	}

	var ops []*operation
	seen := map[string]string{}
	paths := doc.Paths.Map()
	for _, path := range slices.Sorted(maps.Keys(paths)) {
		for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			raw := paths[path].GetOperation(method)
			if raw == nil {
				continue
			}
			lower := strings.ToLower(method)
			ext, _ := raw.Extensions["x-mcp"].(map[string]any)
			if hidden, _ := ext["hidden"].(bool); hidden {
				continue
			}
			name, _ := ext["name"].(string)
			if name == "" {
				name = defaultToolName(raw.OperationID)
			}
			if name == "" {
				return nil, fmt.Errorf("%s %s: no operationId or x-mcp name", lower, path)
			}
			if prev, dup := seen[name]; dup {
				return nil, fmt.Errorf("tool name %q is used by both %s and %s %s", name, prev, lower, path)
			}
			seen[name] = lower + " " + path

			op, err := buildOperation(name, method, path, raw, schemas)
			if err != nil {
				return nil, fmt.Errorf("%s %s: %w", lower, path, err)
			}
			ops = append(ops, op)
		}
	}
	return ops, nil
}

// componentSchemas is each component schema by its name, rewritten for the `$defs` of the input
// schemas once: the tools that refer to one share it, and nothing changes it after.
func componentSchemas(doc *openapi3.T) (map[string]map[string]any, error) {
	schemas := map[string]map[string]any{}
	if doc.Components == nil {
		return schemas, nil
	}
	for name, ref := range doc.Components.Schemas {
		schema, err := copySchema(ref)
		if err != nil {
			return nil, fmt.Errorf("component schema %s: %w", name, err)
		}
		schemas[name] = schema
	}
	return schemas, nil
}

// arguments collects the properties of one tool's input schema: the operation's parameters and the
// fields of its body, which share one namespace.
type arguments struct {
	props    map[string]any
	required []string
}

func (a *arguments) add(argument string, schema map[string]any, isRequired bool) error {
	if _, dup := a.props[argument]; dup {
		return fmt.Errorf("argument %q is declared twice (parameter and body field)", argument)
	}
	a.props[argument] = schema
	if isRequired {
		a.required = append(a.required, argument)
	}
	return nil
}

// inputSchema is the JSON schema of the arguments, with the definitions its properties refer to,
// encoded once: tools/list sends it as is instead of encoding every tool's schema again.
func (a *arguments) inputSchema(schemas map[string]map[string]any) (json.RawMessage, error) {
	input := map[string]any{"type": "object", "properties": a.props, "additionalProperties": false}
	if len(a.required) > 0 {
		input["required"] = slices.Sorted(slices.Values(a.required))
	}
	if defs := collectDefs(input, schemas); len(defs) > 0 {
		input["$defs"] = defs
	}
	raw, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("encode input schema: %w", err)
	}
	return raw, nil
}

func buildOperation(name, method, path string, raw *openapi3.Operation, schemas map[string]map[string]any) (*operation, error) {
	op := &operation{method: method, path: path, bodyFields: map[string]bool{}, response: responseSchema(raw)}
	args := &arguments{props: map[string]any{}}
	if err := addParameters(op, args, raw.Parameters); err != nil {
		return nil, err
	}
	if raw.RequestBody != nil {
		if err := addBody(op, args, raw.RequestBody.Value); err != nil {
			return nil, err
		}
	}

	declared, explicit := raw.Extensions["x-effect"]
	value, _ := declared.(string)
	op.effect = effect(value)
	if method == http.MethodGet && !explicit {
		op.effect = effectRead
	}
	annotations, err := annotationsFor(op.effect, method)
	if err != nil {
		return nil, err
	}
	input, err := args.inputSchema(schemas)
	if err != nil {
		return nil, err
	}

	op.tool = &mcp.Tool{
		Name:        name,
		Description: cmp.Or(raw.Description, raw.Summary),
		InputSchema: input,
		Annotations: annotations,
	}
	return op, nil
}

// addParameters makes an argument of each parameter of the operation.
func addParameters(op *operation, args *arguments, params openapi3.Parameters) error {
	for _, ref := range params {
		param := ref.Value
		if param == nil {
			return fmt.Errorf("unresolved parameter %s", ref.Ref)
		}
		schema, err := copySchema(param.Schema)
		if err != nil {
			return fmt.Errorf("parameter %s: %w", param.Name, err)
		}
		if param.Description != "" {
			schema["description"] = param.Description
		}
		if err := args.add(param.Name, schema, param.Required || param.In == openapi3.ParameterInPath); err != nil {
			return err
		}
		op.params = append(op.params, parameter{name: param.Name, in: param.In})
	}
	return nil
}

// addBody makes an argument of each field of a JSON request body, or one argument for a body that
// is not an object.
func addBody(op *operation, args *arguments, body *openapi3.RequestBody) error {
	var media *openapi3.MediaType
	if body != nil {
		media = body.Content["application/json"]
	}
	if media == nil || media.Schema == nil {
		return errors.New("request body is not application/json")
	}
	op.hasBody = true
	resolved := media.Schema.Value
	if resolved == nil || resolved.Properties == nil {
		op.bodyWhole = true
		schema, err := copySchema(media.Schema)
		if err != nil {
			return fmt.Errorf("request body: %w", err)
		}
		return args.add(bodyArgument, schema, body.Required)
	}
	for _, field := range slices.Sorted(maps.Keys(resolved.Properties)) {
		schema, err := copySchema(resolved.Properties[field])
		if err != nil {
			return fmt.Errorf("body field %s: %w", field, err)
		}
		if err := args.add(field, schema, slices.Contains(resolved.Required, field)); err != nil {
			return err
		}
		op.bodyFields[field] = true
	}
	return nil
}

// annotationsFor projects the operation's effect and the method's idempotency (ADR 0182).
func annotationsFor(e effect, method string) (*mcp.ToolAnnotations, error) {
	a := &mcp.ToolAnnotations{
		OpenWorldHint:  new(e == effectSend),
		IdempotentHint: method == http.MethodPut || method == http.MethodDelete,
	}
	switch e {
	case effectRead:
		a.ReadOnlyHint = true
		return a, nil
	case effectCreate:
		a.DestructiveHint = new(false)
		return a, nil
	case effectChange, effectRemove, effectSend:
		a.DestructiveHint = new(true)
		return a, nil
	}
	return nil, fmt.Errorf("unknown or missing x-effect %q", e)
}

// defaultToolName turns `Contacts_list` into `contacts_list` and
// `EventActions_list` into `event_actions_list`.
func defaultToolName(operationID string) string {
	var b strings.Builder
	for i, r := range operationID {
		if unicode.IsUpper(r) {
			if i > 0 && operationID[i-1] != '_' {
				b.WriteByte('_')
			}
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}

// schemaJSON is a schema as its JSON reads, a reference left as one.
func schemaJSON(ref *openapi3.SchemaRef) (map[string]any, error) {
	if ref == nil {
		return map[string]any{}, nil
	}
	data, err := json.Marshal(ref)
	if err != nil {
		return nil, fmt.Errorf("encode schema: %w", err)
	}
	var schema map[string]any
	if err := json.Unmarshal(data, &schema); err != nil {
		return nil, fmt.Errorf("decode schema: %w", err)
	}
	return schema, nil
}

// copySchema is the JSON of a schema for a tool's input, with component refs rewritten to local
// `$defs` and OpenAPI 3.0 `nullable` to the JSON Schema `type: [t, "null"]` form.
func copySchema(ref *openapi3.SchemaRef) (map[string]any, error) {
	schema, err := schemaJSON(ref)
	if err != nil {
		return nil, err
	}
	out, _ := rewrite(schema).(map[string]any)
	return out, nil
}

// localRef is a component ref as a ref to the input schema's `$defs`.
func localRef(componentRef string) string {
	return defsRefPrefix + strings.TrimPrefix(componentRef, schemaRefPrefix)
}

func rewrite(v any) any {
	switch n := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(n))
		for k, val := range n {
			if k == "$ref" {
				if s, ok := val.(string); ok {
					out[k] = localRef(s)
					continue
				}
			}
			if k == "discriminator" {
				out[k] = rewriteDiscriminator(val)
				continue
			}
			out[k] = rewrite(val)
		}
		if nullable, _ := out["nullable"].(bool); nullable {
			if t, ok := out["type"].(string); ok {
				out["type"] = []any{t, "null"}
			}
		}
		delete(out, "nullable")
		return out
	case []any:
		out := make([]any, len(n))
		for i, val := range n {
			out[i] = rewrite(val)
		}
		return out
	default:
		return v
	}
}

// rewriteDiscriminator is a discriminator whose mapping names its targets as local `$defs` refs:
// a recursive union (a place's Condition) maps each `kind` to a component ref, which a tool's
// schema does not have.
func rewriteDiscriminator(v any) any {
	d, ok := v.(map[string]any)
	if !ok {
		return v
	}
	out := maps.Clone(d)
	if mapping, ok := d["mapping"].(map[string]any); ok {
		local := make(map[string]any, len(mapping))
		for name, target := range mapping {
			if s, ok := target.(string); ok {
				target = localRef(s)
			}
			local[name] = target
		}
		out["mapping"] = local
	}
	return out
}

// collectDefs returns the component schemas transitively referenced by the tool's
// input schema.
func collectDefs(input map[string]any, schemas map[string]map[string]any) map[string]any {
	defs := map[string]any{}
	var visit func(v any)
	visit = func(v any) {
		switch n := v.(type) {
		case map[string]any:
			if ref, ok := n["$ref"].(string); ok {
				name, local := strings.CutPrefix(ref, defsRefPrefix)
				if _, done := defs[name]; local && !done {
					if src, ok := schemas[name]; ok {
						defs[name] = src
						visit(src)
					}
				}
			}
			for _, val := range n {
				visit(val)
			}
		case []any:
			for _, val := range n {
				visit(val)
			}
		}
	}
	visit(input)
	return defs
}
