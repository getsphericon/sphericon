package site_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// The Event filter of an event test (ADR 0153): in Dunder, the Newsletter's /pricing link was
// clicked by DunderPricingClicker, its other link by DunderBlogClicker, the same link in the Promo
// by DunderPromoClicker and in an archived Broadcast by DunderArchivedClicker; three Orders were
// completed, paid, pending and with no status.

// filteredEventTest is an event test of at least one Event of the selection, narrowed by window and filter.
func filteredEventTest(t *testing.T, selection string, window siteapi.OptInt32, filter siteapi.OptEventFilterInput) string {
	t.Helper()
	return testhelper.JSONOf(t, &siteapi.EventLeafInput{
		Kind:      siteapi.EventLeafInputKindEvent,
		Selection: testhelper.ConditionInput[siteapi.EventCountSelectionInput](t, selection),
		Operator:  siteapi.EventCountOperatorAtLeast, Times: 1, WithinDays: window, Filter: filter,
	})
}

// happened is an event test: an Event of the selection whose filter has the entries, at least once.
func happened(t *testing.T, selection string, filterEntries ...string) string {
	t.Helper()
	filter := testhelper.ConditionInput[siteapi.EventFilterInput](t, testhelper.GroupOf(t, conditiontree.And, filterEntries...))
	return filteredEventTest(t, selection, siteapi.OptInt32{}, siteapi.NewOptEventFilterInput(filter))
}

const (
	clickedEmail   = `{"kind":"system","action":"message.clicked","channels":["email"]}`
	sentEmail      = `{"kind":"system","action":"message.sent","channels":["email"]}`
	openedEmail    = `{"kind":"system","action":"email.opened","channels":["email"]}`
	completedOrder = `{"kind":"customer","action":"order.completed"}`

	pricingLink = `{"kind":"property","key":"url","test":{"kind":"text","operator":"contains","value":"/PRICING"}}`
	paidStatus  = `{"kind":"property","key":"status","test":{"kind":"text","operator":"eq","value":"paid"}}`
)

// sentBy is an Event filter's test that the message was sent by the Broadcast or the Automation.
func sentBy(t *testing.T, sender siteapi.MessageSender, id int64) string {
	t.Helper()
	return testhelper.JSONOf(t, &siteapi.SentByLeafInput{Kind: siteapi.SentByLeafInputKindSentBy, Sender: sender, ID: idStr(id)})
}

// negated is a group that holds where the leaf does not.
func negated(t *testing.T, leaf string) string {
	t.Helper()
	return testhelper.Document(t, conditiontree.Group{
		Kind: conditiontree.KindGroup, Combinator: conditiontree.And, Not: true, Entries: []json.RawMessage{json.RawMessage(leaf)},
	})
}

// The Contacts an Event filter matches, as the preview shows them.
func TestSiteSegmentsPreviewFiltersTheEventsItCounts(t *testing.T) {
	env := testhelper.Setup(t)
	dwight := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.DunderID)}

	for name, tc := range map[string]struct {
		leaf   string
		emails []string
	}{
		"one link of one Broadcast, not another link of it nor the link in the Promo": {
			happened(t, clickedEmail, sentBy(t, siteapi.MessageSenderBroadcast, fixtures.BroadcastDunderNewsletterID), pricingLink),
			[]string{fixtures.DunderPricingClickerEmail},
		},
		"every link of one Broadcast": {
			happened(t, clickedEmail, sentBy(t, siteapi.MessageSenderBroadcast, fixtures.BroadcastDunderNewsletterID)),
			[]string{fixtures.DunderPricingClickerEmail, fixtures.DunderBlogClickerEmail},
		},
		"a link of an archived Broadcast, which keeps its Events": {
			happened(t, clickedEmail, sentBy(t, siteapi.MessageSenderBroadcast, fixtures.BroadcastDunderArchivedID), pricingLink),
			[]string{fixtures.DunderArchivedClickerEmail},
		},
		"Orders whose property passes": {
			happened(t, completedOrder, paidStatus),
			[]string{fixtures.DunderPaidBuyerEmail},
		},
		"Orders whose property does not pass: one without the property fails the test, so the negation holds for it": {
			happened(t, completedOrder, negated(t, paidStatus)),
			[]string{fixtures.DunderPendingBuyerEmail, fixtures.DunderStatuslessBuyerEmail},
		},
	} {
		t.Run(name, func(t *testing.T) {
			preview, err := dwight.SiteSegmentsPreview(t.Context(), previewForm(t, tc.leaf), params)

			require.NoError(t, err)
			assert.ElementsMatch(t, tc.emails, previewed(preview))
		})
	}
}

