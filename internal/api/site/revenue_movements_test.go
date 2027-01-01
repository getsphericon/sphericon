package site_test

import (
	"crypto/rand"
	"encoding/json"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The path of order Events from the intake to the revenue report: what each Event moves is the
// Orders module's, tested in internal/domain/contacts/orders.

// noonDaysAgo is noon UTC, n Report days back: well inside a day, and inside the live window.
func noonDaysAgo(n int) time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC).AddDate(0, 0, -n)
}

// at backfills an order Event of Alice dated at, with the properties as raw JSON.
func (s shop) at(at time.Time, action string, props map[string]string) {
	s.t.Helper()
	in := orderInput("alice", action, props)
	in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(at))
	s.backfill(in)
}

func (s shop) backfill(in externalapi.EventInput) {
	s.t.Helper()
	// A Backfill takes any age, so a test does not depend on the time of day it runs at.
	if !in.ClientEventID.IsSet() {
		in.ClientEventID = externalapi.NewOptNilClientEventID(externalapi.ClientEventID(rand.Text()))
	}
	// test writes: callers assert what the backfilled Order Event does to the revenue, the Orders' lines or the Segments over them: its movement, update or refund
	got, err := s.api.EventsCreate(s.t.Context(), &externalapi.RecordEventsInput{Backfill: externalapi.NewOptBool(true), Events: []externalapi.EventInput{in}}, externalapi.EventsCreateParams{})
	require.NoError(s.t, err)
	// Not the whole result: it warns of an Event of someone the shop does not know.
	statuses := lo.Map(got.Results, func(r externalapi.EventResult, _ int) externalapi.EventResultStatus { return r.Status })
	require.Equal(s.t, []externalapi.EventResultStatus{externalapi.EventResultStatusAccepted}, statuses)
}

func orderProps(id, total string, extra ...string) map[string]string {
	props := map[string]string{"order_id": `"` + id + `"`, "total": total, "currency": `"USD"`}
	for i := 0; i+1 < len(extra); i += 2 {
		props[extra[i]] = extra[i+1]
	}
	return props
}

func reportDay(n int) string { return noonDaysAgo(n).Format("2006-01-02") }

func TestARefundIdThatIsNotTextOrANumberIsRefusedAtIngest(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ShopfrontID, apitokens.ScopeEventsWrite))
	refund := orderInput("alice", "Order Refunded", orderProps("A-1", "1.00", "refund_id", `{"a":1}`))
	form := &externalapi.RecordEventsInput{Events: []externalapi.EventInput{refund}}

	// test writes: the intake is the operation under test.
	batch, err := api.EventsCreate(t.Context(), form, externalapi.EventsCreateParams{})

	require.NoError(t, err)
	statuses := lo.Map(batch.Results, func(r externalapi.EventResult, _ int) externalapi.EventResultStatus { return r.Status })
	require.Equal(t, []externalapi.EventResultStatus{externalapi.EventResultStatusFailed}, statuses)
	assert.Contains(t, batch.Results[0].Error.Value.Detail.Or(""), "refund_id")
	published := env.QueuedEnvelopes(t)
	assert.Empty(t, published, "the refused Event is not published")
}

