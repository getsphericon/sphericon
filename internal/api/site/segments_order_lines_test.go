package site_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/order"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The line filter of an order test (ADR 0162, ADR 0180): the shop's Events carry `products`, the
// Order keeps their lines, and a Segment matches the Contacts with an Order that has a matching
// line. Alice's fixture Order has no lines, as an Order stored before they existed. Most tests read
// a Workspace of their own (SegLines... in workspaces.yml); the tests of how the Events change the
// lines record them on SegLinesSku's Alice.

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

// orderWithSku is an order test of at least one Order holding a line of the sku.
func orderWithSku(sku string) string {
	return orderWithLine(lineGroup("and", lineText("sku", "eq", sku)))
}

// orderRevenueWithSku is an order test of the revenue in USD of the Orders holding a line of the sku.
func orderRevenueWithSku(operator, amount, sku string) string {
	return `{"kind":"order","test":{"measure":"revenue","operator":"` + operator + `","amount":"` + amount +
		`","currency":"USD","line":` + lineGroup("and", lineText("sku", "eq", sku)) + `}}`
}

// lastOrderWithSku is an order test of the last Order holding a line of the sku, in the last days.
func lastOrderWithSku(days int, sku string) string {
	return `{"kind":"order","test":{"measure":"last","when":{"kind":"withinLast","days":` + strconv.Itoa(days) + `},"line":` +
		lineGroup("and", lineText("sku", "eq", sku)) + `}}`
}

func TestALineFilterMatchesTheOrdersWithAMatchingLine(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		member      string
		workspaceID int64
		leaf        string
		count       int32
	}{
		// Alice's live Order holds X and Y; Bob's holds Y and Z and is cancelled.
		"a sku of a live Order, not of the cancelled one": {fixtures.SegLinesSkuMemberEmail, fixtures.SegLinesSkuID, orderWithSku("Y"), 1},
		"a sku of a cancelled Order alone":                {fixtures.SegLinesSkuMemberEmail, fixtures.SegLinesSkuID, orderWithSku("Z"), 0},

		// An empty filter holds for every line, and there is none.
		"an Order without lines has no line at all": {fixtures.SegLinesNoneMemberEmail, fixtures.SegLinesNoneID, orderWithLine(lineGroup("and")), 0},
		"an Order without lines has none but Y":     {fixtures.SegLinesNoneMemberEmail, fixtures.SegLinesNoneID, orderWithLine(lineGroup("and", lineText("sku", "neq", "Y"))), 0},
		"an Order without lines still counts":       {fixtures.SegLinesNoneMemberEmail, fixtures.SegLinesNoneID, orderCount("atLeast", 2, ""), 1},

		// 100 and 50 are the whole Orders that hold Y, not the line prices; the Order of Z alone is 400.
		"the whole net revenue of the Orders with Y": {fixtures.SegLinesRevenueMemberEmail, fixtures.SegLinesRevenueID, orderRevenueWithSku("atLeast", "150.00", "Y"), 1},
		"no revenue of the Order without Y":          {fixtures.SegLinesRevenueMemberEmail, fixtures.SegLinesRevenueID, orderRevenueWithSku("atLeast", "150.01", "Y"), 0},
		"the revenue of the Order with Z":            {fixtures.SegLinesRevenueMemberEmail, fixtures.SegLinesRevenueID, orderRevenueWithSku("atLeast", "400.00", "Z"), 1},

		// The Order of Y was placed 5 days ago and the one of Z yesterday.
		"the last Order with Y":                    {fixtures.SegLinesLastMemberEmail, fixtures.SegLinesLastID, lastOrderWithSku(10, "Y"), 1},
		"no Order with Y since, though one with Z": {fixtures.SegLinesLastMemberEmail, fixtures.SegLinesLastID, lastOrderWithSku(3, "Y"), 0},
		"the last Order with Z":                    {fixtures.SegLinesLastMemberEmail, fixtures.SegLinesLastID, lastOrderWithSku(3, "Z"), 1},
	} {
		t.Run(name, func(t *testing.T) {
			member := env.SiteActor(t, tc.member)
			params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(tc.workspaceID)}

			preview, err := member.SiteSegmentsPreview(t.Context(), previewForm(t, tc.leaf), params)

			require.NoError(t, err)
			assert.Equal(t, tc.count, preview.Count)
		})
	}
}

