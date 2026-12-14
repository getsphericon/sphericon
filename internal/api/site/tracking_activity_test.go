package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/trackingattempt"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestRetriedBackfillAppearsTwiceInLiveEventsAndOnceOnThePurchaseDay(t *testing.T) {
	env := testhelper.Setup(t)
	shop := newShop(t, env)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	at := noonDaysAgo(1)
	item := orderInput("alice", "Order Completed", orderProps("receipt-2000", "19.99"))
	item.ClientEventId = externalapi.NewOptNilClientEventId("receipt-2000")
	item.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(at))
	request := &externalapi.RecordEventsInput{Backfill: externalapi.NewOptBool(true), Events: []externalapi.EventInput{item}}
	for range 2 {
		// test writes: the retried backfill is the operation under test: it appears twice in the live events
		_, err := shop.api.EventsCreate(t.Context(), request, externalapi.EventsCreateParams{})
		require.NoError(t, err)
	}

	live, err := member.SiteLiveEventsList(t.Context(), siteapi.SiteLiveEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Identifier: siteapi.NewOptString("receipt-2000"),
	})
	require.NoError(t, err)
	liveOutcomes := attemptOutcomes(live.Items)
	require.Equal(t, []string{"duplicate", "accepted"}, liveOutcomes)
	assert.NotEqual(t, live.Items[0].RequestId, live.Items[1].RequestId)

	log, err := member.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Action: siteapi.NewOptString("Order Completed"), ContactId: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.ContactAliceID))})
	require.NoError(t, err)
	purchases := lo.Filter(log.Items, func(event siteapi.SiteEventResource, _ int) bool {
		props, _ := event.Properties.Get()
		return string(props["order_id"]) == `"receipt-2000"`
	})
	purchasedAt := lo.Map(purchases, func(event siteapi.SiteEventResource, _ int) int64 { return time.Time(event.OccurredAt).Unix() })
	assert.Equal(t, []int64{at.Unix()}, purchasedAt)
	report, err := member.SiteAnalyticsRecentActivity(t.Context(), siteapi.SiteAnalyticsRecentActivityParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Day: siteapi.NewOptString(at.Format(time.DateOnly)),
	})
	require.NoError(t, err)
	alice := activityOfAlice(report.Items)
	aliceActions := activityActions(alice)
	require.Equal(t, []string{"Order Completed"}, aliceActions)
	assert.True(t, at.Equal(time.Time(alice[0].OccurredAt)))
}

func TestLiveEventsKeepRejectedIdentifyWithoutCredentialsUntilErasure(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/collect/identify", strings.NewReader(
		`{"visitorId":"attempt-only","email":"`+fixtures.ContactAliceEmail+`","identityToken":"bad-proof","traits":{"extra":[{"api_key":"private-value","count":3,"tokenCount":2,"copy":"bad-proof"}]}}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Collect-Key", fixtures.AcmeCollectKey)
	w := env.Serve(req)
	require.GreaterOrEqual(t, w.Code, 400)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteLiveEventsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Identifier: siteapi.NewOptString("attempt-only")}
	result, err := member.SiteLiveEventsList(ctx, params)
	require.NoError(t, err)
	actions := lo.Map(result.Items, func(r siteapi.SiteTrackingAttempt, _ int) string { return string(r.Call) + "|" + r.Action })
	require.Equal(t, []string{"identify|"}, actions)
	row := result.Items[0]
	assert.Equal(t, "rejected", string(row.Outcome))
	assert.True(t, row.IdentityTokenPresent)
	assert.Equal(t, "failed", row.IdentityVerification)
	assert.NotEmpty(t, row.Reason)

	// A masked API response alone cannot establish that credentials never reached storage.
	stored := env.DB.Scoped(fixtures.AcmeID).TrackingAttempt().Query().Where(trackingattempt.VisitorID("attempt-only")).OnlyX(ctx)
	raw, err := json.Marshal(stored.Payload)
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"count":3`)
	assert.Contains(t, string(raw), `"tokenCount":2`)
	for _, secret := range []string{"bad-proof", "private-value", fixtures.AcmeCollectKey} {
		assert.NotContains(t, string(raw), secret)
	}

	foreign := env.SiteActor(t, fixtures.OwnerJaneEmail)
	_, err = foreign.SiteLiveEventsList(ctx, params)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	// test writes: the erasure is the operation under test: rejected identifies stay until it
	err = newShop(t, env).api.ContactErasuresCreate(ctx, &externalapi.ContactErasureInput{Email: externalapi.NewOptEmailAddress(fixtures.ContactAliceEmail)}, externalapi.ContactErasuresCreateParams{})
	require.NoError(t, err)
	result, err = member.SiteLiveEventsList(ctx, params)
	require.NoError(t, err)
	assert.Empty(t, result.Items)
}

