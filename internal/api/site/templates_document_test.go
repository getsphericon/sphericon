package site_test

import (
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/emaildoc"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteTemplatesSaveADocumentWithItsBody(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.EntityId(fixtures.AcmeID)

	res, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Name:    "Authored",
		Subject: siteapi.NewOptString("Hi {{ first_name }}"),
		Doc:     siteapi.NewOptNilEditorDocument(testhelper.ParagraphDoc("Hello {{ first_name }}")),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	assert.Contains(t, res.Body, "Hello {{ first_name }}")
	assert.False(t, res.Doc.Null, "the response carries the document")
	assert.Equal(t, emaildoc.EditorVersion(), res.EditorVersion.Value)

	row := env.DB.EmailTemplate.GetX(ctx, int64(res.ID))
	assert.Equal(t, res.Body, row.Body)
	assert.JSONEq(t, `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Hello {{ first_name }}"}]}]}`, string(row.Doc))
	require.NotNil(t, row.EditorVersion)
	assert.Equal(t, emaildoc.EditorVersion(), *row.EditorVersion)

	// Saving another document rebuilds the body.
	upd, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{
		Doc: siteapi.NewOptNilEditorDocument(testhelper.ParagraphDoc("Second")),
	}, siteapi.SiteTemplatesUpdateParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	assert.Contains(t, upd.Body, "Second")
	assert.NotContains(t, upd.Body, "Hello")

	// A subject-only write leaves the document alone.
	_, err = c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{Subject: siteapi.NewOptString("New subject")},
		siteapi.SiteTemplatesUpdateParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	assert.NotEmpty(t, env.DB.EmailTemplate.GetX(ctx, int64(res.ID)).Doc)

	// A body-only write clears the document and its editor version.
	clr, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{Body: siteapi.NewOptString("<p>Plain</p>")},
		siteapi.SiteTemplatesUpdateParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	assert.True(t, clr.Doc.Null, "the response carries no document")
	row = env.DB.EmailTemplate.GetX(ctx, int64(res.ID))
	assert.Empty(t, row.Doc)
	assert.Nil(t, row.EditorVersion)
	assert.Equal(t, "<p>Plain</p>", row.Body)
}

func TestSiteTemplatesWithoutADocumentStayHTMLOnly(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	res, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Name: "Html", Body: siteapi.NewOptString("<p>Hi</p>"),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)

	row := env.DB.EmailTemplate.GetX(ctx, int64(res.ID))
	assert.Empty(t, row.Doc)
	assert.Nil(t, row.EditorVersion)
}

func TestSiteTemplatesRefuseADocumentThatCannotBeRendered(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.EntityId(fixtures.AcmeID)
	before := env.DB.EmailTemplate.Query().IDsX(ctx)
	welcome := env.DB.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)

	badLevel := map[string]jx.Raw{
		"type":    jx.Raw(`"doc"`),
		"content": jx.Raw(`[{"type":"heading","attrs":{"level":9},"content":[{"type":"text","text":"x"}]}]`),
	}
	_, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Name: "Bad", Doc: siteapi.NewOptNilEditorDocument(badLevel),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: workspaceID})
	refused := testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Value, "level")
	stored := env.DB.EmailTemplate.Query().IDsX(ctx)
	assert.ElementsMatch(t, before, stored, "nothing is stored")

	notADoc := map[string]jx.Raw{"type": jx.Raw(`"nope"`)}
	_, err = c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{
		Name: siteapi.NewOptName("Renamed"), Doc: siteapi.NewOptNilEditorDocument(notADoc),
	}, siteapi.SiteTemplatesUpdateParams{WorkspaceId: workspaceID, ID: idStr(fixtures.TemplateWelcomeID)})
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
	after := env.DB.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)
	assert.Equal(t, welcome.Name, after.Name, "nothing is stored")
	assert.Equal(t, welcome.Body, after.Body)
}

// The console's form holds a Template's body and its document both, and sends them (ADR 0206): the
// server builds the body from the document and does not read the one beside it.
func TestSiteTemplatesReadTheDocumentAndNotTheBodyBesideIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	created, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Name: "Both", Body: siteapi.NewOptString("<p>Stale</p>"),
		Doc: siteapi.NewOptNilEditorDocument(testhelper.ParagraphDoc("Fresh")),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	assert.Contains(t, created.Body, "Fresh")
	assert.NotContains(t, created.Body, "Stale")

	updated, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{
		Body: siteapi.NewOptString("<p>Stale</p>"),
		Doc:  siteapi.NewOptNilEditorDocument(testhelper.ParagraphDoc("Fresher")),
	}, siteapi.SiteTemplatesUpdateParams{WorkspaceId: fixtures.AcmeID, ID: created.ID})
	require.NoError(t, err)
	assert.Contains(t, updated.Body, "Fresher")
	assert.NotContains(t, updated.Body, "Stale")
	assert.False(t, updated.Doc.Null)
}

// A new Template as the console's blank form sends it: blank texts and no document.
func TestSiteTemplatesCreateFromTheBlankForm(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	created, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Name: "Blank", Subject: siteapi.NewOptString(""), Body: siteapi.NewOptString(""),
		Doc: siteapi.OptNilEditorDocument{Set: true, Null: true},
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)

	assert.Equal(t, "Blank", created.Name)
	assert.Empty(t, created.Subject)
	assert.Empty(t, created.Body)
	assert.True(t, created.Doc.Null, "a blank form makes no document")
}
