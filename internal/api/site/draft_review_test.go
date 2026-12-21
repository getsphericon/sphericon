package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The review of an Automation's and a Rule's draft (ADR 0132). Fixtures: Acme's Welcome series and
// "Tag a Contact who clicked", each with a live version and a draft, and only approved authors.

// shownOf is a draft review's authors as shown, without their moments and token ids.
func shownOf(authors []siteapi.Author) []shown {
	return lo.Map(authors, func(a siteapi.Author, _ int) shown {
		return shown{
			Kind: a.Kind, UserID: a.User.Value.ID, UserName: a.User.Value.Name, TokenName: a.Token.Value.Name,
			ClientName: a.Client.Value.Name, ClientHost: a.Client.Value.Host,
		}
	})
}

// userAuthor is a User in the app as a review shows them.
func userAuthor(id int64, name string) shown {
	return shown{Kind: siteapi.AuthorKindUser, UserID: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](id)), UserName: name}
}

// agentAuthor is Mary's Agent connection of the client "Example Agent" at agent.example, as a review shows it.
var agentAuthor = shown{
	Kind: siteapi.AuthorKindAgentConnection, UserID: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.MemberMaryID)), UserName: fixtures.MemberMaryName,
	TokenName: "Example Agent", ClientName: "Example Agent", ClientHost: siteapi.NewNilString("agent.example"),
}

func automationReview(t *testing.T, env *testhelper.TestEnv, id int64) *siteapi.SiteAutomationDraftReview {
	t.Helper()
	r, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAutomationsReview(t.Context(),
		siteapi.SiteAutomationsReviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
	return r
}

func ruleReview(t *testing.T, env *testhelper.TestEnv, id int64) *siteapi.SiteRuleDraftReview {
	t.Helper()
	r, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteRulesReview(t.Context(),
		siteapi.SiteRulesReviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), RuleId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
	return r
}

// editAutomationTrigger writes a Trigger to the Welcome series' draft in the app, as the User with
// email.
func editAutomationTrigger(t *testing.T, env *testhelper.TestEnv, email, action string) {
	t.Helper()
	ctx := t.Context()
	id := int64(fixtures.AutomationWelcomeSeriesID)
	// test writes: the Automation draft edit is the operation under test: every caller asserts the authors the review lists, publish approves or revert clears
	_, err := env.SiteActor(t, email).SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Trigger: siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger(action)),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
}

// editRuleTriggers writes the Trigger events of the clicked Rule's draft in the app, the rest as
// read, as the User with email.
func editRuleTriggers(t *testing.T, env *testhelper.TestEnv, email string, triggers ...string) {
	t.Helper()
	ctx := t.Context()
	id := int64(fixtures.RuleTagClickedID)
	c := env.SiteActor(t, email)
	edit := ruleEdit(t, c, testhelper.EID[siteapi.EntityId](id))
	edit.TriggerEvents = testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, triggers...)
	// test writes: the Rule draft edit is the operation under test: every caller asserts the authors the review lists, publish approves or revert clears
	_, err := c.SiteRulesUpdate(ctx, &edit, siteapi.SiteRulesUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), RuleId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
}

// An Agent connection edits an Automation's draft over /api and a User edits a Step in the app: the
// draft's review lists both, earliest first.
func TestTheAutomationDraftReviewListsTheAgentConnectionAndTheUserWhoEditedAStep(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.AutomationWelcomeSeriesID)
	agent := env.MetadataClientBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	// test writes: the agent's Automation update is the edit whose author the review lists
	_, err := env.ExternalWithToken(t, agent).AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{
		Trigger: externalapi.NewOptAutomationTriggerInput(testhelper.ExternalTrigger("signup_by_agent")),
	}, externalapi.AutomationsUpdateParams{AutomationId: testhelper.EID[externalapi.EntityId](id), IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, id))})
	require.NoError(t, err)

	_, err = env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Steps: testhelper.SitePathEdit(siteapi.ApplyTagStepInput{Tag: "welcomed"}),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)

	got := automationReview(t, env, id)
	revision := env.AutomationRevision(ctx, t, id)
	assert.Equal(t, []shown{agentAuthor, userAuthor(fixtures.OwnerJohnID, fixtures.OwnerJohnName)}, shownOf(got.Authors))
	assert.Equal(t, siteapi.Revision(revision), got.Revision)
}

