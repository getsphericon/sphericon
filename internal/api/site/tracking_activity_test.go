package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingcall"
)

// collectRaw posts the body to the tracker's path with Acme's Collect key, as a page that sends it by hand
// does: the generated client cannot send a body the contract refuses.
func collectRaw(t *testing.T, env *testhelper.TestEnv, path, body string) int {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Collect-Key", fixtures.AcmeCollectKey)
	return env.Serve(req).Code
}

// newAttempts are the tracking attempts of Acme besides its fixture one, oldest first.
func newAttempts(t *testing.T, env *testhelper.TestEnv) []*ent.TrackingAttempt {
	t.Helper()
	attempts, err := env.Unscoped.TrackingAttempt.Query().
		Where(trackingattempt.WorkspaceID(fixtures.AcmeID), trackingattempt.IDNEQ(fixtures.TrackingAttemptAcmeID)).Order(ent.Asc(trackingattempt.FieldID)).All(t.Context())
	require.NoError(t, err)
	return attempts
}

// attemptLines are the action and the outcome of each attempt.
func attemptLines(attempts []*ent.TrackingAttempt) []string {
	return lo.Map(attempts, func(a *ent.TrackingAttempt, _ int) string { return a.Action + " " + a.Outcome })
}

func attemptOutcomes(items []siteapi.SiteTrackingAttempt) []string {
	return lo.Map(items, func(r siteapi.SiteTrackingAttempt, _ int) string { return string(r.Outcome) })
}

// A backfill sent again is a second attempt, a duplicate, of one Event, which keeps its own moment.
// request sequence: a retry is the second delivery of the same batch.
func TestARetriedBackfillIsTwoAttemptsAndOneEvent(t *testing.T) {
	env := testhelper.Setup(t)
	server := env.ExternalScoped(t, apitokens.ScopeEventsWrite, apitokens.ScopeContactsErase)
	at := noonDaysAgo(1)
	item := orderInput("alice", "Order Completed", orderProps("receipt-2000", "19.99"))
	item.ClientEventID = externalapi.NewOptNilClientEventID("receipt-2000")
	item.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(at))
	form := &externalapi.RecordEventsInput{Backfill: externalapi.NewOptBool(true), Events: []externalapi.EventInput{item}}
	// test writes: a sequence under test: the first delivery of the backfill is what makes the next one a retry
	_, err := server.EventsCreate(t.Context(), form, externalapi.EventsCreateParams{})
	require.NoError(t, err)

	// test writes: the retry is the operation under test
	_, err = server.EventsCreate(t.Context(), form, externalapi.EventsCreateParams{})

	require.NoError(t, err)
	attempts := newAttempts(t, env)
	require.Equal(t, []string{"Order Completed accepted", "Order Completed duplicate"}, attemptLines(attempts))
	assert.NotEqual(t, attempts[0].RequestID, attempts[1].RequestID)
	recorded := env.Unscoped.Event.Query().
		Where(event.WorkspaceID(fixtures.AcmeID), event.Action("Order Completed"), event.OccurredAt(at)).OnlyX(t.Context())
	assert.Equal(t, "alice", recorded.SubjectID)
}

// A rejected identify is kept with what it sent but its credentials: neither the identity token nor a key
// in its traits reaches storage.
func TestARejectedIdentifyIsKeptWithoutItsCredentials(t *testing.T) {
	env := testhelper.Setup(t)
	form := testhelper.JSONOf(t, &collectapi.CollectIdentifyInput{
		VisitorID: "attempt-only", Email: collectapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail),
		IdentityToken: collectapi.NewOptNilIdentityToken("bad-proof"),
		Traits: collectapi.NewOptNilJSONObject(collectapi.JSONObject{
			"extra": jx.Raw(`[{"api_key":"private-value","count":3,"tokenCount":2,"copy":"bad-proof"}]`),
		}),
	})

	status := collectRaw(t, env, "/collect/identify", form)

	assert.Equal(t, http.StatusBadRequest, status)
	attempt := env.Unscoped.TrackingAttempt.Query().
		Where(trackingattempt.WorkspaceID(fixtures.AcmeID), trackingattempt.VisitorID("attempt-only")).OnlyX(t.Context())
	assert.Equal(t, trackingcall.Identify, attempt.Call)
	assert.Equal(t, "rejected", attempt.Outcome)
	assert.True(t, attempt.IdentityTokenPresent)
	assert.Equal(t, "failed", attempt.IdentityVerification)
	assert.Equal(t, "the identity token does not verify: it must be an HS256 token signed with the workspace's identity secret, name a subject, email or phone, and expire within a day", attempt.Reason)
	payload, err := json.Marshal(attempt.Payload)
	require.NoError(t, err)
	assert.Contains(t, string(payload), `"count":3`)
	assert.Contains(t, string(payload), `"tokenCount":2`)
	for _, secret := range []string{"bad-proof", "private-value", fixtures.AcmeCollectKey} {
		assert.NotContains(t, string(payload), secret)
	}
}

