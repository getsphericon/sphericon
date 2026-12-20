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

// A Contact a Member creates, edits and erases in the console is counted under the manual origin.
func TestContactWritesOfTheConsoleAreCountedUnderTheManualOrigin(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

	created, err := c.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString("console-person@example.com")}, siteapi.SiteContactsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	body := testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(created.ID), func(in *siteapi.SiteUpdateContactInput) { in.LastName = "Edited" })
	_, err = c.SiteContactsUpdate(ctx, body, siteapi.SiteContactsUpdateParams{WorkspaceId: workspace, ContactId: created.ID})
	require.NoError(t, err)
	require.NoError(t, c.SiteContactsDelete(ctx, siteapi.SiteContactsDeleteParams{WorkspaceId: workspace, ContactId: created.ID}))

	value := metricstest.ScrapeMetrics(t).Reader(t)
	for _, op := range []string{"created", "updated", "erased"} {
		assert.InDelta(t, 1, value("contacts_writes_total", map[string]string{"op": op, "origin": "manual"}), 0, op)
	}
	assert.Zero(t, value("contacts_writes_total", map[string]string{"op": "erased", "origin": "api"}))
}