// Publish approves the draft's authors, and neither Publish nor Deactivate is an author's write:
// the next draft's review lists only that draft's author.
func TestPublishApprovesTheAutomationDraftsAuthors(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.AutomationWelcomeSeriesID)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: testhelper.EID[siteapi.EntityId](id)}
	editAutomationTrigger(t, env, fixtures.MemberMaryEmail, "signup_by_mary")
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := john.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, id))}, params)
	require.NoError(t, err)
	afterPublish := automationReview(t, env, id)
	_, err = john.SiteAutomationsDeactivate(ctx, siteapi.SiteAutomationsDeactivateParams(params))
	require.NoError(t, err)
	editAutomationTrigger(t, env, fixtures.AdminAliceEmail, "signup_by_alice")

	got := automationReview(t, env, id)
	assert.Empty(t, afterPublish.Authors)
	assert.Equal(t, []shown{userAuthor(fixtures.AdminAliceID, fixtures.AdminAliceName)}, shownOf(got.Authors))
}

// A rename is no author's write: the name is the Automation's own, not its draft's, and Publish does
// not approve it.
func TestARenameIsNoAuthorOfTheAutomationDraft(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.AutomationWelcomeSeriesID)
	_, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Name: siteapi.NewOptName("Welcome, renamed"),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)

	got := automationReview(t, env, id)
	assert.Empty(t, got.Authors)
}

// Revert drops the draft and its authors: the live version shows no one.
func TestRevertClearsTheAutomationDraftsAuthors(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.AutomationWelcomeSeriesID)
	editAutomationTrigger(t, env, fixtures.MemberMaryEmail, "signup_by_mary")

	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAutomationsRevert(ctx, siteapi.SiteAutomationsRevertParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)

	got := automationReview(t, env, id)
	assert.Empty(t, got.Authors)
}

// An Agent connection edits a Rule's Actions over /api and a User then changes only its Trigger events in
// the app, which are rows of their own: the draft's review lists both.
func TestTheRuleDraftReviewListsTheAgentConnectionAndTheUserWhoChangedTheTriggers(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.RuleTagClickedID)
	agent := env.MetadataClientBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	// test writes: the agent's Rule update is the edit whose author the review lists
	_, err := env.ExternalWithToken(t, agent).RulesUpdate(ctx, &externalapi.UpdateRuleInput{
		Actions: []externalapi.RuleActionInput{{OneOf: externalapi.NewApplyTagActionInputRuleActionInputSum(externalapi.ApplyTagActionInput{Type: externalapi.ApplyTagActionInputTypeApplyTag, Tag: "tagged-by-agent"})}},
	}, externalapi.RulesUpdateParams{RuleId: testhelper.EID[externalapi.EntityId](id), IfMatch: testhelper.ETag(env.RuleRevision(ctx, t, id))})
	require.NoError(t, err)

	editRuleTriggers(t, env, fixtures.OwnerJohnEmail, "rule_click", "rule_tap")

	got := ruleReview(t, env, id)
	revision := env.RuleRevision(ctx, t, id)
	assert.Equal(t, []shown{agentAuthor, userAuthor(fixtures.OwnerJohnID, fixtures.OwnerJohnName)}, shownOf(got.Authors))
	assert.Equal(t, siteapi.Revision(revision), got.Revision)
}

// Publish approves a Rule's draft authors, and Revert drops the next draft's: the review after each
// is empty, and the draft between them lists only its own author.
func TestPublishApprovesAndRevertClearsTheRuleDraftsAuthors(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.RuleTagClickedID)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	editRuleTriggers(t, env, fixtures.MemberMaryEmail, "rule_click", "rule_by_mary")

	_, err := john.SiteRulesPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.RuleRevision(ctx, t, id))},
		siteapi.SiteRulesPublishParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), RuleId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
	afterPublish := ruleReview(t, env, id)
	editRuleTriggers(t, env, fixtures.AdminAliceEmail, "rule_click", "rule_by_alice")
	nextDraft := ruleReview(t, env, id)
	_, err = john.SiteRulesRevert(ctx, siteapi.SiteRulesRevertParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), RuleId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)

	afterRevert := ruleReview(t, env, id)
	assert.Empty(t, afterPublish.Authors)
	assert.Equal(t, []shown{userAuthor(fixtures.AdminAliceID, fixtures.AdminAliceName)}, shownOf(nextDraft.Authors))
	assert.Empty(t, afterRevert.Authors)
}
