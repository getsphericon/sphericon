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
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Rule Action's refusal is one stored result that the frontend reads in the Instance's language and
// the external API in English (ADR 0381). The newest Firing of RuleBookActive is refused an opt-out.

func TestARuleActionsRefusalReadsInTheInstancesLanguage(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "es"))
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRuleFiringsListParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookActiveID)}

	firings, err := rose.SiteRuleFiringsList(t.Context(), params)

	require.NoError(t, err)
	require.Equal(t, eid(fixtures.RuleFiringRuleBookRefusedID), firings.Items[0].ID)
	details := lo.Map(firings.Items[0].Results, func(r siteapi.RuleActionResult, _ int) string { return r.Detail.Or("") })
	unknown := i18n.TIn(i18n.Spanish, i18n.ErrorsSendingSourceAutomationUnknown, nil)
	assert.Equal(t, []string{unknown}, details)
}

func TestARuleActionsRefusalReadsInEnglishOnTheExternalAPI(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "es"))
	reader := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RuleBookID, apitokens.ScopeAutomationsRead))
	params := externalapi.RuleFiringsListParams{RuleID: testhelper.EID[externalapi.EntityID](fixtures.RuleBookActiveID)}

	firings, err := reader.RuleFiringsList(t.Context(), params)

	require.NoError(t, err)
	require.Equal(t, testhelper.EID[externalapi.EntityID](fixtures.RuleFiringRuleBookRefusedID), firings.Items[0].ID)
	details := lo.Map(firings.Items[0].Results, func(r externalapi.RuleActionResult, _ int) string { return r.Detail.Or("") })
	assert.Equal(t, []string{"sendingSource names no automation of this workspace"}, details)
}
