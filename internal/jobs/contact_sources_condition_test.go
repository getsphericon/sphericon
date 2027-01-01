package jobs_test

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitsource"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// "Last source is paid search and has no Order": Alice, who has Orders, and Carol come by the same
// ad, and Carol is the one. She is in from the moment the job has found her Source, in the preview, in the
// saved Segment's members and among the recipients of a Broadcast.
func TestASegmentFindsThoseAnAdBroughtWhoHaveNoOrder(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	const paidSearchWithNoOrder = `{"kind":"group","combinator":"and","entries":[
		{"kind":"source","position":"last","test":{"kind":"text","operator":"eq","value":"paid_search"}},
		{"kind":"order","test":{"measure":"count","operator":"atMost","times":0}}
	]}`
	preview := func() *siteapi.SitePreviewSegmentResult {
		// test writes: the preview of the Condition is the operation under test, and it writes nothing
		res, err := c.SiteSegmentsPreview(t.Context(), &siteapi.SitePreviewSegmentInput{
			Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, paidSearchWithNoOrder)),
			Channel:   siteapi.NewOptBroadcastChannel(siteapi.BroadcastChannelEmail),
		}, siteapi.SiteSegmentsPreviewParams{WorkspaceID: workspace})
		require.NoError(t, err)
		return res
	}
	before := preview()
	require.Zero(t, before.Count)

	ad := entry{ago: aDay, campaign: map[string]any{"gclid": "abc"}}
	enters(t, env, ad)
	ad.contact = fixtures.ContactCarolID
	enters(t, env, ad)
	findSources(t, env)

	found := preview()
	assert.Equal(t, int32(1), found.Count)
	assert.Equal(t, []string{fixtures.ContactCarolEmail}, lo.Map(found.Contacts, func(r siteapi.SiteContactResource, _ int) string { return r.Email }))
	assert.Equal(t, int32(1), found.Recipients.Value)
	// test writes: saving a Segment of the Condition and reading its members is the operation under test
	saved, err := c.SiteSegmentsCreate(t.Context(), &siteapi.CreateSegmentInput{
		Name:      "Paid search, no order",
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, paidSearchWithNoOrder),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	members, err := c.SiteSegmentContactsList(t.Context(), siteapi.SiteSegmentContactsListParams{WorkspaceID: workspace, SegmentID: saved.ID})
	require.NoError(t, err)
	assert.Equal(t, []string{fixtures.ContactCarolEmail}, lo.Map(members.Items, func(r siteapi.SiteContactResource, _ int) string { return r.Email }))
}

const lastCampaignIsSpring = `{"kind":"sourceDetail","position":"last","detail":"campaignName","test":{"kind":"text","operator":"eq","value":"Spring"}}`

// leadOf records the lead Carol leaves now in an ad platform's form of the campaign Spring.
func leadOf(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	// test writes: the lead that asks for the evaluation and gives the Source it reads
	publishEvent(t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactCarolID, Action: visitsource.ActionLead, OccurredAt: time.Now(),
		Properties: map[string]any{"leadId": "l-9", "platform": "ig", "campaignId": "120", "campaignName": "Spring"},
	})
}

// The job of a Rule on a lead runs before the job of the Sources, and its Condition reads the Source the
// lead gives (ADR 0425).
func TestARuleOnALeadReadsTheSourceOfThatLead(t *testing.T) {
	winter := entry{ago: aDay, contact: fixtures.ContactCarolID, campaign: map[string]any{"utm_source": "facebook", "utm_medium": "cpc", "utm_campaign": "Winter"}}
	for name, earlier := range map[string][]entry{"a Contact with no Source": nil, "a Contact with an older Source": {winter}} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.SiteActor(t, fixtures.OwnerJohnEmail)
			workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
			// test writes: saving a Rule of a Condition on the Sources and running it is the operation under test
			created, err := c.SiteRulesCreate(t.Context(), &siteapi.SiteCreateRuleInput{
				Name:          siteapi.NewOptName("Spring leads"),
				TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, visitsource.ActionLead),
				Condition: siteapi.NewOptRuleConditionInput(testhelper.ConditionInput[siteapi.RuleConditionInput](t,
					testhelper.GroupOf(t, conditiontree.And, lastCampaignIsSpring))),
				Actions: []siteapi.SiteRuleActionInput{{Type: siteapi.RuleActionTypeApplyTag, Tag: siteapi.NewOptString("spring-lead")}},
			}, siteapi.SiteRulesCreateParams{WorkspaceID: workspace})
			require.NoError(t, err)
			// test writes: the Rule is live before the lead is recorded
			_, err = c.SiteRulesPublish(t.Context(), &siteapi.RevisionInput{Revision: created.Revision},
				siteapi.SiteRulesPublishParams{WorkspaceID: workspace, RuleID: created.ID})
			require.NoError(t, err)
			for _, visit := range earlier {
				enters(t, env, visit)
			}
			findSources(t, env)

			leadOf(t, env)
			env.PerformEnqueuedJobs(t, jobs.EvaluateRulesArgs{})

			firings, err := scoped.New(env.DB, fixtures.AcmeID).RuleFiring().Query().Where(rulefiring.ContactID(fixtures.ContactCarolID)).All(t.Context())
			require.NoError(t, err)
			fired := lo.Map(firings, func(f *ent.RuleFiring, _ int) string { return strconv.FormatInt(f.RuleID, 10) })
			assert.Contains(t, fired, string(created.ID))
		})
	}
}

// The job that wakes a Wait for event on a lead runs before the job of the Sources, and the Wait for
// event's Condition reads the Source the lead gives.
func TestAWaitForEventReadsTheSourceOfTheEventThatArrives(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	wait := testhelper.Document(t, map[string]any{
		"type": "wait_for_event", "name": "lead", "timeoutSeconds": 3600,
		"awaits": map[string]any{
			"kind":      "event",
			"matchers":  []any{map[string]any{"selection": map[string]any{"kind": "customer", "action": visitsource.ActionLead}}},
			"condition": json.RawMessage(testhelper.GroupOf(t, conditiontree.And, lastCampaignIsSpring)),
		},
		"arrived":  map[string]any{"steps": []any{map[string]any{"type": "apply_tag", "tag": "spring-lead"}}},
		"timedOut": map[string]any{"steps": []any{}},
	})
	// test writes: saving a Wait for event of a Condition on the Sources and running it is the operation under test
	created, err := c.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{
		Name: "Waits for a lead", Trigger: testhelper.SiteTrigger("cart_left"),
		Steps: testhelper.SitePathEdit(testhelper.SiteWaitForEvent(t, wait)),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	// test writes: the Automation is live before the Event that enrolls Carol
	_, err = c.SiteAutomationsPublish(t.Context(), &siteapi.RevisionInput{Revision: created.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: workspace, AutomationID: created.ID})
	require.NoError(t, err)
	// test writes: the Event that enrolls Carol
	publishEvent(t, env, &events.CollectedEvent{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactCarolID, Action: "cart_left", OccurredAt: time.Now()})
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})

	leadOf(t, env)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	env.RunQueuedSteps(t, env.Steps())

	carol, err := scoped.New(env.DB, fixtures.AcmeID).Contact().Query().Where(contact.ID(fixtures.ContactCarolID)).WithTags().Only(t.Context())
	require.NoError(t, err)
	assert.Contains(t, lo.Map(carol.Edges.Tags, func(tg *ent.Tag, _ int) string { return tg.Name }), "spring-lead")
}
