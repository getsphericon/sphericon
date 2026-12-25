package site_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Event filter of an event test (ADR 0153): in Dunder, the Newsletter's /pricing link was
// clicked by DunderPricingClicker, its other link by DunderBlogClicker, the same link in the Promo
// by DunderPromoClicker and in an archived Broadcast by DunderArchivedClicker; three Orders were
// completed, paid, pending and with no status.

// clickedIn is an event test of a click of the Broadcast id whose link holds pricing, at least once.
func clickedIn(id int64, extra string) string {
	return `{"kind":"event","selection":{"kind":"system","action":"message.clicked","channels":["email"]},"operator":"atLeast","times":1,"filter":{"kind":"group","combinator":"and","entries":[` +
		`{"kind":"sentBy","sender":"broadcast","id":"` + strconv.FormatInt(id, 10) + `"}` + extra + `]}}`
}

const pricingLink = `,{"kind":"property","key":"url","test":{"kind":"text","operator":"contains","value":"/PRICING"}}`

// oneLeaf is a Segment's Condition of one leaf.
func oneLeaf(t *testing.T, leaf string) siteapi.SegmentConditionInput {
	t.Helper()
	return testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[`+leaf+`]}`)
}

// createDunderSegment saves, in Dunder, a Segment of one leaf.
func createDunderSegment(t *testing.T, c *siteapi.Client, name, leaf string) (*siteapi.SiteSegmentResource, error) {
	t.Helper()
	// test writes: the Segment creation is the operation under test: every caller asserts the Contacts it counts or the refusal of its event filter
	return c.SiteSegmentsCreate(t.Context(), &siteapi.CreateSegmentInput{
		Name:      siteapi.Name(name),
		Condition: oneLeaf(t, leaf),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.DunderID)})
}

// dunderMembers is the emails of the Contacts a stored Dunder Segment matches.
func dunderMembers(t *testing.T, c *siteapi.Client, seg *siteapi.SiteSegmentResource) []string {
	t.Helper()
	page, err := c.SiteSegmentContactsList(t.Context(), siteapi.SiteSegmentContactsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.DunderID), SegmentID: seg.ID,
	})
	require.NoError(t, err)
	return lo.Map(page.Items, func(ct siteapi.SiteContactResource, _ int) string { return ct.Email })
}

func TestSiteSegmentCountsTheClicksOfOneLinkOfOneBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)

	seg, err := createDunderSegment(t, c, "Pricing in the newsletter", clickedIn(fixtures.BroadcastDunderNewsletterID, pricingLink))
	require.NoError(t, err)
	members := dunderMembers(t, c, seg)
	anyLink := previewOne(t, c, clickedIn(fixtures.BroadcastDunderNewsletterID, ""))

	assert.Equal(t, []string{fixtures.DunderPricingClickerEmail}, members, "not another link of it, nor the link in the Promo")
	assert.Equal(t, int32(2), anyLink.Count, "every link of the newsletter")
}

func TestSiteSegmentCountsOnlyTheEventsWhosePropertiesPass(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	const paid = `{"kind":"property","key":"status","test":{"kind":"text","operator":"eq","value":"paid"}}`

	paidOnly, err := createDunderSegment(t, c, "Paid", `{"kind":"event","selection":{"kind":"customer","action":"order.completed"},"operator":"atLeast","times":1,"filter":{"kind":"group","combinator":"and","entries":[`+paid+`]}}`)
	require.NoError(t, err)
	notPaid, err := createDunderSegment(t, c, "Not paid", `{"kind":"event","selection":{"kind":"customer","action":"order.completed"},"operator":"atLeast","times":1,"filter":{"kind":"group","combinator":"and","not":true,"entries":[`+paid+`]}}`)
	require.NoError(t, err)
	paidMembers, notPaidMembers := dunderMembers(t, c, paidOnly), dunderMembers(t, c, notPaid)

	assert.Equal(t, []string{fixtures.DunderPaidBuyerEmail}, paidMembers)
	assert.ElementsMatch(t, []string{fixtures.DunderPendingBuyerEmail, fixtures.DunderStatuslessBuyerEmail}, notPaidMembers,
		"an Order without a status fails the test, so the negation holds for it")
}

// An archived Broadcast keeps its Events: a filter naming it still matches who clicked in it, and a
// new Segment may name it. Archiving one a Segment names is not refused.
func TestSiteSegmentNamesAnArchivedBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	ctx := t.Context()

	named, err := createDunderSegment(t, c, "Clicked the promo", clickedIn(fixtures.BroadcastDunderPromoID, pricingLink))
	require.NoError(t, err)
	_, archiveErr := c.SiteBroadcastsArchive(ctx, siteapi.SiteBroadcastsArchiveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.DunderID), BroadcastID: idStr(fixtures.BroadcastDunderPromoID)})
	stillMatched := dunderMembers(t, c, named)
	archived, err := createDunderSegment(t, c, "Clicked last month", clickedIn(fixtures.BroadcastDunderArchivedID, pricingLink))
	require.NoError(t, err)
	archivedMembers := dunderMembers(t, c, archived)

	require.NoError(t, archiveErr)
	assert.Equal(t, []string{fixtures.DunderPromoClickerEmail}, stillMatched)
	assert.Equal(t, []string{fixtures.DunderArchivedClickerEmail}, archivedMembers)
}

// A changed Condition is checked as a new one is: naming a Broadcast the Workspace does not have is
// refused, and the Segment keeps the Condition it had.
func TestSiteSegmentUpdateRefusesASenderItCannotName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	seg, err := createDunderSegment(t, c, "Pricing in the newsletter", clickedIn(fixtures.BroadcastDunderNewsletterID, pricingLink))
	require.NoError(t, err)

	_, updateErr := c.SiteSegmentsUpdate(t.Context(), &siteapi.SiteUpdateSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(oneLeaf(t, clickedIn(fixtures.BroadcastArchivedID, ""))),
	}, siteapi.SiteSegmentsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.DunderID), SegmentID: seg.ID})
	members := dunderMembers(t, c, seg)

	refused := testhelper.SiteRefusal(t, updateErr, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "entry 0: filter: entry 0:", "the refusal names the path of the test")
	assert.Equal(t, []string{fixtures.DunderPricingClickerEmail}, members, "the stored Condition is kept")
}

// A Broadcast or Automation the Workspace does not have is refused when the Segment is saved, and so
// is a sent-by test of an action that no message sends.
func TestSiteSegmentRefusesASenderItCannotName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)

	_, otherWorkspaces := createDunderSegment(t, c, "Acme's", clickedIn(fixtures.BroadcastArchivedID, ""))
	_, noAutomation := createDunderSegment(t, c, "No such automation",
		`{"kind":"event","selection":{"kind":"system","action":"message.sent","channels":["email"]},"operator":"atLeast","times":1,"filter":{"kind":"group","combinator":"and","entries":[{"kind":"sentBy","sender":"automation","id":"`+strconv.FormatInt(999999, 10)+`"}]}}`)
	_, notAMessage := createDunderSegment(t, c, "Ordered from the newsletter",
		`{"kind":"event","selection":{"kind":"customer","action":"order.completed"},"operator":"atLeast","times":1,"filter":{"kind":"group","combinator":"and","entries":[{"kind":"sentBy","sender":"broadcast","id":"`+strconv.FormatInt(fixtures.BroadcastDunderNewsletterID, 10)+`"}]}}`)

	refused := testhelper.SiteRefusal(t, otherWorkspaces, http.StatusBadRequest)
	testhelper.SiteRefusal(t, noAutomation, http.StatusBadRequest)
	testhelper.SiteRefusal(t, notAMessage, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "entry 0: filter: entry 0:", "the refusal names the path of the test")
}

// A Tag named in an event test's filter is in Definition use: deleting it is refused and names the
// Segment.
func TestSiteTagDeleteRefusedWhileAnEventFilterNamesIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	_, err := createDunderSegment(t, c, "Became a trial",
		`{"kind":"group","combinator":"or","entries":[{"kind":"event","selection":{"kind":"system","action":"contact.tagged","channels":[]},"operator":"atLeast","times":1,"filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"tag","test":{"kind":"text","operator":"eq","value":"trial"}}]}}]}`)
	require.NoError(t, err)

	deleteErr := c.SiteTagsDelete(t.Context(), siteapi.SiteTagsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.DunderID), TagID: idStr(fixtures.TagDunderTrialID)})

	refused := testhelper.SiteRefusal(t, deleteErr, http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{siteapi.SiteErrorUsedByKindSegment: {"Became a trial"}}, usedBy(refused))
}

