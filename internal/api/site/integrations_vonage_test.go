package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Provider that takes many senders on one account adds a second one beside the default.
func TestSiteVonageSendersShareAConnectionAndKeepTheFirstDefault(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationChannelForm(gofakeit.New(1), "vonage", siteapi.IntegrationChannelSMS, fixtures.ConnectionCourierVonageID, siteapi.SiteSenderValues{"from": "CourierOps"})
	form.Enabled = siteapi.NewOptBool(false)

	created, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.False(t, created.IsDefault)
	assert.False(t, created.Enabled)
	senders := integrationsOn(t, env, fixtures.ConnectionCourierVonageID)
	assert.ElementsMatch(t, []int64{fixtures.IntegrationCourierVonageID, testhelper.Key(created.ID)}, senders)
	first, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierVonageID)
	require.NoError(t, err)
	assert.True(t, first.IsDefault)
}
