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
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationtokens"
)

const (
	schemaRefPrefix = "#/components/schemas/"
	defsRefPrefix   = "#/$defs/"
	bodyArgument    = "body"
)

// parameter is an OpenAPI path/query/header parameter, exposed as a tool argument.
type parameter struct {
	name     string // as the request carries it: the header's own name (`If-Match`)
	argument string // as the tool takes it: a header's name in camelCase (`ifMatch`)
	in       string // an openapi3.ParameterIn…: path, query or header
}

// organizationParameter is the path parameter of an operation of an Organization that names it. A
// tool takes no such argument: the credential names its Organization.
const organizationParameter = "organizationId"

// withholding is an argument an operation's tool does not take, with the refusal of a call that
// gives it and the description the tool has without it.
type withholding struct{ argument, refusal, description string }

// withholdings are by the contract's operationId. An agent never receives a credential (ADR 0016).
var withholdings = map[string]withholding{
	"OrganizationWorkspaces_create": {
		argument: "apiToken",
		refusal: "refused: an agent never receives a credential, so this tool makes no API token. " +
			"A person makes one in the new workspace's settings.",
		description: "Create a Workspace in the Organization, by the rules of the app. It needs an Owner, who is " +
			"an Organization Owner",
	},
}

const (
	jsonBody       = "application/json"
	mergePatchBody = "application/merge-patch+json"
)

// operation is one external-API operation projected as a tool.
type operation struct {
	tool       *mcp.Tool
	method     string
	path       string
	params     []parameter
	bodyFields map[string]bool     // top-level body properties exposed as arguments
	bodyWhole  bool                // the body is not an object: it is passed as the `body` argument
	response   *openapi3.SchemaRef // success schema, to mark untrusted fields in results
	// bodyType is the media type of the request body: JSON, or a JSON Merge Patch for an update
	// (ADR 0222); empty when the operation takes no body.
	bodyType string
	effect   effect
	approval *approvalRule // how the call asks a person before it sends (ADR 0365); nil when it does not
	// scopes and permissions are the access the contract declares for the operation (ADR 0061).
	scopes      []apitokens.Scope
	permissions []memberships.Permission
	// organization marks an operation of an Organization (ADR 0412), which takes an Organization's
	// credential with organizationScopes and no Workspace's.
	organization       bool
	organizationScopes []organizationtokens.Scope
	// withheld is what the tool does not take of what the operation does: the argument, and why.
	withheld map[string]string
	// largeArguments is the input schema of the arguments the list only outlines (deferLarge); nil when
	// the list gives every argument's.
	largeArguments json.RawMessage
}

