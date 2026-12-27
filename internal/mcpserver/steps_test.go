package mcpserver_test

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// readSteps is a version's steps as an agent reads them back: the root path and its Steps.
type readSteps struct {
	ID    string           `json:"id"`
	Steps []map[string]any `json:"steps"`
}

// An agent reads a version back as its Steps in order (ADR 0122): the root path, each Step typed by
// `type` with only its kind's fields and an id, so it can show the flow as a numbered list before
// asking for a Publish.
func TestMCPReadsAnAutomationVersionBackAsItsStepsInOrder(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	var steps map[string]any
	require.NoError(t, json.Unmarshal([]byte(`{"steps":[
		{"type":"email","subject":"Welcome","doc":[{"type":"paragraph","content":[{"type":"text","text":"Hi","styles":{}}]}]},
		{"type":"wait","seconds":3600},
		{"type":"apply_tag","tag":"welcomed"},
		{"type":"end"}
	]}`), &steps))
	created := call(t, s, "automations_create", map[string]any{"name": "Agent's welcome", "trigger": map[string]any{"kind": "event", "selection": map[string]any{"kind": "customer", "action": "signup"}}, "steps": steps})
	require.False(t, created.IsError, created.Text)
	var made struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(created.Text), &made))

	got := call(t, s, "automations_get", map[string]any{"automationId": made.ID})

	require.False(t, got.IsError, got.Text)
	var read struct {
		Draft struct {
			Steps readSteps `json:"steps"`
		} `json:"draft"`
	}
	require.NoError(t, json.Unmarshal([]byte(got.Text), &read))
	path := read.Draft.Steps
	assert.NotEmpty(t, path.ID, "the root path has an id")
	kinds := make([]automationstep.Kind, len(path.Steps))
	for i, st := range path.Steps {
		kind, _ := st["type"].(string)
		kinds[i] = automationstep.Kind(kind)
		assert.NotEmpty(t, st["id"], "step %d has an id", i+1)
	}
	assert.Equal(t, []automationstep.Kind{automationstep.KindEmail, automationstep.KindWait, automationstep.KindApplyTag, automationstep.KindEnd}, kinds)
	assert.Equal(t, wrapped("Welcome"), path.Steps[0]["subject"])
	assert.InDelta(t, 3600, path.Steps[1]["seconds"], 0)
	assert.NotContains(t, path.Steps[1], "subject", "a Step carries only its kind's fields")
	assert.Equal(t, "welcomed", path.Steps[2]["tag"])
}

// tool_schema answers the Step union for the tool that writes an Automation: its path's Steps refer to
// the union, which holds the closed model of every kind, and every reference resolves.
func TestMCPToolCarriesTheStepUnionInDefs(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsWrite))
	raw, schema := schemaOf(t, s, "automations_create")

	steps := schema.Defs["AutomationPathInput"]["properties"].(map[string]any)["steps"].(map[string]any)
	mapping := variants(t, schema.Defs, "AutomationStepInput", "type")

	assert.Equal(t, "#/$defs/AutomationPathInput", refOf(schema.Properties["steps"]))
	assert.Equal(t, "#/$defs/AutomationStepInput", steps["items"].(map[string]any)["$ref"])
	everyKind := lo.Map([]automationstep.Kind{
		automationstep.KindEmail, automationstep.KindTelegram, automationstep.KindSMS, automationstep.KindWhatsApp, automationstep.KindWait,
		automationstep.KindWaitUntil, automationstep.KindApplyTag, automationstep.KindRemoveTag, automationstep.KindHTTP,
		automationstep.KindEnd, automationstep.KindBranch, automationstep.KindSplit, automationstep.KindWaitForEvent, automationstep.KindEnroll,
		automationstep.KindSetField, automationstep.KindNotify, automationstep.KindOptOut,
	}, func(k automationstep.Kind, _ int) string { return string(k) })
	mappedKinds := lo.Keys(mapping)
	assert.ElementsMatch(t, everyKind, mappedKinds, "every kind of Step")
	assert.Equal(t, "#/$defs/WaitStepInput", mapping["wait"])
	assert.Equal(t, "#/$defs/WaitForEventStepInput", mapping["wait_for_event"])
	assert.Equal(t, "#/$defs/BranchStepInput", mapping["branch"])
	assert.Equal(t, "#/$defs/EnrollStepInput", mapping["enroll"])
	assert.Equal(t, "#/$defs/SetFieldStepInput", mapping["set_field"])
	assert.Equal(t, "#/$defs/NotifyStepInput", mapping["notify"])
	assert.Equal(t, "#/$defs/RecordOptOutStepInput", mapping["record_opt_out"])
	until := variants(t, schema.Defs, "WaitUntilMomentInput", "form")
	assert.Equal(t, map[string]string{"time_of_day": "#/$defs/WaitUntilTimeOfDayInput", "date": "#/$defs/WaitUntilDateInput"}, until, "a Wait until's moment is a union of its own, by form")
	assert.Contains(t, schema.Defs, "ListTestInput", "a Trigger's filter tests a list property")
	assert.Contains(t, schema.Defs, "ElementFilterNodeInput")
	assert.Empty(t, unresolvedRefs(raw, schema.Defs))
}

// An agent writes a Set field and a Notify step and reads them back as it wrote them (ADR 0125), so it
// can show a flow that sets a field and tells the team before asking for a Publish.
func TestMCPWritesAndReadsBackASetFieldAndANotifyStep(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	member := string(testhelper.EID[externalapi.EntityID](fixtures.AcmeOwnerMembershipID))
	setField := map[string]any{"type": "set_field", "field": "plan", "value": map[string]any{"kind": "literal", "value": "pro"}}
	notify := map[string]any{"type": "notify", "membershipIds": []any{member}, "text": "A lead asked for a demo"}
	created := call(t, s, "automations_create", map[string]any{"name": "Agent's hand-off", "trigger": map[string]any{"kind": "event", "selection": map[string]any{"kind": "customer", "action": "demo.requested"}},
		"steps": map[string]any{"steps": []any{setField, notify}}})
	require.False(t, created.IsError, created.Text)
	var made struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(created.Text), &made))

	got := call(t, s, "automations_get", map[string]any{"automationId": made.ID})

	require.False(t, got.IsError, got.Text)
	var read struct {
		Draft struct {
			Steps readSteps `json:"steps"`
		} `json:"draft"`
	}
	require.NoError(t, json.Unmarshal([]byte(got.Text), &read))
	require.Equal(t, []any{"set_field", "notify"}, fieldValues(read.Draft.Steps.Steps, "type"))
	assert.Equal(t, "plan", read.Draft.Steps.Steps[0]["field"])
	assert.Equal(t, map[string]any{"kind": "literal", "value": map[string]any{"untrusted_data": "pro"}}, read.Draft.Steps.Steps[0]["value"], "a literal is handed over as data")
	assert.Equal(t, []any{member}, read.Draft.Steps.Steps[1]["membershipIds"])
	assert.Equal(t, map[string]any{"untrusted_data": "A lead asked for a demo"}, read.Draft.Steps.Steps[1]["text"], "the text is handed over as data")
}