// What a sequence of order Events of one purchase leaves in the report, each Event worked before the next: every amount is
// on the day of its own Event, whenever that arrived.
func TestTheEventsOfAnOrderMoveTheRevenueOfTheirOwnDays(t *testing.T) {
	usd := func(total string) map[string]any { return orderIn("A-1", total, "USD") }
	purchase := orderFact("purchase", noonDaysAgo(3), "Order Completed", usd("100"))
	low := orderFact("purchase-low", noonDaysAgo(1), "Order Updated", usd("60"))
	high := orderFact("purchase-high", noonDaysAgo(1), "Order Updated", usd("130"))
	lastMicrosecond := noonDaysAgo(1).Add(12*time.Hour - time.Microsecond)
	lowBySource := orderFact("source-low", lastMicrosecond.Add(800*time.Nanosecond), "Order Updated", usd("60"))
	highBySource := orderFact("source-high", lastMicrosecond.Add(700*time.Nanosecond), "Order Updated", usd("130"))
	latestBySource := orderFact("source-latest", lastMicrosecond.Add(900*time.Nanosecond), "Order Updated", usd("75"))
	ofNobody := func(in eventrecording.Input) eventrecording.Input {
		in.SubjectID, in.Email = "guest-checkout", nil
		return in
	}
	for name, tc := range map[string]struct {
		facts []eventrecording.Input
		total siteapi.MoneyAmount
		days  map[string]siteapi.MoneyAmount
	}{
		"a correction below the refunds, then one above them": {
			[]eventrecording.Input{
				orderFact("purchase", noonDaysAgo(4), "Order Completed", usd("100")),
				orderFact("refund", noonDaysAgo(3), "Order Refunded", usd("80")),
				orderFact("lower", noonDaysAgo(2), "Order Updated", usd("60")),
				orderFact("higher", noonDaysAgo(1), "Order Updated", usd("120")),
			},
			"40.00", map[string]siteapi.MoneyAmount{reportDay(4): "100.00", reportDay(3): "-80.00", reportDay(2): "-20.00", reportDay(1): "40.00"},
		},
		"a refund that arrives after a later correction restates it": {
			[]eventrecording.Input{purchase, low, orderFact("refund", noonDaysAgo(2), "Order Refunded", usd("80"))},
			"0.00", map[string]siteapi.MoneyAmount{reportDay(3): "100.00", reportDay(2): "-80.00", reportDay(1): "-20.00"},
		},
		"a refund of an Order without a Contact": {
			[]eventrecording.Input{
				ofNobody(orderFact("purchase", noonDaysAgo(3), "Order Completed", usd("20.00"))),
				ofNobody(orderFact("lower", noonDaysAgo(1), "Order Updated", usd("8.00"))),
				ofNobody(orderFact("refund", noonDaysAgo(2), "Order Refunded", map[string]any{"order_id": "A-1", "total": json.Number("12.00")})),
			},
			"0.00", map[string]siteapi.MoneyAmount{reportDay(3): "20.00", reportDay(2): "-12.00", reportDay(1): "-8.00"},
		},
		"two corrections of one moment after the purchase": {
			[]eventrecording.Input{purchase, low, high},
			"130.00", map[string]siteapi.MoneyAmount{reportDay(3): "100.00", reportDay(1): "30.00"},
		},
		"two corrections of one moment before the purchase": {
			[]eventrecording.Input{high, low, purchase},
			"130.00", map[string]siteapi.MoneyAmount{reportDay(3): "100.00", reportDay(1): "30.00"},
		},
		"the later of two corrections within a microsecond, that waited for the purchase": {
			[]eventrecording.Input{lowBySource, purchase, highBySource},
			"60.00", map[string]siteapi.MoneyAmount{reportDay(3): "100.00", reportDay(1): "-40.00"},
		},
		"the latest of three corrections within a microsecond": {
			[]eventrecording.Input{lowBySource, purchase, highBySource, latestBySource},
			"75.00", map[string]siteapi.MoneyAmount{reportDay(3): "100.00", reportDay(1): "-25.00"},
		},
		"a refund without a currency, finer than the cent of the purchase it waited for": {
			[]eventrecording.Input{
				orderFact("refund", noonDaysAgo(2), "Order Refunded", map[string]any{"order_id": "A-1", "total": json.Number("5.0000000000000000001")}),
				orderFact("purchase", noonDaysAgo(3), "Order Completed", usd("20")),
			},
			"20.00", map[string]siteapi.MoneyAmount{reportDay(3): "20.00"},
		},
		"a load of history sent again, under its id and under another": {
			[]eventrecording.Input{purchase, purchase, orderFact("purchase-again", noonDaysAgo(3), "Order Completed", usd("100"))},
			"100.00", map[string]siteapi.MoneyAmount{reportDay(3): "100.00"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			buyers := newOrderFeed(t, env, fixtures.ShopfrontID)
			for _, in := range tc.facts {
				buyers.record(in)
			}
			sam := env.SiteActor(t, fixtures.ShopfrontMemberSamEmail)
			params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.ShopfrontID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)}

			revenue, err := sam.SiteAnalyticsRevenue(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.total, revenue.Current.Total)
			assert.Equal(t, int32(1), revenue.Current.Orders)
			assert.Equal(t, tc.days, movedDays(revenue.Series))
		})
	}
}