// The stored Segment's list filters the Events as its preview does, also when the Broadcast it names
// has been archived since.
func TestSiteSegmentStillMatchesTheClicksOfABroadcastArchivedLater(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SegStatesOwnerEmail)
	params := siteapi.SiteSegmentContactsListParams{WorkspaceID: eid(fixtures.SegStatesID), SegmentID: eid(fixtures.SegmentStatesClickedArchivedID)}

	page, err := sam.SiteSegmentContactsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []string{fixtures.ContactStatesClickerEmail}, memberEmails(page.Items))
}

func TestSiteBroadcastASegmentNamesIsArchived(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SegStatesOwnerEmail)
	params := siteapi.SiteBroadcastsArchiveParams{WorkspaceID: eid(fixtures.SegStatesID), BroadcastID: eid(fixtures.BroadcastStatesPromoID)}

	archived, err := sam.SiteBroadcastsArchive(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, archived.ArchivedAt.Null)
}

func TestSiteNewSegmentNamesABroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	dwight := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	params := siteapi.SiteSegmentsCreateParams{WorkspaceID: eid(fixtures.DunderID)}

	for name, broadcastID := range map[string]int64{
		"a sent one":      fixtures.BroadcastDunderNewsletterID,
		"an archived one": fixtures.BroadcastDunderArchivedID,
	} {
		t.Run(name, func(t *testing.T) {
			form := fakeNewSegmentForm(t, gofakeit.New(1))
			form.Condition = oneLeaf(t, happened(t, clickedEmail, sentBy(t, siteapi.MessageSenderBroadcast, broadcastID)))

			created, err := dwight.SiteSegmentsCreate(t.Context(), form, params)

			require.NoError(t, err)
			sent, stored := testhelper.JSONOf(t, &form.Condition), testhelper.JSONOf(t, &created.Condition)
			assert.JSONEq(t, sent, stored)
		})
	}
}

// A Broadcast or Automation the Workspace does not have is refused when the Segment is saved, and so
// is a sent-by test of an action that no message sends. The refusal names the path of the test.
func TestSiteSegmentRefusesASenderItCannotName(t *testing.T) {
	env := testhelper.Setup(t)
	dwight := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	params := siteapi.SiteSegmentsCreateParams{WorkspaceID: eid(fixtures.DunderID)}

	for name, leaf := range map[string]string{
		"a Broadcast of another Workspace": happened(t, clickedEmail, sentBy(t, siteapi.MessageSenderBroadcast, fixtures.BroadcastArchivedID)),
		"an unknown Automation":            happened(t, sentEmail, sentBy(t, siteapi.MessageSenderAutomation, 999999)),
		"an action no message sends":       happened(t, completedOrder, sentBy(t, siteapi.MessageSenderBroadcast, fixtures.BroadcastDunderNewsletterID)),
	} {
		t.Run(name, func(t *testing.T) {
			form := fakeNewSegmentForm(t, gofakeit.New(1))
			form.Condition = oneLeaf(t, leaf)

			_, err := dwight.SiteSegmentsCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			message := testhelper.SiteMessage(refused)
			assert.Contains(t, message, "entry 0: filter: entry 0:")
		})
	}
}

// A changed Condition is checked as a new one is: naming a Broadcast the Workspace does not have is
// refused, and the Segment keeps the Condition it had.
func TestSiteSegmentUpdateRefusesASenderItCannotName(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentProPlanID)}
	form := fakeSegmentForm(t, gofakeit.New(1))
	form.Condition = siteapi.NewOptSegmentConditionInput(oneLeaf(t, happened(t, clickedEmail, sentBy(t, siteapi.MessageSenderBroadcast, fixtures.BroadcastDunderNewsletterID))))

	_, err := john.SiteSegmentsUpdate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	message := testhelper.SiteMessage(refused)
	assert.Contains(t, message, "entry 0: filter: entry 0:")
	kept := env.Unscoped.Segment.GetX(t.Context(), fixtures.SegmentProPlanID)
	condition := testhelper.Document(t, kept.Condition)
	assert.Equal(t, fixtures.SegmentProPlanName, kept.Name)
	assert.JSONEq(t, proPlan, condition)
}

