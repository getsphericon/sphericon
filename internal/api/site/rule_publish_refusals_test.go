package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// unpublishableRules are Rules never published whose draft cannot be, and the field each is refused at:
// RuleNoActions has no Action, and the one Action of RuleEnrollArchivedDraft enrolls in an archived Automation
// (AutomationRetiredGreeting).
var unpublishableRules = map[string]struct {
	rule  int64
	name  string
	field string
}{
	"no Actions":                          {fixtures.RuleNoActionsID, fixtures.RuleNoActionsName, "actions"},
	"an Action of an archived Automation": {fixtures.RuleEnrollArchivedDraftID, fixtures.RuleEnrollArchivedDraftName, "actions[0].automationId"},
}

func TestSiteRulesPublishRefusesADraftThatCannotAct(t *testing.T) {
	for name, tc := range unpublishableRules {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteRulesPublishParams{WorkspaceID: eid(fixtures.AcmeID), RuleID: eid(tc.rule)}

			_, err := john.SiteRulesPublish(t.Context(), &siteapi.RevisionInput{Revision: 1}, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.field}, lo.Keys(refused.Fields))
			stored := storedRuleOf(t, env, tc.rule)
			assert.Equal(t, storedRule{tc.name, definitionstate.ActivityStateInactive, []definitionstate.PublicationState{definitionstate.PublicationStateDraft}}, stored)
		})
	}
}

// The review a Rule's Publish is confirmed on refuses what the Publish would refuse, at the same
// field (ADR 0203): the frontend places it there, and the confirmation never opens for a draft that
// cannot be published.
func TestSiteRulesReviewRefusesWhatThePublishWould(t *testing.T) {
	for name, tc := range unpublishableRules {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteRulesReviewParams{WorkspaceID: eid(fixtures.AcmeID), RuleID: eid(tc.rule)}

			_, err := john.SiteRulesReview(t.Context(), params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.field}, lo.Keys(refused.Fields))
		})
	}
}
