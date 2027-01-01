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

func TestSiteWebhooksGetShowsTheFailureState(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksGetParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookCodebasicsFailingID)}

	failing, err := john.SiteWebhooksGet(t.Context(), params)

	require.NoError(t, err)
	failure, ok := failing.Failure.Get()
	require.True(t, ok)
	assert.Equal(t, siteapi.WebhookErrorKindHTTPStatus, failure.Kind)
	assert.Equal(t, siteapi.NewOptInt32(503), failure.Status)
	assert.Equal(t, int32(7), failure.ConsecutiveFailures)
	span := time.Time(failure.LastFailureAt).Sub(time.Time(failure.Since))
	assert.Equal(t, 24*time.Hour, span)
	assert.True(t, failing.Enabled)
}

func TestSiteWebhooksGetShowsNoFailureOfAHealthyEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksGetParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookCodebasicsID)}

	healthy, err := john.SiteWebhooksGet(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, healthy.Failure.IsSet())
	assert.False(t, healthy.DisabledReason.IsSet())
	assert.False(t, healthy.DisabledAt.IsSet())
}

func TestSiteWebhooksGetShowsWhyAnEndpointIsOff(t *testing.T) {
	for name, tc := range map[string]struct {
		webhookID int64
		reason    siteapi.WebhookDisabledReason
	}{
		"the receiver answered that it is gone": {fixtures.WebhookCodebasicsGoneID, siteapi.WebhookDisabledReasonGone},
		"the owner turned it off":               {fixtures.WebhookCodebasicsDisabledID, siteapi.WebhookDisabledReasonOwner},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteWebhooksGetParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(tc.webhookID)}

			endpoint, err := john.SiteWebhooksGet(t.Context(), params)

			require.NoError(t, err)
			assert.False(t, endpoint.Enabled)
			assert.Equal(t, siteapi.NewOptWebhookDisabledReason(tc.reason), endpoint.DisabledReason)
			stored := env.Unscoped.WebhookEndpoint.GetX(t.Context(), tc.webhookID)
			assert.True(t, stored.DisabledAt.Equal(time.Time(endpoint.DisabledAt.Value)), "when it turned off is shown")
		})
	}
}
