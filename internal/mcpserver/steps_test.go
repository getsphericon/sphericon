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

// The tool that writes an Automation carries the Step union in `$defs`: its path's Steps refer to
// the union, whose discriminator maps every kind to its closed model, and every reference
// resolves.
func TestMCPToolCarriesTheStepUnionInDefs(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsWrite))
	tools := listedTools(t, s)
	require.Contains(t, tools, "automations_create")
	raw, err := json.Marshal(tools["automations_create"].InputSchema)
	require.NoError(t, err)
	var schema struct {
		Properties map[string]map[string]any `json:"properties"`
		Defs       map[string]map[string]any `json:"$defs"`
	}
	require.NoError(t, json.Unmarshal(raw, &schema))

	steps := schema.Defs["AutomationPathInput"]["properties"].(map[string]any)["steps"].(map[string]any)
	mapping := schema.Defs["AutomationStepInput"]["discriminator"].(map[string]any)["mapping"].(map[string]any)

	assert.Equal(t, "#/$defs/AutomationPathInput", refOf(schema.Properties["steps"]))
	assert.Equal(t, "#/$defs/AutomationStepInput", steps["items"].(map[string]any)["$ref"])
	everyKind := lo.Map([]automationstep.Kind{
		automationstep.KindEmail, automationstep.KindTelegram, automationstep.KindSMS, automationstep.KindWait,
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
	until := schema.Defs["WaitUntilMomentInput"]["discriminator"].(map[string]any)["mapping"].(map[string]any)
	assert.Equal(t, map[string]any{"time_of_day": "#/$defs/WaitUntilTimeOfDayInput", "date": "#/$defs/WaitUntilDateInput"}, until, "a Wait until's moment is a union of its own, by form")
	assert.Empty(t, unresolvedRefs(raw, schema.Defs))
}

// An agent writes a Wait until in the version tree and reads it back as it wrote it (ADR 0126), so
// it can show "the next weekday at 9:00" before asking for a Publish.
func TestMCPWritesAndReadsBackAWaitUntil(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	until := map[string]any{"form": "time_of_day", "localTime": "09:00", "weekdays": []any{"monday", "friday"}}
	created := call(t, s, "automations_create", map[string]any{"name": "Agent's mornings", "trigger": map[string]any{"kind": "event", "selection": map[string]any{"kind": "customer", "action": "signup"}},
		"steps": map[string]any{"steps": []any{map[string]any{"type": "wait_until", "until": until}}}})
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
	kinds := fieldValues(read.Draft.Steps.Steps, "type")
	require.Equal(t, []any{"wait_until"}, kinds)
	step := read.Draft.Steps.Steps[0]
	assert.Equal(t, "wait_until", step["type"])
	assert.Equal(t, until, step["until"])
}

// An agent writes a Wait until on a date (ADR 0126) and reads it back as it wrote it; one naming a
// Custom field that is not a datetime is refused, naming the Step.
func TestMCPWritesAWaitUntilOnADateAndRefusesAFieldThatIsNoDatetime(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	until := map[string]any{"form": "date", "field": map[string]any{"kind": "customField", "key": "trial_ends_at"},
		"recurrence": "once", "offsetDays": float64(-3), "localTime": "10:00"}
	created := call(t, s, "automations_create", map[string]any{"name": "Trial ending", "trigger": map[string]any{"kind": "event", "selection": map[string]any{"kind": "customer", "action": "signup"}},
		"steps": map[string]any{"steps": []any{map[string]any{"type": "wait_until", "until": until}}}})
	require.False(t, created.IsError, created.Text)
	var made struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(created.Text), &made))
	onPlan := map[string]any{"form": "date", "field": map[string]any{"kind": "customField", "key": "plan"},
		"recurrence": "once", "offsetDays": 0, "localTime": "10:00"}

	got := call(t, s, "automations_get", map[string]any{"automationId": made.ID})
	refused := call(t, s, "automations_create", map[string]any{"name": "On the plan", "trigger": map[string]any{"kind": "event", "selection": map[string]any{"kind": "customer", "action": "signup"}},
		"steps": map[string]any{"steps": []any{map[string]any{"type": "wait_until", "until": onPlan}}}})

	require.False(t, got.IsError, got.Text)
	var read struct {
		Draft struct {
			Steps readSteps `json:"steps"`
		} `json:"draft"`
	}
	require.NoError(t, json.Unmarshal([]byte(got.Text), &read))
	kinds := fieldValues(read.Draft.Steps.Steps, "type")
	require.Equal(t, []any{"wait_until"}, kinds)
	assert.Equal(t, until, read.Draft.Steps.Steps[0]["until"])
	assert.True(t, refused.IsError)
	assert.Contains(t, refused.Text, "not a datetime")
}