func TestLiveEventsDiscardMalformedBodyAndExpireAfterADay(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/collect/events", strings.NewReader(`{"password":"discard-this"`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Collect-Key", fixtures.AcmeCollectKey)
	require.Equal(t, http.StatusBadRequest, env.Serve(req).Code)
	params := siteapi.SiteLiveEventsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}
	read := func() []siteapi.SiteTrackingAttempt {
		t.Helper()
		res, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteLiveEventsList(t.Context(), params)
		require.NoError(t, err)
		return res.Items
	}
	rejected := read()
	rejectedOutcomes := attemptOutcomes(rejected)
	require.Equal(t, []string{"rejected"}, rejectedOutcomes)
	assert.True(t, rejected[0].Payload.Null)
	clock.Advance(24*time.Hour + time.Second)
	expired := read()
	assert.Empty(t, expired)
	env.EnqueueJob(t, jobs.PruneTrackingAttemptsArgs{})
	env.PerformEnqueuedJobs(t, jobs.PruneTrackingAttemptsArgs{})
	kept := env.DB.Scoped(fixtures.AcmeID).TrackingAttempt().Query().IDsX(t.Context())
	assert.Empty(t, kept)
}

func TestLiveEventsFilterByTheCallOfAnAttempt(t *testing.T) {
	env := testhelper.Setup(t)
	browser := env.CollectWithKey(t, fixtures.AcmeCollectKey)
	// test writes: an Event and an Identify through the tracker are the two calls the filter tells apart
	require.NoError(t, browser.CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{{VisitorId: "call-filter", Action: "page.view"}}}))
	// test writes: the identify is the second call the filter tells apart from the Event
	_, err := browser.CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{VisitorId: "call-filter", Email: collectapi.NewOptNilEmailAddress(collectapi.EmailAddress(fixtures.ContactAliceEmail))})
	require.NoError(t, err)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	list := func(call siteapi.OptSiteTrackingCall) []string {
		res, err := member.SiteLiveEventsList(t.Context(), siteapi.SiteLiveEventsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Identifier: siteapi.NewOptString("call-filter"), Call: call})
		require.NoError(t, err)
		return lo.Map(res.Items, func(r siteapi.SiteTrackingAttempt, _ int) string { return string(r.Call) + "|" + r.Action })
	}
	assert.ElementsMatch(t, []string{"event|page.view", "identify|"}, list(siteapi.OptSiteTrackingCall{}))
	assert.Equal(t, []string{"identify|"}, list(siteapi.NewOptSiteTrackingCall(siteapi.SiteTrackingCallIdentify)))
	assert.Equal(t, []string{"event|page.view"}, list(siteapi.NewOptSiteTrackingCall(siteapi.SiteTrackingCallEvent)))
}

