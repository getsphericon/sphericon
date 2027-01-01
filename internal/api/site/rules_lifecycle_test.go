package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// Delete discards a Rule whether or not it has fired (ADR 0100): the Rule stops and stays, with its versions
// and its Firings.
func TestSiteRulesDeleteKeepsARuleWithOrWithoutFirings(t *testing.T) {
	for name, tc := range map[string]struct {
		rule    int64
		firings []int64
	}{
		"one that has fired":   {fixtures.RuleBookActiveID, []int64{fixtures.RuleFiringRuleBookReadID, fixtures.RuleFiringRuleBookRefusedID}},
		"one that never fired": {fixtures.RuleBookDraftID, nil},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)
			rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
			params := siteapi.SiteRulesDeleteParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(tc.rule)}

			err := rose.SiteRulesDelete(t.Context(), params)

			require.NoError(t, err)
			stored := env.Unscoped.Rule.GetX(t.Context(), tc.rule)
			require.NotNil(t, stored.DiscardedAt)
			assert.WithinDuration(t, env.FixturesNow(), *stored.DiscardedAt, time.Second)
			assert.Equal(t, "inactive", string(stored.ActivityState))
			firings := env.Unscoped.RuleFiring.Query().Where(rulefiring.RuleID(tc.rule)).Order(ent.Asc(rulefiring.FieldID)).IDsX(t.Context())
			assert.Equal(t, tc.firings, firings)
		})
	}
}

func TestSiteRulesDeleteOfADeletedRuleChangesNothing(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesDeleteParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookDeletedID)}

	err := rose.SiteRulesDelete(t.Context(), params)

	require.NoError(t, err)
	stored := env.Unscoped.Rule.GetX(t.Context(), fixtures.RuleBookDeletedID)
	assert.WithinDuration(t, env.FixturesNow().Add(-48*time.Hour), *stored.DiscardedAt, time.Second)
}

func TestSiteRulesGetReadsADeletedRule(t *testing.T) {
	for name, id := range map[string]int64{
		"one that has fired":   fixtures.RuleBookDeletedID,
		"one that never fired": fixtures.RuleBookDeletedUnfiredID,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)
			rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
			params := siteapi.SiteRulesGetParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(id)}

			deleted, err := rose.SiteRulesGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.RuleActivityStateInactive, deleted.ActivityState)
			assert.WithinDuration(t, env.FixturesNow().Add(-48*time.Hour), time.Time(deleted.DiscardedAt.Value), time.Second)
		})
	}
}

func TestSiteRuleFiringsOfADeletedRuleAreStillListed(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRuleFiringsListParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookDeletedID)}

	firings, err := rose.SiteRuleFiringsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(firings.Items, func(f siteapi.RuleFiringResource, _ int) siteapi.EntityID { return f.ID })
	assert.Equal(t, []siteapi.EntityID{eid(fixtures.RuleFiringRuleBookDeletedID)}, ids)
}

func TestSiteRulesUpdateRefusesADeletedRule(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesUpdateParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookDeletedID)}
	form := fakeRuleForm(gofakeit.New(1))

	_, err := rose.SiteRulesUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	stored := storedRuleOf(t, env, fixtures.RuleBookDeletedID)
	assert.Equal(t, storedRule{fixtures.RuleBookDeletedName, definitionstate.ActivityStateInactive, []definitionstate.PublicationState{definitionstate.PublicationStateLive}}, stored)
}

func TestSiteRulesPublishRefusesADeletedRule(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesPublishParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookDeletedID)}

	_, err := rose.SiteRulesPublish(t.Context(), &siteapi.RevisionInput{Revision: 1}, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	stored := storedRuleOf(t, env, fixtures.RuleBookDeletedID)
	assert.Equal(t, storedRule{fixtures.RuleBookDeletedName, definitionstate.ActivityStateInactive, []definitionstate.PublicationState{definitionstate.PublicationStateLive}}, stored)
}

func TestSiteRulesCreateRefusesTooManyActions(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(fixtures.RuleBookID)}
	form := fakeNewRuleForm(gofakeit.New(1))
	form.Actions = lo.Times(rules.MaxActions+1, func(int) siteapi.SiteRuleActionInput { return form.Actions[0] })

	_, err := rose.SiteRulesCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "at most 20 Actions")
}

func TestSiteRulesCreateRefusesAnOversizedCondition(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(fixtures.RuleBookID)}
	wide := testhelper.ConditionInput[siteapi.RuleConditionInput](t, vipCondition)
	wide.Entries = lo.Times(condition.MaxNodes+1, func(int) siteapi.RuleConditionNodeInput { return wide.Entries[0] })
	form := fakeNewRuleForm(gofakeit.New(1))
	form.Condition = siteapi.NewOptRuleConditionInput(wide)

	_, err := rose.SiteRulesCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "Condition")
}