// An agent writes a Wait for event in the version tree and reads it back as it wrote it (ADR 0124),
// with its paths, so it can show "wait up to three days for a purchase" before asking for a Publish.
func TestMCPWritesAndReadsBackAWaitForEvent(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	awaits := map[string]any{"kind": "event", "matchers": []any{map[string]any{"selection": map[string]any{"kind": "customer", "action": "order.created"}}}}
	thanks := map[string]any{"type": "apply_tag", "tag": "buyer"}
	created := call(t, s, "automations_create", map[string]any{"name": "Agent's purchase wait", "trigger": map[string]any{"kind": "event", "selection": map[string]any{"kind": "customer", "action": "signup"}},
		"steps": map[string]any{"steps": []any{map[string]any{
			"type": "wait_for_event", "name": "purchase", "timeoutSeconds": 259200, "awaits": awaits,
			"arrived": map[string]any{"steps": []any{thanks}}, "timedOut": map[string]any{"steps": []any{}},
		}}}})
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
	kinds := fieldValues(read.Draft.Steps.Steps, "type")
	require.Equal(t, []any{"wait_for_event"}, kinds)
	step := read.Draft.Steps.Steps[0]
	assert.Equal(t, "wait_for_event", step["type"])
	assert.Equal(t, "purchase", step["name"])
	assert.Equal(t, awaits, step["awaits"])
	arrived := step["arrived"].(map[string]any)
	assert.NotEmpty(t, arrived["id"])
	children := arrived["steps"].([]any)
	tags := make([]any, 0, len(children))
	for _, child := range children {
		tags = append(tags, child.(map[string]any)["tag"])
	}
	assert.Equal(t, []any{"buyer"}, tags)
}

// An agent writes a Set field and a Notify step and reads them back as it wrote them (ADR 0125), so it
// can show a flow that sets a field and tells the team before asking for a Publish.
func TestMCPWritesAndReadsBackASetFieldAndANotifyStep(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	member := string(testhelper.EID[externalapi.EntityId](fixtures.AcmeOwnerMembershipID))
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

// An agent writes a Set field step that copies a property of an HTTP step's response and reads it
// back with its subject as written; one naming no HTTP step before it is refused.
func TestMCPWritesAndReadsBackASetFieldStepOfAnHTTPResponse(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	shop := map[string]any{"type": "http", "name": "shop", "url": "https://example.com/coupon", "body": "{}"}
	setField := map[string]any{"type": "set_field", "field": "plan", "value": map[string]any{
		"kind": "property", "key": "coupon", "subject": map[string]any{"kind": "http", "name": "shop"}}}
	write := func(steps ...any) toolReply {
		return call(t, s, "automations_create", map[string]any{"name": "Coupon", "trigger": map[string]any{"kind": "event", "selection": map[string]any{"kind": "customer", "action": "demo.requested"}},
			"steps": map[string]any{"steps": steps}})
	}

	created := write(shop, setField)
	refused := write(setField, shop)

	require.False(t, created.IsError, created.Text)
	var made struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(created.Text), &made))
	got := call(t, s, "automations_get", map[string]any{"automationId": made.ID})
	var read struct {
		Draft struct {
			Steps readSteps `json:"steps"`
		} `json:"draft"`
	}
	require.NoError(t, json.Unmarshal([]byte(got.Text), &read))
	assert.Equal(t, map[string]any{"kind": "property", "key": "coupon", "subject": map[string]any{"kind": "http", "name": "shop"}}, read.Draft.Steps.Steps[1]["value"])
	assert.True(t, refused.IsError, "no HTTP step before the Set field")
}