// Live Events shows the attempts of the last day, the newest first: TrackingAttemptTansyExpired is older. A
// body that could not be read has no payload.
func TestSiteLiveEventsListShowsTheAttemptsOfTheLastDay(t *testing.T) {
	env := testhelper.Setup(t)
	toshi := env.SiteActor(t, fixtures.TansyOwnerToshiEmail)
	params := siteapi.SiteLiveEventsListParams{WorkspaceID: eid(fixtures.TansyID)}

	attempts, err := toshi.SiteLiveEventsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(attempts.Items, func(a siteapi.SiteTrackingAttempt, _ int) siteapi.EntityID { return a.ID })
	require.Equal(t, []siteapi.EntityID{eid(fixtures.TrackingAttemptTansyUnreadableID), eid(fixtures.TrackingAttemptTansyIdentifyID)}, ids)
	unreadable, identify := attempts.Items[0], attempts.Items[1]
	assert.True(t, unreadable.Payload.Null)
	assert.Equal(t, siteapi.SiteTrackingCallIdentify, identify.Call)
	assert.Empty(t, identify.Action)
	assert.Equal(t, siteapi.SiteTrackingOutcomeRejected, identify.Outcome)
	assert.True(t, identify.IdentityTokenPresent)
	assert.Equal(t, "failed", identify.IdentityVerification)
	assert.Equal(t, "identity verification failed", identify.Reason)
}

func TestSiteLiveEventsListHidesAnotherWorkspacesAttempts(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteLiveEventsListParams{WorkspaceID: eid(fixtures.TansyID)}

	_, err := jane.SiteLiveEventsList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestTheAttemptsPastADayArePruned(t *testing.T) {
	env := testhelper.Setup(t)
	env.EnqueueJob(t, jobs.PruneTrackingAttemptsArgs{})

	env.PerformEnqueuedJobs(t, jobs.PruneTrackingAttemptsArgs{})

	kept := env.Unscoped.TrackingAttempt.Query().Where(trackingattempt.WorkspaceID(fixtures.TansyID)).Order(ent.Asc(trackingattempt.FieldID)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.TrackingAttemptTansyIdentifyID, fixtures.TrackingAttemptTansyUnreadableID}, kept)
}

// A body that cannot be read is an attempt, and what it said is discarded.
func TestABodyThatCannotBeReadIsAnAttemptWithoutIt(t *testing.T) {
	env := testhelper.Setup(t)

	status := collectRaw(t, env, "/collect/events", `{"password":"discard-this"`)

	assert.Equal(t, http.StatusBadRequest, status)
	attempts := newAttempts(t, env)
	require.Equal(t, []string{" rejected"}, attemptLines(attempts))
	assert.Empty(t, attempts[0].Payload)
	assert.NotContains(t, attempts[0].Reason, "discard-this")
}

func TestSiteLiveEventsListFiltersByTheCallOfAnAttempt(t *testing.T) {
	for name, tc := range map[string]struct {
		call siteapi.OptSiteTrackingCall
		want []string
	}{
		"every call":     {siteapi.OptSiteTrackingCall{}, []string{"event|page.view", "identify|"}},
		"the identifies": {siteapi.NewOptSiteTrackingCall(siteapi.SiteTrackingCallIdentify), []string{"identify|"}},
		"the events":     {siteapi.NewOptSiteTrackingCall(siteapi.SiteTrackingCallEvent), []string{"event|page.view"}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
			params := siteapi.SiteLiveEventsListParams{WorkspaceID: eid(fixtures.GlobexID), Identifier: siteapi.NewOptString("call-filter"), Call: tc.call}

			attempts, err := jane.SiteLiveEventsList(t.Context(), params)

			require.NoError(t, err)
			calls := lo.Map(attempts.Items, func(r siteapi.SiteTrackingAttempt, _ int) string { return string(r.Call) + "|" + r.Action })
			assert.ElementsMatch(t, tc.want, calls)
		})
	}
}

