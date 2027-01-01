package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// previewed is the emails of the Contacts a preview shows.
func previewed(res *siteapi.SitePreviewSegmentResult) []string {
	return lo.Map(res.Contacts, func(item siteapi.SiteContactResource, _ int) string { return item.Email })
}

// The preview shows who matches before the Condition is saved: the first five, ascending by id. The
// count is of every match, not of the ones shown: Dunder has nine Contacts.
func TestSiteSegmentsPreviewAnswersTheFirstMatchingContacts(t *testing.T) {
	env := testhelper.Setup(t)
	dwight := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.DunderID)}

	preview, err := dwight.SiteSegmentsPreview(t.Context(), &siteapi.SitePreviewSegmentInput{}, params)

	require.NoError(t, err)
	assert.Equal(t, []string{
		fixtures.DunderPreviewTargetEmail, fixtures.DunderEventPreviewEmail, fixtures.DunderPricingClickerEmail, fixtures.DunderBlogClickerEmail, fixtures.DunderPromoClickerEmail,
	}, previewed(preview))
	assert.Equal(t, int32(9), preview.Count)
}

// The tests of a Custom field and of an Event, in Dunder: DunderPreviewTarget is on the plan
// preview-pro, holds 12 seats and renewed two days ago; DunderEventPreview signed up a day ago. A
// Custom field test reads its operand as the field's type, by the rule a send uses (ADR 0247).
func TestSiteSegmentsPreviewCountsMatchingContacts(t *testing.T) {
	env := testhelper.Setup(t)
	dwight := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.DunderID)}
	beforeAMonthAgo := testhelper.JSONOf(t, &siteapi.CustomFieldLeafInput{
		Kind: siteapi.CustomFieldLeafInputKindCustomField, Key: "renews_at",
		Test: siteapi.CustomFieldTestInput{OneOf: siteapi.NewMomentTestInputCustomFieldTestInputSum(siteapi.MomentTestInput{
			Kind: siteapi.MomentTestInputKindMoment, Operator: siteapi.MomentOperatorBefore, Day: time.Now().AddDate(0, 0, -30).UTC(),
		})},
	})

	for name, tc := range map[string]struct {
		leaf  string
		count int32
	}{
		"a text":                       {`{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"preview-pro"}}`, 1},
		"a number equal to the text":   {`{"kind":"customField","key":"seats","test":{"kind":"text","operator":"eq","value":"12"}}`, 1},
		"the number written otherwise": {`{"kind":"customField","key":"seats","test":{"kind":"text","operator":"eq","value":"12.0"}}`, 1},
		"another number":               {`{"kind":"customField","key":"seats","test":{"kind":"text","operator":"eq","value":"13"}}`, 0},
		"the nine Contacts but the one with the number": {negated(t, `{"kind":"customField","key":"seats","test":{"kind":"text","operator":"eq","value":"12"}}`), 8},
		"at least a number":                             {`{"kind":"customField","key":"seats","test":{"kind":"number","operator":"gte","value":10}}`, 1},
		"more than the number":                          {`{"kind":"customField","key":"seats","test":{"kind":"number","operator":"gt","value":12}}`, 0},
		"in the last days":                              {`{"kind":"customField","key":"renews_at","test":{"kind":"withinLast","days":7}}`, 1},
		"before a day":                                  {beforeAMonthAgo, 0},
		"an Event once":                                 {`{"kind":"event","selection":{"kind":"customer","action":"signed_up"},"operator":"atLeast","times":1,"withinDays":30}`, 1},
		"one Event is not two":                          {`{"kind":"event","selection":{"kind":"customer","action":"signed_up"},"operator":"atLeast","times":2,"withinDays":30}`, 0},
	} {
		t.Run(name, func(t *testing.T) {
			preview, err := dwight.SiteSegmentsPreview(t.Context(), previewForm(t, tc.leaf), params)

			require.NoError(t, err)
			assert.Equal(t, tc.count, preview.Count)
		})
	}
}

