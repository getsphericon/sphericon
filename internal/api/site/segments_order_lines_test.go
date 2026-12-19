package site_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/order"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The line filter of an order test (ADR 0162, ADR 0180): the shop's Events carry `products`, the
// Order keeps their lines, and a Segment matches the Contacts with an Order that has a matching
// line. Alice's fixture Order has no lines, as an Order stored before they existed. Most tests read
// a Workspace of their own (SegLines... in workspaces.yml); the tests of how the Events change the
// lines send their own Orders, and the refund test refunds SegLinesSku's live one.

// lineText is a property test of a line's key by a text test.
func lineText(key, operator, value string) string {
	return `{"kind":"property","key":"` + key + `","test":{"kind":"text","operator":"` + operator + `","value":"` + value + `"}}`
}

// lineNumber is a property test of a line's key by a number test.
func lineNumber(key, operator string, value int) string {
	return `{"kind":"property","key":"` + key + `","test":{"kind":"number","operator":"` + operator + `","value":` + strconv.Itoa(value) + `}}`
}

// lineGroup is a line filter of the entries, joined by combinator.
func lineGroup(combinator string, entries ...string) string {
	joined := strings.Join(entries, ",")
	return `{"kind":"group","combinator":"` + combinator + `","entries":[` + joined + `]}`
}

// orderWithLine is an order test of a count of at least one Order, narrowed by the line filter.
func orderWithLine(filter string) string {
	return `{"kind":"order","test":{"measure":"count","operator":"atLeast","times":1,"line":` + filter + `}}`
}

// orderRevenueWithLine is an order test of the revenue in USD, narrowed by the line filter.
func orderRevenueWithLine(operator string, amount int, filter string) string {
	return `{"kind":"order","test":{"measure":"revenue","operator":"` + operator + `","amount":` + strconv.Itoa(amount) +
		`,"currency":"USD","line":` + filter + `}}`
}

// skuCount is how many Acme Contacts hold, in an Order, a line of the sku.
func skuCount(t *testing.T, c *siteapi.Client, sku string) int32 {
	t.Helper()
	return skuCountIn(t, c, fixtures.AcmeID, sku)
}

// skuCountIn is how many Contacts of the Workspace hold, in an Order, a line of the sku.
func skuCountIn(t *testing.T, c *siteapi.Client, workspaceID int64, sku string) int32 {
	t.Helper()
	return previewCountIn(t, c, workspaceID, orderWithLine(lineGroup("and", lineText("sku", "eq", sku))))
}

// placed sends the shop's Order Completed Event of the Order, placed daysAgo days ago; the Event
// is what the tests that call it assert the effect of.
func placed(s shop, id, total string, daysAgo int, extra ...string) {
	s.t.Helper()
	s.at(noonDaysAgo(daysAgo), "Order Completed", orderProps(id, total, extra...))
}

func TestALineFilterOnTheSkuMatchesAnOrderHoldingItAndNotACancelledOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SegLinesSkuMemberEmail)
	const ws = fixtures.SegLinesSkuID

	// Alice's live Order holds X and Y; Bob's holds Y and Z and is cancelled.
	holdingY := skuCountIn(t, c, ws, "Y")
	holdingZ := skuCountIn(t, c, ws, "Z")

	assert.Equal(t, int32(1), holdingY, "Alice's Order, not the cancelled one")
	assert.Equal(t, int32(0), holdingZ, "the only Order with Z is cancelled")
}

