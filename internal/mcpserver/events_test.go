package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Whoever sends an Event writes its action, its phone, its properties and their keys (ADR 0132), so each
// reaches an agent wrapped.
func TestMCPWrapsWhatTheSenderOfAnEventWrote(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeEventsRead))

	read := call(t, s, "events_get", map[string]any{"eventId": testhelper.ID(fixtures.EventPurchaseLiamID)})
	require.False(t, read.IsError, read.Text)
	event := decode(t, read.Text)
	assert.Equal(t, wrapped("purchase"), event["action"])
	assert.Equal(t, wrapped(map[string]any{"amount": 49.0, "currency": "USD"}), event["properties"])

	listed := call(t, s, "events_properties_list", map[string]any{"action": "purchase"})
	require.False(t, listed.IsError, listed.Text)
	currency := item(t, decode(t, listed.Text), "items", 1)
	assert.Equal(t, wrapped("currency"), currency["key"])
	assert.Equal(t, wrapped([]any{"USD"}), currency["examples"])
}

// The tool answers a backfilled Event of an unknown person as POST /events does.
func TestMCPWarnsOfABackfilledEventWithoutAContact(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeEventsWrite))

	recorded := call(t, s, "events_record", map[string]any{"backfill": true, "events": []any{map[string]any{
		"subjectId": "mcp-nobody", "action": "signed_up", "clientEventId": "mcp-warned", "occurredAt": "2020-01-02T03:04:05Z",
	}}})

	require.False(t, recorded.IsError, recorded.Text)
	result := item(t, decode(t, recorded.Text), "results", 0)
	assert.Equal(t, []any{"contact_not_found"}, result["warnings"])
}

// The tool words the refusal of a repeated order fact as POST /events does.
func TestMCPAdvisesNoOrderUpdatedForAnotherRefundAmount(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeEventsWrite))
	refund := func(total float64) map[string]any {
		recorded := call(t, s, "events_record", map[string]any{"events": []any{map[string]any{
			"subjectId": "user:" + fixtures.ContactAliceEmail, "action": "Order Refunded",
			"properties": map[string]any{"order_id": "fixture-order-1", "refund_id": "mcp-back", "total": total},
		}}})
		require.False(t, recorded.IsError, recorded.Text)
		return item(t, decode(t, recorded.Text), "results", 0)
	}
	require.Equal(t, "accepted", refund(5)["status"])

	refused := refund(6)

	require.Equal(t, "failed", refused["status"])
	problem, ok := refused["error"].(map[string]any)
	require.True(t, ok, "the failed result carries its error")
	assert.Contains(t, problem["detail"], "an accepted refund does not change")
	assert.NotContains(t, problem["detail"], "Order Updated")
}

// An agent reads the Events in the order of the frontend, by when they happened (ADR 0342).
func TestMCPListsEventsByWhenTheyHappened(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeEventsRead))

	listed := call(t, s, "events_list", map[string]any{"action": fixtures.EventOrderNewestAction})

	require.False(t, listed.IsError, listed.Text)
	page := decode(t, listed.Text)
	ids := []any{
		item(t, page, "items", 0)["id"], item(t, page, "items", 1)["id"],
		item(t, page, "items", 2)["id"], item(t, page, "items", 3)["id"],
	}
	assert.Equal(t, []any{
		testhelper.ID(fixtures.EventOrderNewestID), testhelper.ID(fixtures.EventOrderNoonSecondID),
		testhelper.ID(fixtures.EventOrderNoonFirstID), testhelper.ID(fixtures.EventOrderOldestID),
	}, ids)
}

// An agent narrows the list by when the Events happened, not by when they were recorded (ADR 0374).
func TestMCPKeepsTheEventsOfAPeriodByWhenTheyHappened(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeEventsRead))

	listed := call(t, s, "events_list", map[string]any{
		"action": fixtures.EventOrderNewestAction, "occurredAfter": "2026-01-03T00:00:00Z", "occurredBefore": "2026-01-04T00:00:00Z",
	})

	require.False(t, listed.IsError, listed.Text)
	page := decode(t, listed.Text)
	assert.EqualValues(t, 1, page["totalItems"])
	first := item(t, page, "items", 0)
	assert.Equal(t, testhelper.ID(fixtures.EventOrderNewestID), first["id"])
}
