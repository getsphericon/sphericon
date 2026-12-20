package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The review a Rule's Publish is confirmed on refuses what the Publish would refuse, at the same
// field (ADR 0203): the console places it there, and the confirmation never opens for a draft that
// cannot be published.

// ruleReviewAndPublishRefusals are the fields the review and the Publish of the Rule id are each
// refused at, as an Owner of Acme asks them.
func ruleReviewAndPublishRefusals(t *testing.T, env *testhelper.TestEnv, id int64) (review, publish []string) {
	t.Helper()
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	ruleID := testhelper.EID[siteapi.EntityId](id)

	_, reviewed := c.SiteRulesReview(ctx, siteapi.SiteRulesReviewParams{WorkspaceId: workspaceID, RuleId: ruleID})
	// test writes: the Rule publish is the operation under test: both callers assert its refusal and the review's
	_, published := c.SiteRulesPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.RuleRevision(ctx, t, id))},
		siteapi.SiteRulesPublishParams{WorkspaceId: workspaceID, RuleId: ruleID})

	fields := func(err error) []string {
		problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		return lo.Keys(testhelper.FieldDetails(problem.Errors))
	}
	return fields(reviewed), fields(published)
}

// Fixture: RuleNoActions, a never-published draft with no Action.
func TestTheReviewAndPublishOfARuleWithNoActionsAreRefusedAtItsActions(t *testing.T) {
	env := testhelper.Setup(t)

	review, publish := ruleReviewAndPublishRefusals(t, env, fixtures.RuleNoActionsID)

	assert.Equal(t, []string{"/actions"}, review)
	assert.Equal(t, []string{"/actions"}, publish)
}

// Fixture: RuleEnrollArchivedDraft, a never-published draft whose one Action enrolls in an archived
// Automation (AutomationRetiredGreeting).
func TestTheReviewAndPublishOfARuleEnrollingInAGoneAutomationAreRefusedAtItsAutomation(t *testing.T) {
	env := testhelper.Setup(t)

	review, publish := ruleReviewAndPublishRefusals(t, env, fixtures.RuleEnrollArchivedDraftID)

	assert.Equal(t, []string{"/actions/0/automationId"}, review)
	assert.Equal(t, []string{"/actions/0/automationId"}, publish)
}