// Alice's Order has a line of Acme's, a Hat XL, three at 25, and one of another brand, one at 5.
// Every test of an "and" must hold on one line.
func TestALineFilterMatchesTheAttributesOfALine(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.SegLinesAttrsMemberEmail)
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.SegLinesAttrsID)}

	for name, tc := range map[string]struct {
		filter string
		count  int32
	}{
		"a brand":                            {lineGroup("and", lineText("brand", "eq", "Acme")), 1},
		"a variant":                          {lineGroup("and", lineText("variant", "eq", "XL")), 1},
		"a variant set":                      {lineGroup("and", `{"kind":"property","key":"variant","test":{"kind":"presence","operator":"set"}}`), 1},
		"a category":                         {lineGroup("and", lineText("category", "beginsWith", "Ha")), 1},
		"a quantity":                         {lineGroup("and", lineNumber("quantity", "gte", 3)), 1},
		"a quantity no line has":             {lineGroup("and", lineNumber("quantity", "gt", 3)), 0},
		"a price":                            {lineGroup("and", lineNumber("price", "lt", 10)), 1},
		"a price no line has":                {lineGroup("and", lineNumber("price", "gt", 25)), 0},
		"a brand and a price of two lines":   {lineGroup("and", lineText("brand", "eq", "Acme"), lineNumber("price", "lt", 10)), 0},
		"a variant and a brand of two lines": {lineGroup("and", lineText("variant", "eq", "XL"), lineText("brand", "eq", "Other")), 0},
		"one of two tests":                   {lineGroup("or", lineText("brand", "eq", "Nope"), lineNumber("price", "lt", 10)), 1},
	} {
		t.Run(name, func(t *testing.T) {
			preview, err := member.SiteSegmentsPreview(t.Context(), previewForm(t, orderWithLine(tc.filter)), params)

			require.NoError(t, err)
			assert.Equal(t, tc.count, preview.Count)
		})
	}
}

// recordOrderEvent records an Event of the shop about an Order of SegLinesSku's Alice, dated at, and
// works it into the Order.
func recordOrderEvent(t *testing.T, env *testhelper.TestEnv, id string, at time.Time, action string, properties map[string]any) {
	t.Helper()
	// test writes: the operation under test, what the module makes of the lines of an Order on each Event of the shop
	err := testhelper.Module[*eventrecording.Module](env).Record(t.Context(), env.DB.Scoped(fixtures.SegLinesSkuID), []eventrecording.Input{{
		Email: new(fixtures.ContactSegLinesSkuAliceEmail), Action: action, Properties: properties, OccurredAt: at, ClientEventID: id, Backfill: true,
	}})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
}

// products is the properties of an Event about the Order of 100 USD with the products.
func products(orderID string, items ...any) map[string]any {
	return map[string]any{"order_id": orderID, "total": 100.0, "currency": "USD", "products": items}
}

// The lines follow the latest update by the time it is dated at: a product it removed no longer
// matches, and an older update arriving late does not replace the newer lines.
func TestTheLinesOfAnOrderFollowItsLatestUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.SegLinesSkuMemberEmail)
	recordOrderEvent(t, env, "up-placed", noonDaysAgo(5), "Order Completed", products("UP-1", map[string]any{"sku": "A"}))
	recordOrderEvent(t, env, "up-updated", noonDaysAgo(2), "Order Updated", products("UP-1", map[string]any{"sku": "B"}))
	recordOrderEvent(t, env, "up-late", noonDaysAgo(3), "Order Updated", products("UP-1", map[string]any{"sku": "C"}))
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.SegLinesSkuID)}

	for name, tc := range map[string]struct {
		sku   string
		count int32
	}{
		"the product it was placed with":        {"A", 0},
		"the product of the latest update":      {"B", 1},
		"the product of the late, older update": {"C", 0},
	} {
		t.Run(name, func(t *testing.T) {
			preview, err := member.SiteSegmentsPreview(t.Context(), previewForm(t, orderWithSku(tc.sku)), params)

			require.NoError(t, err)
			assert.Equal(t, tc.count, preview.Count)
		})
	}
}