// A Custom field named in an event test's filter is in Definition use too: any retype is refused,
// since it is the change that removes the field the filter names, and names the Segment.
func TestSiteCustomFieldRetypeRefusedWhileAnEventFilterNamesIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	_, err := createDunderSegment(t, c, "Changed plan",
		`{"kind":"event","selection":{"kind":"system","action":"contact.field_changed","channels":[]},"operator":"atLeast","times":1,"filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"customFieldKey","test":{"kind":"text","operator":"eq","value":"plan"}}]}}`)
	require.NoError(t, err)
	plan := fieldByKey(t, c, testhelper.EID[siteapi.EntityID](fixtures.DunderID), "plan")

	_, retypeErr := updateField(c, testhelper.EID[siteapi.EntityID](fixtures.DunderID), plan.ID, &siteapi.SiteUpdateCustomFieldInput{Type: siteapi.NewOptCustomFieldType(siteapi.CustomFieldTypeNumber)})

	refused := testhelper.SiteRefusal(t, retypeErr, http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{siteapi.SiteErrorUsedByKindSegment: {"Changed plan"}}, usedBy(refused))
}

// A Segment condition on an Event reads every Event the Contact ever recorded (ADR 0215): with the
// clock 500 days past Erin's only open, "opened an email at least once" still matches her, and the
// preview carries the counts alone, no kept days.
func TestSiteSegmentMatchesAnOpen500DaysOld(t *testing.T) {
	opened := time.Date(2026, 1, 2, 1, 0, 0, 0, time.UTC) // EventErasableOpened, Erin's only open
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return opened.AddDate(0, 0, 500) }))
	c := env.SiteActor(t, fixtures.InitechCoOwnerOwenEmail)
	ctx := t.Context()
	cond := oneLeaf(t, `{"kind":"event","selection":{"kind":"system","action":"email.opened","channels":["email"]},"operator":"atLeast","times":1}`)

	seg, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{Name: "Opened ever", Condition: cond},
		siteapi.SiteSegmentsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID)})
	require.NoError(t, err)
	page, err := c.SiteSegmentContactsList(ctx, siteapi.SiteSegmentContactsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID), SegmentID: seg.ID})
	require.NoError(t, err)
	preview, err := c.SiteSegmentsPreview(ctx, &siteapi.SitePreviewSegmentInput{Condition: siteapi.NewOptSegmentConditionInput(cond)},
		siteapi.SiteSegmentsPreviewParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID)})
	require.NoError(t, err)
	within := func(days int) int32 {
		leaf := oneLeaf(t, `{"kind":"event","selection":{"kind":"system","action":"email.opened","channels":["email"]},"operator":"atLeast","times":1,"withinDays":`+strconv.Itoa(days)+`}`)
		res, err := c.SiteSegmentsPreview(ctx, &siteapi.SitePreviewSegmentInput{Condition: siteapi.NewOptSegmentConditionInput(leaf)},
			siteapi.SiteSegmentsPreviewParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID)})
		require.NoError(t, err)
		return res.Count
	}
	inside, outside := within(600), within(400)

	members := lo.Map(page.Items, func(ct siteapi.SiteContactResource, _ int) string { return ct.Email })
	assert.Equal(t, []string{fixtures.ContactErasableEmail}, members)
	keys := testhelper.JSONKeys(t, preview)
	assert.Equal(t, []string{"contacts", "count", "unknownEngagement"}, keys)
	assert.Equal(t, int32(1), inside, "a window of 600 days reaches the open")
	assert.Equal(t, int32(0), outside, "a window of 400 days does not: the open is 500 days old")
}

