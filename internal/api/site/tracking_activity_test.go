package site_test

import (
	"encoding/json"
	"github.com/samber/lo"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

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
	item.ClientEventId = externalapi.NewOptNilString("receipt-2000")
	item.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(at))
	request := &externalapi.RecordEventsBatchInput{Backfill: externalapi.NewOptBool(true), Events: []externalapi.EventInput{item}}
	for range 2 {
		_, err := shop.api.EventsBatchSubmit(t.Context(), request)
		require.NoError(t, err)
	}

	live, err := member.SiteLiveEventsList(t.Context(), siteapi.SiteLiveEventsListParams{
		WorkspaceId: fixtures.AcmePublicID, Identifier: siteapi.NewOptString("receipt-2000"),
	})
	require.NoError(t, err)
	require.Len(t, live.Items, 2)
	assert.Equal(t, "duplicate", string(live.Items[0].Outcome))
	assert.Equal(t, "accepted", string(live.Items[1].Outcome))
	assert.NotEqual(t, live.Items[0].RequestId, live.Items[1].RequestId)

	log, err := member.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{WorkspaceId: fixtures.AcmePublicID, Action: siteapi.NewOptString("Order Completed"), ContactId: siteapi.NewOptEntityId(fixtures.ContactAliceID)})
	require.NoError(t, err)
	purchases := lo.CountBy(log.Items, func(event siteapi.SiteEventResource) bool {
		props, _ := event.Properties.Get()
		return string(props["order_id"]) == `"receipt-2000"`
	})
	assert.Equal(t, 1, purchases)
	report, err := member.SiteAnalyticsRecentActivity(t.Context(), siteapi.SiteAnalyticsRecentActivityParams{
		WorkspaceId: fixtures.AcmePublicID, Day: siteapi.NewOptString(at.Format(time.DateOnly)),
	})
	require.NoError(t, err)
	alice := activityOfAlice(report.Items)
	require.Len(t, alice, 1)
	assert.Equal(t, "Order Completed", alice[0].Action)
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
	params := siteapi.SiteLiveEventsListParams{WorkspaceId: fixtures.AcmePublicID, Identifier: siteapi.NewOptString("attempt-only")}
	result, err := member.SiteLiveEventsList(ctx, params)
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	row := result.Items[0]
	assert.Equal(t, "Identify", row.Action)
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
	err = newShop(t, env).api.ContactsEraseBy(ctx, externalapi.ContactsEraseByParams{Email: externalapi.NewOptEmailAddress(fixtures.ContactAliceEmail)})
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
	params := siteapi.SiteLiveEventsListParams{WorkspaceId: fixtures.AcmePublicID}
	read := func() []siteapi.SiteTrackingAttempt {
		t.Helper()
		res, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteLiveEventsList(t.Context(), params)
		require.NoError(t, err)
		return res.Items
	}
	rejected := read()
	require.Len(t, rejected, 1)
	assert.Equal(t, "rejected", string(rejected[0].Outcome))
	assert.True(t, rejected[0].Payload.Null)
	clock.Advance(24*time.Hour + time.Second)
	assert.Empty(t, read())
	env.EnqueueJob(t, jobs.PruneTrackingAttemptsArgs{})
	env.PerformEnqueuedJobs(t, jobs.PruneTrackingAttemptsArgs{})
	assert.Zero(t, env.DB.Scoped(fixtures.AcmeID).TrackingAttempt().Query().CountX(t.Context()))
}

func TestLiveEventsDistinguishAtomicAndPartialBatchFailures(t *testing.T) {
	env := testhelper.Setup(t)
	shop := newShop(t, env)
	valid := orderInput("alice", "page.view", nil)
	invalid := orderInput("alice", "email.sent", nil)
	err := shop.api.EventsCreate(t.Context(), &externalapi.RecordEventsInput{Events: []externalapi.EventInput{valid, invalid}})
	require.Error(t, err)
	_, err = shop.api.EventsBatchSubmit(t.Context(), &externalapi.RecordEventsBatchInput{Events: []externalapi.EventInput{valid, invalid}})
	require.NoError(t, err)
	rows, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteLiveEventsList(t.Context(), siteapi.SiteLiveEventsListParams{WorkspaceId: fixtures.AcmePublicID})
	require.NoError(t, err)
	require.Len(t, rows.Items, 4)
	assert.Equal(t, rows.Items[0].RequestId, rows.Items[1].RequestId)
	assert.Equal(t, rows.Items[2].RequestId, rows.Items[3].RequestId)
	assert.NotEqual(t, rows.Items[0].RequestId, rows.Items[2].RequestId)
	for i, want := range []string{"rejected", "accepted", "rejected", "rejected"} {
		assert.Equal(t, want, string(rows.Items[i].Outcome))
	}
}

func TestRecentActivityStitchesTheOriginalLocalDayAndKeepsTheLastQualifyingAction(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	setTimezone(t, owner, fixtures.AcmePublicID, "Asia/Tokyo")
	at := noonDaysAgo(6).Add(4 * time.Hour)
	day := at.Add(9 * time.Hour).Format(time.DateOnly)
	visitor := "after-local-midnight"
	browser := env.CollectAcme(t)
	err := browser.CollectEventsCreate(ctx, &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{{VisitorId: visitor, Action: "page.view", OccurredAt: collectapi.NewOptNilTimestamp(collectapi.Timestamp(at))}}})
	require.NoError(t, err)
	read := func() []siteapi.SiteRecentActivityItem {
		t.Helper()
		r, err := owner.SiteAnalyticsRecentActivity(ctx, siteapi.SiteAnalyticsRecentActivityParams{WorkspaceId: fixtures.AcmePublicID, Day: siteapi.NewOptString(day)})
		require.NoError(t, err)
		return r.Items
	}
	for _, r := range read() {
		assert.False(t, at.Equal(time.Time(r.OccurredAt)))
	}
	env.IdentifyVisitor(t, visitor, fixtures.ContactAliceEmail)
	stitched := activityOfAlice(read())
	require.Len(t, stitched, 1)
	assert.Equal(t, "page.view", stitched[0].Action)
	assert.True(t, at.Equal(time.Time(stitched[0].OccurredAt)))
	shop := newShop(t, env)
	shop.at(at.Add(time.Hour), "Order Completed", orderProps("local-day", "10.00"))
	shop.at(at.Add(2*time.Hour), "Order Updated", orderProps("local-day", "20.00"))
	got := read()
	alice := activityOfAlice(got)
	require.Len(t, alice, 1)
	assert.Equal(t, "Order Completed", alice[0].Action)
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
	res, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteLiveEventsList(t.Context(), siteapi.SiteLiveEventsListParams{WorkspaceId: fixtures.AcmePublicID})
	require.NoError(t, err)
	require.Len(t, res.Items, 2)
	assert.Equal(t, res.Items[0].RequestId, res.Items[1].RequestId)
	for _, row := range res.Items {
		assert.Equal(t, "rejected", string(row.Outcome))
		assert.False(t, row.Payload.Null)
		assert.NotEmpty(t, row.Reason)
	}
}

func activityOfAlice(items []siteapi.SiteRecentActivityItem) []siteapi.SiteRecentActivityItem {
	return lo.Filter(items, func(r siteapi.SiteRecentActivityItem, _ int) bool {
		return int64(r.ContactId) == fixtures.ContactAliceID
	})
}