func TestALineFilterMatchesTheBrandVariantCategoryQuantityAndPriceOfALine(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SegLinesAttrsMemberEmail)
	count := func(filter string) int32 {
		return previewCountIn(t, c, fixtures.SegLinesAttrsID, orderWithLine(filter))
	}

	assert.Equal(t, int32(1), count(lineGroup("and", lineText("brand", "eq", "Acme"))))
	assert.Equal(t, int32(1), count(lineGroup("and", lineText("variant", "eq", "XL"))))
	assert.Equal(t, int32(1), count(lineGroup("and", lineText("category", "beginsWith", "Ha"))))
	assert.Equal(t, int32(1), count(lineGroup("and", lineNumber("quantity", "gte", 3))))
	assert.Equal(t, int32(0), count(lineGroup("and", lineNumber("quantity", "gt", 3))))
	assert.Equal(t, int32(1), count(lineGroup("and", lineNumber("price", "lt", 10))))
	assert.Equal(t, int32(0), count(lineGroup("and", lineNumber("price", "gt", 25))))
	assert.Equal(t, int32(0), count(lineGroup("and", lineText("brand", "eq", "Acme"), lineNumber("price", "lt", 10))),
		"both tests must hold on one line: the cheap line is another brand")
	assert.Equal(t, int32(1), count(lineGroup("or", lineText("brand", "eq", "Nope"), lineNumber("price", "lt", 10))))
	assert.Equal(t, int32(1), count(lineGroup("and", `{"kind":"property","key":"variant","test":{"kind":"presence","operator":"set"}}`)))
	assert.Equal(t, int32(0), count(lineGroup("and", lineText("variant", "eq", "XL"), lineText("brand", "eq", "Other"))),
		"the variant and the brand are of different lines")
}

func TestAnOrderWithoutLinesMatchesNoLineFilterButStillCounts(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SegLinesNoneMemberEmail)
	const ws = fixtures.SegLinesNoneID

	anySku := previewCountIn(t, c, ws, orderWithLine(lineGroup("and")))
	notY := previewCountIn(t, c, ws, orderWithLine(lineGroup("and", lineText("sku", "neq", "Y"))))
	counted := previewCountIn(t, c, ws, orderCount("atLeast", 2, ""))

	assert.Equal(t, int32(0), anySku, "an empty filter holds for every line, and there is none")
	assert.Equal(t, int32(0), notY)
	assert.Equal(t, int32(1), counted, "the Order still counts without a line filter")
}

func TestARevenueTestWithALineFilterSumsTheWholeNetRevenueOfTheMatchingOrders(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SegLinesRevenueMemberEmail)
	const ws = fixtures.SegLinesRevenueID
	onlyY := lineGroup("and", lineText("sku", "eq", "Y"))

	whole := previewCountIn(t, c, ws, orderRevenueWithLine("atLeast", 15000, onlyY))
	over := previewCountIn(t, c, ws, orderRevenueWithLine("atLeast", 15001, onlyY))
	cheaper := previewCountIn(t, c, ws, orderRevenueWithLine("atLeast", 40000, lineGroup("and", lineText("sku", "eq", "Z"))))

	assert.Equal(t, int32(1), whole, "100 and 50 are the whole Orders that hold Y, not the line prices")
	assert.Equal(t, int32(0), over, "the Order of Z is not summed")
	assert.Equal(t, int32(1), cheaper, "the Order of Z alone is 400")
}

func TestALineFilterNarrowsTheLastOrderToo(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SegLinesLastMemberEmail)
	const ws = fixtures.SegLinesLastID
	last := func(days int, sku string) string {
		return `{"kind":"order","test":{"measure":"last","when":{"kind":"withinLast","days":` + strconv.Itoa(days) + `},"line":` +
			lineGroup("and", lineText("sku", "eq", sku)) + `}}`
	}

	recentY := previewCountIn(t, c, ws, last(10, "Y"))
	staleY := previewCountIn(t, c, ws, last(3, "Y"))
	recentZ := previewCountIn(t, c, ws, last(3, "Z"))

	assert.Equal(t, int32(1), recentY)
	assert.Equal(t, int32(0), staleY, "the Order of Y was placed 5 days ago")
	assert.Equal(t, int32(1), recentZ)
}

