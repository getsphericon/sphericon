package collect_test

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

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

const visitingBrowser = "v-visit"

// visitAgo is a visit the tracker of visitingBrowser says started that long ago.
func visitAgo(t *testing.T, ago time.Duration, properties map[string]string) collectapi.CollectEventInput {
	t.Helper()
	raw := lo.MapValues(properties, func(value, _ string) jx.Raw {
		text, err := json.Marshal(value)
		require.NoError(t, err)
		return text
	})
	return collectapi.CollectEventInput{
		VisitorID: visitingBrowser, Action: systemevent.VisitStarted,
		Properties: collectapi.NewOptNilJSONObject(raw),
		OccurredAt: collectapi.NewOptNilTimestamp(collectapi.Timestamp(time.Now().Add(-ago))),
	}
}

// visitsOf is the properties of each visit stored for the browser, in the order they happened.
func visitsOf(t *testing.T, env *testhelper.TestEnv, visitorID string) []map[string]any {
	t.Helper()
	rows, err := env.DB.Scoped(fixtures.AcmeID).Event().Query().
		Where(event.VisitorID(visitorID), event.Action(systemevent.VisitStarted)).Order(event.ByOccurredAt()).All(t.Context())
	require.NoError(t, err)
	out := make([]map[string]any, len(rows))
	for i, row := range rows {
		out[i] = row.Properties
	}
	return out
}

// The collect key is public, so a caller may send any address. Only what a visit keeps is stored.
func TestAVisitIsStoredWithoutTheRestOfItsAddresses(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: collecting the visit is the operation under test: what it stores is asserted
	err := testhelper.CollectEvents(t.Context(), env.CollectAcme(t), &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{
		visitAgo(t, 0, map[string]string{
			"url":      "https://ann:secret@shop.example/pricing?utm_source=news&token=t0ken&email=ann%40example.com&gclid=g1&utm_my=x#access",
			"referrer": "https://mail.example/inbox?q=ann%40example.com",
			"note":     "ann@example.com",
		}),
	}})
	require.NoError(t, err)

	got := visitsOf(t, env, visitingBrowser)
	assert.Equal(t, []map[string]any{{
		"url": "https://shop.example/pricing", "referrer": "https://mail.example/inbox",
		"utm_source": "news", "utm_my": "x", "gclid": "g1",
	}}, got)
	published := testhelper.Queued[*contactevents.VisitStarted](t, env, systemevent.VisitStarted)
	assert.Equal(t, got, lo.Map(published, func(e *contactevents.VisitStarted, _ int) map[string]any { return e.Properties }))
}

// Two tabs opened at once each say that a visit started, before either knows of the other.
func TestAVisitTwoTabsReportIsStoredOnce(t *testing.T) {
	env := testhelper.Setup(t)
	entry := map[string]string{"url": "https://shop.example/?utm_source=news", "referrer": "https://search.example/"}

	// test writes: collecting the visit of both tabs is the operation under test
	err := testhelper.CollectEvents(t.Context(), env.CollectAcme(t), &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{
		visitAgo(t, time.Minute, entry), visitAgo(t, 2*time.Minute, entry),
	}})
	require.NoError(t, err, "a repeat is accepted")

	got := visitsOf(t, env, visitingBrowser)
	assert.Equal(t, []map[string]any{{"url": "https://shop.example/", "referrer": "https://search.example/", "utm_source": "news"}}, got)
}

func TestAVisitAfterTheIdleTimeFromAnotherSiteOrWithAnotherCampaignIsStored(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: collecting the visits is the operation under test: each is asserted to be stored
	err := testhelper.CollectEvents(t.Context(), env.CollectAcme(t), &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{
		visitAgo(t, 50*time.Minute, map[string]string{"url": "https://shop.example/first"}),
		visitAgo(t, 15*time.Minute, map[string]string{"url": "https://shop.example/idle"}),
		visitAgo(t, 10*time.Minute, map[string]string{"url": "https://shop.example/entered", "referrer": "https://blog.example/post"}),
		visitAgo(t, 5*time.Minute, map[string]string{"url": "https://shop.example/campaign?utm_campaign=spring"}),
	}})
	require.NoError(t, err)

	urls := lo.Map(visitsOf(t, env, visitingBrowser), func(p map[string]any, _ int) any { return p["url"] })
	assert.Equal(t, []any{"https://shop.example/first", "https://shop.example/idle", "https://shop.example/entered", "https://shop.example/campaign"}, urls)
}

