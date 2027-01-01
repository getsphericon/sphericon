package external_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/emailtemplate"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func entityIDString(id int64) externalapi.EntityID {
	return testhelper.EID[externalapi.EntityID](id)
}

// fakeExternalNewTemplateForm is a valid form of a new marketing Template filled from faker.
func fakeExternalNewTemplateForm(faker *gofakeit.Faker) *externalapi.CreateTemplateInput {
	return &externalapi.CreateTemplateInput{
		Purpose: externalapi.TemplatePurposeMarketing,
		Name:    externalapi.Name(faker.ProductName()),
		Subject: externalapi.NewOptString(faker.ProductName()),
	}
}

func templateSummaryIDs(items []externalapi.TemplateSummary) []externalapi.EntityID {
	return lo.Map(items, func(it externalapi.TemplateSummary, _ int) externalapi.EntityID { return it.ID })
}

// acmeTemplateNames are the names of the Templates Acme holds.
func acmeTemplateNames(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	names, err := env.Unscoped.EmailTemplate.Query().
		Where(emailtemplate.WorkspaceID(fixtures.AcmeID)).Select(emailtemplate.FieldName).Strings(t.Context())
	require.NoError(t, err)
	return names
}

// The list holds the Workspace's own Templates, none of Globex's.
func TestExternalTemplatesList(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)

	page, err := c.TemplatesList(t.Context(), externalapi.TemplatesListParams{PageSize: externalapi.NewOptInt32(100)})

	require.NoError(t, err)
	listed := templateSummaryIDs(page.Items)
	assert.ElementsMatch(t, []externalapi.EntityID{
		entityIDString(fixtures.TemplateWelcomeID), entityIDString(fixtures.TemplateWeeklyDigestID), entityIDString(fixtures.TemplateReceiptID),
		entityIDString(fixtures.TemplateAuthoredID), entityIDString(fixtures.TemplateWithVariablesID),
		entityIDString(fixtures.TemplateBrokenSubjectID), entityIDString(fixtures.TemplateWithLinkID),
		entityIDString(fixtures.TemplateReviewHostsID),
	}, listed)
}

// The list filters by purpose (ADR 0255).
func TestExternalTemplatesListByPurpose(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)
	params := externalapi.TemplatesListParams{Purpose: []externalapi.TemplatePurpose{externalapi.TemplatePurposeTransactional}}

	list, err := c.TemplatesList(t.Context(), params)

	require.NoError(t, err)
	listed := templateSummaryIDs(list.Items)
	assert.ElementsMatch(t, []externalapi.EntityID{
		entityIDString(fixtures.TemplateReceiptID), entityIDString(fixtures.TemplateWithVariablesID),
		entityIDString(fixtures.TemplateBrokenSubjectID), entityIDString(fixtures.TemplateWithLinkID),
		entityIDString(fixtures.TemplateReviewHostsID),
	}, listed)
}

func TestExternalTemplatesGet(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)

	tpl, err := c.TemplatesGet(t.Context(), externalapi.TemplatesGetParams{TemplateID: entityIDString(fixtures.TemplateWelcomeID)})

	require.NoError(t, err)
	assert.Equal(t, "Welcome", tpl.Response.Name)
	assert.Contains(t, tpl.Response.Body, "Start your first course today.", "the body is the render of the document")
}

func TestExternalTemplatesCreate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite)
	form := fakeExternalNewTemplateForm(gofakeit.New(1))

	created, err := c.TemplatesCreate(t.Context(), form, externalapi.TemplatesCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, form.Subject.Value, created.Response.Subject)
	stored, err := env.Unscoped.EmailTemplate.Get(t.Context(), testhelper.Key(created.Response.ID))
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
	assert.Equal(t, string(form.Name), stored.Name)
	assert.Equal(t, form.Subject.Value, stored.Subject)
	assert.Equal(t, string(form.Purpose), string(stored.Purpose))
	assert.Equal(t, testhelper.ETag(stored.Revision), created.ETag)
}

