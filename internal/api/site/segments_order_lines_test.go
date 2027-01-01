package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// The line filter of an order test (ADR 0162, ADR 0180): the shop's Events carry `products`, the
// Order keeps their lines, and a Segment matches the Contacts with an Order that has a matching
// line. Alice's fixture Order has no lines, as an Order stored before they existed. Most tests read
// a Workspace of their own (SegLines... in workspaces.yml); the tests of how the Events change the
// lines record them on SegLinesSku's Alice.

// lineTest is a property leaf of a line's key.
func lineTest(t *testing.T, key siteapi.LineKey, test siteapi.PropertyTestInputSum) string {
	t.Helper()
	return testhelper.JSONOf(t, &siteapi.LineFilterPropertyLeafInput{
		Kind: siteapi.LineFilterPropertyLeafInputKindProperty, Key: key, Test: siteapi.PropertyTestInput{OneOf: test},
	})
}

// lineText is a property test of a line's key by a text test.
func lineText(t *testing.T, key siteapi.LineKey, operator siteapi.TextOperator, value string) string {
	t.Helper()
	return lineTest(t, key, siteapi.NewTextTestInputPropertyTestInputSum(siteapi.TextTestInput{Kind: siteapi.TextTestInputKindText, Operator: operator, Value: value}))
}

// lineNumber is a property test of a line's key by a number test.
func lineNumber(t *testing.T, key siteapi.LineKey, operator siteapi.NumberOperator, value float64) string {
	t.Helper()
	return lineTest(t, key, siteapi.NewNumberTestInputPropertyTestInputSum(siteapi.NumberTestInput{Kind: siteapi.NumberTestInputKindNumber, Operator: operator, Value: value}))
}

// withLine is an order test narrowed by the line filter.
func withLine(t *testing.T, filter string) siteapi.OptLineFilterInput {
	t.Helper()
	return siteapi.NewOptLineFilterInput(testhelper.ConditionInput[siteapi.LineFilterInput](t, filter))
}

// withSku is an order test narrowed to the Orders holding a line of the sku.
func withSku(t *testing.T, sku string) siteapi.OptLineFilterInput {
	t.Helper()
	return withLine(t, testhelper.GroupOf(t, conditiontree.And, lineText(t, "sku", siteapi.TextOperatorEq, sku)))
}

// orderWithLine is an order test of a count of at least one Order, narrowed by the line filter.
func orderWithLine(t *testing.T, line siteapi.OptLineFilterInput) string {
	t.Helper()
	return orderTest(t, siteapi.NewOrderCountTestInputOrderTestInputSum(siteapi.OrderCountTestInput{
		Measure: siteapi.OrderCountTestInputMeasureCount, Operator: siteapi.EventCountOperatorAtLeast, Times: 1, Line: line,
	}))
}

// orderWithSku is an order test of at least one Order holding a line of the sku.
func orderWithSku(t *testing.T, sku string) string {
	t.Helper()
	return orderWithLine(t, withSku(t, sku))
}

// orderRevenueWithSku is an order test of a least revenue in USD of the Orders holding a line of the sku.
func orderRevenueWithSku(t *testing.T, amount, sku string) string {
	t.Helper()
	return orderTest(t, siteapi.NewOrderRevenueTestInputOrderTestInputSum(siteapi.OrderRevenueTestInput{
		Measure: siteapi.OrderRevenueTestInputMeasureRevenue, Operator: siteapi.EventCountOperatorAtLeast,
		Amount: amount, Currency: "USD", Line: withSku(t, sku),
	}))
}

