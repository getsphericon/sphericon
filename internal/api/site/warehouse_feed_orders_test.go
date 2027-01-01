package site_test

import (
	"encoding/json"
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// fedOrder is the row of an Order of the version 1 in the customer's database, of the Contact when it is not 0.
func fedOrder(id int64, externalID string, contactID int64) *v1.WarehouseRow {
	order := &v1.WarehouseOrder{Id: id, Version: 1, ExternalId: externalID, Currency: "USD"}
	if contactID != 0 {
		order.ContactId = &contactID
	}
	return &v1.WarehouseRow{Row: &v1.WarehouseRow_Order{Order: order}}
}

// A price of more than 17 digits goes as it was sent, and a credit goes with its click.
func TestWarehouseFeedLoadSendsAnOrderWhole(t *testing.T) {
	env := newFeedEnv(t)

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabNewOrdersID)

	require.NoError(t, out.Err)
	rows := fedRows(env.database(t, fixtures.ConnectionFeedlabNewID), "orders")
	assert.Equal(t, map[int64]map[string]any{
		fixtures.OrderFeedlabChangedID: {
			"id": int64(fixtures.OrderFeedlabChangedID), "version": int64(200), "external_id": "A-1", "contact_id": nil, "currency": "USD",
			"lines":        []json.RawMessage{json.RawMessage(`{"price":1234567890.123456789,"product_id":"sku-1","quantity":2}`)},
			"broadcast_id": nil, "automation_id": nil, "credited_channel": nil, "credited_click_at": nil,
		},
		fixtures.OrderFeedlabOldID: {
			"id": int64(fixtures.OrderFeedlabOldID), "version": int64(100), "external_id": "B-1", "contact_id": int64(fixtures.ContactFeedlabTheoID),
			"currency": "USD", "lines": []json.RawMessage{}, "broadcast_id": int64(4202001), "automation_id": nil, "credited_channel": "email",
			"credited_click_at": time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC),
		},
	}, rows)
}

// The removal of a buyer who was erased takes their Orders out, and the Erasure wrote those Orders again without them.
func TestWarehouseFeedLoadKeepsTheOrdersOfAnErasedBuyer(t *testing.T) {
	const gone = 4202004
	env := newFeedEnv(t)
	env.gives(t, fixtures.ConnectionFeedlabFollowingID, warehousefeedstate.Orders,
		fedOrder(fixtures.OrderFeedlabChangedID, "A-1", feedlabErasedContactID),
		fedOrder(fixtures.OrderFeedlabOldID, "B-1", fixtures.ContactFeedlabTheoID), fedOrder(gone, "C-1", 0))

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabFollowingOrdersID)

	require.NoError(t, out.Err)
	buyers := fedColumn(env.database(t, fixtures.ConnectionFeedlabFollowingID), "orders", "contact_id")
	assert.Equal(t, map[int64]any{fixtures.OrderFeedlabChangedID: nil, fixtures.OrderFeedlabOldID: int64(fixtures.ContactFeedlabTheoID)}, buyers)
}

// The movements add up to the revenue that the app reports, the largest amount included, which a binary float would not
// add up. One that a restated Order lost leaves the database.
func TestWarehouseFeedLoadFollowsTheMovementsOfTheRevenue(t *testing.T) {
	const gone = 4202004
	env := newFeedEnv(t)
	movement := func(id int64, amount string) *v1.WarehouseRow {
		return &v1.WarehouseRow{Row: &v1.WarehouseRow_OrderMovement{OrderMovement: &v1.WarehouseOrderMovement{
			Id: id, Version: 1, OrderId: fixtures.OrderFeedlabChangedID, Kind: "completed", Currency: "USD", Amount: amount,
			OccurredAt: timestamppb.New(time.Unix(0, 0)),
		}}}
	}
	env.gives(t, fixtures.ConnectionFeedlabFollowingID, warehousefeedstate.OrderMovements, movement(4202001, "1234567890123.45"), movement(gone, "3"))

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabFollowingOrderMovementsID)

	require.NoError(t, out.Err)
	rows := lo.MapValues(fedRows(env.database(t, fixtures.ConnectionFeedlabFollowingID), "order_movements"), func(row map[string]any, _ int64) map[string]any {
		return lo.OmitByKeys(row, []string{"id", "version", "occurred_at"})
	})
	assert.Equal(t, map[int64]map[string]any{
		4202001: {"order_id": int64(fixtures.OrderFeedlabChangedID), "kind": "completed", "currency": "USD", "amount": "1234567890123.45"},
		4202002: {"order_id": int64(fixtures.OrderFeedlabChangedID), "kind": "refunded", "currency": "USD", "amount": "-10.05"},
	}, rows)
}

func TestSiteAnalyticsRevenueIsTheSumOfTheMovementsTheWarehouseFeedSends(t *testing.T) {
	env := newFeedEnv(t)
	milo := env.SiteActor(t, fixtures.FeedlabMemberMiloEmail)
	params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.FeedlabID)}

	revenue, err := milo.SiteAnalyticsRevenue(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.MoneyAmount("1234567890113.40"), revenue.Current.Total)
	assert.Equal(t, siteapi.NewNilCurrencyCode("USD"), revenue.ReportingCurrency)
}

// A refund that arrives late restates its Order: the movements after it are deleted, each with the removal that a
// Warehouse feed follows, and written anew.
func TestExternalEventsCreateOfALateRefundRecordsTheRemovalOfTheMovementsAfterIt(t *testing.T) {
	const later = 6101
	env := newFeedEnv(t)
	gotham := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GothamID, apitokens.ScopeEventsWrite))
	refund := orderInput("late-refund", "Order Refunded", orderProps("gotham-current", "1.00"))
	refund.ClientEventID = externalapi.NewOptNilClientEventID("late-refund")
	refund.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(time.Date(2026, time.March, 12, 18, 0, 0, 0, time.UTC)))
	form := &externalapi.RecordEventsInput{Backfill: externalapi.NewOptBool(true), Events: []externalapi.EventInput{refund}}

	// test writes: the late refund is the operation under test
	_, err := gotham.EventsCreate(t.Context(), form, externalapi.EventsCreateParams{})

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	removals, err := env.Unscoped.AnalyticsRemoval.Query().
		Where(analyticsremoval.WorkspaceID(fixtures.GothamID), analyticsremoval.KindEQ(analyticsremovalkind.OrderMovement)).All(t.Context())
	require.NoError(t, err)
	gone := lo.Map(removals, func(r *ent.AnalyticsRemoval, _ int) int64 { return lo.FromPtr(r.SubjectID) })
	assert.Equal(t, []int64{later}, gone)
}
