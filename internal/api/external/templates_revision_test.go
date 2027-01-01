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

// /api refuses a stale If-Match: a 412 revision_changed, nothing written (ADR 0222). The fixture
// Template is at revision 3, so the ETag of revision 2 is what an earlier read held.
func TestExternalTemplateUpdateOnAStaleRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.QuillID, apitokens.ScopeTemplatesWrite))
	params := externalapi.TemplatesUpdateParams{TemplateID: entityIDString(fixtures.TemplateQuillCoauthoredID), IfMatch: testhelper.ETag(2)}
	form := &externalapi.UpdateTemplateInput{Subject: externalapi.NewOptString("Second")}

	_, err := c.TemplatesUpdate(t.Context(), form, params)

	refused := testhelper.ExternalRefusal(t, err, http.StatusPreconditionFailed)
	assert.Equal(t, externalapi.ProblemCodeRevisionChanged, refused.Code)
	stored, err := env.Unscoped.EmailTemplate.Get(t.Context(), fixtures.TemplateQuillCoauthoredID)
	require.NoError(t, err)
	assert.Equal(t, "Ours", stored.Subject)
	assert.Equal(t, int64(3), stored.Revision)
}

// /api's edit of a Rule's draft compares the ETag it names in If-Match (ADR 0222): an edit made on
// the ETag of an earlier revision is a 412 revision_changed, and the Rule keeps its name.
func TestExternalRuleUpdateOnAStaleRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RereadID, apitokens.ScopeAutomationsWrite))
	params := externalapi.RulesUpdateParams{RuleID: entityIDString(fixtures.RuleRereadID), IfMatch: testhelper.ETag(1)}
	form := &externalapi.UpdateRuleInput{Name: externalapi.NewOptName("Second")}

	_, err := c.RulesUpdate(t.Context(), form, params)

	refused := testhelper.ExternalRefusal(t, err, http.StatusPreconditionFailed)
	assert.Equal(t, externalapi.ProblemCodeRevisionChanged, refused.Code)
	stored, err := env.Unscoped.Rule.Get(t.Context(), fixtures.RuleRereadID)
	require.NoError(t, err)
	assert.Equal(t, "First", stored.Name)
	assert.Equal(t, int64(2), stored.Revision)
}
