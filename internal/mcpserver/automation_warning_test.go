package mcpserver_test

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

func TestStructuralWarningsAcrossSurfaces(t *testing.T) {
	sendID := automationstep.NewID()
	t.Run("cart reminder", func(t *testing.T) {
		checkStructuralWarningsAcrossSurfaces(t, "Cart Updated", sendID, []any{
			map[string]any{"code": "purchase_ending_missing", "setting": "exitEvents"},
			map[string]any{"code": "send_before_wait", "stepId": sendID.String()},
		}, []siteapi.AutomationStructuralWarning{
			{Code: "purchase_ending_missing", Setting: siteapi.NewOptAutomationWarningSetting("exitEvents")},
			{Code: "send_before_wait", StepID: siteapi.NewOptStepID(siteapi.StepID(sendID))},
		}, []externalapi.AutomationStructuralWarning{
			{Code: "purchase_ending_missing", Setting: externalapi.NewOptAutomationWarningSetting("exitEvents")},
			{Code: "send_before_wait", StepID: externalapi.NewOptStepID(externalapi.StepID(sendID))},
		})
	})
	t.Run("order confirmation", func(t *testing.T) {
		checkStructuralWarningsAcrossSurfaces(t, "Order Completed", sendID, []any{
			map[string]any{"code": "repeat_order_skipped", "setting": "entryPolicy"},
		}, []siteapi.AutomationStructuralWarning{
			{Code: "repeat_order_skipped", Setting: siteapi.NewOptAutomationWarningSetting("entryPolicy")},
		}, []externalapi.AutomationStructuralWarning{
			{Code: "repeat_order_skipped", Setting: externalapi.NewOptAutomationWarningSetting("entryPolicy")},
		})
	})
}

func checkStructuralWarningsAcrossSurfaces(t *testing.T, action string, sendID automationstep.ID, expected []any, siteWarnings []siteapi.AutomationStructuralWarning, apiWarnings []externalapi.AutomationStructuralWarning) {
	t.Helper()
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	agent := env.MCPClient(t, bearer)
	api := env.ExternalWithToken(t, bearer)
	site := env.SiteActor(t, fixtures.OwnerJohnEmail)
	id := int64(fixtures.AutomationWinBackID)
	// test writes: exercise the MCP draft update and its returned structural warnings.
	draft := call(t, agent, "automations_update", map[string]any{
		"automationId": testhelper.ID(id), "ifMatch": testhelper.ETag(env.AutomationRevision(t.Context(), t, id)),
		"trigger":    map[string]any{"kind": "event", "selection": map[string]any{"kind": "customer", "action": action}},
		"exitEvents": []any{}, "goalEvent": nil,
		"steps": map[string]any{"steps": []any{
			map[string]any{"id": sendID.String(), "type": "email", "subject": "Still shopping?", "doc": []any{
				map[string]any{"type": "paragraph", "content": []any{
					map[string]any{"type": "text", "text": "Your cart is waiting for you.", "styles": map[string]any{}},
				}},
			}},
			map[string]any{"type": "wait", "seconds": 60},
		}},
	})
	require.False(t, draft.IsError, draft.Text)
	got := decode(t, draft.Text)
	draftRead := object(t, got, "draft")
	assert.Equal(t, expected, draftRead["structuralWarnings"])

	siteRead, err := site.SiteAutomationsGet(t.Context(), siteapi.SiteAutomationsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](id),
	})
	require.NoError(t, err)
	read, err := api.AutomationsGet(t.Context(), externalapi.AutomationsGetParams{AutomationID: testhelper.EID[externalapi.EntityID](id)})
	require.NoError(t, err)
	assert.Equal(t, siteWarnings, siteRead.Draft.Value.StructuralWarnings)
	assert.Equal(t, apiWarnings, read.Response.Draft.Value.StructuralWarnings)

	review := call(t, agent, "automations_review", map[string]any{"automationId": testhelper.ID(id)})
	require.False(t, review.IsError, review.Text)
	reviewRead := decode(t, review.Text)
	assert.Equal(t, expected, reviewRead["structuralWarnings"])
	siteReview, err := site.SiteAutomationsReview(t.Context(), siteapi.SiteAutomationsReviewParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](id),
	})
	require.NoError(t, err)
	assert.Equal(t, siteWarnings, siteReview.StructuralWarnings)
	apiReview, err := api.AutomationsReview(t.Context(), externalapi.AutomationsReviewParams{AutomationID: testhelper.EID[externalapi.EntityID](id)})
	require.NoError(t, err)
	assert.Equal(t, apiWarnings, apiReview.StructuralWarnings)

	publisher := env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsPublish, apitokens.ScopeMcpSend)
	// test writes: exercise MCP Publish with a warning-only definition.
	published := call(t, env.MCPClient(t, publisher), "automations_publish", map[string]any{
		"automationId": testhelper.ID(id), "ifMatch": testhelper.ETag(int64(got["revision"].(float64))),
	})
	require.False(t, published.IsError, published.Text)
	publishedRead := decode(t, published.Text)
	live := object(t, publishedRead, "live")
	assert.Equal(t, expected, live["structuralWarnings"])

	// test writes: exercise site Publish with a warning-only definition.
	sitePublished, err := site.SiteAutomationsPublish(t.Context(), &siteapi.RevisionInput{
		Revision: siteapi.Revision(publishedRead["revision"].(float64)),
	}, siteapi.SiteAutomationsPublishParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](id)})
	require.NoError(t, err)
	assert.Equal(t, siteWarnings, sitePublished.Live.Value.StructuralWarnings)
	// test writes: exercise external Publish with a warning-only definition.
	apiPublished, err := env.ExternalWithToken(t, publisher).AutomationsPublish(t.Context(), externalapi.AutomationsPublishParams{
		AutomationID: testhelper.EID[externalapi.EntityID](id), IfMatch: testhelper.ETag(int64(sitePublished.Revision)),
	})
	require.NoError(t, err)
	assert.Equal(t, apiWarnings, apiPublished.Response.Live.Value.StructuralWarnings)
}

