package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contacttag"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/ent/tag"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The preview tries the draft the frontend shows and says what each of its Actions would do.
func TestSiteRulesPreviewFiringShowsTheActionsAndWritesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteRulesCreateFiringPreviewParams{WorkspaceID: eid(fixtures.AcmeID), RuleID: eid(fixtures.RuleTagClickedID)}

	preview, err := john.SiteRulesCreateFiringPreview(t.Context(), &siteapi.DryRunRuleInput{EventID: eid(fixtures.EventRuleClickLiamID)}, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.RuleDryRunOutcomeWouldFire, preview.Outcome)
	types := lo.Map(preview.Actions, func(a siteapi.RuleDryRunAction, _ int) string { return a.Type })
	require.Equal(t, []string{"apply_tag"}, types)
	assert.Contains(t, preview.Actions[0].Summary, "rule-clicked")
	firings := env.Unscoped.RuleFiring.Query().Where(rulefiring.RuleID(fixtures.RuleTagClickedID)).Order(ent.Asc(rulefiring.FieldID)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.RuleFiringDoneID, fixtures.RuleFiringPendingID}, firings)
	applied := env.Unscoped.ContactTag.Query().
		Where(contacttag.ContactID(fixtures.ContactLiamID), contacttag.HasTagWith(tag.NameHasPrefix("rule-clicked"))).AllX(t.Context())
	assert.Empty(t, applied)
}

func TestSiteRulesPreviewFiringSaysWhyItWouldNotFire(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteRulesCreateFiringPreviewParams{WorkspaceID: eid(fixtures.AcmeID), RuleID: eid(fixtures.RuleVipOnlyID)}

	preview, err := john.SiteRulesCreateFiringPreview(t.Context(), &siteapi.DryRunRuleInput{EventID: eid(fixtures.EventRuleVipLiamID)}, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.RuleDryRunOutcomeConditionNotMet, preview.Outcome)
	assert.Empty(t, preview.Actions)
}

func TestSiteRulesPreviewFiringRefusesAnotherWorkspacesEvent(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteRulesCreateFiringPreviewParams{WorkspaceID: eid(fixtures.AcmeID), RuleID: eid(fixtures.RuleTagClickedID)}

	_, err := john.SiteRulesCreateFiringPreview(t.Context(), &siteapi.DryRunRuleInput{EventID: eid(fixtures.EventGlobexID)}, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
