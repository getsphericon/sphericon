package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationauthor"
	"github.com/getsphericon/sphericon/ent/ruleauthor"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/authorkind"
)

// The review of an Automation's and a Rule's draft (ADR 0132) lists who wrote it since it was last
// approved. Fixtures: Sable's AutomationSableAuthored and RuleSableAuthored, each with a live version whose
// author was approved and a draft an Agent connection and then its Owner wrote; Acme's Welcome series and
// "Tag a Contact who clicked", each with a draft whose authors are all approved.

// shownOf is a draft review's authors as shown, without their moments and token ids.
func shownOf(authors []siteapi.Author) []shown {
	return lo.Map(authors, func(a siteapi.Author, _ int) shown {
		return shown{
			Kind: a.Kind, UserID: a.User.Value.ID, UserName: a.User.Value.Name, TokenName: a.Token.Value.Name,
			ClientName: a.Client.Value.Name, ClientHost: a.Client.Value.Host,
		}
	})
}

// sableAuthors are the two authors of Sable's drafts as a review shows them, the earliest first.
func sableAuthors() []shown {
	sofia := siteapi.NewOptEntityID(eid(fixtures.SableOwnerSofiaID))
	return []shown{
		{
			Kind: siteapi.AuthorKindAgentConnection, UserID: sofia, UserName: fixtures.SableOwnerSofiaName,
			TokenName: "Example Agent", ClientName: "Example Agent", ClientHost: siteapi.NewNilString("agent.example"),
		},
		{Kind: siteapi.AuthorKindUser, UserID: sofia, UserName: fixtures.SableOwnerSofiaName},
	}
}

// writtenBy is an author of a draft as stored: the User, and the host of the client of an Agent connection.
type writtenBy struct {
	Kind       authorkind.Kind
	UserID     int64
	ClientHost string
}

var (
	byMary       = writtenBy{Kind: authorkind.User, UserID: fixtures.MemberMaryID}
	byMarysAgent = writtenBy{Kind: authorkind.AgentConnection, UserID: fixtures.MemberMaryID, ClientHost: "agent.example"}
)

