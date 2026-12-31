package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestSiteWebhooksCRUD(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	// Invalid URL is rejected.
	_, err := c.SiteWebhooksCreate(ctx, &siteapi.CreateWebhookInput{URL: "not-a-url"},
		siteapi.SiteWebhooksCreateParams{WorkspaceID: workspaceID})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	// Create with an event filter.
	created, err := c.SiteWebhooksCreate(ctx, &siteapi.CreateWebhookInput{
		URL:        "https://example.com/hook",
		EventTypes: []siteapi.WebhookEventSelectionInput{testhelper.SiteSystemWebhook(systemevent.ContactCreated)},
	}, siteapi.SiteWebhooksCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	res := created
	assert.Equal(t, "https://example.com/hook", res.URL)
	require.NotEmpty(t, res.EventTypes)
	selection, ok := res.EventTypes[0].OneOf.GetSystemEventSelection()
	require.True(t, ok)
	assert.Equal(t, siteapi.SystemEventActionContactCreated, selection.Action)
	assert.True(t, res.Enabled)
	assert.NotEmpty(t, res.Secret, "signing secret is returned for verification")

	// Fetch it back by id (selection by key).
	gotRes, err := c.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceID: workspaceID, WebhookID: res.ID})
	require.NoError(t, err)
	assert.Equal(t, res.ID, gotRes.ID)

	// Update: disable and broaden to all events.
	updRes, err := c.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{
		Enabled:    siteapi.NewOptBool(false),
		EventTypes: []siteapi.WebhookEventSelectionInput{},
	}, siteapi.SiteWebhooksUpdateParams{WorkspaceID: workspaceID, WebhookID: res.ID})
	require.NoError(t, err)
	assert.False(t, updRes.Enabled)
	assert.Empty(t, updRes.EventTypes)
	assert.Equal(t, res.Secret, updRes.Secret, "secret is stable across updates")

	// Delete; a fetch by id then resolves to 404.
	err = c.SiteWebhooksDelete(ctx, siteapi.SiteWebhooksDeleteParams{WorkspaceID: workspaceID, WebhookID: res.ID})
	require.NoError(t, err)

	_, err = c.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceID: workspaceID, WebhookID: res.ID})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// The frontend sends an endpoint's URL as typed: the server trims it on a create and on an update
// (ADR 0206).
func TestSiteWebhooksTakeTheURLAsTyped(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	created, err := c.SiteWebhooksCreate(ctx, &siteapi.CreateWebhookInput{URL: "  https://example.com/hook  "},
		siteapi.SiteWebhooksCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	assert.Equal(t, "https://example.com/hook", created.URL)

	updated, err := c.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{URL: siteapi.NewOptString(" https://example.com/other\t")},
		siteapi.SiteWebhooksUpdateParams{WorkspaceID: workspaceID, WebhookID: created.ID})
	require.NoError(t, err)
	assert.Equal(t, "https://example.com/other", updated.URL)
}
