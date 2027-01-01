package external_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Delete discards a Rule whether or not it has fired (ADR 0100): the row is kept.
func TestExternalRulesDeleteKeepsARuleWithOrWithoutFirings(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	for name, id := range map[string]int64{"one that fired": fixtures.RuleTagClickedID, "one that did not": fixtures.RuleInactiveID} {
		t.Run(name, func(t *testing.T) {
			err := author.RulesDelete(t.Context(), externalapi.RulesDeleteParams{RuleID: entityIDString(id)})

			require.NoError(t, err)
			stored := env.Unscoped.Rule.GetX(t.Context(), id)
			assert.NotNil(t, stored.DiscardedAt)
		})
	}
}

func TestExternalDeletedRuleIsStillReadByID(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RuleBookID, apitokens.ScopeAutomationsRead))
	for name, id := range map[string]int64{"one that fired": fixtures.RuleBookDeletedID, "one that did not": fixtures.RuleBookDeletedUnfiredID} {
		t.Run(name, func(t *testing.T) {
			kept, err := reader.RulesGet(t.Context(), externalapi.RulesGetParams{RuleID: entityIDString(id)})

			require.NoError(t, err)
			_, discarded := kept.Response.DiscardedAt.Get()
			assert.True(t, discarded, "the Rule is kept, marked discarded")
		})
	}
}

func TestExternalDeletedRuleChangesNoMore(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RuleBookID, apitokens.ScopeAutomationsWrite))
	form := &externalapi.UpdateRuleInput{Name: externalapi.NewOptName("renamed")}
	id := entityIDString(fixtures.RuleBookDeletedID)
	params := externalapi.RulesUpdateParams{RuleID: id, IfMatch: testhelper.ETag(env.RuleRevision(t.Context(), t, fixtures.RuleBookDeletedID))}
	before := env.Unscoped.Rule.GetX(t.Context(), fixtures.RuleBookDeletedID)

	_, err := author.RulesUpdate(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	after := env.Unscoped.Rule.GetX(t.Context(), fixtures.RuleBookDeletedID)
	assert.Equal(t, before.Name, after.Name)
}
