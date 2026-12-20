package external_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestExternalWebhooksShowTheFailureState(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead)

	got, err := c.WebhooksGet(t.Context(), externalapi.WebhooksGetParams{WebhookId: entityIDString(fixtures.WebhookCodebasicsFailingID)})
	require.NoError(t, err)
	hook := got
	f, has := hook.Response.Failure.Get()
	require.True(t, has)
	assert.Equal(t, externalapi.WebhookErrorKindHTTPStatus, f.Kind)
	assert.Equal(t, int32(503), f.Status.Value)
	assert.Equal(t, int32(7), f.ConsecutiveFailures)
}

func TestExternalWebhooksShowWhyAnEndpointTurnedItselfOff(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead)

	got, err := c.WebhooksGet(t.Context(), externalapi.WebhooksGetParams{WebhookId: entityIDString(fixtures.WebhookCodebasicsGoneID)})
	require.NoError(t, err)
	hook := got
	assert.False(t, hook.Response.Enabled)
	assert.Equal(t, externalapi.WebhookDisabledReasonGone, hook.Response.DisabledReason.Value)
}