// A test that does not fit what it reads is refused, however deep it sits, by the path of the test.
func TestSiteSegmentsPreviewRefusesATestThatDoesNotFit(t *testing.T) {
	env := testhelper.Setup(t)
	dwight := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.DunderID)}

	for name, tc := range map[string]struct{ leaf, path string }{
		"a system action named as the customer's": {
			`{"kind":"group","combinator":"or","not":true,"entries":[{"kind":"event","selection":{"kind":"customer","action":" Contact.Consent_Superseded "},"operator":"atMost","times":0}]}`,
			"condition.entries[0].entries[0].selection",
		},
		"a number test of a text property": {
			`{"kind":"event","selection":{"kind":"system","action":"contact.tagged","channels":[]},"operator":"atLeast","times":1,"filter":{"kind":"group","combinator":"and","entries":[
{"kind":"group","combinator":"or","not":true,"entries":[{"kind":"property","key":"tag","test":{"kind":"number","operator":"gt","value":2}}]}]}}`,
			"condition.entries[0].filter.entries[0].entries[0].test",
		},
		"a Channel the action has no Events of": {
			`{"kind":"event","selection":{"kind":"system","action":"email.opened","channels":["email","sms"]},"operator":"atMost","times":0}`,
			"condition.entries[0].selection",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := dwight.SiteSegmentsPreview(t.Context(), previewForm(t, tc.leaf), params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, map[string]string(refused.Fields), tc.path)
		})
	}
}

// An operand the Custom field's type does not read is refused: seats is a number (ADR 0247).
func TestSiteSegmentsPreviewRefusesAnOperandTheFieldDoesNotRead(t *testing.T) {
	env := testhelper.Setup(t)
	dwight := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.DunderID)}
	form := previewForm(t, `{"kind":"customField","key":"seats","test":{"kind":"text","operator":"eq","value":"twelve"}}`)

	_, err := dwight.SiteSegmentsPreview(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// A Custom field lists, per typed test, the operators a Condition's test of it takes: a number field
// is compared by a number test, its text by eq and neq, never by contains.
func TestSiteCustomFieldsListTheTestsAConditionTakes(t *testing.T) {
	env := testhelper.Setup(t)
	dwight := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	params := siteapi.SiteCustomFieldsListParams{WorkspaceID: eid(fixtures.DunderID)}

	fields, err := dwight.SiteCustomFieldsList(t.Context(), params)

	require.NoError(t, err)
	seats, found := lo.Find(fields.Items, func(f siteapi.SiteCustomFieldResource) bool { return f.Key == "seats" })
	require.True(t, found)
	assert.Equal(t, siteapi.CustomFieldConditionTests{
		Text:     []siteapi.TextOperator{siteapi.TextOperatorEq, siteapi.TextOperatorNeq},
		Number:   []siteapi.NumberOperator{siteapi.NumberOperatorGt, siteapi.NumberOperatorGte, siteapi.NumberOperatorLt, siteapi.NumberOperatorLte},
		Moment:   []siteapi.MomentOperator{},
		Presence: []siteapi.PresenceOperator{siteapi.PresenceOperatorSet},
	}, seats.ConditionTests)
}

// A Segment keeps each typed test as it was sent.
func TestSiteSegmentsStoreTheTestsAsSent(t *testing.T) {
	env := testhelper.Setup(t)
	dwight := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	params := siteapi.SiteSegmentsCreateParams{WorkspaceID: eid(fixtures.DunderID)}

	for name, leaf := range map[string]string{
		"a system Event's count and Channel": `{"kind":"event","selection":{"kind":"system","action":"email.opened","channels":["email"]},"operator":"atLeast","times":2,"withinDays":7}`,
		"a list property's filter":           boughtUnitsTwice,
		"a number":                           `{"kind":"customField","key":"seats","test":{"kind":"number","operator":"lte","value":2.5}}`,
		"a day":                              `{"kind":"customField","key":"renews_at","test":{"kind":"moment","operator":"after","day":"2026-01-02"}}`,
		"the last days":                      `{"kind":"customField","key":"renews_at","test":{"kind":"withinLast","days":30}}`,
	} {
		t.Run(name, func(t *testing.T) {
			form := fakeNewSegmentForm(t, gofakeit.New(1))
			form.Condition = oneLeaf(t, leaf)

			created, err := dwight.SiteSegmentsCreate(t.Context(), form, params)

			require.NoError(t, err)
			stored := testhelper.JSONOf(t, &created.Condition)
			sent := testhelper.GroupOf(t, conditiontree.And, leaf)
			assert.JSONEq(t, sent, stored)
		})
	}
}

// A Condition that tests a Custom field the Workspace does not have is refused by a create and by an
// update alike.
const unknownField = `{"kind":"customField","key":"nope","test":{"kind":"text","operator":"eq","value":"x"}}`

func TestSiteSegmentsCreateRefusesAnUnknownCustomField(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSegmentForm(t, gofakeit.New(1))
	form.Condition = oneLeaf(t, unknownField)

	_, err := john.SiteSegmentsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestSiteSegmentsUpdateRefusesAnUnknownCustomField(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentActiveID)}
	form := fakeSegmentForm(t, gofakeit.New(1))
	form.Condition = siteapi.NewOptSegmentConditionInput(oneLeaf(t, unknownField))

	_, err := john.SiteSegmentsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	kept := env.Unscoped.Segment.GetX(t.Context(), fixtures.SegmentActiveID)
	condition := testhelper.Document(t, kept.Condition)
	assert.Equal(t, fixtures.SegmentActiveName, kept.Name)
	assert.JSONEq(t, `{"kind":"group","combinator":"and","entries":[{"kind":"attribute","attribute":"email","test":{"kind":"presence","operator":"set"}}]}`, condition)
}

