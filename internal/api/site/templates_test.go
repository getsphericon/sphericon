package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteTemplatesCRUD(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

	res, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Name:    "Welcome",
		Subject: siteapi.NewOptString("Welcome {{ first_name }}"),
		Doc:     testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("Hi")),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	assert.Equal(t, "Welcome", res.Name)

	gotRes, err := c.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	assert.Equal(t, res.ID, gotRes.ID)

	updRes, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{
		Name: siteapi.NewOptName("Welcome v2"),
	}, siteapi.SiteTemplatesUpdateParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	assert.Equal(t, "Welcome v2", updRes.Name)

	err = c.SiteTemplatesDelete(ctx, siteapi.SiteTemplatesDeleteParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)

	_, err = c.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceId: workspaceID, ID: res.ID})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// A test-send that is held (here: a suspended Workspace) is rejected with 400.
func TestSiteBroadcastsTestSendHeldIs400(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	env.SuspendWorkspace(ctx, fixtures.AcmeID, time.Now())

	_, err := c.SiteEmailBroadcastsTestSend(ctx, &siteapi.SiteTestSendEmailBroadcastInput{
		Email: "qa@test.dev",
	}, siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: idStr(fixtures.BroadcastDraftID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// Mapping only: the blank-name rule itself is tested at the templates module.
func TestSiteTemplatesMapABlankNameTo400(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{Name: siteapi.NewOptName("")},
		siteapi.SiteTemplatesUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: idStr(fixtures.TemplateWelcomeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, fixtures.TemplateWelcomeName, env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID).Name)
}

func TestSiteTemplatesCreateMapsABlankNameTo400(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteTemplatesCreate(t.Context(), &siteapi.SiteCreateTemplateInput{Name: ""},
		siteapi.SiteTemplatesCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}