// A Template is made with a purpose (ADR 0255), and the one it is made with is the one it keeps.
func TestExternalTemplatesAreMadeWithAPurpose(t *testing.T) {
	for name, purpose := range map[string]externalapi.TemplatePurpose{
		"for a mailing":        externalapi.TemplatePurposeMarketing,
		"for a single message": externalapi.TemplatePurposeTransactional,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite)
			form := fakeExternalNewTemplateForm(gofakeit.New(1))
			form.Purpose = purpose

			created, err := c.TemplatesCreate(t.Context(), form, externalapi.TemplatesCreateParams{})

			require.NoError(t, err)
			assert.Equal(t, purpose, created.Response.Purpose)
			stored, err := env.Unscoped.EmailTemplate.Get(t.Context(), testhelper.Key(created.Response.ID))
			require.NoError(t, err)
			assert.Equal(t, string(purpose), string(stored.Purpose))
		})
	}
}

func TestExternalTemplatesUpdateKeepsWhatItDoesNotName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite)
	params := externalapi.TemplatesUpdateParams{TemplateID: entityIDString(fixtures.TemplateWelcomeID), IfMatch: testhelper.ETag(1)}
	form := &externalapi.UpdateTemplateInput{Name: externalapi.NewOptName("Win-back v2")}

	updated, err := c.TemplatesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Win-back v2", updated.Response.Name)
	assert.Equal(t, "Welcome to CodeBasics \U0001F44B", updated.Response.Subject)
	stored, err := env.Unscoped.EmailTemplate.Get(t.Context(), fixtures.TemplateWelcomeID)
	require.NoError(t, err)
	assert.Equal(t, "Win-back v2", stored.Name)
	assert.Equal(t, "Welcome to CodeBasics \U0001F44B", stored.Subject)
	assert.Equal(t, testhelper.ETag(stored.Revision), updated.ETag)
}

func TestExternalTemplatesDelete(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite)

	err := c.TemplatesDelete(t.Context(), externalapi.TemplatesDeleteParams{TemplateID: entityIDString(fixtures.TemplateAuthoredID)})

	require.NoError(t, err)
	kept, err := env.Unscoped.EmailTemplate.Query().Where(emailtemplate.ID(fixtures.TemplateAuthoredID)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, kept)
}

func TestExternalTemplatesNeedTheirScope(t *testing.T) {
	welcome := entityIDString(fixtures.TemplateWelcomeID)
	for name, tc := range map[string]struct {
		scope  apitokens.Scope
		status int
		call   func(*testing.T, *externalapi.Client) error
	}{
		"reading with contacts scopes": {apitokens.ScopeContactsRead, http.StatusForbidden, func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.TemplatesList(t.Context(), externalapi.TemplatesListParams{})
			return err
		}},
		"creating by a reader": {apitokens.ScopeTemplatesRead, http.StatusForbidden, func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.TemplatesCreate(t.Context(), fakeExternalNewTemplateForm(gofakeit.New(1)), externalapi.TemplatesCreateParams{})
			return err
		}},
		"editing by a reader": {apitokens.ScopeTemplatesRead, http.StatusForbidden, func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.TemplatesUpdate(t.Context(), &externalapi.UpdateTemplateInput{Name: externalapi.NewOptName("hijack")},
				externalapi.TemplatesUpdateParams{TemplateID: welcome, IfMatch: testhelper.ETag(1)})
			return err
		}},
		"deleting by a reader": {apitokens.ScopeTemplatesRead, http.StatusForbidden, func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			return c.TemplatesDelete(t.Context(), externalapi.TemplatesDeleteParams{TemplateID: welcome})
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, tc.scope)
			before := acmeTemplateNames(t, env)

			err := tc.call(t, c)

			testhelper.ExternalRefusal(t, err, tc.status)
			kept := acmeTemplateNames(t, env)
			assert.ElementsMatch(t, before, kept)
		})
	}
}