// With a channel the preview also says how many of the matching contacts a Broadcast there would
// take: on Telegram those with an eligible Binding on the routed Integration, not every contact.
// SegTopicChat's bot has two Contacts bound, one of them in two chats. A Topic narrows the recipients as the
// Broadcast's own audience does (ADR 0276): the Contact bound in the chat that left it is not one.
func TestSiteSegmentsPreviewCountsTheRecipientsOfATelegramBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	tess := env.SiteActor(t, fixtures.SegTopicChatOwnerEmail)
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.SegTopicChatID)}

	for name, tc := range map[string]struct {
		topic      siteapi.OptNilEntityID
		recipients int32
	}{
		"without a Topic": {recipients: 2},
		"under the Topic": {topic: siteapi.NewOptNilEntityID(eid(fixtures.TopicSegTopicChatID)), recipients: 1},
	} {
		t.Run(name, func(t *testing.T) {
			form := &siteapi.SitePreviewSegmentInput{
				Channel:       siteapi.NewOptBroadcastChannel(siteapi.BroadcastChannelTelegram),
				IntegrationID: siteapi.NewOptNilEntityID(eid(fixtures.IntegrationSegTopicChatID)),
				TopicID:       tc.topic,
			}

			preview, err := tess.SiteSegmentsPreview(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.NewOptInt32(tc.recipients), preview.Recipients)
			assert.Equal(t, int32(3), preview.Count, "every Contact matches, the two bound ones among them")
		})
	}
}

func TestSiteSegmentsPreviewLeavesRecipientsOutWithoutAChannel(t *testing.T) {
	env := testhelper.Setup(t)
	dwight := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.DunderID)}

	preview, err := dwight.SiteSegmentsPreview(t.Context(), &siteapi.SitePreviewSegmentInput{}, params)

	require.NoError(t, err)
	assert.False(t, preview.Recipients.Set)
}

const openedNothing = `{"kind":"event","selection":{"kind":"system","action":"email.opened","channels":["email"]},"operator":"atMost","times":0,"withinDays":90}`

// Everyone is tracked by default, so no count is unknown.
func TestSiteSegmentsPreviewLeavesNoTrackedContactOut(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.AcmeID)}

	preview, err := john.SiteSegmentsPreview(t.Context(), previewForm(t, openedNothing), params)

	require.NoError(t, err)
	assert.Equal(t, int32(0), preview.UnknownEngagement)
}

// Under the dont_track default of SegDontTrack nobody granted tracking, so a count of opens is unknown
// for the two Contacts with an address: the preview leaves them out and says how many, and the one
// without an address keeps its answer (ADR 0123). The negation leaves them out too, so matched, not
// matched and left out are the three Contacts.
func TestSiteSegmentsPreviewReportsTheContactsLeftOutForUnknownEngagement(t *testing.T) {
	env := testhelper.Setup(t)
	dina := env.SiteActor(t, fixtures.SegDontTrackOwnerEmail)
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.SegDontTrackID)}

	for name, tc := range map[string]struct {
		leaf           string
		count, unknown int32
	}{
		"opened nothing":          {openedNothing, 1, 2},
		"its negation":            {negated(t, openedNothing), 0, 2},
		"a test of no engagement": {`{"kind":"attribute","attribute":"email","test":{"kind":"presence","operator":"set"}}`, 2, 0},
	} {
		t.Run(name, func(t *testing.T) {
			preview, err := dina.SiteSegmentsPreview(t.Context(), previewForm(t, tc.leaf), params)

			require.NoError(t, err)
			assert.Equal(t, tc.count, preview.Count)
			assert.Equal(t, tc.unknown, preview.UnknownEngagement)
		})
	}
}
