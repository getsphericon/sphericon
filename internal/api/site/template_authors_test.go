package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	"github.com/getsphericon/sphericon/ent/emailtemplateauthor"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/authorkind"
)

// shownQuinn and shownQuinnsAgent are the authors of TemplateQuillCoauthored, the Agent connection's write
// first.
var (
	shownQuinn       = shown{Kind: siteapi.AuthorKindUser, UserID: siteapi.NewOptEntityID(eid(fixtures.QuillOwnerQuinnID)), UserName: fixtures.QuillOwnerQuinnName}
	shownQuinnsAgent = shown{
		Kind: siteapi.AuthorKindAgentConnection, UserID: siteapi.NewOptEntityID(eid(fixtures.QuillOwnerQuinnID)), UserName: fixtures.QuillOwnerQuinnName,
		TokenName: "Example Agent", ClientName: "Example Agent", ClientHost: siteapi.NewNilString("agent.example"),
	}
)

// templateAuthors are the stored authors of the Template.
func templateAuthors(t *testing.T, env *testhelper.TestEnv, id int64) []writtenBy {
	t.Helper()
	authors, err := env.Unscoped.EmailTemplateAuthor.Query().
		Where(emailtemplateauthor.EmailTemplateID(id)).Order(ent.Asc(emailtemplateauthor.FieldCreatedAt)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(authors, func(a *ent.EmailTemplateAuthor, _ int) writtenBy {
		return writtenBy{Kind: a.Kind, UserID: lo.FromPtr(a.UserID), ClientHost: lo.FromPtr(a.ClientHost)}
	})
}

// A Template's authors are every author since it was made, in the order of their first writes: nothing
// approves a Template, so no schedule of a Broadcast starts the list again (ADR 0132).
func TestSiteTemplatesGetListsEveryAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteTemplatesGetParams{WorkspaceID: eid(fixtures.QuillID), TemplateID: eid(fixtures.TemplateQuillCoauthoredID)}

	template, err := quinn.SiteTemplatesGet(t.Context(), params)

	require.NoError(t, err)
	authors := shownList(template.Authors)
	assert.Equal(t, []shown{shownQuinnsAgent, shownQuinn}, authors)
}

func TestSiteTemplatesListShowsEveryAuthorOfEachTemplate(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteTemplatesListParams{WorkspaceID: eid(fixtures.QuillID)}

	templates, err := quinn.SiteTemplatesList(t.Context(), params)

	require.NoError(t, err)
	authors := lo.SliceToMap(templates.Items, func(template siteapi.SiteEmailTemplateResource) (string, []shown) {
		return template.Name, shownList(template.Authors)
	})
	assert.Equal(t, map[string][]shown{
		fixtures.TemplateQuillCoauthoredName: {shownQuinnsAgent, shownQuinn},
		fixtures.TemplateQuillReceiptName:    {},
		fixtures.TemplateQuillWarnedName:     {},
		fixtures.TemplateQuillUnwrittenName:  {},
	}, authors)
}

// A User's edit of a Template nobody is the author of, a starter of a Brand kit among them, is an
// author's write.
func TestSiteTemplatesUpdateAddsItsAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: eid(fixtures.QuillID), TemplateID: eid(fixtures.TemplateQuillWarnedID)}
	form := &siteapi.SiteUpdateTemplateInput{Subject: siteapi.NewOptString("Quinn's subject")}

	updated, err := quinn.SiteTemplatesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	authors := shownList(updated.Authors)
	assert.Equal(t, []shown{shownQuinn}, authors)
	stored := templateAuthors(t, env, fixtures.TemplateQuillWarnedID)
	assert.Equal(t, []writtenBy{{Kind: authorkind.User, UserID: fixtures.QuillOwnerQuinnID}}, stored)
}

func TestATemplateListsTheAgentConnectionThatWroteIt(t *testing.T) {
	env := testhelper.Setup(t)
	agent := env.ExternalOverMCP(t, env.MetadataClientBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite))
	params := externalapi.TemplatesUpdateParams{TemplateID: testhelper.EID[externalapi.EntityID](fixtures.TemplateAuthoredID), IfMatch: testhelper.ETag(1)}
	form := &externalapi.UpdateTemplateInput{Subject: externalapi.NewOptString("An agent's subject")}

	// test writes: the agent's save is the operation under test: its answer lists the Agent connection
	updated, err := agent.TemplatesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	kinds := lo.Map(updated.Response.Authors, func(author externalapi.Author, _ int) externalapi.AuthorKind { return author.Kind })
	require.Equal(t, []externalapi.AuthorKind{externalapi.AuthorKindAgentConnection}, kinds)
	author := updated.Response.Authors[0]
	assert.Equal(t, fixtures.MemberMaryName, author.User.Value.Name)
	assert.Equal(t, "Example Agent", author.Client.Value.Name)
	assert.Equal(t, externalapi.NewNilString("agent.example"), author.Client.Value.Host)
	stored := templateAuthors(t, env, fixtures.TemplateAuthoredID)
	assert.Equal(t, []writtenBy{byMarysAgent}, stored)
}

// A Brand kit's starter Templates record no author: the app wrote them, though a User's first save
// made them.
func TestABrandKitsStarterTemplatesRecordNoAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	art := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.VandelayID)}
	form := fakeBrandKitForm(gofakeit.New(1))

	_, err := art.SiteBrandKitSave(t.Context(), form, params)

	require.NoError(t, err)
	templates := env.Unscoped.EmailTemplate.Query().Where(emailtemplate.WorkspaceID(fixtures.VandelayID)).AllX(t.Context())
	names := lo.Map(templates, func(template *ent.EmailTemplate, _ int) string { return template.Name })
	assert.ElementsMatch(t, append([]string{fixtures.TemplateVandelayName}, starterNames...), names)
	authored := env.Unscoped.EmailTemplateAuthor.Query().Where(emailtemplateauthor.WorkspaceID(fixtures.VandelayID)).ExistX(t.Context())
	assert.False(t, authored)
}

// Recreating the starter Templates records no author either.
func TestRecreatedStarterTemplatesRecordNoAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteBrandKitRecreateStarterTemplatesParams{WorkspaceID: eid(fixtures.InitechID)}

	starters, err := olga.SiteBrandKitRecreateStarterTemplates(t.Context(), params)

	require.NoError(t, err)
	names := lo.Map(starters, func(starter siteapi.SiteEmailTemplateResource, _ int) string { return starter.Name })
	assert.Equal(t, starterNames, names)
	authors := lo.FlatMap(starters, func(template siteapi.SiteEmailTemplateResource, _ int) []siteapi.Author { return template.Authors })
	assert.Empty(t, authors)
	authored := env.Unscoped.EmailTemplateAuthor.Query().Where(emailtemplateauthor.WorkspaceID(fixtures.InitechID)).ExistX(t.Context())
	assert.False(t, authored)
}
