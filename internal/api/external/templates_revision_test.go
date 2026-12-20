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

// /api refuses a stale If-Match: a 412 revision_changed, nothing written (ADR 0222).
func TestExternalTemplateUpdateOnAStaleRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	ctx := t.Context()
	id := entityIDString(fixtures.TemplateWelcomeID)
	read, err := c.TemplatesGet(ctx, externalapi.TemplatesGetParams{TemplateId: id})
	require.NoError(t, err)

	first, err := c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{Subject: externalapi.NewOptString("First")}, externalapi.TemplatesUpdateParams{TemplateId: id, IfMatch: testhelper.ETag(int64(read.Response.Revision))})
	require.NoError(t, err)
	_, err = c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{Subject: externalapi.NewOptString("Second")}, externalapi.TemplatesUpdateParams{TemplateId: id, IfMatch: testhelper.ETag(int64(read.Response.Revision))})

	refused := testhelper.ExternalRefusal(t, err, http.StatusPreconditionFailed)
	assert.Equal(t, externalapi.ProblemCodeRevisionChanged, refused.Code)
	stored := env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)
	assert.Equal(t, "First", stored.Subject)
	assert.EqualValues(t, first.Response.Revision, stored.Revision)
}

// /api's edit of a Rule's draft compares the ETag it names in If-Match (ADR 0222): a second edit made
// on the ETag the first read is a 412 revision_changed, and the Rule keeps the first's name.
func TestExternalRuleUpdateOnAStaleRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	ctx := t.Context()
	id := int64(fixtures.RuleTagClickedID)
	params := externalapi.RulesUpdateParams{RuleId: entityIDString(id), IfMatch: testhelper.ETag(env.RuleRevision(ctx, t, id))}
	_, err := c.RulesUpdate(ctx, &externalapi.UpdateRuleInput{Name: externalapi.NewOptName("First")}, params)
	require.NoError(t, err)

	_, err = c.RulesUpdate(ctx, &externalapi.UpdateRuleInput{Name: externalapi.NewOptName("Second")}, params)

	refused := testhelper.ExternalRefusal(t, err, http.StatusPreconditionFailed)
	assert.Equal(t, externalapi.ProblemCodeRevisionChanged, refused.Code)
	stored := env.Unscoped.Rule.GetX(ctx, id)
	assert.Equal(t, "First", stored.Name)
}