// An item the API refuses in a batch is rejected alone.
func TestAPartialBatchOfTheAPIIsAnAttemptPerItem(t *testing.T) {
	env := testhelper.Setup(t)
	server := env.ExternalScoped(t, apitokens.ScopeEventsWrite, apitokens.ScopeContactsErase)
	form := &externalapi.RecordEventsInput{Events: []externalapi.EventInput{orderInput("alice", "page.view", nil), orderInput("alice", "message.sent", nil)}}

	// test writes: the batch with an invalid item is the operation under test: only that item fails
	_, err := server.EventsCreate(t.Context(), form, externalapi.EventsCreateParams{})

	require.NoError(t, err)
	attempts := newAttempts(t, env)
	require.ElementsMatch(t, []string{"page.view accepted", "message.sent rejected"}, attemptLines(attempts))
	assert.Equal(t, attempts[0].RequestID, attempts[1].RequestID)
}

func TestAPartialBatchOfTheTrackerIsAnAttemptPerItem(t *testing.T) {
	env := testhelper.Setup(t)
	browser := env.CollectAcme(t)
	form := &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{
		{VisitorID: "partly", Action: "message.sent"}, {VisitorID: "partly", Action: "page.view"},
	}}

	// test writes: the batch with a refused event is the operation under test: only that event is rejected
	err := testhelper.CollectEvents(t.Context(), browser, form)

	testhelper.CollectRefusal(t, err, http.StatusBadRequest)
	attempts := newAttempts(t, env)
	lines := attemptLines(attempts)
	assert.ElementsMatch(t, []string{"message.sent rejected", "page.view accepted"}, lines)
}

// A batch the schema refuses keeps every item, each with what it said.
func TestABatchTheSchemaRefusesIsAnAttemptPerItem(t *testing.T) {
	env := testhelper.Setup(t)
	form := testhelper.Document(t, map[string]any{"sentAt": "2026-01-01T00:00:00Z", "events": []map[string]any{
		{"visitorId": "schema-one", "clientEventId": "id-schema-one", "action": "page.view"},
		{"visitorId": "schema-two", "clientEventId": "id-schema-two", "action": 17},
	}})

	status := collectRaw(t, env, "/collect/events", form)

	assert.Equal(t, http.StatusBadRequest, status)
	attempts := newAttempts(t, env)
	visitors := lo.Map(attempts, func(a *ent.TrackingAttempt, _ int) any { return a.Payload["visitorId"] })
	require.ElementsMatch(t, []any{"schema-one", "schema-two"}, visitors)
	assert.Equal(t, attempts[0].RequestID, attempts[1].RequestID)
	for _, attempt := range attempts {
		assert.Equal(t, "rejected", attempt.Outcome)
		assert.Contains(t, attempt.Reason, `decode field "events": callback: decode CollectEventInput: callback: decode field "action"`)
	}
}

// The report's day is the Workspace's own: what Tansy's Contacts did after Tokyo's midnight is the next
// day's, and Vera's page view of the evening before is not in it. A Contact is listed once, by the last of
// its actions that counts, which an update of an Order is not and a visit is.
func TestSiteAnalyticsRecentActivityIsOfTheWorkspacesDayAndOfTheLastQualifyingAction(t *testing.T) {
	env := testhelper.Setup(t)
	toshi := env.SiteActor(t, fixtures.TansyOwnerToshiEmail)
	minas := env.Unscoped.Event.GetX(t.Context(), fixtures.EventTansyMinaID)
	day := minas.OccurredAt.UTC().AddDate(0, 0, 1).Format(time.DateOnly)
	params := siteapi.SiteAnalyticsRecentActivityParams{WorkspaceID: eid(fixtures.TansyID), Day: siteapi.NewOptString(day)}

	report, err := toshi.SiteAnalyticsRecentActivity(t.Context(), params)

	require.NoError(t, err)
	at := minas.OccurredAt
	lines := lo.Map(report.Items, func(item siteapi.SiteRecentActivityItem, _ int) string {
		return item.ContactLabel + " " + item.Action + " " + time.Time(item.OccurredAt).Sub(at).String()
	})
	assert.Equal(t, []string{"vera@tansy.test visit.started 3h0m0s", "otto@tansy.test Order Completed 1h0m0s", "mina@tansy.test page.view 0s"}, lines)
}
