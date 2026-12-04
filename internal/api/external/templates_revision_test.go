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

// /api refuses a stale revision as /site does: a 409 revision_changed, nothing written (ADR 0119).
func TestExternalTemplateUpdateOnAStaleRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	ctx := t.Context()
	id := entityIDString(fixtures.TemplateWelcomeID)
	read, err := c.TemplatesGet(ctx, externalapi.TemplatesGetParams{ID: id})
	require.NoError(t, err)

	first, err := c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{Revision: read.Revision, Subject: externalapi.NewOptString("First")}, externalapi.TemplatesUpdateParams{ID: id})
	require.NoError(t, err)
	_, err = c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{Revision: read.Revision, Subject: externalapi.NewOptString("Second")}, externalapi.TemplatesUpdateParams{ID: id})

	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Equal(t, externalapi.ProblemCodeRevisionChanged, refused.Code.Value)
	stored := env.DB.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)
	assert.Equal(t, "First", stored.Subject)
	assert.EqualValues(t, first.Revision, stored.Revision)
}

// /api requires the revision, where a console write may name none (ADR 0205): an update without one
// is refused and writes nothing.
func TestExternalTemplateUpdateWithoutARevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	c := env.ExternalVia(t, bearer, testhelper.DropField("revision"))
	ctx := t.Context()
	before := env.DB.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)

	_, err := c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{Revision: externalapi.Revision(before.Revision), Subject: externalapi.NewOptString("Blind")},
		externalapi.TemplatesUpdateParams{ID: entityIDString(fixtures.TemplateWelcomeID)})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	after := env.DB.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)
	assert.Equal(t, before.Subject, after.Subject)
	assert.Equal(t, before.Revision, after.Revision)
}

// /api's Revert names the revision too, where the console's may not (ADR 0205): one without it is
// refused and leaves the Rule's draft.
func TestExternalRuleRevertWithoutARevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	c := env.ExternalVia(t, bearer, testhelper.DropField("revision"))
	ctx := t.Context()
	id := int64(fixtures.RuleTagClickedID)
	before := env.DB.Rule.GetX(ctx, id)

	_, err := c.RulesRevert(ctx, &externalapi.RevisionInput{Revision: externalapi.Revision(before.Revision)},
		externalapi.RulesRevertParams{ID: externalapi.EntityId(id)})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	after := env.DB.Rule.GetX(ctx, id)
	assert.Equal(t, before.Revision, after.Revision)
}

// /api's edit of a Rule's draft compares the revision it names (ADR 0119): a second edit made on the
// revision the first read is a 409 revision_changed, and the Rule keeps the first's name.
func TestExternalRuleUpdateOnAStaleRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	ctx := t.Context()
	id := int64(fixtures.RuleTagClickedID)
	params := externalapi.RulesUpdateParams{ID: externalapi.EntityId(id)}
	read := externalapi.Revision(env.RuleRevision(ctx, t, id))
	_, err := c.RulesUpdate(ctx, &externalapi.UpdateRuleInput{Revision: read, Name: externalapi.NewOptName("First")}, params)
	require.NoError(t, err)

	_, err = c.RulesUpdate(ctx, &externalapi.UpdateRuleInput{Revision: read, Name: externalapi.NewOptName("Second")}, params)

	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Equal(t, externalapi.ProblemCodeRevisionChanged, refused.Code.Value)
	stored := env.DB.Rule.GetX(ctx, id)
	assert.Equal(t, "First", stored.Name)
}
