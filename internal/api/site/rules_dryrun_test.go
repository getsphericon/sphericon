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
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteRulesPreviewFiringShowsTheActionsAndWritesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	firings := env.Unscoped.RuleFiring.Query().Order(ent.Asc(rulefiring.FieldID)).IDsX(ctx)
	tags := contactTagPairs(t, env)
	params := siteapi.SiteRulesCreateFiringPreviewParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), RuleID: testhelper.EID[siteapi.EntityID](fixtures.RuleTagClickedID)}

	out, err := c.SiteRulesCreateFiringPreview(ctx, &siteapi.DryRunRuleInput{EventID: testhelper.EID[siteapi.EntityID](fixtures.EventRuleClickLiamID)}, params)

	require.NoError(t, err)
	res := out
	assert.Equal(t, siteapi.RuleDryRunOutcomeWouldFire, res.Outcome)
	types := lo.Map(res.Actions, func(a siteapi.RuleDryRunAction, _ int) string { return a.Type })
	require.Equal(t, []string{"apply_tag"}, types)
	assert.Contains(t, res.Actions[0].Summary, "rule-clicked")
	firingsAfter := env.Unscoped.RuleFiring.Query().Order(ent.Asc(rulefiring.FieldID)).IDsX(ctx)
	assert.Equal(t, firings, firingsAfter, "no Firing")
	tagsAfter := contactTagPairs(t, env)
	assert.Equal(t, tags, tagsAfter, "no Tag change")
}

// contactTagPair is a Tag a Contact holds.
type contactTagPair struct {
	ContactID int64 `json:"contact_id"`
	TagID     int64 `json:"tag_id"`
}

// contactTagPairs are the Tags every Contact holds, by Contact and then Tag.
func contactTagPairs(t *testing.T, env *testhelper.TestEnv) []contactTagPair {
	t.Helper()
	var pairs []contactTagPair
	err := env.Unscoped.ContactTag.Query().
		Order(ent.Asc(contacttag.FieldContactID), ent.Asc(contacttag.FieldTagID)).
		Select(contacttag.FieldContactID, contacttag.FieldTagID).
		Scan(t.Context(), &pairs)
	require.NoError(t, err)
	return pairs
}

func TestSiteRulesPreviewFiringSaysWhyItWouldNotFire(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteRulesCreateFiringPreviewParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), RuleID: testhelper.EID[siteapi.EntityID](fixtures.RuleVipOnlyID)}

	out, err := c.SiteRulesCreateFiringPreview(ctx, &siteapi.DryRunRuleInput{EventID: testhelper.EID[siteapi.EntityID](fixtures.EventRuleVipLiamID)}, params)

	require.NoError(t, err)
	res := out
	assert.Equal(t, siteapi.RuleDryRunOutcomeConditionNotMet, res.Outcome)
	assert.Empty(t, res.Actions)
}

func TestSiteRulesPreviewFiringRefusesAnotherWorkspacesEvent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteRulesCreateFiringPreviewParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), RuleID: testhelper.EID[siteapi.EntityID](fixtures.RuleTagClickedID)}

	_, err := c.SiteRulesCreateFiringPreview(t.Context(), &siteapi.DryRunRuleInput{EventID: testhelper.EID[siteapi.EntityID](fixtures.EventGlobexID)}, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