func TestPurchaseEndingWarningsFollowDraftEdits(t *testing.T) {
	env := testhelper.Setup(t)
	agent := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	id := int64(fixtures.AutomationWinBackID)
	purchase := map[string]any{"selection": map[string]any{"kind": "customer", "action": "Order Completed"}}
	orderID := func(test map[string]any) map[string]any {
		return map[string]any{"selection": map[string]any{"kind": "customer", "action": "Order Completed"}, "filter": map[string]any{
			"kind": "group", "combinator": "and", "entries": []any{map[string]any{
				"kind": "property", "key": "order_id", "test": test,
			}},
		}}
	}
	purchaseWarning := []any{map[string]any{"code": "purchase_ending_missing", "setting": "exitEvents"}}
	for _, tc := range []struct {
		name     string
		trigger  string
		exits    []any
		goal     any
		warnings []any
	}{
		{name: "product view without a purchase ending", trigger: "Product Viewed", warnings: purchaseWarning},
		{name: "product add without a purchase ending", trigger: "Product Added", warnings: purchaseWarning},
		{name: "cart view without a purchase ending", trigger: "Cart Viewed", warnings: purchaseWarning},
		{name: "cart update without a purchase ending", trigger: "Cart Updated", warnings: purchaseWarning},
		{name: "checkout without a purchase ending", trigger: "Checkout Started", warnings: purchaseWarning},
		{name: "exact event names only", trigger: "checkout started"},
		{name: "purchase exit", trigger: "Cart Updated", exits: []any{purchase}},
		{name: "purchase goal", trigger: "Cart Updated", goal: purchase},
		{name: "purchase exit testing a required string", trigger: "Cart Updated", exits: []any{orderID(map[string]any{"kind": "presence", "operator": "set"})}},
		{name: "purchase exit matching any order ID", trigger: "Cart Updated", exits: []any{orderID(map[string]any{"kind": "text", "operator": "contains", "value": ""})}},
		{name: "purchase goal excluding completed orders", trigger: "Cart Updated", goal: orderID(map[string]any{"kind": "presence", "operator": "notSet"}), warnings: purchaseWarning},
	} {
		t.Run(tc.name, func(t *testing.T) {
			exits := append([]any{}, tc.exits...)
			edited := call(t, agent, "automations_update", map[string]any{
				"automationId": testhelper.ID(id), "ifMatch": testhelper.ETag(env.AutomationRevision(t.Context(), t, id)),
				"trigger": map[string]any{"kind": "event", "selection": map[string]any{"kind": "customer", "action": tc.trigger}}, "exitEvents": exits, "goalEvent": tc.goal,
			})
			require.False(t, edited.IsError, edited.Text)
			draft := object(t, decode(t, edited.Text), "draft")
			warnings, _ := draft["structuralWarnings"].([]any)
			expected := append([]any{}, tc.warnings...)
			actual := append([]any{}, warnings...)
			assert.Equal(t, expected, actual)
		})
	}
}

