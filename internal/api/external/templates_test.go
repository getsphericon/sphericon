package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func entityIDString(id int64) externalapi.EntityID {
	return testhelper.EID[externalapi.EntityID](id)
}

func TestExternalTemplatesCRUD(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	ctx := t.Context()

	page, err := c.TemplatesList(ctx, externalapi.TemplatesListParams{})
	require.NoError(t, err)
	names := map[string]bool{}
	for _, it := range page.Items {
		names[it.Name] = true
	}
	assert.True(t, names["Welcome"], "fixture template 1 is listed")

	tpl, err := c.TemplatesGet(ctx, externalapi.TemplatesGetParams{TemplateID: entityIDString(fixtures.TemplateWelcomeID)})
	require.NoError(t, err)
	assert.Equal(t, "Welcome", tpl.Response.Name)
	assert.Contains(t, tpl.Response.Body, "Start your first course today.", "the body is the render of the document")

	res, err := c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Purpose: externalapi.TemplatePurposeMarketing,
		Name:    "Win-back",
		Subject: externalapi.NewOptString("We miss you"),
	}, externalapi.TemplatesCreateParams{})
	require.NoError(t, err)
	assert.Equal(t, "We miss you", res.Response.Subject)

	updated, err := c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{Name: externalapi.NewOptName("Win-back v2")},
		externalapi.TemplatesUpdateParams{TemplateID: res.Response.ID, IfMatch: testhelper.ETag(int64(res.Response.Revision))})
	require.NoError(t, err)
	assert.Equal(t, "Win-back v2", updated.Response.Name)
	assert.Equal(t, "We miss you", updated.Response.Subject, "unset fields are kept")

	err = c.TemplatesDelete(ctx, externalapi.TemplatesDeleteParams{TemplateID: res.Response.ID})
	require.NoError(t, err)

	_, err = c.TemplatesGet(ctx, externalapi.TemplatesGetParams{TemplateID: res.Response.ID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalTemplatesScopes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	_, err := env.ExternalAnonymous(t).TemplatesList(ctx, externalapi.TemplatesListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)

	// A contacts-only token reaches no template operation.
	other := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	_, err = other.TemplatesList(ctx, externalapi.TemplatesListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	// Read-only token cannot write.
	ro := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)
	_, err = ro.TemplatesGet(ctx, externalapi.TemplatesGetParams{TemplateID: entityIDString(fixtures.TemplateWelcomeID)})
	require.NoError(t, err)

	_, err = ro.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{Purpose: externalapi.TemplatePurposeMarketing, Name: "x"}, externalapi.TemplatesCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = ro.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{}, externalapi.TemplatesUpdateParams{TemplateID: entityIDString(fixtures.TemplateWelcomeID), IfMatch: testhelper.ETag(int64(1))})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	err = ro.TemplatesDelete(ctx, externalapi.TemplatesDeleteParams{TemplateID: entityIDString(fixtures.TemplateWelcomeID)})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestExternalTemplatesAreWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	id := entityIDString(fixtures.TemplateGlobexID)

	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)

	list, err := c.TemplatesList(ctx, externalapi.TemplatesListParams{})
	require.NoError(t, err)
	for _, it := range list.Items {
		assert.NotEqual(t, fixtures.TemplateGlobexName, it.Name)
	}
	_, err = c.TemplatesGet(ctx, externalapi.TemplatesGetParams{TemplateID: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{Name: externalapi.NewOptName("hijack")}, externalapi.TemplatesUpdateParams{TemplateID: id, IfMatch: testhelper.ETag(int64(1))})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	err = c.TemplatesDelete(ctx, externalapi.TemplatesDeleteParams{TemplateID: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

// A Template is made with a purpose (ADR 0255), and the one it is made with is the one it keeps.
func TestExternalTemplatesAreMadeWithAPurpose(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	ctx := t.Context()

	for _, purpose := range []externalapi.TemplatePurpose{externalapi.TemplatePurposeMarketing, externalapi.TemplatePurposeTransactional} {
		created, err := c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{Name: externalapi.Name("A " + string(purpose)), Purpose: purpose}, externalapi.TemplatesCreateParams{})
		require.NoError(t, err)
		assert.Equal(t, purpose, created.Response.Purpose)
	}
}

// The list filters by purpose (ADR 0255).
func TestExternalTemplatesListByPurpose(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)

	list, err := c.TemplatesList(t.Context(), externalapi.TemplatesListParams{
		Purpose: []externalapi.TemplatePurpose{externalapi.TemplatePurposeTransactional},
	})

	require.NoError(t, err)
	ids := lo.Map(list.Items, func(it externalapi.TemplateSummary, _ int) externalapi.EntityID { return it.ID })
	assert.Contains(t, ids, entityIDString(fixtures.TemplateWithVariablesID))
	assert.NotContains(t, ids, entityIDString(fixtures.TemplateWelcomeID))
}

// A transactional Template has no footer, so a footer tag in it is refused on the field that holds
// it; a marketing Template accepts both (ADR 0255).
func TestExternalTransactionalTemplateRefusesTheFootersTagsOnTheirField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	ctx := t.Context()

	for _, name := range []string{"unsubscribe_url", "postal_address", "postal_address_line"} {
		tag := "{{ " + name + " }}"
		_, err := c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
			Purpose: externalapi.TemplatePurposeTransactional, Name: externalapi.Name("Receipt " + tag),
			Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.VariableBlocks("Thanks ", name)),
		}, externalapi.TemplatesCreateParams{})
		refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest, tag)
		assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/doc", tag)

		_, err = c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
			Purpose: externalapi.TemplatePurposeMarketing, Name: externalapi.Name("Campaign " + tag),
			Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.VariableBlocks("Hi ", name)),
		}, externalapi.TemplatesCreateParams{})
		require.NoError(t, err, tag)
	}

	_, err := c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{
		Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.VariableBlocks("Thanks ", "unsubscribe_url")),
	}, externalapi.TemplatesUpdateParams{TemplateID: entityIDString(fixtures.TemplateWithVariablesID), IfMatch: testhelper.ETag(int64(1))})
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/doc")
}
