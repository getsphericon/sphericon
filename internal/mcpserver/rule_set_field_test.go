package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent writes a Set field in a Rule and reads it back as it wrote it (ADR 0125): the literal
// reaches it wrapped as data, and what does not fit, or reads an Automation's subject, is refused.
func TestMCPWritesAndReadsBackARulesSetField(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	trigger := map[string]any{"kind": "trigger"}
	create := func(actions ...any) toolReply {
		return call(t, s, "rules_create", map[string]any{"name": "Agent's plan", "triggerEvents": []any{map[string]any{"selection": map[string]any{"kind": "customer", "action": "plan_chosen"}}}, "actions": actions})
	}
	copied := map[string]any{"type": "set_field", "field": "plan", "value": map[string]any{"kind": "property", "subject": trigger, "key": "plan"}}
	literal := map[string]any{"type": "set_field", "field": "courses_completed", "value": map[string]any{"kind": "literal", "value": 3}}

	created := create(copied, literal, map[string]any{"type": "set_field", "field": "is_trial", "value": map[string]any{"kind": "clear"}})

	require.False(t, created.IsError, created.Text)
	read := decode(t, created.Text)
	actions := object(t, read, "draft")["actions"].([]any)
	assert.Equal(t, copied, actions[0])
	assert.Equal(t, map[string]any{"type": "set_field", "field": "courses_completed", "value": map[string]any{"kind": "literal", "value": wrapped(3.0)}}, actions[1], "the literal is the author's text, so wrapped")
	assert.Equal(t, map[string]any{"kind": "clear"}, actions[2].(map[string]any)["value"])

	for name, action := range map[string]map[string]any{
		"a field not in the catalogue": {"type": "set_field", "field": "no_such_field", "value": map[string]any{"kind": "clear"}},
		"a number given as text":       {"type": "set_field", "field": "courses_completed", "value": map[string]any{"kind": "literal", "value": "42"}},
		"an awaited subject":           {"type": "set_field", "field": "plan", "value": map[string]any{"kind": "property", "subject": map[string]any{"kind": "awaited", "name": "paid"}, "key": "plan"}},
		"a field the contract lacks":   {"type": "set_field", "field": "plan", "value": map[string]any{"kind": "clear", "extra": true}},
	} {
		assert.True(t, create(action).IsError, name)
	}
}

// An agent spells a Rule's enroll Action `enroll`: the earlier spelling `enroll_automation` is
// refused, and `enroll` is taken.
func TestMCPRefusesTheEarlierSpellingOfARulesEnrollAction(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	create := func(kind string) toolReply {
		return call(t, s, "rules_create", map[string]any{"name": "Agent's enroll", "triggerEvents": []any{map[string]any{"selection": map[string]any{"kind": "customer", "action": "plan_chosen"}}},
			"actions": []any{map[string]any{"type": kind, "automationId": testhelper.ID(fixtures.AutomationJobsGreetingID)}}})
	}

	assert.True(t, create("enroll_automation").IsError, "the earlier spelling")
	assert.False(t, create("enroll").IsError, "the spelling of the contract")
}