// withheldIn is the refusal of a call that gives an argument the tool does not take; "" for none.
func (op *operation) withheldIn(args map[string]any) string {
	for argument, refusal := range op.withheld {
		if args[argument] != nil {
			return refusal
		}
		delete(args, argument)
	}
	return ""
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

// Every tool that takes an id would repeat what an id is, so the instructions say it once and the tools
// go without (TestMCPListOfADefaultConnectionFitsItsBudget).
const (
	// entityID is the schema of an id.
	entityID = "EntityId"
	// keyDescription is what the contract says of every resource's key: of an argument named after its
	// resource it says nothing more.
	keyDescription = "Unique identifier"
)

// componentSchemas is each component schema by its name, rewritten for the `$defs` of the input
// schemas once: the tools that refer to one share it, and nothing changes it after. The scalars come
// first, since every other schema has them written out (rewrite).
func componentSchemas(doc *openapi3.T) (map[string]map[string]any, error) {
	schemas := map[string]map[string]any{}
	if doc.Components == nil {
		return schemas, nil
	}
	scalars, others := lo.FilterReject(slices.Sorted(maps.Keys(doc.Components.Schemas)), func(name string, _ int) bool {
		return isScalarType(doc.Components.Schemas[name].Value.Type)
	})
	for _, name := range append(scalars, others...) {
		schema, err := copySchema(doc.Components.Schemas[name], schemas)
		if err != nil {
			return nil, fmt.Errorf("component schema %s: %w", name, err)
		}
		if name == entityID {
			delete(schema, "description")
			delete(schema, "pattern")
		}
		schemas[name] = schema
	}
	return schemas, nil
}

// isScalarType reports the type of one string, number or boolean.
func isScalarType(stated *openapi3.Types) bool {
	return stated != nil && len(*stated) == 1 && !stated.Is(openapi3.TypeObject) && !stated.Is(openapi3.TypeArray)
}

// scalarDefinition is the schema the reference names when it is a scalar's, which refers to no other; nil otherwise.
func scalarDefinition(componentRef string, schemas map[string]map[string]any) map[string]any {
	schema := schemas[strings.TrimPrefix(componentRef, schemaRefPrefix)]
	if stated, ok := schema["type"].(string); ok && isScalarType(&openapi3.Types{stated}) {
		return schema
	}
	return nil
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
	op := &operation{
		method: method, path: path, bodyFields: map[string]bool{}, response: responseSchema(raw),
		scopes:      declared[apitokens.Scope](raw, "x-required-scopes"),
		permissions: declared[memberships.Permission](raw, "x-required-permissions"),
	}
	_, op.organization = raw.Extensions["x-required-organization-scopes"]
	op.organizationScopes = declared[organizationtokens.Scope](raw, "x-required-organization-scopes")
	args := &arguments{props: map[string]any{}}
	parameters := raw.Parameters
	if op.organization {
		parameters = slices.DeleteFunc(slices.Clone(parameters), func(p *openapi3.ParameterRef) bool {
			return p.Value != nil && p.Value.Name == organizationParameter
		})
	}
	if err := addParameters(op, args, parameters, schemas); err != nil {
		return nil, err
	}
	if raw.RequestBody != nil {
		if err := addBody(op, args, raw.RequestBody.Value, schemas); err != nil {
			return nil, err
		}
	}

	stated, explicit := raw.Extensions["x-effect"]
	value, _ := stated.(string)
	op.effect = effect(value)
	if method == http.MethodGet && !explicit {
		op.effect = effectRead
	}
	op.approval = approvalOf(raw.OperationID, op.effect)
	// Every change of an Organization asks a person, each in its own words (ADR 0412).
	if op.organization && op.effect != effectRead && op.approval == nil {
		return nil, errors.New("an operation that changes an Organization has no approval rule")
	}
	description := cmp.Or(raw.Description, raw.Summary)
	if held, ok := withholdings[raw.OperationID]; ok {
		delete(args.props, held.argument)
		delete(op.bodyFields, held.argument)
		op.withheld = map[string]string{held.argument: held.refusal}
		description = held.description
	}
	annotations, err := annotationsFor(op.effect, method)
	if err != nil {
		return nil, err
	}
	if op.largeArguments, err = args.deferLarge(schemas); err != nil {
		return nil, err
	}
	input, err := args.inputSchema(schemas)
	if err != nil {
		return nil, err
	}

	op.tool = &mcp.Tool{
		Name:        name,
		Title:       raw.Summary,
		Description: description,
		InputSchema: input,
		Annotations: annotations,
	}
	return op, nil
}

// declared is the list of names an extension of the operation holds.
func declared[T ~string](raw *openapi3.Operation, extension string) []T {
	values, _ := raw.Extensions[extension].([]any)
	names := make([]T, 0, len(values))
	for _, value := range values {
		if name, ok := value.(string); ok {
			names = append(names, T(name))
		}
	}
	return names
}

// addParameters makes an argument of each parameter of the operation.
func addParameters(op *operation, args *arguments, params openapi3.Parameters, schemas map[string]map[string]any) error {
	for _, ref := range params {
		param := ref.Value
		if param == nil {
			return fmt.Errorf("unresolved parameter %s", ref.Ref)
		}
		schema, err := copySchema(param.Schema, schemas)
		if err != nil {
			return fmt.Errorf("parameter %s: %w", param.Name, err)
		}
		if param.Description != "" && param.Description != keyDescription {
			schema["description"] = param.Description
		}
		argument := param.Name
		if param.In == openapi3.ParameterInHeader {
			argument = headerArgument(param.Name)
		}
		if err := args.add(argument, schema, param.Required || param.In == openapi3.ParameterInPath); err != nil {
			return err
		}
		op.params = append(op.params, parameter{name: param.Name, argument: argument, in: param.In})
	}
	return nil
}

// headerArgument is the argument that carries a request header: its name in camelCase, as every
// other argument is written (`If-Match` is `ifMatch`).
func headerArgument(header string) string {
	words := strings.Split(strings.ToLower(header), "-")
	for i := 1; i < len(words); i++ {
		words[i] = strings.ToUpper(words[i][:1]) + words[i][1:]
	}
	return strings.Join(words, "")
}

// addBody makes an argument of each field of a JSON request body, or one argument for a body that
// is not an object.
func addBody(op *operation, args *arguments, body *openapi3.RequestBody, schemas map[string]map[string]any) error {
	var media *openapi3.MediaType
	if body != nil {
		for _, bodyType := range []string{jsonBody, mergePatchBody} {
			if media = body.Content[bodyType]; media != nil {
				op.bodyType = bodyType
				break
			}
		}
	}
	if media == nil || media.Schema == nil {
		return errors.New("request body is not application/json or application/merge-patch+json")
	}
	resolved := media.Schema.Value
	if resolved == nil || resolved.Properties == nil {
		op.bodyWhole = true
		schema, err := copySchema(media.Schema, schemas)
		if err != nil {
			return fmt.Errorf("request body: %w", err)
		}
		return args.add(bodyArgument, schema, body.Required)
	}
	for _, field := range slices.Sorted(maps.Keys(resolved.Properties)) {
		schema, err := copySchema(resolved.Properties[field], schemas)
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
// `$defs` and a value that may be null written as JSON Schema writes it (orNull).
func copySchema(ref *openapi3.SchemaRef, schemas map[string]map[string]any) (map[string]any, error) {
	schema, err := schemaJSON(ref)
	if err != nil {
		return nil, err
	}
	out, _ := rewrite(schema, schemas).(map[string]any)
	return out, nil
}

// localRef is a component ref as a ref to the input schema's `$defs`.
func localRef(componentRef string) string {
	return defsRefPrefix + strings.TrimPrefix(componentRef, schemaRefPrefix)
}

// rewrite writes a schema for a tool's input. A scalar definition (an id, a name) is written where it is
// referred to, its description giving way to the one beside the reference: the reference and the
// definition took more of the tool list than the scalar itself.
func rewrite(v any, schemas map[string]map[string]any) any {
	switch n := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(n))
		for k, val := range n {
			if k == "$ref" {
				if s, ok := val.(string); ok {
					if definition := scalarDefinition(s, schemas); definition != nil {
						maps.Copy(out, beside(out, definition))
						continue
					}
					out[k] = localRef(s)
					continue
				}
			}
			// OpenAPI's keyword and none of JSON Schema's: each member of the union states its own kind.
			if k == "discriminator" {
				continue
			}
			// The width of an integer is OpenAPI's too; a bound the contract sets is in minimum and maximum.
			if k == "format" && (val == "int32" || val == "int64") {
				continue
			}
			out[k] = rewrite(val, schemas)
		}
		return orNull(out)
	case []any:
		out := make([]any, len(n))
		for i, val := range n {
			out[i] = rewrite(val, schemas)
		}
		return out
	default:
		return v
	}
}

// beside is what the definition says that the schema does not say itself.
func beside(schema, definition map[string]any) map[string]any {
	return lo.OmitBy(definition, func(k string, _ any) bool { _, own := schema[k]; return own })
}

// orNull writes a schema the way a tool's input states a value that may be null: a scalar, a
// list or an object of its own is `type: [t, "null"]`, and a reference stays the anyOf of it and
// null that OpenAPI 3.2 writes (ADR 0222), members of its own (a description, a default) beside it. So
// does an enum, whose type could not add null to its values.
func orNull(s map[string]any) map[string]any {
	of, _ := s["anyOf"].([]any)
	if len(of) != 2 {
		return s
	}
	for i, member := range of {
		other, _ := of[1-i].(map[string]any)
		if m, _ := member.(map[string]any); len(m) != 1 || m["type"] != "null" || other == nil || other["$ref"] != nil || other["enum"] != nil {
			continue
		}
		t, ok := other["type"].(string)
		if !ok {
			return s
		}
		delete(s, "anyOf")
		maps.Copy(s, beside(s, other))
		s["type"] = []any{t, "null"}
		return s
	}
	return s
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
