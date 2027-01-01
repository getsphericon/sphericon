package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/rulefiring"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A dry run only reads, so the automations:read scope is enough; it writes no Firing.
func TestExternalRulesPreviewFiringNeedsOnlyTheReadScopeAndWritesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
	form := &externalapi.DryRunRuleInput{EventID: entityIDString(fixtures.EventRuleClickLiamID)}
	params := externalapi.FiringPreviewsCreateParams{RuleID: entityIDString(fixtures.RuleTagClickedID)}

	res, err := reader.FiringPreviewsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.RuleDryRunOutcomeWouldFire, res.Outcome)
	actions := lo.Map(res.Actions, func(a externalapi.RuleDryRunAction, _ int) string { return a.Type })
	assert.Equal(t, []string{"apply_tag"}, actions)
	firings := env.Unscoped.RuleFiring.Query().Where(rulefiring.RuleID(fixtures.RuleTagClickedID)).IDsX(t.Context())
	assert.ElementsMatch(t, []int64{fixtures.RuleFiringDoneID, fixtures.RuleFiringPendingID}, firings, "the Rule's fixture Firings only")
}

func TestExternalRulesPreviewFiringNeedsTheAutomationsScope(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	form := &externalapi.DryRunRuleInput{EventID: entityIDString(fixtures.EventRuleClickLiamID)}
	params := externalapi.FiringPreviewsCreateParams{RuleID: entityIDString(fixtures.RuleTagClickedID)}

	_, err := reader.FiringPreviewsCreate(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}
