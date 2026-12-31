package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
)

// A Contact a Member creates, edits and erases in the frontend is counted under the manual origin.
func TestContactWritesOfTheFrontendAreCountedUnderTheManualOrigin(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	created, err := c.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString("console-person@example.com")}, siteapi.SiteContactsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	body := testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(created.ID), func(in *siteapi.SiteUpdateContactInput) { in.LastName = "Edited" })
	_, err = c.SiteContactsUpdate(ctx, body, siteapi.SiteContactsUpdateParams{WorkspaceID: workspace, ContactID: created.ID})
	require.NoError(t, err)
	require.NoError(t, c.SiteContactsDelete(ctx, siteapi.SiteContactsDeleteParams{WorkspaceID: workspace, ContactID: created.ID}))

	value := metricstest.ScrapeMetrics(t).Reader(t)
	for _, op := range []string{"created", "updated", "erased"} {
		assert.InDelta(t, 1, value("contacts_writes_total", map[string]string{"op": op, "origin": "manual"}), 0, op)
	}
	assert.Zero(t, value("contacts_writes_total", map[string]string{"op": "erased", "origin": "api"}))
}