// A Rule's Condition and an Automation's Event filter take a sent-by test as a Segment's does: one
// naming a Broadcast of the Workspace is saved, one naming a Broadcast it does not have is refused
// (400), and so is one in the filter of an action no message sends (400).
func TestSiteRulesAndAutomationsNameWhatSentAMessage(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	ctx := t.Context()
	rule := func(leaf string) error {
		_, err := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{
			Name: siteapi.NewOptName("Clickers"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "signed_up"),
			Condition: siteapi.NewOptRuleConditionInput(testhelper.ConditionInput[siteapi.RuleConditionInput](t, `{"kind":"group","combinator":"and","entries":[`+leaf+`]}`)),
			Actions:   []siteapi.SiteRuleActionInput{tagAction(siteapi.RuleActionTypeApplyTag, "clicker")},
		}, siteapi.SiteRulesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.DunderID)})
		return err
	}
	automation := func(action string, id int64) error {
		filter := testhelper.ConditionInput[siteapi.EventFilterInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"sentBy","sender":"broadcast","id":"`+strconv.FormatInt(id, 10)+`"}]}`)
		_, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{Name: "Clicked the newsletter", Trigger: testhelper.SiteTrigger(action, filter)},
			siteapi.SiteAutomationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.DunderID)})
		return err
	}

	knownRule := rule(clickedIn(fixtures.BroadcastDunderNewsletterID, pricingLink))
	unknownRule := rule(clickedIn(fixtures.BroadcastArchivedID, ""))
	knownTrigger := automation("message.clicked", fixtures.BroadcastDunderNewsletterID)
	unknownTrigger := automation("message.clicked", fixtures.BroadcastArchivedID)
	orderTrigger := automation("order.completed", fixtures.BroadcastDunderNewsletterID)

	require.NoError(t, knownRule)
	testhelper.SiteRefusal(t, unknownRule, http.StatusBadRequest)
	require.NoError(t, knownTrigger)
	testhelper.SiteRefusal(t, unknownTrigger, http.StatusBadRequest)
	testhelper.SiteRefusal(t, orderTrigger, http.StatusBadRequest)
}

// A refusal of tracking reaches a click count that filters its Events as it reaches one that does
// not (ADR 0123): once the pricing clicker and the blog clicker refuse tracking of their email, the
// Segment on the newsletter's /pricing link leaves the first out and its negation the second, and
// the preview counts both among the Contacts left out for unknown engagement.
func TestSiteSegmentLeavesOutAFilteredClickOfAnUntrackedAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	ctx := t.Context()
	leaf := clickedIn(fixtures.BroadcastDunderNewsletterID, pricingLink)
	negated := `{"kind":"group","combinator":"and","not":true,"entries":[` + leaf + `]}`
	refuse := func(contactID int64, address string) {
		t.Helper()
		// test writes: the refusal recorded through /ui is the change the Segment and its preview react to (ADR 0123)
		_, err := testhelper.RecordSiteTracking(ctx, c, siteapi.EngagementTrackingStateDenied, trackingOfEmail(address), testhelper.EID[siteapi.EntityID](fixtures.DunderID), testhelper.EID[siteapi.EntityID](contactID))
		require.NoError(t, err)
	}
	clicked, err := createDunderSegment(t, c, "Pricing in the newsletter", leaf)
	require.NoError(t, err)
	notClicked, err := createDunderSegment(t, c, "Not pricing in the newsletter", negated)
	require.NoError(t, err)
	everyone, err := c.SiteSegmentsPreview(ctx, &siteapi.SitePreviewSegmentInput{}, siteapi.SiteSegmentsPreviewParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.DunderID)})
	require.NoError(t, err)
	clickedBefore, notClickedBefore := dunderMembers(t, c, clicked), dunderMembers(t, c, notClicked)
	previewBefore := previewOne(t, c, leaf)

	refuse(fixtures.DunderPricingClickerID, fixtures.DunderPricingClickerEmail)
	refuse(fixtures.DunderBlogClickerID, fixtures.DunderBlogClickerEmail)
	clickedAfter, notClickedAfter := dunderMembers(t, c, clicked), dunderMembers(t, c, notClicked)
	previewAfter, previewNegated := previewOne(t, c, leaf), previewOne(t, c, negated)
	accounted := previewAfter.Count + previewNegated.Count + previewAfter.UnknownEngagement

	assert.Equal(t, []string{fixtures.DunderPricingClickerEmail}, clickedBefore)
	assert.Contains(t, notClickedBefore, fixtures.DunderBlogClickerEmail, "the blog clicker clicked another link")
	assert.Zero(t, previewBefore.UnknownEngagement, "everyone is tracked by default")
	assert.Empty(t, clickedAfter, "the pricing clicker's click is unknown now")
	assert.NotContains(t, notClickedAfter, fixtures.DunderBlogClickerEmail, "the negation does not put the blog clicker back")
	assert.NotContains(t, notClickedAfter, fixtures.DunderPricingClickerEmail)
	assert.Equal(t, int32(2), previewAfter.UnknownEngagement, "both refusals are left out")
	assert.Equal(t, int32(2), previewNegated.UnknownEngagement, "under the negation too")
	assert.Equal(t, everyone.Count, accounted, "matched, not matched and left out are everyone")
}

func TestSiteSegmentCountsMatchingEventsRatherThanMatchingElements(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.DunderID)
	const leaf = `{"kind":"event","selection":{"kind":"customer","action":"segment_purchase_completed"},"operator":"atLeast","times":2,"withinDays":7,
		"filter":{"kind":"group","combinator":"and","entries":[
			{"kind":"property","key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
				{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":"Y"}},
				{"kind":"property","key":"quantity","test":{"kind":"number","operator":"gt","value":1}}
			]}}}
		]}}`
	seg, err := createDunderSegment(t, c, "Bought multiple units twice", leaf)
	require.NoError(t, err)
	stored, err := c.SiteSegmentsGet(t.Context(), siteapi.SiteSegmentsGetParams{WorkspaceID: workspace, SegmentID: seg.ID})
	require.NoError(t, err)

	storedCondition := testhelper.JSONOf(t, &stored.Condition)
	members := dunderMembers(t, c, seg)
	previewTotal := previewOne(t, c, leaf).Count
	assert.JSONEq(t, `{"kind":"group","combinator":"and","entries":[`+leaf+`]}`, storedCondition)
	assert.Equal(t, []string{fixtures.DunderPaidBuyerEmail}, members)
	assert.EqualValues(t, 1, previewTotal)
	for _, example := range []struct {
		email string
		count int32
	}{
		{fixtures.DunderPaidBuyerEmail, 1},
		{fixtures.DunderPendingBuyerEmail, 0},    // Two matching lines on one recent Event; the second is too old.
		{fixtures.DunderStatuslessBuyerEmail, 0}, // Split checks across two lines; the matching lines are on another action.
	} {
		// Preview returns a count. Narrow it to a known Contact to verify its identity.
		cond := testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[`+
			`{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"eq","value":"`+example.email+`"}},`+leaf+`]}`)
		preview, err := c.SiteSegmentsPreview(t.Context(), &siteapi.SitePreviewSegmentInput{Condition: siteapi.NewOptSegmentConditionInput(cond)},
			siteapi.SiteSegmentsPreviewParams{WorkspaceID: workspace})
		require.NoError(t, err)
		assert.Equal(t, example.count, preview.Count, example.email)
	}
}
