package site_test

import (
	"context"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
)

// refusingOptOuter refuses every Record opt-out, as the use case refuses a source it cannot record.
type refusingOptOuter struct{}

func (refusingOptOuter) OptOut(context.Context, *ent.Scoped, rules.OptOutInput) (rules.OptOutOutcome, error) {
	return rules.OptOutOutcome{}, unsubscriberecording.ErrUnknownAutomation
}

// A Rule Action's refusal is one stored result that the frontend reads in the Instance's language and
// the external API in English (ADR 0381). The Firing records an opt-out its Rule's Contact cannot be
// given.
func TestARuleActionsRefusalReadsInEachSurfacesLanguage(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "es"))
	ctx := t.Context()
	runner := rules.NewRunner(testhelper.Module[*rules.Module](env), nil, refusingOptOuter{})
	// test writes: running the fixture Firing's Actions, as the Actions job does, is the operation under test
	require.NoError(t, runner.Run(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.RuleFiringOptOutPendingID))

	frontend, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteRuleFiringsList(ctx, siteapi.SiteRuleFiringsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), RuleID: testhelper.EID[siteapi.EntityID](fixtures.RuleRecordOptOutID),
	})
	require.NoError(t, err)
	external, err := env.ExternalScoped(t, apitokens.ScopeAutomationsRead).RuleFiringsList(ctx, externalapi.RuleFiringsListParams{RuleID: testhelper.EID[externalapi.EntityID](fixtures.RuleRecordOptOutID)})
	require.NoError(t, err)

	said := lo.Map(frontend.Items[0].Results, func(r siteapi.RuleActionResult, _ int) string { return r.Detail.Or("") })
	unknown := i18n.TIn(i18n.Spanish, i18n.ErrorsSendingSourceAutomationUnknown, nil)
	assert.Equal(t, []string{unknown}, said)
	answered := lo.Map(external.Items[0].Results, func(r externalapi.RuleActionResult, _ int) string { return r.Detail.Or("") })
	assert.Equal(t, []string{"sendingSource names no automation of this workspace"}, answered)
}