func TestALineFollowsTheLatestUpdateAndALaterArrivingOlderOneLeavesIt(t *testing.T) {
	env, s := setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	placed(s, "UP-1", "100", 5, "products", `[{"sku":"A"}]`)
	s.at(noonDaysAgo(2), "Order Updated", orderProps("UP-1", "100", "products", `[{"sku":"B"}]`))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	afterUpdate := [2]int32{skuCount(t, c, "A"), skuCount(t, c, "B")}
	s.at(noonDaysAgo(3), "Order Updated", orderProps("UP-1", "100", "products", `[{"sku":"C"}]`))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	assert.Equal(t, [2]int32{0, 1}, afterUpdate, "a product removed by the update no longer matches")
	holdingB := skuCount(t, c, "B")
	holdingC := skuCount(t, c, "C")
	assert.Equal(t, int32(1), holdingB, "an older update arriving late does not replace the newer lines")
	assert.Equal(t, int32(0), holdingC)
}

func TestARefundLeavesTheLinesOfAnOrder(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SegLinesSkuMemberEmail)
	s := shop{t: t, api: env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SegLinesSkuID, apitokens.ScopeEventsWrite))}
	// Alice's live Order LN-1 holds X and Y.
	refund := orderInput("alice", "Order Refunded", map[string]string{"order_id": `"LN-1"`, "refund_id": `"rf-1"`, "total": "100"})
	refund.Email = externalapi.NewOptNilEmailAddress(fixtures.ContactSegLinesSkuAliceEmail)
	refund.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(noonDaysAgo(1)))
	s.backfill(refund)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	bought := skuCountIn(t, c, fixtures.SegLinesSkuID, "Y")

	assert.Equal(t, int32(1), bought, "bought Y stays true after a refund")
}

func TestAMalformedProductIsSkippedAndTheEventAccepted(t *testing.T) {
	env, s := setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	placed(s, "MP-1", "100", 5, "products", `["text", 7, null, {"unknown":"x"}, {"sku":"Y","secret":"nope"}]`)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	bought := skuCount(t, c, "Y")
	counted := previewCountIn(t, c, fixtures.AcmeID, orderCount("atLeast", 2, ""))

	assert.Equal(t, int32(1), bought)
	assert.Equal(t, int32(1), counted, "the Order was recorded")
}

// A key a line never keeps would save and match nothing for ever, so the save refuses it, at any depth.
func TestASaveRefusesALineFilterOnAKeyALineNeverKeeps(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	save := func(filter string) error {
		_, err := c.SiteSegmentsCreate(t.Context(), &siteapi.CreateSegmentInput{Name: "Mug buyers", Condition: oneLeaf(t, orderWithLine(filter))},
			siteapi.SiteSegmentsCreateParams{WorkspaceId: acme()})
		return err
	}

	topLevel := save(lineGroup("and", lineText("url", "eq", "https://example.com/mug")))
	nested := save(lineGroup("and", lineGroup("or", lineText("sku", "eq", "Y"), lineText("coupon", "eq", "SECRET"))))
	known := save(lineGroup("and", lineText("sku", "eq", "Y")))

	testhelper.SiteRefusal(t, topLevel, http.StatusBadRequest)
	testhelper.SiteRefusal(t, nested, http.StatusBadRequest)
	assert.NoError(t, known)
}

// Erasure removes the Contact's personal data; a line holds none, so the Order keeps its lines.
func TestAnErasureLeavesTheLinesOfTheAnonymousOrder(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SegLinesErasureID, apitokens.ScopeContactsErase))

	// test writes: the erasure is the operation under test: the anonymous order keeps its lines
	err := api.ContactErasuresCreate(t.Context(), &externalapi.ContactErasureInput{Email: externalapi.NewOptEmailAddress(fixtures.ContactSegLinesErasureBuyerEmail)}, externalapi.ContactErasuresCreateParams{})
	require.NoError(t, err)

	kept := env.DB.Scoped(fixtures.SegLinesErasureID).Order().Query().Where(order.OrderID("ER-1")).OnlyX(t.Context())
	assert.Nil(t, kept.ContactID)
	assert.Equal(t, []map[string]any{{"sku": "X"}, {"sku": "Y", "name": "Cap"}}, kept.Lines)
}