func TestAVisitAfterAPauseIsStoredThoughAnEventCameJustBefore(t *testing.T) {
	env := testhelper.Setup(t)
	entry := map[string]string{"url": "https://shop.example/", "referrer": "https://search.example/"}

	// test writes: collecting the visits and the Event between them is the operation under test
	err := testhelper.CollectEvents(t.Context(), env.CollectAcme(t), &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{
		visitAgo(t, 24*time.Hour, entry),
		{VisitorID: visitingBrowser, Action: "video.played", OccurredAt: collectapi.NewOptNilTimestamp(collectapi.Timestamp(time.Now().Add(-10 * time.Minute)))},
		visitAgo(t, 5*time.Minute, entry),
	}})
	require.NoError(t, err)

	urls := lo.Map(visitsOf(t, env, visitingBrowser), func(p map[string]any, _ int) any { return p["url"] })
	assert.Equal(t, []any{"https://shop.example/", "https://shop.example/"}, urls)
}

// Live events show a call as it came, for a day. The addresses of a visit are cleared there as well,
// also of one that is refused and of a call that does not match the contract.
func TestLiveEventsKeepAVisitWithoutTheRestOfItsAddresses(t *testing.T) {
	kept := map[string]any{"url": "https://shop.example/", "referrer": "https://mail.example/inbox", "utm_source": "news"}
	for name, tc := range map[string]struct {
		action, url string
		// others are the events of the call beside the visit.
		others []any
		want   any
	}{
		"stored":                      {action: "visit.started", url: "https://shop.example/?token=t0ken&utm_source=news", want: kept},
		"refused for its address":     {action: "visit.started", url: "/?token=t0ken"},
		"refused for its action":      {action: " Visit.Started", url: "https://shop.example/?token=t0ken&utm_source=news", want: kept},
		"in a call that is not valid": {action: "visit.started", url: "https://shop.example/?token=t0ken&utm_source=news", others: []any{map[string]any{"action": 17}}, want: kept},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			events := append([]any{map[string]any{
				"visitorId": visitingBrowser, "clientEventId": "visit-1", "action": tc.action,
				"properties": map[string]any{"url": tc.url, "referrer": "https://mail.example/inbox?q=ann@example.com", "note": "ann@example.com"},
			}}, tc.others...)
			body := testhelper.Document(t, map[string]any{"sentAt": "2026-01-01T00:00:00Z", "events": events})
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/collect/events", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Collect-Key", fixtures.AcmeCollectKey)

			env.Serve(req)

			attempt, err := env.DB.Scoped(fixtures.AcmeID).TrackingAttempt().Query().Where(trackingattempt.VisitorID(visitingBrowser)).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, tc.want, attempt.Payload["properties"])
		})
	}
}

func TestAVisitOfNoWebAddressAndAnotherActionOfItsNamespaceAreRefused(t *testing.T) {
	for name, refused := range map[string]struct {
		event  collectapi.CollectEventInput
		detail string
	}{
		"no address":            {event: visitAgo(t, 0, map[string]string{"url": "/pricing"}), detail: "entry page"},
		"another visit. action": {event: collectapi.CollectEventInput{VisitorID: visitingBrowser, Action: "visit.ended"}, detail: "reserved"},
		"a padded action":       {event: collectapi.CollectEventInput{VisitorID: visitingBrowser, Action: " Visit.Started"}, detail: "reserved"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			// test writes: collecting the Event is the operation under test: its refusal is asserted
			err := testhelper.CollectEvents(t.Context(), env.CollectAcme(t), &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{refused.event}})

			problem := testhelper.CollectRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, problem.Detail.Or(""), refused.detail)
			published := env.QueuedEnvelopes(t)
			assert.Empty(t, published, "nothing is published")
		})
	}
}

// A visit made before the person is known becomes theirs, as every Event of the Visitor does.
func TestAnIdentifyGivesTheVisitToTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.CollectAcme(t)
	// test writes: the visit is the anonymous Event the identify is asserted to stitch
	err := testhelper.CollectEvents(t.Context(), c, &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{
		visitAgo(t, time.Minute, map[string]string{"url": "https://shop.example/"}),
	}})
	require.NoError(t, err)

	err = c.CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
		VisitorID: visitingBrowser, Email: collectapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail),
	})
	require.NoError(t, err)

	whose, err := env.DB.Scoped(fixtures.AcmeID).Event().Query().
		Where(event.VisitorID(visitingBrowser), event.Action(systemevent.VisitStarted)).Select(event.FieldContactID).Ints(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int{fixtures.ContactAliceID}, whose)
}
