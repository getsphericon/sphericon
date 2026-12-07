package emailblocks_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/emailblocks"
)

// compiled is a JSON Schema the agent is given, compiled as a validator of its own would.
func compiled(t *testing.T, schema json.RawMessage) *jsonschema.Schema {
	t.Helper()
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schema))
	require.NoError(t, err)
	c := jsonschema.NewCompiler()
	require.NoError(t, c.AddResource("schema.json", doc))
	s, err := c.Compile("schema.json")
	require.NoError(t, err)
	return s
}

// validates says whether the JSON value passes the schema.
func validates(t *testing.T, s *jsonschema.Schema, value []byte) error {
	t.Helper()
	v, err := jsonschema.UnmarshalJSON(bytes.NewReader(value))
	if err != nil {
		return err
	}
	return s.Validate(v)
}

func styleJSON(t *testing.T, s emailblocks.Style) []byte {
	t.Helper()
	out, err := json.Marshal(s)
	require.NoError(t, err)
	return out
}

// An agent starts from the example: it passes the check the save runs.
func TestTheAgentsExamplePassesTheCheck(t *testing.T) {
	example := emailblocks.AgentSchema().Example

	err := emailblocks.Check(example, style)

	require.NoError(t, err)
}

// A document and a style the check accepts pass the JSON Schema an agent is given.
func TestTheAgentsJSONSchemaAcceptsWhatTheCheckAccepts(t *testing.T) {
	agent := emailblocks.AgentSchema()
	document, styleSchema := compiled(t, agent.Document), compiled(t, agent.Style)

	golden, brandStyle := readGolden(t), styleJSON(t, style)

	goldenErr := validates(t, document, golden)
	exampleErr := validates(t, document, agent.Example)
	styleErr := validates(t, styleSchema, brandStyle)

	require.NoError(t, goldenErr, "the golden document holds every Email block and style")
	require.NoError(t, exampleErr)
	require.NoError(t, styleErr)
}

// inWords are the refusals the JSON Schema leaves to its rules in words: an address's scheme and
// characters, and what is not JSON at all.
var inWords = map[string]bool{
	"a javascript link":         true,
	"a scheme hidden by a tab":  true,
	"a relative link":           true,
	"a web link without a host": true,
	"a javascript button":       true,
	"a mailto image":            true,
	"not JSON":                  true,
}

// The JSON Schema refuses what the check refuses, but for the rules it states in words: the two are
// written from one table and cannot drift.
func TestTheAgentsJSONSchemaRefusesWhatTheCheckRefuses(t *testing.T) {
	agent := emailblocks.AgentSchema()
	document, styleSchema := compiled(t, agent.Document), compiled(t, agent.Style)

	for _, tc := range lo.Reject(refusals, func(r refusal, _ int) bool { return inWords[r.name] }) {
		t.Run(tc.name, func(t *testing.T) {
			doc := []byte(tc.doc)

			checkErr := emailblocks.Check(doc, style)
			schemaErr := validates(t, document, doc)

			require.Error(t, checkErr)
			assert.Error(t, schemaErr)
		})
	}
	for _, tc := range styleRefusals {
		t.Run(tc.name, func(t *testing.T) {
			s := style
			tc.style(&s)
			written := styleJSON(t, s)

			checkErr := emailblocks.Check([]byte(`[]`), s)
			schemaErr := validates(t, styleSchema, written)

			require.Error(t, checkErr)
			assert.Error(t, schemaErr)
		})
	}
}

// The rules in words name what the JSON Schema cannot: the addresses' schemes and the limits.
func TestTheAgentsRulesNameTheSchemesAndTheLimits(t *testing.T) {
	rules := emailblocks.AgentSchema().Rules

	joined := strings.Join(rules, "\n")
	for _, want := range []string{"https:", "mailto:", "tel:", "{{ cta_url }}", "3000", "24 levels", "Brand kit"} {
		assert.Contains(t, joined, want)
	}
}
