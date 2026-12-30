package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The tool list is loaded whole by some clients, and an argument that holds a Condition or a path of
// Steps takes tens of kilobytes to describe; a Rule's actions or a batch of Contacts, seven or eight;
// a Broadcast's Variants or a Message style, one to four, once for every operation that writes it. So an argument whose schema, with the definitions it
// refers to, is over inlineSchemaLimit is listed by its type and description alone, and the schema is
// answered by the tool toolSchemaName. It is the one tool that is no operation of the contract: /api
// callers have the OpenAPI document.
const (
	inlineSchemaLimit = 1024
	toolSchemaName    = "tool_schema"
	toolArgument      = "tool"
	readFirst         = "Read its schema with " + toolSchemaName + " first."
	// maxSchemaChars is how long an answer of tool_schema Claude Code hands to the model rather than
	// writes to a file: over the longest one (an Automation's).
	maxSchemaChars = 200_000
)

// deferLarge takes the arguments whose schema is over inlineSchemaLimit out of a, leaving each its type
// and description, and answers their input schema; nil when there is none.
func (a *arguments) deferLarge(schemas map[string]map[string]any) (json.RawMessage, error) {
	large := &arguments{props: map[string]any{}}
	for _, name := range slices.Sorted(maps.Keys(a.props)) {
		schema, _ := a.props[name].(map[string]any)
		encoded, err := json.Marshal([]any{schema, collectDefs(schema, schemas)})
		if err != nil {
			return nil, fmt.Errorf("encode the schema of argument %s: %w", name, err)
		}
		if len(encoded) <= inlineSchemaLimit {
			continue
		}
		large.props[name] = schema
		a.props[name] = outline(schema, schemas)
	}
	if len(large.props) == 0 {
		return nil, nil
	}
	return large.inputSchema(schemas)
}

// outline is what the tool list says of an argument whose schema is read on demand.
func outline(schema map[string]any, schemas map[string]map[string]any) map[string]any {
	description, _ := schema["description"].(string)
	if description = strings.TrimSpace(description); description != "" {
		description = strings.TrimSuffix(description, ".") + ". "
	}
	out := map[string]any{"description": description + readFirst}
	switch types := typesOf(schema, schemas); len(types) {
	case 0:
	case 1:
		out["type"] = types[0]
	default:
		out["type"] = types
	}
	return out
}

// typesOf is the JSON types a schema admits, read through its references and unions; none when it does
// not say.
func typesOf(schema map[string]any, schemas map[string]map[string]any) []any {
	switch stated := schema["type"].(type) {
	case string:
		return []any{stated}
	case []any:
		return stated
	}
	if ref, ok := schema["$ref"].(string); ok {
		return typesOf(schemas[strings.TrimPrefix(ref, defsRefPrefix)], schemas)
	}
	var types []any
	for _, union := range []string{"allOf", "anyOf", "oneOf"} {
		members, _ := schema[union].([]any)
		for _, member := range members {
			m, _ := member.(map[string]any)
			for _, t := range typesOf(m, schemas) {
				if !slices.Contains(types, t) {
					types = append(types, t)
				}
			}
		}
	}
	return types
}

// schemaTool is the tool that answers the schemas deferLarge took out of the list.
func schemaTool() *mcp.Tool {
	return &mcp.Tool{
		Name:  toolSchemaName,
		Title: "Read a tool's argument schema",
		Description: "Read the JSON Schema of the arguments of a tool whose descriptions say it is not there. " +
			"Call it before the first call of such a tool; the answer does not change within a conversation.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"` + toolArgument +
			`":{"type":"string","description":"The name of the tool, such as segments_create"}},"required":["` + toolArgument + `"],"additionalProperties":false}`),
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)},
		Meta:        mcp.Meta{"anthropic/maxResultSizeChars": maxSchemaChars},
	}
}

// onDemand is the operations open to the connecting token whose schema tool_schema answers.
func (p *Projection) onDemand(ctx context.Context) []*operation {
	return slices.DeleteFunc(slices.Clone(p.ops), func(op *operation) bool { return op.largeArguments == nil || !op.openTo(ctx) })
}

// readSchema answers a call of tool_schema.
func (p *Projection) readSchema(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args map[string]string
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, fmt.Errorf("arguments of %s: %w", toolSchemaName, err)
	}
	var names []string
	for _, op := range p.onDemand(ctx) {
		if op.tool.Name == args[toolArgument] {
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(op.largeArguments)}}}, nil
		}
		names = append(names, op.tool.Name)
	}
	return toolError(fmt.Sprintf("%q is not a tool whose schema is read here: the list gives the whole schema of every tool but %s",
		args[toolArgument], strings.Join(names, ", "))), nil
}