func TestLiveEventsKeepAPartialBatchFailurePerItem(t *testing.T) {
	env := testhelper.Setup(t)
	shop := newShop(t, env)
	valid := orderInput("alice", "page.view", nil)
	invalid := orderInput("alice", "email.sent", nil)
	// test writes: the batch with an invalid item is the operation under test: only that item fails
	_, err := shop.api.EventsCreate(t.Context(), &externalapi.RecordEventsInput{Events: []externalapi.EventInput{valid, invalid}}, externalapi.EventsCreateParams{})
	require.NoError(t, err)
	rows, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteLiveEventsList(t.Context(), siteapi.SiteLiveEventsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	attempts := lo.Map(rows.Items, func(r siteapi.SiteTrackingAttempt, _ int) string { return r.Action + " " + string(r.Outcome) })
	require.Equal(t, []string{"email.sent rejected", "page.view accepted"}, attempts)
	assert.Equal(t, rows.Items[0].RequestId, rows.Items[1].RequestId)
}

func TestRecentActivityStitchesTheOriginalLocalDayAndKeepsTheLastQualifyingAction(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// SqShopfrontTokyo is Asia/Tokyo from its fixture: the local day the stitched activity is read on.
	owner := env.SiteActor(t, fixtures.ShopfrontMemberSamEmail)
	ws := testhelper.EID[siteapi.EntityId](fixtures.SqShopfrontTokyoID)
	at := noonDaysAgo(6).Add(4 * time.Hour)
	day := at.Add(9 * time.Hour).Format(time.DateOnly)
	visitor := "after-local-midnight"
	browser := env.CollectWithKey(t, fixtures.SqShopfrontTokyoCollectKey)
	// test writes: the browser event is the anonymous activity at a chosen instant that the identify is asserted to stitch to the Contact on the right local day
	err := browser.CollectEventsCreate(ctx, &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{{VisitorId: visitor, Action: "page.view", OccurredAt: collectapi.NewOptNilTimestamp(collectapi.Timestamp(at))}}})
	require.NoError(t, err)
	read := func() []siteapi.SiteRecentActivityItem {
		t.Helper()
		r, err := owner.SiteAnalyticsRecentActivity(ctx, siteapi.SiteAnalyticsRecentActivityParams{WorkspaceId: ws, Day: siteapi.NewOptString(day)})
		require.NoError(t, err)
		return r.Items
	}
	for _, r := range read() {
		assert.False(t, at.Equal(time.Time(r.OccurredAt)))
	}
	// test writes: the identify of the visitor is the step that stitches the visitor's activity to the Contact
	_, err = browser.CollectIdentifyCreate(ctx, &collectapi.CollectIdentifyInput{
		VisitorId: visitor, Email: collectapi.NewOptNilEmailAddress(collectapi.EmailAddress(fixtures.ContactSqShopfrontTokyoAliceEmail)),
	})
	require.NoError(t, err)
	stitched := activityOfContact(read(), fixtures.ContactSqShopfrontTokyoAliceID)
	stitchedActions := activityActions(stitched)
	require.Equal(t, []string{"page.view"}, stitchedActions)
	assert.True(t, at.Equal(time.Time(stitched[0].OccurredAt)))
	shop := newShopOf(t, env, fixtures.SqShopfrontTokyoID)
	shop.at(at.Add(time.Hour), "Order Completed", orderProps("local-day", "10.00"))
	shop.at(at.Add(2*time.Hour), "Order Updated", orderProps("local-day", "20.00"))
	got := read()
	alice := activityOfContact(got, fixtures.ContactSqShopfrontTokyoAliceID)
	aliceActions := activityActions(alice)
	require.Equal(t, []string{"Order Completed"}, aliceActions)
	assert.True(t, slices.IsSortedFunc(got, func(a, b siteapi.SiteRecentActivityItem) int {
		return time.Time(b.OccurredAt).Compare(time.Time(a.OccurredAt))
	}))
}

func TestLiveEventsKeepEveryRejectedItemWhenJSONFailsSchemaValidation(t *testing.T) {
	env := testhelper.Setup(t)
	raw := `{"events":[{"visitorId":"schema-one","action":"page.view"},{"visitorId":"schema-two","action":17}]}`
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/collect/events", strings.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Collect-Key", fixtures.AcmeCollectKey)
	require.GreaterOrEqual(t, env.Serve(req).Code, 400)
	res, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteLiveEventsList(t.Context(), siteapi.SiteLiveEventsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	visitors := lo.Map(res.Items, func(r siteapi.SiteTrackingAttempt, _ int) string { return string(r.Payload.Value["visitorId"]) })
	require.ElementsMatch(t, []string{`"schema-one"`, `"schema-two"`}, visitors)
	assert.Equal(t, res.Items[0].RequestId, res.Items[1].RequestId)
	for _, row := range res.Items {
		assert.Equal(t, "rejected", string(row.Outcome))
		assert.False(t, row.Payload.Null)
		assert.NotEmpty(t, row.Reason)
	}
}

func activityOfAlice(items []siteapi.SiteRecentActivityItem) []siteapi.SiteRecentActivityItem {
	return activityOfContact(items, fixtures.ContactAliceID)
}

func activityOfContact(items []siteapi.SiteRecentActivityItem, id int64) []siteapi.SiteRecentActivityItem {
	return lo.Filter(items, func(r siteapi.SiteRecentActivityItem, _ int) bool {
		return testhelper.Key(r.ContactId) == id
	})
}

func activityActions(items []siteapi.SiteRecentActivityItem) []string {
	return lo.Map(items, func(r siteapi.SiteRecentActivityItem, _ int) string { return r.Action })
}

func attemptOutcomes(items []siteapi.SiteTrackingAttempt) []string {
	return lo.Map(items, func(r siteapi.SiteTrackingAttempt, _ int) string { return string(r.Outcome) })
}
