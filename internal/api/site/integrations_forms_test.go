package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// The credentials stay with the Connection: a sender shows its own settings alone.
func TestSiteIntegrationsGetShowsNoCredentials(t *testing.T) {
	for name, tc := range map[string]struct {
		id     int64
		values siteapi.SiteSenderValues
	}{
		"a relay with a login": {fixtures.IntegrationAcmeSmtpLoginID, siteapi.SiteSenderValues{"from": "sender@acme.test"}},
		"an SES account":       {fixtures.IntegrationAcmeSesID, siteapi.SiteSenderValues{"from": "hello@codebasics.dev"}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteIntegrationsGetParams{WorkspaceID: eid(fixtures.AcmeID), IntegrationID: eid(tc.id)}

			sender, err := john.SiteIntegrationsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.values, sender.Config.OneOf.SiteGenericConfig.Values)
		})
	}
}

func TestSiteIntegrationsCreateNamesAnUnnamedSenderByItsAddress(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := &siteapi.SiteCreateIntegrationInput{Config: emailSenderInput("smtp", eid(fixtures.ConnectionCourierSmtpID), "unnamed@mail.courier.test")}

	created, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "unnamed@mail.courier.test", created.Name)
	stored, err := env.Unscoped.Integration.Get(t.Context(), testhelper.Key(created.ID))
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.CourierID), stored.WorkspaceID)
	assert.Equal(t, new(int64(fixtures.ConnectionCourierSmtpID)), stored.ConnectionID)
	assert.Equal(t, "unnamed@mail.courier.test", stored.Name)
}

// The first Integration of a Channel is the Channel's default: Papermill has no SMS sender.
func TestSiteIntegrationsCreateMakesTheFirstOfAChannelTheDefault(t *testing.T) {
	env := testhelper.Setup(t)
	pam := env.SiteActor(t, fixtures.PapermillOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.PapermillID)}
	form := fakeIntegrationChannelForm(gofakeit.New(1), "vonage", siteapi.IntegrationChannelSMS, fixtures.ConnectionPapermillVonageID, siteapi.SiteSenderValues{"from": "Papermill"})

	created, err := pam.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, created.IsDefault)
	stored, err := env.Unscoped.Integration.Get(t.Context(), testhelper.Key(created.ID))
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.PapermillID), stored.WorkspaceID)
	assert.Equal(t, new(int64(fixtures.ConnectionPapermillVonageID)), stored.ConnectionID)
	assert.Equal(t, channels.SMS, stored.Channel)
	assert.True(t, stored.IsDefault)
}
