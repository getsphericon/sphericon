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

func entityIDString(id int64) externalapi.EntityId {
	return testhelper.EID[externalapi.EntityId](id)
}

func TestExternalTemplatesCRUD(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	ctx := t.Context()

	page, err := c.TemplatesList(ctx, externalapi.TemplatesListParams{})
	require.NoError(t, err)
	names := map[string]bool{}
	for _, it := range page.Response.Items {
		names[it.Name] = true
	}
	assert.True(t, names["Welcome"], "fixture template 1 is listed")

	tpl, err := c.TemplatesGet(ctx, externalapi.TemplatesGetParams{ID: entityIDString(fixtures.TemplateWelcomeID)})
	require.NoError(t, err)
	assert.Equal(t, "Welcome", tpl.Response.Name)
	assert.Contains(t, tpl.Response.Body, "Start your first course today.", "the body is the render of the document")

	res, err := c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Name:    "Win-back",
		Subject: externalapi.NewOptString("We miss you"),
	}, externalapi.TemplatesCreateParams{})
	require.NoError(t, err)
	assert.Equal(t, "We miss you", res.Response.Subject)

	updated, err := c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{Name: externalapi.NewOptName("Win-back v2")},
		externalapi.TemplatesUpdateParams{ID: res.Response.ID, IfMatch: testhelper.ETag(int64(res.Response.Revision))})
	require.NoError(t, err)
	assert.Equal(t, "Win-back v2", updated.Response.Name)
	assert.Equal(t, "We miss you", updated.Response.Subject, "unset fields are kept")

	_, err = c.TemplatesDelete(ctx, externalapi.TemplatesDeleteParams{ID: res.Response.ID})
	require.NoError(t, err)

	_, err = c.TemplatesGet(ctx, externalapi.TemplatesGetParams{ID: res.Response.ID})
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
	_, err = ro.TemplatesGet(ctx, externalapi.TemplatesGetParams{ID: entityIDString(fixtures.TemplateWelcomeID)})
	require.NoError(t, err)

	_, err = ro.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{Name: "x"}, externalapi.TemplatesCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = ro.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{}, externalapi.TemplatesUpdateParams{ID: entityIDString(fixtures.TemplateWelcomeID), IfMatch: testhelper.ETag(int64(1))})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = ro.TemplatesDelete(ctx, externalapi.TemplatesDeleteParams{ID: entityIDString(fixtures.TemplateWelcomeID)})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestExternalTemplatesAreWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	id := entityIDString(fixtures.TemplateGlobexID)

	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)

	list, err := c.TemplatesList(ctx, externalapi.TemplatesListParams{})
	require.NoError(t, err)
	for _, it := range list.Response.Items {
		assert.NotEqual(t, fixtures.TemplateGlobexName, it.Name)
	}
	_, err = c.TemplatesGet(ctx, externalapi.TemplatesGetParams{ID: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{Name: externalapi.NewOptName("hijack")}, externalapi.TemplatesUpdateParams{ID: id, IfMatch: testhelper.ETag(int64(1))})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.TemplatesDelete(ctx, externalapi.TemplatesDeleteParams{ID: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}