// automationAuthors are the authors of the Automation's draft that no Publish approved.
func automationAuthors(t *testing.T, env *testhelper.TestEnv, id int64) []writtenBy {
	t.Helper()
	authors, err := env.Unscoped.AutomationAuthor.Query().
		Where(automationauthor.AutomationID(id), automationauthor.ApprovedAtIsNil()).Order(ent.Asc(automationauthor.FieldCreatedAt)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(authors, func(a *ent.AutomationAuthor, _ int) writtenBy {
		return writtenBy{Kind: a.Kind, UserID: lo.FromPtr(a.UserID), ClientHost: lo.FromPtr(a.ClientHost)}
	})
}

// ruleAuthors are the authors of the Rule's draft that no Publish approved.
func ruleAuthors(t *testing.T, env *testhelper.TestEnv, id int64) []writtenBy {
	t.Helper()
	authors, err := env.Unscoped.RuleAuthor.Query().
		Where(ruleauthor.RuleID(id), ruleauthor.ApprovedAtIsNil()).Order(ent.Asc(ruleauthor.FieldCreatedAt)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(authors, func(a *ent.RuleAuthor, _ int) writtenBy {
		return writtenBy{Kind: a.Kind, UserID: lo.FromPtr(a.UserID), ClientHost: lo.FromPtr(a.ClientHost)}
	})
}

// sableAutomationReview is the review of the draft of Sable's Automation.
func sableAutomationReview(t *testing.T, id int64) *siteapi.SiteAutomationDraftReview {
	t.Helper()
	env := testhelper.Setup(t)
	sofia := env.SiteActor(t, fixtures.SableOwnerSofiaEmail)
	params := siteapi.SiteAutomationsReviewParams{WorkspaceID: eid(fixtures.SableID), AutomationID: eid(id)}

	review, err := sofia.SiteAutomationsReview(t.Context(), params)

	require.NoError(t, err)
	return review
}

func TestTheAutomationDraftReviewListsItsAuthorsEarliestFirst(t *testing.T) {
	review := sableAutomationReview(t, fixtures.AutomationSableAuthoredID)

	authors := shownOf(review.Authors)
	assert.Equal(t, sableAuthors(), authors)
	assert.Equal(t, siteapi.Revision(3), review.Revision)
}

func TestTheRuleDraftReviewListsItsAuthorsEarliestFirst(t *testing.T) {
	env := testhelper.Setup(t)
	sofia := env.SiteActor(t, fixtures.SableOwnerSofiaEmail)
	params := siteapi.SiteRulesReviewParams{WorkspaceID: eid(fixtures.SableID), RuleID: eid(fixtures.RuleSableAuthoredID)}

	review, err := sofia.SiteRulesReview(t.Context(), params)

	require.NoError(t, err)
	authors := shownOf(review.Authors)
	assert.Equal(t, sableAuthors(), authors)
	assert.Equal(t, siteapi.Revision(3), review.Revision)
}

// An Agent connection's edit over /api makes it an author.
func TestAnAgentConnectionThatEditsAnAutomationIsAnAuthorOfItsDraft(t *testing.T) {
	env := testhelper.Setup(t)
	agent := env.ExternalOverMCP(t, env.MetadataClientBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	params := externalapi.AutomationsUpdateParams{AutomationID: testhelper.EID[externalapi.EntityID](fixtures.AutomationWelcomeSeriesID), IfMatch: testhelper.ETag(1)}
	form := &externalapi.UpdateAutomationInput{Trigger: externalapi.NewOptAutomationTriggerInput(testhelper.ExternalTrigger("signup_by_agent"))}

	// test writes: the agent's edit is the operation under test: it makes the Agent connection an author
	_, err := agent.AutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	authors := automationAuthors(t, env, fixtures.AutomationWelcomeSeriesID)
	assert.Equal(t, []writtenBy{byMarysAgent}, authors)
}

func TestAnAgentConnectionThatEditsARuleIsAnAuthorOfItsDraft(t *testing.T) {
	env := testhelper.Setup(t)
	agent := env.ExternalOverMCP(t, env.MetadataClientBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	params := externalapi.RulesUpdateParams{RuleID: testhelper.EID[externalapi.EntityID](fixtures.RuleTagClickedID), IfMatch: testhelper.ETag(1)}
	form := &externalapi.UpdateRuleInput{Actions: []externalapi.RuleActionInput{{
		OneOf: externalapi.NewApplyTagActionInputRuleActionInputSum(externalapi.ApplyTagActionInput{Type: externalapi.ApplyTagActionInputTypeApplyTag, Tag: "tagged-by-agent"}),
	}}}

	// test writes: the agent's edit is the operation under test: it makes the Agent connection an author
	_, err := agent.RulesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	authors := ruleAuthors(t, env, fixtures.RuleTagClickedID)
	assert.Equal(t, []writtenBy{byMarysAgent}, authors)
}

// A User's edit of the draft in the app makes them an author. A rename does not: the name is the
// Automation's own, not its draft's, and Publish does not approve it.
func TestAUserIsAnAuthorOfAnAutomationsDraftByWhatTheyEdit(t *testing.T) {
	for name, tc := range map[string]struct {
		form siteapi.SiteUpdateAutomationInput
		want []writtenBy
	}{
		"the Steps":   {siteapi.SiteUpdateAutomationInput{Steps: testhelper.SitePathEdit(siteapi.ApplyTagStepInput{Tag: "welcomed"})}, []writtenBy{byMary}},
		"the Trigger": {siteapi.SiteUpdateAutomationInput{Trigger: siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("signup_by_mary"))}, []writtenBy{byMary}},
		"the name":    {siteapi.SiteUpdateAutomationInput{Name: siteapi.NewOptName("Welcome, renamed")}, []writtenBy{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			mary := env.SiteActor(t, fixtures.MemberMaryEmail)
			params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWelcomeSeriesID)}

			_, err := mary.SiteAutomationsUpdate(t.Context(), &tc.form, params)

			require.NoError(t, err)
			authors := automationAuthors(t, env, fixtures.AutomationWelcomeSeriesID)
			assert.Equal(t, tc.want, authors)
		})
	}
}

// The Trigger events of a Rule are rows of their own: an edit of them alone is an author's too.
func TestAUserWhoChangesOnlyTheTriggersOfARuleIsAnAuthorOfItsDraft(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteRulesUpdateParams{WorkspaceID: eid(fixtures.AcmeID), RuleID: eid(fixtures.RuleTagClickedID)}
	form := &siteapi.SiteUpdateRuleInput{
		Name:          fixtures.RuleTagClickedName,
		TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "rule_click", "rule_tap"),
		Condition:     testhelper.ConditionInput[siteapi.RuleConditionInput](t, noCondition),
		Actions:       []siteapi.SiteRuleActionEdit{actionEdit(siteapi.SiteRuleActionInput{Type: siteapi.RuleActionTypeApplyTag, Tag: siteapi.NewOptString("rule-clicked-v2")})},
	}

	_, err := mary.SiteRulesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	authors := ruleAuthors(t, env, fixtures.RuleTagClickedID)
	assert.Equal(t, []writtenBy{byMary}, authors)
}

