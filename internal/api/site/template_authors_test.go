package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// templateOf reads the Template id of the Workspace through /site, as the User with email.
func templateOf(t *testing.T, env *testhelper.TestEnv, email string, workspace siteapi.WorkspaceId, id int64) *siteapi.SiteEmailTemplateResource {
	t.Helper()
	tpl, err := env.SiteActor(t, email).SiteTemplatesGet(t.Context(), siteapi.SiteTemplatesGetParams{WorkspaceId: workspace, ID: siteapi.EntityId(id)})
	require.NoError(t, err)
	return tpl
}

// retitleTemplateInApp changes the subject of the Template id of the Workspace in the app, as the
// User with email.
func retitleTemplateInApp(t *testing.T, env *testhelper.TestEnv, email string, workspace siteapi.WorkspaceId, id int64, subject string) *siteapi.SiteEmailTemplateResource {
	t.Helper()
	revision := templateOf(t, env, email, workspace, id).Revision
	res, err := env.SiteActor(t, email).SiteTemplatesUpdate(t.Context(),
		&siteapi.UpdateTemplateInput{Revision: revision, Subject: siteapi.NewOptString(subject)},
		siteapi.SiteTemplatesUpdateParams{WorkspaceId: workspace, ID: siteapi.EntityId(id)})
	require.NoError(t, err)
	return res
}

// A Template's authors are every author since it was made: a Connection's edit before a Broadcast
// is scheduled and a User's after it are both listed, since nothing approves a Template (ADR 0132).
func TestATemplateListsEveryAuthorAcrossSchedules(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	agent := env.AgentConnectionBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	api := env.ExternalWithToken(t, agent)
	revision := templateOf(t, env, fixtures.OwnerJohnEmail, fixtures.AcmePublicID, fixtures.TemplateAuthoredID).Revision
	edited, err := api.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{Revision: externalapi.Revision(revision), Subject: externalapi.NewOptString("An agent's subject")},
		externalapi.TemplatesUpdateParams{ID: externalapi.EntityId(fixtures.TemplateAuthoredID)})
	require.NoError(t, err)
	_, err = env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsSchedule(ctx, &siteapi.ScheduleBroadcastInput{
		Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastDraftID)), ScheduledAt: siteapi.Timestamp(time.Now().Add(time.Hour)),
	}, siteapi.SiteBroadcastsScheduleParams{WorkspaceId: fixtures.AcmePublicID, ID: siteapi.EntityId(fixtures.BroadcastDraftID)})
	require.NoError(t, err)

	updated := retitleTemplateInApp(t, env, fixtures.OwnerJohnEmail, fixtures.AcmePublicID, fixtures.TemplateAuthoredID, "John's subject")

	want := []shown{
		{Kind: siteapi.AuthorKindConnection, UserID: siteapi.NewOptEntityId(fixtures.MemberMaryID), UserName: fixtures.MemberMaryName,
			TokenName: "Example Agent", ClientName: "Example Agent", ClientHost: siteapi.NewNilString("agent.example")},
		{Kind: siteapi.AuthorKindUser, UserID: siteapi.NewOptEntityId(fixtures.OwnerJohnID), UserName: fixtures.OwnerJohnName},
	}
	read := templateOf(t, env, fixtures.OwnerJohnEmail, fixtures.AcmePublicID, fixtures.TemplateAuthoredID)
	assert.Equal(t, want, shownList(read.Authors))
	assert.Equal(t, want, shownList(updated.Authors), "the update's answer lists them too")
	editedKinds := lo.Map(edited.Authors, func(a externalapi.Author, _ int) externalapi.AuthorKind { return a.Kind })
	assert.Equal(t, []externalapi.AuthorKind{externalapi.AuthorKindConnection}, editedKinds, "/api answers with the authors so far")

	page, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteTemplatesList(ctx, siteapi.SiteTemplatesListParams{
		WorkspaceId: fixtures.AcmePublicID, PageSize: siteapi.NewOptInt32(100),
	})
	require.NoError(t, err)
	listed, found := lo.Find(page.Items, func(tpl siteapi.SiteEmailTemplateResource) bool { return int64(tpl.ID) == fixtures.TemplateAuthoredID })
	require.True(t, found)
	assert.Equal(t, want, shownList(listed.Authors), "the list shows them too")
}

// A Brand kit's starter Templates record no author: the app wrote them, though a User's first save
// made them. A later edit by the User is an author's write.
func TestABrandKitsStarterTemplateRecordsNoAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	before, err := c.SiteTemplatesList(t.Context(), siteapi.SiteTemplatesListParams{WorkspaceId: fixtures.VandelayPublicID, PageSize: siteapi.NewOptInt32(100)})
	require.NoError(t, err)
	known := lo.Map(before.Items, func(tpl siteapi.SiteEmailTemplateResource, _ int) siteapi.EntityId { return tpl.ID })

	saveBrandKit(t, c, fixtures.VandelayPublicID, brandKitInput())

	after, err := c.SiteTemplatesList(t.Context(), siteapi.SiteTemplatesListParams{WorkspaceId: fixtures.VandelayPublicID, PageSize: siteapi.NewOptInt32(100)})
	require.NoError(t, err)
	starters := lo.Reject(after.Items, func(tpl siteapi.SiteEmailTemplateResource, _ int) bool { return lo.Contains(known, tpl.ID) })
	starterNames := lo.Map(starters, func(tpl siteapi.SiteEmailTemplateResource, _ int) string { return tpl.Name })
	require.ElementsMatch(t, []string{"Welcome", "Receipt", "Digest", "One button"}, starterNames)
	authors := lo.FlatMap(starters, func(tpl siteapi.SiteEmailTemplateResource, _ int) []siteapi.Author { return tpl.Authors })
	assert.Empty(t, authors)

	edited := retitleTemplateInApp(t, env, fixtures.VandelayOwnerArtEmail, fixtures.VandelayPublicID, int64(starters[0].ID), "Art's subject")
	assert.Equal(t, []shown{{Kind: siteapi.AuthorKindUser, UserID: siteapi.NewOptEntityId(fixtures.VandelayOwnerArtID), UserName: fixtures.VandelayOwnerArtName}},
		shownList(edited.Authors))
}

// Recreating the starter Templates records no author either.
func TestRecreatedStarterTemplatesRecordNoAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)

	made, err := c.SiteBrandKitRecreateStarterTemplates(t.Context(), siteapi.SiteBrandKitRecreateStarterTemplatesParams{WorkspaceId: fixtures.InitechPublicID})
	require.NoError(t, err)
	madeNames := lo.Map(made, func(tpl siteapi.SiteEmailTemplateResource, _ int) string { return tpl.Name })
	require.ElementsMatch(t, []string{"Welcome", "Receipt", "Digest", "One button"}, madeNames)

	read := templateOf(t, env, fixtures.InitechOwnerOlgaEmail, fixtures.InitechPublicID, int64(made[0].ID))
	assert.Empty(t, read.Authors)
}
