package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestAMemberCanFollowOneEventSourceInputToItsDeliveryOutcomes(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	logs := testhelper.CaptureJSONLogs(t)
	ctx := t.Context()
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	website := issueKey(t, admin, "segment")
	// test writes: the new input starts without activity and has independent delivery diagnostics.
	backend, err := admin.SiteEventSourcesAddInput(ctx, &siteapi.SiteEventSourceInputName{Name: "Backend"},
		siteapi.SiteEventSourcesAddInputParams{WorkspaceId: acme(), Platform: "segment"})
	require.NoError(t, err)

	list := func(c *siteapi.Client, workspace, input siteapi.EntityId) []siteapi.SiteTrackingAttempt {
		t.Helper()
		res, err := c.SiteLiveEventsList(ctx, siteapi.SiteLiveEventsListParams{
			WorkspaceId: workspace, InputId: siteapi.NewOptEntityId(input),
		})
		require.NoError(t, err)
		return res.Items
	}
	post := func(key, body string, status int) {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/sources/segment", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+key)
		require.Equal(t, status, env.Serve(req).Code)
	}
	activity := func(input siteapi.EntityId) siteapi.SiteEventSourceResource {
		t.Helper()
		for _, item := range listEventSources(t, member) {
			if item.InputId == input {
				return item
			}
		}
		t.Fatalf("input %s missing", input)
		return siteapi.SiteEventSourceResource{}
	}
	websiteTrack := fixtureInputMessage(t, "segment", "track_anonymous", map[string]any{"event": "Website viewed"})
	sendInputMessage(t, env, "segment", website.Key, websiteTrack)
	require.Empty(t, list(member, acme(), backend.Resource.InputId))
	assert.True(t, activity(backend.Resource.InputId).KeyLastUsedAt.Null)
	assert.True(t, activity(backend.Resource.InputId).LastDeliveredAt.Null)

	now = now.Add(2 * time.Hour)
	post(backend.Key, `{"batch":[
		{"type":"track","anonymousId":"backend-visitor","event":"Backend imported","messageId":"backend-import","timestamp":"2026-12-10T12:00:00Z","properties":{}},
		{"type":"track","anonymousId":"backend-visitor","event":"Bad item"},
		{"type":"group","userId":"backend-user","groupId":"backend-group"}
	]}`, http.StatusOK)
	backfill := activity(backend.Resource.InputId)
	require.False(t, backfill.LastDeliveredAt.Null)
	assert.WithinDuration(t, now, time.Time(backfill.LastDeliveredAt.Value), 0)

	sendInputMessage(t, env, "segment", backend.Key, fixtureInputMessage(t, "segment", "track_anonymous", map[string]any{
		"anonymousId": "backend-visitor", "event": "Backend imported", "messageId": "backend-import",
		"properties": map[string]any{"note": backend.Key, backend.Key: true},
	}))
	now = now.Add(2 * time.Hour)
	sendInputMessage(t, env, "segment", website.Key, fixtureInputMessage(t, "segment", "track_anonymous", map[string]any{"messageId": "website-next"}))
	post(backend.Key, `{"type":"group","userId":"backend-user","groupId":"backend-group"}`, http.StatusOK)
	post(backend.Key, `{"type":"track","anonymousId":"backend-visitor","event":"Bad item"}`, http.StatusBadRequest)
	post("invalid", `{"type":"track"}`, http.StatusUnauthorized)
	// test writes: only the authoritative direct feed can deliver this store's order.
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err = owner.SiteWorkspacesUpdateRevenueSettings(ctx, &siteapi.SiteUpdateRevenueSettingsInput{
		AuthoritativeOrderFeeds: []siteapi.SiteOrderFeedRuleInput{{System: "storefront", Store: "alpine", Feed: siteapi.OrderFeedDirect}},
	}, siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceId: acme()})
	require.NoError(t, err)
	sendInputMessage(t, env, "segment", backend.Key, fixtureInputMessage(t, "segment", "track_order_completed", map[string]any{
		"properties": map[string]any{
			"order_id": "order-1", "total": 59.9, "currency": "USD", "order_system": "storefront", "order_store": "alpine",
		},
	}))
	latest := activity(backend.Resource.InputId)
	assert.Equal(t, backfill.LastDeliveredAt, latest.LastDeliveredAt)
	assert.WithinDuration(t, now, time.Time(latest.KeyLastUsedAt.Value), 0)

	// test writes: renaming is the operation under test, and diagnostics retain the input.
	renamed, err := admin.SiteEventSourcesRenameInput(ctx, &siteapi.SiteEventSourceInputName{Name: "Backend renamed"},
		siteapi.SiteEventSourcesRenameInputParams{WorkspaceId: acme(), Platform: "segment", InputId: backend.Resource.InputId})
	require.NoError(t, err)
	got := list(member, acme(), renamed.InputId)
	var outcomes []siteapi.SiteTrackingOutcome
	var reasons []string
	for _, row := range got {
		assert.Equal(t, renamed.InputId, row.InputId.Value)
		assert.Equal(t, "segment", row.Source)
		outcomes = append(outcomes, row.Outcome)
		reasons = append(reasons, row.Reason)
	}
	assert.ElementsMatch(t, []siteapi.SiteTrackingOutcome{
		siteapi.SiteTrackingOutcomeAccepted, siteapi.SiteTrackingOutcomeRejected, siteapi.SiteTrackingOutcomeIgnored,
		siteapi.SiteTrackingOutcomeDuplicate, siteapi.SiteTrackingOutcomeIgnored, siteapi.SiteTrackingOutcomeRejected,
		siteapi.SiteTrackingOutcomeIgnored,
	}, outcomes)
	assert.Contains(t, reasons, "A different feed is authoritative for this order origin")
	assert.Contains(t, strings.Join(reasons, "\n"), "messageId is required")
	raw, err := json.Marshal(got)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), backend.Key)
	assert.NotContains(t, logs.String(), backend.Key)
	assert.NotContains(t, string(raw), "Website viewed")
	websiteRows := list(member, acme(), website.Resource.InputId)
	assert.Equal(t, []string{string(siteapi.SiteTrackingOutcomeAccepted), string(siteapi.SiteTrackingOutcomeAccepted)}, attemptOutcomes(websiteRows))
	outside := env.SiteActor(t, fixtures.OwnerJaneEmail)
	foreign := list(outside, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), renamed.InputId)
	assert.Empty(t, foreign)
}
