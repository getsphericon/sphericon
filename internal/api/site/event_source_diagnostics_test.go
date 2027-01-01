package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func liveEventIDs(items []siteapi.SiteTrackingAttempt) []siteapi.EntityID {
	return lo.Map(items, func(attempt siteapi.SiteTrackingAttempt, _ int) siteapi.EntityID { return attempt.ID })
}

// Any Member follows one input, or one platform, to what became of its messages (ADR 0236).
func TestSiteLiveEventsListFollowsAnEventSource(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.EventInputsMemberEmail)
	backend := []siteapi.EntityID{
		eid(fixtures.AttemptEventInputsBackendAcceptedID), eid(fixtures.AttemptEventInputsBackendDuplicateID),
		eid(fixtures.AttemptEventInputsBackendIgnoredID), eid(fixtures.AttemptEventInputsBackendRejectedID),
	}
	for name, tc := range map[string]struct {
		params siteapi.SiteLiveEventsListParams
		want   []siteapi.EntityID
	}{
		"an input":   {siteapi.SiteLiveEventsListParams{InputID: siteapi.NewOptEntityID(eid(fixtures.EventInputsBackendID))}, backend},
		"a platform": {siteapi.SiteLiveEventsListParams{Source: siteapi.NewOptString("segment")}, append([]siteapi.EntityID{eid(fixtures.AttemptEventInputsWebsiteID)}, backend...)},
		"the ignored messages of a platform": {siteapi.SiteLiveEventsListParams{
			Source: siteapi.NewOptString("segment"), Outcome: siteapi.NewOptSiteTrackingOutcome(siteapi.SiteTrackingOutcomeIgnored),
		}, []siteapi.EntityID{eid(fixtures.AttemptEventInputsBackendIgnoredID)}},
	} {
		t.Run(name, func(t *testing.T) {
			params := tc.params
			params.WorkspaceID = eid(fixtures.EventInputsID)

			live, err := member.SiteLiveEventsList(t.Context(), params)

			require.NoError(t, err)
			ids := liveEventIDs(live.Items)
			assert.ElementsMatch(t, tc.want, ids)
		})
	}
}

func TestSiteLiveEventsListShowsNothingOfAnotherWorkspacesInput(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteLiveEventsListParams{
		WorkspaceID: eid(fixtures.AcmeID), InputID: siteapi.NewOptEntityID(eid(fixtures.EventInputsBackendID)),
	}

	live, err := john.SiteLiveEventsList(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, live.Items)
}

// inputAttempt is what an attempt says became of a message.
type inputAttempt struct {
	Action, Outcome, Reason string
	InputID                 int64
}

func newInputAttemptViews(t *testing.T, env *testhelper.TestEnv) []inputAttempt {
	t.Helper()
	attempts := newInputAttempts(t, env)
	views := make([]inputAttempt, 0, len(attempts))
	for _, attempt := range attempts {
		views = append(views, inputAttempt{attempt.Action, attempt.Outcome, attempt.Reason, *attempt.EventSourceInputID})
	}
	return views
}

// Each message of a batch is an attempt of its input, with the reason of a refusal.
func TestEventSourceBatchRecordsAnAttemptPerMessage(t *testing.T) {
	env := testhelper.Setup(t)
	const batch = `{"batch":[
		{"type":"track","anonymousId":"backend-visitor","event":"Backend imported","messageId":"backend-import","properties":{}},
		{"type":"track","anonymousId":"backend-visitor","event":"Bad item"},
		{"type":"group","userId":"backend-user","groupId":"backend-group"}
	]}`

	answer := deliverToInput(t, env, "/sources/segment", eventInputKey("inbackendkp2"), batch)

	require.Equal(t, http.StatusOK, answer.Code)
	attempts := newInputAttemptViews(t, env)
	outcomes := lo.Map(attempts, func(attempt inputAttempt, _ int) string { return attempt.Action + ": " + attempt.Outcome })
	require.Equal(t, []string{"Backend imported: accepted", ": rejected", ": ignored"}, outcomes)
	assert.Contains(t, attempts[1].Reason, "messageId is required")
	inputs := lo.Uniq(lo.Map(attempts, func(attempt inputAttempt, _ int) int64 { return attempt.InputID }))
	assert.Equal(t, []int64{fixtures.EventInputsBackendID}, inputs)
}

// The Workspace takes the orders of this store from its own server, so the same order forwarded by an Event
// source is ignored, and the attempt says why.
func TestEventSourceOrderOfAStoreAnotherFeedOwnsIsIgnored(t *testing.T) {
	env := testhelper.Setup(t)
	order := fixtureInputMessage(t, "segment", "track_order_completed", map[string]any{"properties": map[string]any{
		"order_id": "order-1", "total": 59.9, "currency": "USD", "order_system": "storefront", "order_store": "event-inputs",
	}})

	answer := deliverToInput(t, env, "/sources/segment", eventInputKey("inbackendkp2"), order)

	require.Equal(t, http.StatusOK, answer.Code)
	attempts := newInputAttemptViews(t, env)
	assert.Equal(t, []inputAttempt{
		{"Order Completed", "ignored", "A different feed is authoritative for this order origin", fixtures.EventInputsBackendID},
	}, attempts)
}