// lastOrderWithSku is an order test of the last Order holding a line of the sku, in the last days.
func lastOrderWithSku(t *testing.T, days int32, sku string) string {
	t.Helper()
	return orderTest(t, siteapi.NewOrderLastTestInputOrderTestInputSum(siteapi.OrderLastTestInput{
		Measure: siteapi.OrderLastTestInputMeasureLast, When: siteapi.OrderLastWhenInput{OneOf: lastWithin(days)}, Line: withSku(t, sku),
	}))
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
		"a sku of a live Order, not of the cancelled one": {fixtures.SegLinesSkuMemberEmail, fixtures.SegLinesSkuID, orderWithSku(t, "Y"), 1},
		"a sku of a cancelled Order alone":                {fixtures.SegLinesSkuMemberEmail, fixtures.SegLinesSkuID, orderWithSku(t, "Z"), 0},

		// An empty filter holds for every line, and there is none.
		"an Order without lines has no line at all": {fixtures.SegLinesNoneMemberEmail, fixtures.SegLinesNoneID, orderWithLine(t, withLine(t, testhelper.GroupOf(t, conditiontree.And))), 0},
		"an Order without lines has none but Y":     {fixtures.SegLinesNoneMemberEmail, fixtures.SegLinesNoneID, orderWithLine(t, withLine(t, testhelper.GroupOf(t, conditiontree.And, lineText(t, "sku", siteapi.TextOperatorNeq, "Y")))), 0},
		"an Order without lines still counts":       {fixtures.SegLinesNoneMemberEmail, fixtures.SegLinesNoneID, orderCount(t, siteapi.EventCountOperatorAtLeast, 2, siteapi.OptInt32{}), 1},

		// 100 and 50 are the whole Orders that hold Y, not the line prices; the Order of Z alone is 400.
		"the whole net revenue of the Orders with Y": {fixtures.SegLinesRevenueMemberEmail, fixtures.SegLinesRevenueID, orderRevenueWithSku(t, "150.00", "Y"), 1},
		"no revenue of the Order without Y":          {fixtures.SegLinesRevenueMemberEmail, fixtures.SegLinesRevenueID, orderRevenueWithSku(t, "150.01", "Y"), 0},
		"the revenue of the Order with Z":            {fixtures.SegLinesRevenueMemberEmail, fixtures.SegLinesRevenueID, orderRevenueWithSku(t, "400.00", "Z"), 1},

		// The Order of Y was placed 5 days ago and the one of Z yesterday.
		"the last Order with Y":                    {fixtures.SegLinesLastMemberEmail, fixtures.SegLinesLastID, lastOrderWithSku(t, 10, "Y"), 1},
		"no Order with Y since, though one with Z": {fixtures.SegLinesLastMemberEmail, fixtures.SegLinesLastID, lastOrderWithSku(t, 3, "Y"), 0},
		"the last Order with Z":                    {fixtures.SegLinesLastMemberEmail, fixtures.SegLinesLastID, lastOrderWithSku(t, 3, "Z"), 1},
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
		"a brand":                            {testhelper.GroupOf(t, conditiontree.And, lineText(t, "brand", siteapi.TextOperatorEq, "Acme")), 1},
		"a variant":                          {testhelper.GroupOf(t, conditiontree.And, lineText(t, "variant", siteapi.TextOperatorEq, "XL")), 1},
		"a variant set":                      {testhelper.GroupOf(t, conditiontree.And, `{"kind":"property","key":"variant","test":{"kind":"presence","operator":"set"}}`), 1},
		"a category":                         {testhelper.GroupOf(t, conditiontree.And, lineText(t, "category", siteapi.TextOperatorBeginsWith, "Ha")), 1},
		"a quantity":                         {testhelper.GroupOf(t, conditiontree.And, lineNumber(t, "quantity", siteapi.NumberOperatorGte, 3)), 1},
		"a quantity no line has":             {testhelper.GroupOf(t, conditiontree.And, lineNumber(t, "quantity", siteapi.NumberOperatorGt, 3)), 0},
		"a price":                            {testhelper.GroupOf(t, conditiontree.And, lineNumber(t, "price", siteapi.NumberOperatorLt, 10)), 1},
		"a price no line has":                {testhelper.GroupOf(t, conditiontree.And, lineNumber(t, "price", siteapi.NumberOperatorGt, 25)), 0},
		"a brand and a price of two lines":   {testhelper.GroupOf(t, conditiontree.And, lineText(t, "brand", siteapi.TextOperatorEq, "Acme"), lineNumber(t, "price", siteapi.NumberOperatorLt, 10)), 0},
		"a variant and a brand of two lines": {testhelper.GroupOf(t, conditiontree.And, lineText(t, "variant", siteapi.TextOperatorEq, "XL"), lineText(t, "brand", siteapi.TextOperatorEq, "Other")), 0},
		"one of two tests":                   {testhelper.GroupOf(t, conditiontree.Or, lineText(t, "brand", siteapi.TextOperatorEq, "Nope"), lineNumber(t, "price", siteapi.NumberOperatorLt, 10)), 1},
	} {
		t.Run(name, func(t *testing.T) {
			preview, err := member.SiteSegmentsPreview(t.Context(), previewForm(t, orderWithLine(t, withLine(t, tc.filter))), params)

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
	err := testhelper.Module[*eventrecording.Module](env).Record(t.Context(), scoped.New(env.DB, fixtures.SegLinesSkuID), []eventrecording.Input{{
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
			preview, err := member.SiteSegmentsPreview(t.Context(), previewForm(t, orderWithSku(t, tc.sku)), params)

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

	preview, err := member.SiteSegmentsPreview(t.Context(), previewForm(t, orderWithSku(t, "Y")), params)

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
		"its product matches":              orderWithSku(t, "M"),
		"it counts beside the two she had": orderCount(t, siteapi.EventCountOperatorAtLeast, 3, siteapi.OptInt32{}),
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
	form.Condition = oneLeaf(t, orderWithSku(t, "Y"))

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
		"at the top": testhelper.GroupOf(t, conditiontree.And, lineText(t, "url", siteapi.TextOperatorEq, "https://example.com/mug")),
		"nested":     testhelper.GroupOf(t, conditiontree.And, testhelper.GroupOf(t, conditiontree.Or, lineText(t, "sku", siteapi.TextOperatorEq, "Y"), lineText(t, "coupon", siteapi.TextOperatorEq, "SECRET"))),
	} {
		t.Run(name, func(t *testing.T) {
			form := fakeNewSegmentForm(t, gofakeit.New(1))
			form.Condition = oneLeaf(t, orderWithLine(t, withLine(t, filter)))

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
	kept := scoped.New(env.DB, fixtures.SegLinesErasureID).Order().Query().Where(order.OrderID("ER-1")).OnlyX(t.Context())
	assert.Nil(t, kept.ContactID)
	assert.Equal(t, []map[string]any{{"sku": "X"}, {"sku": "Y", "name": "Cap"}}, kept.Lines)
}
