package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteRuleReadsItsLiveVersionAndItsDraft(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	got, err := c.SiteRulesGet(t.Context(), siteapi.SiteRulesGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), RuleID: testhelper.EID[siteapi.EntityID](fixtures.RuleTagClickedID),
	})

	require.NoError(t, err)
	res := got
	assert.Equal(t, siteapi.SitePublicationDecisionPublish, res.PublicationDecision)
	live, isLive := res.Live.Get()
	draft, drafted := res.Draft.Get()
	require.True(t, isLive)
	require.True(t, drafted)
	assert.EqualValues(t, 1, live.Number)
	assert.Equal(t, "rule-clicked", live.Actions[0].Tag)
	assert.EqualValues(t, 2, draft.Number)
	assert.Equal(t, "rule-clicked-v2", draft.Actions[0].Tag)
	draftActions := testhelper.RuleTriggerActions(t, draft.TriggerEvents)
	assert.Equal(t, []string{"rule_click"}, draftActions)
}

// The editor sends every field on save, the empty group for no Condition: saving a live Rule
// unchanged makes no draft.
func TestSiteSavingALiveRuleUnchangedMakesNoDraft(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	updated, err := c.SiteRulesUpdate(t.Context(), &siteapi.SiteUpdateRuleInput{
		Name:          "Either of two events",
		TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "rule_multi_a", "rule_multi_b"),
		Condition:     testhelper.ConditionInput[siteapi.RuleConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`),
		Actions: []siteapi.SiteRuleActionEdit{
			actionEdit(tagAction(siteapi.RuleActionTypeApplyTag, "rule-multi")),
			actionEdit(tagAction(siteapi.RuleActionTypeRemoveTag, "vip")),
		},
	}, siteapi.SiteRulesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), RuleID: testhelper.EID[siteapi.EntityID](fixtures.RuleMultiTriggerID)})

	require.NoError(t, err)
	res := updated
	assert.True(t, res.Draft.Null)
}

func TestSiteRevertRefusesARuleNeverPublished(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteRulesRevert(t.Context(), siteapi.SiteRulesRevertParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), RuleID: testhelper.EID[siteapi.EntityID](fixtures.RuleInactiveID),
	})

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, "no unpublished changes to revert", testhelper.SiteMessage(refused))
}

func TestSiteRulePublicationDecisionAndReviewedRevision(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	draftID := testhelper.EID[siteapi.EntityID](fixtures.RuleInactiveID)
	draft, err := c.SiteRulesGet(ctx, siteapi.SiteRulesGetParams{WorkspaceID: workspace, RuleID: draftID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SitePublicationDecisionPublish, draft.PublicationDecision)

	id := testhelper.EID[siteapi.EntityID](fixtures.RuleMultiTriggerID)
	active, err := c.SiteRulesGet(ctx, siteapi.SiteRulesGetParams{WorkspaceID: workspace, RuleID: id})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SitePublicationDecisionNothingToPublish, active.PublicationDecision)

	paused, err := c.SiteRulesDeactivate(ctx, siteapi.SiteRulesDeactivateParams{WorkspaceID: workspace, RuleID: id})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SitePublicationDecisionResume, paused.PublicationDecision)
	resumeReview := ruleReview(t, env, fixtures.RuleMultiTriggerID)
	assert.Equal(t, siteapi.SitePublicationDecisionResume, resumeReview.PublicationDecision)

	edit := ruleEdit(t, c, id)
	edit.TriggerEvents = testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "rule_review_changed")
	// test writes: the saved draft changes the action and makes the Resume review stale
	changed, err := c.SiteRulesUpdate(ctx, &edit, siteapi.SiteRulesUpdateParams{WorkspaceID: workspace, RuleID: id})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SitePublicationDecisionPublish, changed.PublicationDecision)
	_, err = c.SiteRulesPublish(ctx, &siteapi.RevisionInput{Revision: resumeReview.Revision}, siteapi.SiteRulesPublishParams{WorkspaceID: workspace, RuleID: id})
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	after, err := c.SiteRulesGet(ctx, siteapi.SiteRulesGetParams{WorkspaceID: workspace, RuleID: id})
	require.NoError(t, err)
	assert.Equal(t, paused.ActivityState, after.ActivityState)
	assert.Equal(t, paused.Live, after.Live)
	assert.Equal(t, changed.Draft, after.Draft)
}
