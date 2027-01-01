package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

func TestSiteRuleReadsItsLiveVersionAndItsDraft(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesGetParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookEditedID)}

	rule, err := rose.SiteRulesGet(t.Context(), params)

	require.NoError(t, err)
	require.False(t, rule.Live.Null)
	require.False(t, rule.Draft.Null)
	assert.Equal(t, int32(1), rule.Live.Value.Number)
	assert.Equal(t, "buyer", rule.Live.Value.Actions[0].Tag)
	assert.Equal(t, int32(2), rule.Draft.Value.Number)
	assert.Equal(t, "buyer-v2", rule.Draft.Value.Actions[0].Tag)
	drafted := testhelper.RuleTriggerActions(t, rule.Draft.Value.TriggerEvents)
	assert.Equal(t, []string{"book_bought"}, drafted)
}

// A Rule says what its Publish would do, from whether it acts and whether it has a draft.
func TestSiteRuleReadsWhatItsPublishWouldDo(t *testing.T) {
	for name, tc := range map[string]struct {
		rule     int64
		decision siteapi.SitePublicationDecision
	}{
		"never published":       {fixtures.RuleBookDraftID, siteapi.SitePublicationDecisionPublish},
		"acting as published":   {fixtures.RuleBookActiveID, siteapi.SitePublicationDecisionNothingToPublish},
		"acting, with a draft":  {fixtures.RuleBookEditedID, siteapi.SitePublicationDecisionPublish},
		"stopped":               {fixtures.RuleBookPausedID, siteapi.SitePublicationDecisionResume},
		"stopped, with a draft": {fixtures.RuleBookPausedEditedID, siteapi.SitePublicationDecisionPublish},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
			params := siteapi.SiteRulesGetParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(tc.rule)}

			rule, err := rose.SiteRulesGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.decision, rule.PublicationDecision)
		})
	}
}

// The review the Publish is confirmed on says the same and names the revision it was made on.
func TestSiteRulesReviewOfAStoppedRuleOffersToResumeIt(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesReviewParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookPausedID)}

	review, err := rose.SiteRulesReview(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SitePublicationDecisionResume, review.PublicationDecision)
	assert.Equal(t, siteapi.Revision(1), review.Revision)
}

func TestSiteRulesPublishResumesAStoppedRule(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesPublishParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookPausedID)}

	resumed, err := rose.SiteRulesPublish(t.Context(), &siteapi.RevisionInput{Revision: 1}, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.RuleActivityStateActive, resumed.ActivityState)
	assert.Equal(t, int32(1), resumed.Live.Value.Number)
	assert.True(t, resumed.Draft.Null)
	stored := storedRuleOf(t, env, fixtures.RuleBookPausedID)
	assert.Equal(t, storedRule{fixtures.RuleBookPausedName, definitionstate.ActivityStateActive, []definitionstate.PublicationState{definitionstate.PublicationStateLive}}, stored)
}

// A Publish names the revision its review was made on: a draft saved since is not published unseen.
func TestSiteRulesPublishRefusesARevisionTheRuleHasMovedPast(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesPublishParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookPausedEditedID)}

	_, err := rose.SiteRulesPublish(t.Context(), &siteapi.RevisionInput{Revision: 1}, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	stored := storedRuleOf(t, env, fixtures.RuleBookPausedEditedID)
	assert.Equal(t, storedRule{fixtures.RuleBookPausedEditedName, definitionstate.ActivityStateInactive, []definitionstate.PublicationState{definitionstate.PublicationStateLive, definitionstate.PublicationStateDraft}}, stored)
}

// The editor sends every field on save: saving a live Rule unchanged makes no draft.
func TestSiteSavingALiveRuleUnchangedMakesNoDraft(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesUpdateParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookPausedID)}
	form := fakeRuleForm(gofakeit.New(1))
	form.Name = fixtures.RuleBookPausedName
	form.TriggerEvents = []siteapi.RuleTriggerEventInput{ruleTrigger("book_read")}
	form.Actions = []siteapi.SiteRuleActionEdit{actionEdit(tagAction(siteapi.RuleActionTypeRemoveTag, "cold"))}

	saved, err := rose.SiteRulesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, saved.Draft.Null)
	assert.Equal(t, int32(1), saved.Live.Value.Number)
	stored := storedRuleOf(t, env, fixtures.RuleBookPausedID)
	assert.Equal(t, storedRule{fixtures.RuleBookPausedName, definitionstate.ActivityStateInactive, []definitionstate.PublicationState{definitionstate.PublicationStateLive}}, stored)
}

func TestSiteRulesRevertDropsTheDraft(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesRevertParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookEditedID)}

	reverted, err := rose.SiteRulesRevert(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, reverted.Draft.Null)
	assert.Equal(t, "buyer", reverted.Live.Value.Actions[0].Tag)
	assert.Equal(t, siteapi.RuleActivityStateActive, reverted.ActivityState)
	stored := storedRuleOf(t, env, fixtures.RuleBookEditedID)
	assert.Equal(t, storedRule{fixtures.RuleBookEditedName, definitionstate.ActivityStateActive, []definitionstate.PublicationState{definitionstate.PublicationStateLive}}, stored)
}

func TestSiteRulesRevertRefusesARuleNeverPublished(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesRevertParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookDraftID)}

	_, err := rose.SiteRulesRevert(t.Context(), params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, "no unpublished changes to revert", testhelper.SiteMessage(refused))
	stored := storedRuleOf(t, env, fixtures.RuleBookDraftID)
	assert.Equal(t, storedRule{fixtures.RuleBookDraftName, definitionstate.ActivityStateInactive, []definitionstate.PublicationState{definitionstate.PublicationStateDraft}}, stored)
}
