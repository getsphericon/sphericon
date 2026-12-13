package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The site list returns the workspace's transactional sends, scoped to the
// workspace and never leaking another tenant's rows.
func TestSiteTransactionalEmailsList(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// acme's own transactional sends come from the fixtures; Globex's is the cross-tenant negative case.

	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	res, err := c.SiteTransactionalEmailsList(ctx, siteapi.SiteTransactionalEmailsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	page := res
	require.NotEmpty(t, page.Items, "acme has seeded transactional sends")
	for _, it := range page.Items {
		assert.NotEqual(t, fixtures.ContactGlobexEmail, it.Destination, "cross-workspace row leaked")
	}
}

func TestSiteTransactionalEmailsFilterByRecipientAndOutcome(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTransactionalEmailsListParams{
		WorkspaceId:   testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		Search:        siteapi.NewOptString("ETHAN.DATA"),
		DeliveryState: []siteapi.SiteTransactionalEmailDeliveryState{siteapi.SiteTransactionalEmailDeliveryStateSuppressed},
	}
	res, err := c.SiteTransactionalEmailsList(t.Context(), params)
	require.NoError(t, err)
	emailIDs := lo.Map(res.Items, func(item siteapi.SiteTransactionalEmailResource, _ int) siteapi.EntityId { return item.ID })
	require.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.OutboundMessageSkippedID)}, emailIDs)
	assert.Equal(t, siteapi.SiteTransactionalEmailDeliveryStateSuppressed, res.Items[0].DeliveryState)
	assert.Equal(t, fixtures.OutboundMessageSkippedDestination, res.Items[0].Destination)
	params.DeliveryState = []siteapi.SiteTransactionalEmailDeliveryState{siteapi.SiteTransactionalEmailDeliveryStateSent}
	res, err = c.SiteTransactionalEmailsList(t.Context(), params)
	require.NoError(t, err)
	assert.Empty(t, res.Items)
}

// The list requires a valid JWT like the rest of the site API.
func TestSiteTransactionalEmailsRequireAuth(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)

	_, err := c.SiteTransactionalEmailsList(t.Context(), siteapi.SiteTransactionalEmailsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.Error(t, err)
}
