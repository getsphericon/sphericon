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
	ctx := t.Context()
	reader := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
	params := externalapi.FiringPreviewsCreateParams{RuleID: entityIDString(fixtures.RuleTagClickedID)}
	body := &externalapi.DryRunRuleInput{EventID: entityIDString(fixtures.EventRuleClickLiamID)}

	res, err := reader.FiringPreviewsCreate(ctx, body, params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.RuleDryRunOutcomeWouldFire, res.Outcome)
	actions := lo.Map(res.Actions, func(a externalapi.RuleDryRunAction, _ int) string { return a.Type })
	assert.Equal(t, []string{"apply_tag"}, actions)
	firings, err := env.Unscoped.RuleFiring.Query().Where(rulefiring.RuleID(fixtures.RuleTagClickedID)).IDs(ctx)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{fixtures.RuleFiringDoneID, fixtures.RuleFiringPendingID}, firings, "the Rule's fixture Firings only")

	_, err = env.ExternalScoped(t, apitokens.ScopeContactsRead).FiringPreviewsCreate(ctx, body, params)
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}