// "Bought Y" stays true after a refund of the Order.
func TestARefundLeavesTheLinesOfAnOrder(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.SegLinesSkuMemberEmail)
	recordOrderEvent(t, env, "refunded", noonDaysAgo(1), "Order Refunded", map[string]any{"order_id": "LN-1", "refund_id": "rf-1", "total": 100.0})
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.SegLinesSkuID)}

	preview, err := member.SiteSegmentsPreview(t.Context(), previewForm(t, orderWithSku("Y")), params)

	require.NoError(t, err)
	assert.Equal(t, int32(1), preview.Count)
}

// The product with a sku is kept from among the malformed ones, and the Order is recorded.
func TestAMalformedProductIsSkippedAndTheOrderRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.SegLinesSkuMemberEmail)
	recordOrderEvent(t, env, "malformed", noonDaysAgo(5), "Order Completed",
		products("MP-1", "text", 7.0, nil, map[string]any{"unknown": "x"}, map[string]any{"sku": "M", "secret": "nope"}))
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.SegLinesSkuID)}

	for name, leaf := range map[string]string{
		"its product matches":              orderWithSku("M"),
		"it counts beside the two she had": orderCount("atLeast", 3, ""),
	} {
		t.Run(name, func(t *testing.T) {
			preview, err := member.SiteSegmentsPreview(t.Context(), previewForm(t, leaf), params)

			require.NoError(t, err)
			assert.Equal(t, int32(1), preview.Count)
		})
	}
}

func TestASaveTakesALineFilter(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteSegmentsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSegmentForm(t, gofakeit.New(1))
	form.Condition = oneLeaf(t, orderWithSku("Y"))

	created, err := mary.SiteSegmentsCreate(t.Context(), form, params)

	require.NoError(t, err)
	sent, stored := testhelper.JSONOf(t, &form.Condition), testhelper.JSONOf(t, &created.Condition)
	assert.JSONEq(t, sent, stored)
}

// A key a line never keeps would save and match nothing for ever, so the save refuses it, at any depth.
func TestASaveRefusesALineFilterOnAKeyALineNeverKeeps(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteSegmentsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}

	for name, filter := range map[string]string{
		"at the top": lineGroup("and", lineText("url", "eq", "https://example.com/mug")),
		"nested":     lineGroup("and", lineGroup("or", lineText("sku", "eq", "Y"), lineText("coupon", "eq", "SECRET"))),
	} {
		t.Run(name, func(t *testing.T) {
			form := fakeNewSegmentForm(t, gofakeit.New(1))
			form.Condition = oneLeaf(t, orderWithLine(filter))

			_, err := mary.SiteSegmentsCreate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		})
	}
}

// Erasure removes the Contact's personal data; a line holds none, so the Order keeps its lines.
func TestAnErasureLeavesTheLinesOfTheAnonymousOrder(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SegLinesErasureID, apitokens.ScopeContactsErase))
	form := &externalapi.PrivacyErasureInput{Address: fixtures.ContactSegLinesErasureBuyerEmail}

	// test writes: the erasure is the operation under test: the anonymous order keeps its lines
	err := api.PrivacyErasuresCreate(t.Context(), form, externalapi.PrivacyErasuresCreateParams{})

	require.NoError(t, err)
	kept := env.DB.Scoped(fixtures.SegLinesErasureID).Order().Query().Where(order.OrderID("ER-1")).OnlyX(t.Context())
	assert.Nil(t, kept.ContactID)
	assert.Equal(t, []map[string]any{{"sku": "X"}, {"sku": "Y", "name": "Cap"}}, kept.Lines)
}