func TestSendBeforeWaitWarningsFollowPaths(t *testing.T) {
	env := testhelper.Setup(t)
	agent := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	id := int64(fixtures.AutomationWinBackID)
	sendID, joinID := automationstep.NewID(), automationstep.NewID()
	send := map[string]any{"id": sendID.String(), "type": "email", "subject": "Still shopping?"}
	join := map[string]any{"id": joinID.String(), "type": "email", "subject": "Your cart is waiting"}
	wait := map[string]any{"type": "wait", "seconds": 60}
	end := map[string]any{"type": "end"}
	branch := func(steps, otherwise []any) map[string]any {
		return map[string]any{"type": "branch",
			"paths": []any{map[string]any{
				"condition": map[string]any{"kind": "group", "combinator": "and", "entries": []any{
					map[string]any{"kind": "tag", "name": "vip", "operator": "has"},
				}},
				"steps": steps,
			}},
			"otherwise": map[string]any{"steps": otherwise},
		}
	}
	split := func(steps, holdout []any) map[string]any {
		return map[string]any{"type": "split", "conversionWindowDays": 7, "paths": []any{
			map[string]any{"weight": 50, "steps": steps},
			map[string]any{"weight": 50, "steps": holdout},
		}}
	}
	awaitEvent := map[string]any{
		"type": "wait_for_event", "name": "continued_shopping", "timeoutSeconds": 300,
		"awaits":   map[string]any{"kind": "event", "matchers": []any{map[string]any{"selection": map[string]any{"kind": "customer", "action": "Product Viewed"}}}},
		"arrived":  map[string]any{"steps": []any{wait}},
		"timedOut": map[string]any{"steps": []any{send}},
	}
	for _, tc := range []struct {
		name     string
		action   string
		steps    []any
		affected []automationstep.ID
	}{
		{"wait before send", "Cart Updated", []any{wait, send}, nil},
		{"wait after send", "Cart Viewed", []any{send, wait}, []automationstep.ID{sendID}},
		{"noncanonical event", "cart updated", []any{send}, nil},
		{"unrelated event", "Newsletter Signup", []any{send}, nil},
		{"branch and join", "Product Added", []any{branch([]any{wait}, []any{send}), join}, []automationstep.ID{sendID, joinID}},
		{"split and join", "Product Viewed", []any{split([]any{wait}, []any{send}), join}, []automationstep.ID{sendID, joinID}},
		{"event fork and join", "Cart Updated", []any{awaitEvent, join}, []automationstep.ID{sendID, joinID}},
		{"all branch paths wait", "Checkout Started", []any{branch([]any{wait}, []any{wait}), join}, nil},
		{"all split paths reach the join", "Cart Updated", []any{split([]any{}, []any{}), join}, []automationstep.ID{joinID}},
		{"one branch ends and the other waits", "Cart Updated", []any{branch([]any{end}, []any{wait}), join}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			edited := call(t, agent, "automations_update", map[string]any{
				"automationId": testhelper.ID(id), "ifMatch": testhelper.ETag(env.AutomationRevision(t.Context(), t, id)),
				"trigger":    map[string]any{"kind": "event", "selection": map[string]any{"kind": "customer", "action": tc.action}},
				"exitEvents": []any{map[string]any{"selection": map[string]any{"kind": "customer", "action": "Order Completed"}}},
				"steps":      map[string]any{"steps": tc.steps},
			})
			require.False(t, edited.IsError, edited.Text)
			draft := object(t, decode(t, edited.Text), "draft")
			warnings, _ := draft["structuralWarnings"].([]any)
			want := make([]any, 0, len(tc.affected))
			for _, stepID := range tc.affected {
				want = append(want, map[string]any{"code": "send_before_wait", "stepId": stepID.String()})
			}
			actual := append([]any{}, warnings...)
			assert.Equal(t, want, actual)
		})
	}
}

func TestRepeatOrderWarningFollowsEntrySettings(t *testing.T) {
	env := testhelper.Setup(t)
	agent := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	id := int64(fixtures.AutomationWinBackID)
	send := map[string]any{"type": "email", "subject": "Order confirmation"}
	wait := map[string]any{"type": "wait", "seconds": 60}
	warn := []any{map[string]any{"code": "repeat_order_skipped", "setting": "entryPolicy"}}
	for _, tc := range []struct {
		name     string
		action   string
		settings map[string]any
		steps    []any
		want     []any
	}{
		{"default once", "Order Completed", nil, []any{send}, warn},
		{"explicit once", "Order Completed", map[string]any{"entryPolicy": "once"}, []any{send, wait}, warn},
		{"default cooldown", "Order Completed", map[string]any{"entryPolicy": "again"}, []any{send}, warn},
		{"configured cooldown", "Order Completed", map[string]any{"entryPolicy": "again", "cooldownHours": 24}, []any{send}, warn},
		{"cooldown scoped to currency", "Order Completed", map[string]any{"entryPolicy": "again", "enrollmentKey": "currency"}, []any{send}, warn},
		{"key must be exact", "Order Completed", map[string]any{"enrollmentKey": "Order_ID"}, []any{send}, warn},
		{"once per order", "Order Completed", map[string]any{"enrollmentKey": "order_id"}, []any{send}, nil},
		{"cooldown per order", "Order Completed", map[string]any{"entryPolicy": "again", "enrollmentKey": "order_id"}, []any{send}, nil},
		{"wait before send", "Order Completed", map[string]any{"entryPolicy": "once", "enrollmentKey": ""}, []any{wait, send}, nil},
		{"no send", "Order Completed", nil, []any{wait}, nil},
		{"action must be exact", "order completed", nil, []any{send}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			trigger := map[string]any{"kind": "event", "selection": map[string]any{"kind": "customer", "action": tc.action}}
			maps.Copy(trigger, tc.settings)
			edited := call(t, agent, "automations_update", map[string]any{
				"automationId": testhelper.ID(id), "ifMatch": testhelper.ETag(env.AutomationRevision(t.Context(), t, id)),
				"trigger": trigger,
				"steps":   map[string]any{"steps": tc.steps},
			})
			require.False(t, edited.IsError, edited.Text)
			draft := object(t, decode(t, edited.Text), "draft")
			warnings, _ := draft["structuralWarnings"].([]any)
			assert.Equal(t, append([]any{}, tc.want...), append([]any{}, warnings...))
		})
	}
}