// Publish approves the draft's authors, and neither Publish nor Deactivate is an author's write: what
// stands after each has no author that waits for a review.
func TestPublishApprovesTheAutomationDraftsAuthors(t *testing.T) {
	env := testhelper.Setup(t)
	sofia := env.SiteActor(t, fixtures.SableOwnerSofiaEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.SableID), AutomationID: eid(fixtures.AutomationSableAuthoredID)}
	form := &siteapi.RevisionInput{Revision: 3}

	_, err := sofia.SiteAutomationsPublish(t.Context(), form, params)

	require.NoError(t, err)
	authors := automationAuthors(t, env, fixtures.AutomationSableAuthoredID)
	assert.Empty(t, authors)
}

func TestDeactivateIsNoAuthorOfTheAutomationsDraft(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsDeactivateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWelcomeSeriesID)}

	_, err := john.SiteAutomationsDeactivate(t.Context(), params)

	require.NoError(t, err)
	authors := automationAuthors(t, env, fixtures.AutomationWelcomeSeriesID)
	assert.Empty(t, authors)
}

func TestPublishApprovesTheRuleDraftsAuthors(t *testing.T) {
	env := testhelper.Setup(t)
	sofia := env.SiteActor(t, fixtures.SableOwnerSofiaEmail)
	params := siteapi.SiteRulesPublishParams{WorkspaceID: eid(fixtures.SableID), RuleID: eid(fixtures.RuleSableAuthoredID)}
	form := &siteapi.RevisionInput{Revision: 3}

	_, err := sofia.SiteRulesPublish(t.Context(), form, params)

	require.NoError(t, err)
	authors := ruleAuthors(t, env, fixtures.RuleSableAuthoredID)
	assert.Empty(t, authors)
}

// Revert drops the draft and its authors: the live version shows no one.
func TestRevertClearsTheAutomationDraftsAuthors(t *testing.T) {
	env := testhelper.Setup(t)
	sofia := env.SiteActor(t, fixtures.SableOwnerSofiaEmail)
	params := siteapi.SiteAutomationsRevertParams{WorkspaceID: eid(fixtures.SableID), AutomationID: eid(fixtures.AutomationSableAuthoredID)}

	_, err := sofia.SiteAutomationsRevert(t.Context(), params)

	require.NoError(t, err)
	authors := automationAuthors(t, env, fixtures.AutomationSableAuthoredID)
	assert.Empty(t, authors)
}

func TestRevertClearsTheRuleDraftsAuthors(t *testing.T) {
	env := testhelper.Setup(t)
	sofia := env.SiteActor(t, fixtures.SableOwnerSofiaEmail)
	params := siteapi.SiteRulesRevertParams{WorkspaceID: eid(fixtures.SableID), RuleID: eid(fixtures.RuleSableAuthoredID)}

	_, err := sofia.SiteRulesRevert(t.Context(), params)

	require.NoError(t, err)
	authors := ruleAuthors(t, env, fixtures.RuleSableAuthoredID)
	assert.Empty(t, authors)
}
