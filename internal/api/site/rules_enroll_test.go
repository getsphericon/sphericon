package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// enrollAction enrolls the Contact in the Automation.
func enrollAction(automation int64) siteapi.SiteRuleActionInput {
	return siteapi.SiteRuleActionInput{Type: siteapi.RuleActionTypeEnroll, AutomationID: siteapi.NewOptNilEntityID(eid(automation))}
}

func TestSiteEnrollmentTargetIsReadWhileItCanBeChosen(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationEnrollmentTargetsGetParams{WorkspaceID: eid(fixtures.AcmeID), TargetID: eid(fixtures.AutomationNotifySlackID)}

	target, err := john.SiteAutomationEnrollmentTargetsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.AutomationNotifySlackID), target.ID)
	assert.True(t, target.UnavailableReason.Null)
}

// A target archived after it was chosen is still read by name, with the reason it can be chosen no more.
func TestSiteEnrollmentTargetArchivedSaysWhyItCannotBeChosen(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationEnrollmentTargetsGetParams{WorkspaceID: eid(fixtures.AcmeID), TargetID: eid(fixtures.AutomationRetiredGreetingID)}

	target, err := john.SiteAutomationEnrollmentTargetsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Name(fixtures.AutomationRetiredGreetingName), target.Name)
	assert.Equal(t, siteapi.EnrollmentTargetUnavailableReason("archived"), target.UnavailableReason.Value)
}

func TestSiteRuleSavesAnEnrollInAnAutomationThatStartsOnAnEventOrIsADraft(t *testing.T) {
	for name, automation := range map[string]int64{
		"draft date":         fixtures.EnrollmentTargetDraftDateID,
		"live Event Trigger": fixtures.EnrollmentTargetLiveEventID,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
			params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(fixtures.EnrollmentTargetWorkspaceID)}
			form := fakeNewRuleForm(gofakeit.New(1))
			form.Actions = []siteapi.SiteRuleActionInput{enrollAction(automation)}

			created, err := dan.SiteRulesCreate(t.Context(), form, params)

			require.NoError(t, err)
			targets := lo.Map(created.Actions, func(a siteapi.SiteRuleAction, _ int) siteapi.EntityID { return a.AutomationID.Value })
			assert.Equal(t, []siteapi.EntityID{eid(automation)}, targets)
			stored := definedRuleOf(t, env, testhelper.Key(created.ID))
			assert.Equal(t, []ruleaction.Action{{Type: ruleaction.Enroll, AutomationID: automation}}, stored.Versions[0].Actions)
		})
	}
}

func TestSiteRuleRefusesAnEnrollInAnAutomationNobodyCanEnter(t *testing.T) {
	for name, tc := range map[string]struct {
		email                 string
		workspace, automation int64
		detail                string
	}{
		"archived": {fixtures.OwnerJohnEmail, fixtures.AcmeID, fixtures.AutomationRetiredGreetingID, "archived"},
		"live date with a draft Event Trigger": {
			fixtures.DuffOwnerDanEmail, fixtures.EnrollmentTargetWorkspaceID, fixtures.EnrollmentTargetLiveDateWithDraftID, "starts on a date",
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, tc.email)
			params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(tc.workspace)}
			form := fakeNewRuleForm(gofakeit.New(1))
			form.Actions = []siteapi.SiteRuleActionInput{enrollAction(tc.automation)}

			_, err := owner.SiteRulesCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			require.Equal(t, []string{"actions[0].automationId"}, lo.Keys(refused.Fields))
			assert.Contains(t, refused.Fields["actions[0].automationId"], tc.detail)
		})
	}
}
