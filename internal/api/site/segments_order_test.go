package site_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
)

// The order test of a Condition (ADR 0162), measures count and last: in Acme, Alice has one Order
// from the fixtures, placed 200 days ago; no other Contact of Acme has one. The shop's Events make
// the Orders, performed by the orders job.

// orderCount is an order test of a count.
func orderCount(operator string, times int, withinDays string) string {
	return `{"kind":"order","test":{"measure":"count","operator":"` + operator + `","times":` + itoa(times) + withinDays + `}}`
}

// orderLast is an order test of the last Order.
func orderLast(when string) string {
	return `{"kind":"order","test":{"measure":"last","when":` + when + `}}`
}

func itoa(n int) string { return strconv.Itoa(n) }

func within(days int) string { return `,"withinDays":` + itoa(days) }

// acmeCount previews, in Acme, a Segment of one leaf and says how many Contacts it matches.
func acmeCount(t *testing.T, c *siteapi.Client, leaf string) int32 {
	t.Helper()
	out, err := c.SiteSegmentsPreview(t.Context(), &siteapi.SitePreviewSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(oneLeaf(t, leaf)),
	}, siteapi.SiteSegmentsPreviewParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	return out.Count
}

func placed(s shop, id, total string, daysAgo int, extra ...string) {
	s.t.Helper()
	s.at(noonDaysAgo(daysAgo), "Order Completed", orderProps(id, total, extra...))
}

func TestAnOrderCountSkipsACancelledOrderAndCountsEveryPaidOne(t *testing.T) {
	env, s := setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	placed(s, "P-1", "100", 3)
	placed(s, "P-2", "50", 2)
	placed(s, "P-3", "500", 1)
	s.at(noonDaysAgo(0), "Order Cancelled", map[string]string{"order_id": `"P-3"`})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	// Alice's fixture Order and the two paid ones.
	three := acmeCount(t, c, orderCount("atLeast", 3, ""))
	four := acmeCount(t, c, orderCount("atLeast", 4, ""))

	assert.Equal(t, int32(1), three)
	assert.Equal(t, int32(0), four, "the cancelled Order counts in nothing")
}

func TestNoOrderInNinetyDaysMatchesWhoseLastOrderIsOlderAndWhoNeverOrdered(t *testing.T) {
	env, s := setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	everyone := acmeCount(t, c, orderCount("atLeast", 0, ""))
	lapsed := acmeCount(t, c, orderCount("atMost", 0, within(90)))
	placed(s, "L-1", "10", 120)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	stillLapsed := acmeCount(t, c, orderCount("atMost", 0, within(90)))
	placed(s, "L-2", "10", 5)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	bought := acmeCount(t, c, orderCount("atMost", 0, within(90)))

	assert.Equal(t, everyone, lapsed, "Alice's Order is 200 days old and the others never ordered")
	assert.Equal(t, everyone, stillLapsed, "an Order 120 days old is outside the window")
	assert.Equal(t, everyone-1, bought)
}

func TestAFullyRefundedOrderAndAnOrderInAnotherCurrencyStillCount(t *testing.T) {
	env, s := setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	placed(s, "R-1", "100", 3)
	s.at(noonDaysAgo(2), "Order Refunded", map[string]string{"order_id": `"R-1"`, "refund_id": `"rf-1"`, "total": "100"})
	s.at(noonDaysAgo(1), "Order Completed", map[string]string{"order_id": `"R-2"`, "total": "20", "currency": `"EUR"`})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	atLeastThree := acmeCount(t, c, orderCount("atLeast", 3, ""))
	lastWithin := acmeCount(t, c, orderLast(`{"kind":"withinLast","days":2}`))

	assert.Equal(t, int32(1), atLeastThree, "the fixture Order, the refunded one and the euro one")
	assert.Equal(t, int32(1), lastWithin, "the euro Order was placed a day ago")
}

func TestTheLastOrderIsReadAtItsPlacementNotWhenItWasRecorded(t *testing.T) {
	env, s := setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	placed(s, "T-1", "10", 120)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	sixtyDaysAgo := noonDaysAgo(60).Format(time.RFC3339)

	before := acmeCount(t, c, orderLast(`{"kind":"moment","operator":"before","at":"`+sixtyDaysAgo+`"}`))
	after := acmeCount(t, c, orderLast(`{"kind":"moment","operator":"after","at":"`+sixtyDaysAgo+`"}`))
	within := acmeCount(t, c, orderLast(`{"kind":"withinLast","days":90}`))

	assert.Equal(t, int32(1), before)
	assert.Equal(t, int32(0), after, "recorded today, placed 120 days ago")
	assert.Equal(t, int32(0), within)
}

func TestAnOrderTestIsStoredAndListsItsMembers(t *testing.T) {
	env, s := setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	placed(s, "S-1", "10", 3)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	seg, err := c.SiteSegmentsCreate(t.Context(), &siteapi.CreateSegmentInput{
		Name: "Repeat buyers", Condition: oneLeaf(t, orderCount("atLeast", 2, "")),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	page, err := c.SiteSegmentContactsList(t.Context(), siteapi.SiteSegmentContactsListParams{WorkspaceId: fixtures.AcmeID, SegmentId: seg.ID})
	require.NoError(t, err)

	emails := lo.Map(page.Items, func(ct siteapi.SiteContactResource, _ int) string { return ct.Email })
	assert.Equal(t, []string{fixtures.ContactAliceEmail}, emails)
}
