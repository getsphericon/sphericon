package sources_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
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
		call    trackingattempt.Call
		action  string
	}{
		"a track":                {"track_server", trackingattempt.CallEvent, "Subscription Renewed"},
		"a page":                 {"page", trackingattempt.CallEvent, "page.view"},
		"a screen":               {"screen", trackingattempt.CallEvent, "screen.view"},
		"a track named Identify": {"track_named_identify", trackingattempt.CallEvent, "Identify"},
		"an identify":            {"identify_new_user", trackingattempt.CallIdentify, ""},
		"a group":                {"group", trackingattempt.CallGroup, ""},
		"an alias":               {"alias", trackingattempt.CallAlias, ""},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)

			deliverSegmentOK(t, env, tc.message)

			rows, err := env.DB.Scoped(fixtures.StarkID).TrackingAttempt().Query().All(t.Context())
			require.NoError(t, err)
			recorded := lo.Map(rows, func(r *ent.TrackingAttempt, _ int) string { return string(r.Call) + "|" + r.Action })
			assert.Equal(t, []string{string(tc.call) + "|" + tc.action}, recorded)
		})
	}
}

func TestAnIgnoredCallWithoutAMessageIDAnswers200AndShowsAsIgnored(t *testing.T) {
	for _, message := range []string{"group", "alias", "unknown_type"} {
		t.Run(message, func(t *testing.T) {
			env := setup(t)

			body := recorded(t, "segment", message)
			deliverOK(t, env, delivery{path: segmentPath, key: segmentKey, body: body})
			deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: body})
			actions, err := env.DB.Scoped(fixtures.StarkID).Event().Query().Select(event.FieldAction).Strings(t.Context())
			require.NoError(t, err)
			segment := attemptOutcomes(t, env, "segment")
			rudder := attemptOutcomes(t, env, "rudderstack")
			assert.Empty(t, actions)
			assert.Equal(t, []string{"ignored"}, segment)
			assert.Equal(t, []string{"ignored"}, rudder)
		})
	}
}

// A live Event older than the live window is history (ADR 0044 as amended by ADR 0236): recorded,
// seen by Segments, and starting nothing.
func TestATrackOlderThanTheLiveWindowIsABackfillThatEnrollsNoAutomation(t *testing.T) {
	env := setup(t)
	late := deliverSegment(t, env, "track_late")
	afterLate := env.JobsOf(t, jobs.EvaluateTriggerArgs{}.Kind())
	live := deliverSegment(t, env, "track_server")
	afterLive := env.JobsOf(t, jobs.EvaluateTriggerArgs{}.Kind())

	require.Equal(t, http.StatusOK, late.Code, late.Body.String())
	require.Equal(t, http.StatusOK, live.Code, live.Body.String())
	stored := storedEvents(t, env, "Subscription Renewed")
	assert.Equal(t, []string{`2026-12-01T09:00:00Z {"plan":"pro"}`, `2026-12-11T11:30:00Z {"plan":"pro","seats":3}`}, stored)
	assert.Empty(t, afterLate, "a late Event is a Backfill and queues no evaluation")
	queuedActions := lo.Map(afterLive, func(args map[string]any, _ int) any { return args["action"] })
	assert.Equal(t, []any{"Subscription Renewed"}, queuedActions, "the same Event live queues its evaluation")
}

func TestARepeatOfAnOrderCompletedChangesNothing(t *testing.T) {
	env := setup(t)
	body := recorded(t, "segment", "track_order_completed")

	first := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: body})
	second := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: body})

	require.Equal(t, http.StatusOK, first.Code, first.Body.String())
	require.Equal(t, http.StatusOK, second.Code, second.Body.String())
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	orders, err := env.DB.Scoped(fixtures.StarkID).Order().Query().Where(order.OrderID("A-7731")).All(t.Context())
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