// An agent writes a Set field that copies a property of an awaited Event and reads it back with the
// Wait for event's name in a field of its own, and one naming no earlier Wait for event is refused.
func TestMCPWritesAndReadsBackASetFieldOfAnAwaitedEvent(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	wait := map[string]any{
		"type": "wait_for_event", "name": "purchase", "timeoutSeconds": 3600,
		"awaits":  map[string]any{"kind": "event", "matchers": []any{map[string]any{"selection": map[string]any{"kind": "customer", "action": "order.created"}}}},
		"arrived": map[string]any{"steps": []any{}}, "timedOut": map[string]any{"steps": []any{}},
	}
	setField := func(name string) map[string]any {
		return map[string]any{"type": "set_field", "field": "plan", "value": map[string]any{
			"kind": "property", "subject": map[string]any{"kind": "awaited", "name": name}, "key": "product"}}
	}
	write := func(name string) toolReply {
		return call(t, s, "automations_create", map[string]any{"name": "Agent's copy", "trigger": map[string]any{"kind": "event", "selection": map[string]any{"kind": "customer", "action": "demo.requested"}},
			"steps": map[string]any{"steps": []any{wait, setField(name)}}})
	}
	created := write("purchase")
	require.False(t, created.IsError, created.Text)
	var made struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(created.Text), &made))

	got := call(t, s, "automations_get", map[string]any{"automationId": made.ID})
	refused := write("refund")

	require.False(t, got.IsError, got.Text)
	var read struct {
		Draft struct {
			Steps readSteps `json:"steps"`
		} `json:"draft"`
	}
	require.NoError(t, json.Unmarshal([]byte(got.Text), &read))
	value := read.Draft.Steps.Steps[1]["value"].(map[string]any)
	assert.Equal(t, map[string]any{"kind": "awaited", "name": "purchase"}, value["subject"])
	assert.True(t, refused.IsError, "a Wait for event no Step before it names is refused")
}

func TestMCPWritesAndReadsBackAnAwaitedListTest(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	const condition = `{"kind":"group","combinator":"and","entries":[
		{"kind":"property","of":{"kind":"awaited","name":"purchase"},"key":"products","test":{"kind":"list","filter":{
			"kind":"group","combinator":"and","entries":[{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":"Y"}}]
		}}}
	]}`
	var steps map[string]any
	require.NoError(t, json.Unmarshal([]byte(`{"steps":[
		{"type":"wait_for_event","name":"purchase","timeoutSeconds":3600,"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"order.created"}}]},
			"arrived":{"steps":[]},"timedOut":{"steps":[]}},
		{"type":"wait_for_event","name":"review","timeoutSeconds":3600,"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"review.posted"}}],"condition":`+condition+`},
			"arrived":{"steps":[]},"timedOut":{"steps":[]}}
	]}`), &steps))
	created := call(t, s, "automations_create", map[string]any{
		"name": "Reviews after a purchase", "trigger": map[string]any{"kind": "event", "selection": map[string]any{"kind": "customer", "action": "signup"}}, "steps": steps,
	})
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
	step, found := lo.Find(read.Draft.Steps.Steps, func(step map[string]any) bool {
		return step["name"] == "review"
	})
	require.True(t, found, "review Wait for event is present")
	awaits := step["awaits"].(map[string]any)
	raw, err := json.Marshal(awaits["condition"])
	require.NoError(t, err)
	assert.JSONEq(t, condition, string(raw))
}
