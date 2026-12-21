package site_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteWebhooksShowTheFailureState(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	failing, err := c.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: testhelper.EID[siteapi.EntityID](fixtures.WebhookCodebasicsFailingID)})
	require.NoError(t, err)
	res := failing
	f, has := res.Failure.Get()
	require.True(t, has)
	assert.Equal(t, siteapi.WebhookErrorKindHTTPStatus, f.Kind)
	assert.Equal(t, int32(503), f.Status.Value)
	assert.Equal(t, int32(7), f.ConsecutiveFailures)
	assert.True(t, time.Time(f.Since).Before(time.Time(f.LastFailureAt)))

	healthy, err := c.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: testhelper.EID[siteapi.EntityID](fixtures.WebhookCodebasicsID)})
	require.NoError(t, err)
	assert.False(t, healthy.Failure.IsSet())
}

func TestSiteWebhooksShowWhyAnEndpointTurnedItselfOff(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	gone, err := c.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: testhelper.EID[siteapi.EntityID](fixtures.WebhookCodebasicsGoneID)})
	require.NoError(t, err)
	res := gone
	assert.False(t, res.Enabled)
	assert.Equal(t, siteapi.WebhookDisabledReasonGone, res.DisabledReason.Value)
	assert.True(t, res.DisabledAt.IsSet(), "when it turned off is shown")

	byOwner, err := c.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: testhelper.EID[siteapi.EntityID](fixtures.WebhookCodebasicsDisabledID)})
	require.NoError(t, err)
	ownerRes := byOwner
	assert.Equal(t, siteapi.WebhookDisabledReasonOwner, ownerRes.DisabledReason.Value)
	assert.True(t, ownerRes.DisabledAt.IsSet())

	healthy, err := c.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: testhelper.EID[siteapi.EntityID](fixtures.WebhookCodebasicsID)})
	require.NoError(t, err)
	assert.False(t, healthy.DisabledReason.IsSet())
	assert.False(t, healthy.DisabledAt.IsSet())
}