// A Tag named in an event test's filter is in Definition use: deleting it is refused and names the
// Segment.
func TestSiteTagDeleteRefusedWhileAnEventFilterNamesIt(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SegStatesOwnerEmail)
	params := siteapi.SiteTagsDeleteParams{WorkspaceID: eid(fixtures.SegStatesID), TagID: eid(fixtures.TagStatesTrialID)}

	err := sam.SiteTagsDelete(t.Context(), params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{siteapi.SiteErrorUsedByKindSegment: {fixtures.SegmentStatesBecameTrialName}}, usedBy(refused))
}

// A Custom field named in an event test's filter is in Definition use too: any retype is refused,
// since it is the change that removes the field the filter names, and names the Segment.
func TestSiteCustomFieldRetypeRefusedWhileAnEventFilterNamesIt(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SegStatesOwnerEmail)
	params := siteapi.SiteCustomFieldsUpdateParams{WorkspaceID: eid(fixtures.SegStatesID), CustomFieldID: eid(fixtures.CustomFieldStatesPlanID)}
	form := &siteapi.SiteUpdateCustomFieldInput{Type: siteapi.NewOptCustomFieldType(siteapi.CustomFieldTypeNumber)}

	_, err := sam.SiteCustomFieldsUpdate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{siteapi.SiteErrorUsedByKindSegment: {fixtures.SegmentStatesChangedPlanName}}, usedBy(refused))
}

// A Segment condition on an Event reads every Event the Contact ever recorded (ADR 0215): with the
// clock 500 days past Erin's only open, "opened an email at least once" still matches her, and a
// window counts the days back from now.
func TestSiteSegmentMatchesAnOpen500DaysOld(t *testing.T) {
	opened := time.Date(2026, 1, 2, 1, 0, 0, 0, time.UTC) // EventErasableOpened, Erin's only open
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return opened.AddDate(0, 0, 500) }))
	owen := env.SiteActor(t, fixtures.InitechCoOwnerOwenEmail)
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.InitechID)}

	for name, tc := range map[string]struct {
		window siteapi.OptInt32
		emails []string
	}{
		"ever":                              {siteapi.OptInt32{}, []string{fixtures.ContactErasableEmail}},
		"in a window that reaches the open": {within(600), []string{fixtures.ContactErasableEmail}},
		"in a window that starts after it":  {within(400), []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			form := previewForm(t, filteredEventTest(t, openedEmail, tc.window, siteapi.OptEventFilterInput{}))

			preview, err := owen.SiteSegmentsPreview(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.emails, previewed(preview))
		})
	}
}

// newRuleForm is a form of a Rule that tags the Contacts its Condition of one leaf holds for.
func newRuleForm(t *testing.T, leaf string) *siteapi.SiteCreateRuleInput {
	t.Helper()
	return &siteapi.SiteCreateRuleInput{
		Name: siteapi.NewOptName("Clickers"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "signed_up"),
		Condition: siteapi.NewOptRuleConditionInput(testhelper.ConditionInput[siteapi.RuleConditionInput](t, testhelper.GroupOf(t, conditiontree.And, leaf))),
		Actions:   []siteapi.SiteRuleActionInput{tagAction(siteapi.RuleActionTypeApplyTag, "clicker")},
	}
}

// newAutomationForm is a form of an Automation started by the action of a message the Broadcast sent.
func newAutomationForm(t *testing.T, action string, broadcastID int64) *siteapi.CreateAutomationInput {
	t.Helper()
	filter := testhelper.ConditionInput[siteapi.EventFilterInput](t, testhelper.GroupOf(t, conditiontree.And, sentBy(t, siteapi.MessageSenderBroadcast, broadcastID)))
	return &siteapi.CreateAutomationInput{Name: "Clicked the newsletter", Trigger: testhelper.SiteTrigger(action, filter)}
}

