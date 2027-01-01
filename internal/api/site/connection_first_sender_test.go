package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func firstSender(values siteapi.SiteSenderValues) siteapi.OptFirstSenderInput {
	return siteapi.NewOptFirstSenderInput(siteapi.FirstSenderInput{
		Config: siteapi.FirstSenderConfigInput{OneOf: siteapi.NewFirstSenderGenericConfigFirstSenderConfigInputSum(
			siteapi.FirstSenderGenericConfig{
				Kind: siteapi.FirstSenderGenericConfigKindGeneric, ProviderID: testhelper.FixtureSendingProviderID,
				Channel: siteapi.IntegrationChannelEmail, Values: values,
			},
		)},
	})
}

// firstSenderOf is the first sender of the Provider on the Channel with the values.
func firstSenderOf(provider string, channel siteapi.IntegrationChannel, values siteapi.SiteSenderValues) siteapi.OptFirstSenderInput {
	return siteapi.NewOptFirstSenderInput(siteapi.FirstSenderInput{
		Config: siteapi.FirstSenderConfigInput{OneOf: siteapi.NewFirstSenderGenericConfigFirstSenderConfigInputSum(
			siteapi.FirstSenderGenericConfig{Kind: siteapi.FirstSenderGenericConfigKindGeneric, ProviderID: provider, Channel: channel, Values: values},
		)},
	})
}

// An account of a Provider the app has never heard of is saved with its first sender in one request
// (ADR 0298, ADR 0319).
func TestSiteConnectionsCreateSavesTheFirstSender(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewFixtureConnectionForm(gofakeit.New(1))
	form.Sender = firstSender(siteapi.SiteSenderValues{"from": " hello@example.com "})

	created, err := john.SiteConnectionsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.Name, created.Name)
	addresses := lo.Map(accountSenders(t, env, fixtures.AcmeID, testhelper.Key(created.ID)), func(sender integrations.View, _ int) string {
		return string(sender.ProviderID) + " " + sender.Config.Generic.Address
	})
	assert.Equal(t, []string{"fixture-sender hello@example.com"}, addresses, "the sender sends through the account the request created")
}

// A refusal of the authorization or of the sender is reported at its field and saves neither.
func TestSiteConnectionsCreateRefusedSavesNeitherTheAccountNorItsSender(t *testing.T) {
	for name, tc := range map[string]struct {
		authorization siteapi.ConnectionAuthorizationInput
		sender        siteapi.OptFirstSenderInput
		field         string
	}{
		"the authorization": {testhelper.SiteAccess(nil, nil), firstSender(siteapi.SiteSenderValues{"from": "hello@example.com"}), "authorization.secrets.apiKey"},
		"the sender":        {testhelper.SiteAccess(nil, map[string]string{"apiKey": "fixture-key"}), firstSender(siteapi.SiteSenderValues{"from": ""}), "sender.config.values.from"},
		"no sender":         {testhelper.SiteAccess(nil, map[string]string{"apiKey": "fixture-key"}), siteapi.OptFirstSenderInput{}, "sender"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewFixtureConnectionForm(gofakeit.New(1))
			form.Authorization, form.Sender = tc.authorization, tc.sender

			_, err := john.SiteConnectionsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields, tc.field)
			accounts := accountsNamed(t, env, fixtures.AcmeID, string(form.Name))
			assert.Empty(t, accounts)
			senders := env.Unscoped.Integration.Query().
				Where(integration.WorkspaceID(fixtures.AcmeID), integration.HasConnectionWith(connection.ProviderID(testhelper.FixtureSendingProviderID))).
				IDsX(t.Context())
			assert.Empty(t, senders)
		})
	}
}

// The access of an account that is not saved lists the choices of its second step, checked as a save would
// check it.
func TestSiteConnectionsPreviewSenderOptionsChecksTheAccess(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsPreviewSenderOptionsParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.PreviewSenderOptionsInput{
		ProviderID: testhelper.FixtureSendingProviderID, Authorization: testhelper.SiteAccess(nil, nil),
		Lookup: siteapi.ConnectionOptionsInput{Channel: siteapi.IntegrationChannelEmail, Field: "from"},
	}

	_, err := john.SiteConnectionsPreviewSenderOptions(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields, "authorization.secrets.apiKey")
	saved := env.Unscoped.Connection.Query().
		Where(connection.WorkspaceID(fixtures.AcmeID), connection.ProviderID(testhelper.FixtureSendingProviderID)).IDsX(t.Context())
	assert.Empty(t, saved)
}

// The server decides what needs a Member's attention, so the frontend does not: an email sender with no
// Inbound adapter and an unverified Sending domain has an unfinished setup step, a Telegram sender has none.
func TestSiteIntegrationsListReportsTheSenderThatNeedsAttention(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteIntegrationsListParams{WorkspaceID: eid(fixtures.HarborID)}

	senders, err := owner.SiteIntegrationsList(t.Context(), params)

	require.NoError(t, err)
	attention := lo.SliceToMap(senders, func(sender siteapi.SiteIntegrationResource) (siteapi.EntityID, bool) {
		return sender.ID, sender.NeedsAttention
	})
	unfinished, healthy := eid(fixtures.IntegrationHarborMailID), eid(fixtures.IntegrationHarborChatID)
	assert.Equal(t, map[siteapi.EntityID]bool{unfinished: true, healthy: false}, lo.PickByKeys(attention, []siteapi.EntityID{unfinished, healthy}))
}

// What one sender lacks is not its account's: an account with nothing wrong of its own reads as working.
func TestSiteConnectionsListKeepsASendersAttentionFromItsAccount(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteConnectionsListParams{WorkspaceID: eid(fixtures.HarborID)}

	accounts, err := owner.SiteConnectionsList(t.Context(), params)

	require.NoError(t, err)
	statuses := connectionStatuses(accounts)
	assert.Equal(t, siteapi.ConnectionStatusWorking, statuses[eid(fixtures.ConnectionHarborMailID)])
	assert.Equal(t, siteapi.ConnectionStatusWorking, statuses[eid(fixtures.ConnectionHarborChatID)])
}
