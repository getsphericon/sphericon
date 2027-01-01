package sources_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingcall"
)

func TestAPageAndAScreenAreRecordedWithTheFieldsTheTrackerRecords(t *testing.T) {
	for name, tc := range map[string]struct{ message, action, recorded string }{
		"page": {"page", "page.view",
			`2026-12-11T11:10:00.123Z {"path":"/pricing","referrer":"https://www.google.com/","title":"Pricing","url":"https://stark.example.com/pricing?plan=pro"}`},
		"screen": {"screen", "screen.view", `2026-12-11T11:15:00Z {"name":"Course Library"}`},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)

			deliverSegmentOK(t, env, tc.message)
			stored := storedEvents(t, env, tc.action)
			outcomes := attemptOutcomes(t, env, "segment")
			assert.Equal(t, []string{tc.recorded}, stored)
			assert.Equal(t, []string{"accepted"}, outcomes)
		})
	}
}

func TestAnEventSourceAttemptRecordsItsCallApartFromItsAction(t *testing.T) {
	for name, tc := range map[string]struct {
		message string
		call    trackingcall.Call
		action  string
	}{
		"a track":                {"track_server", trackingcall.Event, "Subscription Renewed"},
		"a page":                 {"page", trackingcall.Event, "page.view"},
		"a screen":               {"screen", trackingcall.Event, "screen.view"},
		"a track named Identify": {"track_named_identify", trackingcall.Event, "Identify"},
		"an identify":            {"identify_new_user", trackingcall.Identify, ""},
		"a group":                {"group", trackingcall.Group, ""},
		"an alias":               {"alias", trackingcall.Alias, ""},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)

			deliverSegmentOK(t, env, tc.message)

			rows, err := scoped.New(env.DB, fixtures.StarkID).TrackingAttempt().Query().All(t.Context())
			require.NoError(t, err)
			recorded := lo.Map(rows, func(r *ent.TrackingAttempt, _ int) string { return string(r.Call) + "|" + r.Action })
			assert.Equal(t, []string{string(tc.call) + "|" + tc.action}, recorded)
		})
	}
}

func TestAnIgnoredCallWithoutAMessageIDAnswers200AndShowsAsIgnored(t *testing.T) {
	for _, source := range []struct{ platform, path, key string }{
		{"segment", segmentPath, segmentKey},
		{"rudderstack", rudderPath, rudderKey},
	} {
		for _, message := range []string{"group", "alias", "unknown_type"} {
			t.Run(source.platform+" "+message, func(t *testing.T) {
				env := setup(t)

				before, err := scoped.New(env.DB, fixtures.StarkID).Event().Query().IDs(t.Context())
				require.NoError(t, err)

				deliverOK(t, env, delivery{path: source.path, key: source.key, body: recorded(t, "segment", message)})

				after, err := scoped.New(env.DB, fixtures.StarkID).Event().Query().IDs(t.Context())
				require.NoError(t, err)
				outcomes := attemptOutcomes(t, env, source.platform)
				assert.ElementsMatch(t, before, after)
				assert.Equal(t, []string{"ignored"}, outcomes)
			})
		}
	}
}

// A live Event older than the live window is history (ADR 0044, ADR 0236): recorded,
// seen by Segments, and starting nothing.
func TestATrackOlderThanTheLiveWindowIsABackfillThatEnrollsNoAutomation(t *testing.T) {
	env := setup(t)

	deliverSegmentOK(t, env, "track_late")

	stored := storedEvents(t, env, "Subscription Renewed")
	queued := env.EvaluatedEvents(t, jobs.EvaluateTriggerArgs{}.Kind())
	assert.Equal(t, []string{`2026-12-01T09:00:00Z {"plan":"pro"}`}, stored)
	assert.Empty(t, queued, "a late Event is a Backfill and queues no evaluation")
}

func TestALiveTrackQueuesItsEvaluation(t *testing.T) {
	env := setup(t)

	deliverSegmentOK(t, env, "track_server")

	queued := env.EvaluatedEvents(t, jobs.EvaluateTriggerArgs{}.Kind())
	actions := lo.Map(queued, func(row *ent.Event, _ int) string { return row.Action })
	assert.Equal(t, []string{"Subscription Renewed"}, actions)
}

// request sequence: the redelivery of an order is the rule under test.
func TestARepeatOfAnOrderCompletedChangesNothing(t *testing.T) {
	env := setup(t)
	body := recorded(t, "segment", "track_order_completed")

	first := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: body})
	second := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: body})

	require.Equal(t, http.StatusOK, first.Code, first.Body.String())
	require.Equal(t, http.StatusOK, second.Code, second.Body.String())
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	orders, err := scoped.New(env.DB, fixtures.StarkID).Order().Query().Where(order.OrderID("A-7731")).All(t.Context())
	require.NoError(t, err)
	stored := storedEvents(t, env, "Order Completed")
	outcomes := attemptOutcomes(t, env, "segment")
	orderIDs := lo.Map(orders, func(o *ent.Order, _ int) string { return o.OrderID })
	require.Equal(t, []string{"A-7731"}, orderIDs)
	assert.EqualValues(t, fixtures.ContactStarkFullID, *orders[0].ContactID)
	assert.Equal(t, []string{`2026-12-11T10:00:00Z {"currency":"USD","order_id":"A-7731","products":[{"name":"Go basics course","price":59.9,"product_id":"sku-1","quantity":1}],"total":59.9}`}, stored)
	assert.Equal(t, []string{"duplicate", "accepted"}, outcomes)
}

func TestAnOrderEventWithAnUnknownCurrencyAnswers400WithItsReason(t *testing.T) {
	env := setup(t)

	rec := deliverSegment(t, env, "track_order_unknown_currency")

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	detail := problemOf(t, rec)
	assert.Contains(t, detail, "currency")
	outcomes := attemptOutcomes(t, env, "segment")
	assert.Equal(t, []string{"rejected"}, outcomes)
}