// A Rule's Condition and an Automation's Event filter take a sent-by test as a Segment's does: one
// naming a Broadcast of the Workspace is saved.
func TestSiteRuleNamesTheBroadcastThatSentAMessage(t *testing.T) {
	env := testhelper.Setup(t)
	dwight := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(fixtures.DunderID)}
	form := newRuleForm(t, happened(t, clickedEmail, sentBy(t, siteapi.MessageSenderBroadcast, fixtures.BroadcastDunderNewsletterID), pricingLink))

	_, err := dwight.SiteRulesCreate(t.Context(), form, params)

	require.NoError(t, err)
}

func TestSiteAutomationNamesTheBroadcastThatSentAMessage(t *testing.T) {
	env := testhelper.Setup(t)
	dwight := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.DunderID)}
	form := newAutomationForm(t, "message.clicked", fixtures.BroadcastDunderNewsletterID)

	_, err := dwight.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
}

func TestSiteRuleRefusesABroadcastOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	dwight := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(fixtures.DunderID)}
	form := newRuleForm(t, happened(t, clickedEmail, sentBy(t, siteapi.MessageSenderBroadcast, fixtures.BroadcastArchivedID)))

	_, err := dwight.SiteRulesCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestSiteAutomationRefusesASenderItCannotName(t *testing.T) {
	env := testhelper.Setup(t)
	dwight := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.DunderID)}

	for name, tc := range map[string]struct {
		action      string
		broadcastID int64
	}{
		"a Broadcast of another Workspace": {"message.clicked", fixtures.BroadcastArchivedID},
		"an action no message sends":       {"order.completed", fixtures.BroadcastDunderNewsletterID},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := dwight.SiteAutomationsCreate(t.Context(), newAutomationForm(t, tc.action, tc.broadcastID), params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		})
	}
}

// A refusal of tracking reaches a click count that filters its Events as it reaches one that does
// not (ADR 0123). In SegRefused the clicker of the /pricing link and the clicker of another one refused
// tracking of their email: the Segment on the /pricing link leaves the first out, its negation does not
// put the second back, and the preview counts both among the Contacts left out for unknown engagement.
func TestSiteSegmentLeavesOutAFilteredClickOfAnUntrackedAddress(t *testing.T) {
	env := testhelper.Setup(t)
	ross := env.SiteActor(t, fixtures.SegRefusedOwnerEmail)
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.SegRefusedID)}
	clicked := happened(t, clickedEmail, sentBy(t, siteapi.MessageSenderBroadcast, fixtures.BroadcastRefusedNewsID), pricingLink)

	for name, tc := range map[string]struct {
		leaf    string
		matched string
	}{
		"the click":    {clicked, fixtures.ContactRefusedTrackedEmail},
		"its negation": {negated(t, clicked), fixtures.ContactRefusedIdleEmail},
	} {
		t.Run(name, func(t *testing.T) {
			preview, err := ross.SiteSegmentsPreview(t.Context(), previewForm(t, tc.leaf), params)

			require.NoError(t, err)
			assert.Equal(t, int32(1), preview.Count)
			assert.Equal(t, []string{tc.matched}, previewed(preview))
			assert.Equal(t, int32(2), preview.UnknownEngagement)
		})
	}
}

// A test of a list property counts the Events with an element that passes, not the elements: the
// pending buyer has two matching lines on one recent Event and the second Event too old, the
// statusless buyer splits the checks across two lines and has the matching lines on another action.
func TestSiteSegmentCountsMatchingEventsRatherThanMatchingElements(t *testing.T) {
	env := testhelper.Setup(t)
	dwight := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.DunderID)}
	form := previewForm(t, boughtUnitsTwice)

	preview, err := dwight.SiteSegmentsPreview(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(1), preview.Count)
	assert.Equal(t, []string{fixtures.DunderPaidBuyerEmail}, previewed(preview))
}

// boughtUnitsTwice is an event test of two purchases, each with a line of more than one unit of Y.
const boughtUnitsTwice = `{"kind":"event","selection":{"kind":"customer","action":"segment_purchase_completed"},"operator":"atLeast","times":2,"withinDays":7,
	"filter":{"kind":"group","combinator":"and","entries":[
		{"kind":"property","key":"products","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
			{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":"Y"}},
			{"kind":"property","key":"quantity","test":{"kind":"number","operator":"gt","value":1}}
		]}}}
	]}}`
