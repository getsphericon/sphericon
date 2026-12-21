package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The check calls the adapter of a Provider the app has never heard of the way it calls any other,
// and reports what it found as a code and the property it concerns (ADR 0319).
func TestSiteConnectionCheckReportsAMadeUpProvidersWarningAsACodeAndProperty(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	// test writes: an account of the made-up Provider with a key the check warns of, and one without.
	create := func(name, key string) siteapi.EntityId {
		created, err := owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
			ProviderId: testhelper.FixtureSendingProviderID, Name: siteapi.Name(name),
			Authorization: siteapi.ConnectionSettings{"apiKey": key},
			Sender:        firstSender(siteapi.SiteSenderValues{"from": "checked@example.com"}),
		}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
		require.NoError(t, err)
		return created.ID
	}
	check := func(id siteapi.EntityId) *siteapi.ConnectionCheck {
		report, err := owner.SiteConnectionsCheck(t.Context(), siteapi.SiteConnectionsCheckParams{WorkspaceId: workspace, ConnectionId: id})
		require.NoError(t, err)
		return report
	}

	warned := check(create("Warned account", testhelper.FixtureWarningAPIKey))
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, warned.Access)
	assert.Equal(t, []siteapi.SenderWarning{{Code: siteapi.SenderWarningCodeSettingNotFound, Property: "apiKey"}}, warned.Warnings)
	assert.Contains(t, warned.Features, siteapi.ConnectionFeatureCheck{
		Capability: siteapi.ProviderCapabilityEmailSend, Availability: siteapi.ConnectionCheckStateAvailable,
	})

	clean := check(create("Clean account", "plain-key"))
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, clean.Access)
	assert.Empty(t, clean.Warnings)
}