func TestExternalTemplatesNeedAToken(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalAnonymous(t)

	_, err := c.TemplatesList(t.Context(), externalapi.TemplatesListParams{})

	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
}

func TestExternalTemplatesAreWorkspaceScoped(t *testing.T) {
	foreign := entityIDString(fixtures.TemplateGlobexID)
	for name, call := range map[string]func(*testing.T, *externalapi.Client) error{
		"reading": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.TemplatesGet(t.Context(), externalapi.TemplatesGetParams{TemplateID: foreign})
			return err
		},
		"editing": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.TemplatesUpdate(t.Context(), &externalapi.UpdateTemplateInput{Name: externalapi.NewOptName("hijack")},
				externalapi.TemplatesUpdateParams{TemplateID: foreign, IfMatch: testhelper.ETag(1)})
			return err
		},
		"deleting": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			return c.TemplatesDelete(t.Context(), externalapi.TemplatesDeleteParams{TemplateID: foreign})
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)

			err := call(t, c)

			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
			kept, err := env.Unscoped.EmailTemplate.Get(t.Context(), fixtures.TemplateGlobexID)
			require.NoError(t, err)
			assert.Equal(t, fixtures.TemplateGlobexName, kept.Name)
		})
	}
}

// A transactional Template has no footer, so a footer tag in it is refused on the field that holds
// it (ADR 0255).
func TestExternalTransactionalTemplateRefusesTheFootersTagsOnTheirField(t *testing.T) {
	for _, tag := range []string{"unsubscribe_url", "postal_address", "postal_address_line"} {
		t.Run(tag, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite)
			form := fakeExternalNewTemplateForm(gofakeit.New(1))
			form.Purpose = externalapi.TemplatePurposeTransactional
			form.Doc = testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.VariableBlocks("Thanks ", tag))
			before := acmeTemplateNames(t, env)

			_, err := c.TemplatesCreate(t.Context(), form, externalapi.TemplatesCreateParams{})

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/doc")
			kept := acmeTemplateNames(t, env)
			assert.ElementsMatch(t, before, kept)
		})
	}
}

// A marketing Template accepts the footer tags a transactional one refuses.
func TestExternalMarketingTemplateAcceptsTheFootersTags(t *testing.T) {
	for _, tag := range []string{"unsubscribe_url", "postal_address", "postal_address_line"} {
		t.Run(tag, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite)
			form := fakeExternalNewTemplateForm(gofakeit.New(1))
			doc := testhelper.VariableBlocks("Hi ", tag)
			form.Doc = testhelper.Blocks[[]externalapi.EmailBlock](t, doc)

			created, err := c.TemplatesCreate(t.Context(), form, externalapi.TemplatesCreateParams{})

			require.NoError(t, err)
			assert.Equal(t, externalapi.TemplatePurposeMarketing, created.Response.Purpose)
			stored := env.Unscoped.EmailTemplate.GetX(t.Context(), testhelper.Key(created.Response.ID))
			assert.JSONEq(t, doc, string(stored.Doc))
		})
	}
}

func TestExternalTransactionalTemplateUpdateRefusesTheFootersTags(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite)
	params := externalapi.TemplatesUpdateParams{TemplateID: entityIDString(fixtures.TemplateWithVariablesID), IfMatch: testhelper.ETag(1)}
	form := &externalapi.UpdateTemplateInput{
		Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.VariableBlocks("Thanks ", "unsubscribe_url")),
	}
	before, err := env.Unscoped.EmailTemplate.Get(t.Context(), fixtures.TemplateWithVariablesID)
	require.NoError(t, err)

	_, err = c.TemplatesUpdate(t.Context(), form, params)

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/doc")
	kept, err := env.Unscoped.EmailTemplate.Get(t.Context(), fixtures.TemplateWithVariablesID)
	require.NoError(t, err)
	assert.Equal(t, before.Doc, kept.Doc)
	assert.Equal(t, before.Body, kept.Body)
}
