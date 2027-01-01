package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Connection says where it takes a new sender (ADR 0305), and the creation of one refuses where it says
// none, as the tests of SiteIntegrationsCreate below hold.
func TestSiteConnectionsGetSaysWhereAnAccountTakesASender(t *testing.T) {
	for name, tc := range map[string]struct {
		account   int64
		channels  []siteapi.IntegrationChannel
		blockedBy siteapi.NilConnectionSenderBlocker
	}{
		"an account that sends": {
			fixtures.ConnectionAcmeSmtpID, []siteapi.IntegrationChannel{siteapi.IntegrationChannelEmail}, siteapi.NilConnectionSenderBlocker{Null: true},
		},
		"a Provider that is not available for senders": {
			fixtures.ConnectionAcmeShopifyID, []siteapi.IntegrationChannel{},
			siteapi.NewNilConnectionSenderBlocker(siteapi.ConnectionSenderBlockerProviderUnavailable),
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.AcmeID), ConnectionID: eid(tc.account)}

			account, err := john.SiteConnectionsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.channels, account.SenderChannels)
			assert.Equal(t, tc.blockedBy, account.SenderBlockedBy)
		})
	}
}

// The list answers as the page of each account does, for a paused account too.
func TestSiteConnectionsListSaysWhereAnAccountTakesASender(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteConnectionsListParams{WorkspaceID: eid(fixtures.HarborID)}

	accounts, err := owner.SiteConnectionsList(t.Context(), params)

	require.NoError(t, err)
	listed := lo.KeyBy(accounts, func(row siteapi.ConnectionResource) siteapi.EntityID { return row.ID })
	open, paused := listed[eid(fixtures.ConnectionHarborRelayID)], listed[eid(fixtures.ConnectionHarborPausedRelayID)]
	unavailable := listed[eid(fixtures.ConnectionHarborMailID)]
	assert.Equal(t, []siteapi.IntegrationChannel{siteapi.IntegrationChannelEmail}, open.SenderChannels)
	assert.True(t, open.SenderBlockedBy.Null)
	assert.Empty(t, paused.SenderChannels)
	assert.Equal(t, siteapi.NewNilConnectionSenderBlocker(siteapi.ConnectionSenderBlockerPaused), paused.SenderBlockedBy)
	assert.Empty(t, unavailable.SenderChannels)
	assert.Equal(t, siteapi.NewNilConnectionSenderBlocker(siteapi.ConnectionSenderBlockerProviderUnavailable), unavailable.SenderBlockedBy)
}

func TestSiteConnectionsPauseTakesNoMoreSenders(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsPauseParams{WorkspaceID: eid(fixtures.AcmeID), ConnectionID: eid(fixtures.ConnectionAcmeSmtpID)}

	paused, err := john.SiteConnectionsPause(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, paused.SenderChannels)
	assert.Equal(t, siteapi.NewNilConnectionSenderBlocker(siteapi.ConnectionSenderBlockerPaused), paused.SenderBlockedBy)
	stored := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionAcmeSmtpID)
	assert.True(t, stored.Paused)
}

func TestSiteIntegrationsCreateRefusesASenderOnAPausedAccount(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.HarborID)}
	form := fakeNewSenderForm(gofakeit.New(1), genericEmailSender("smtp", eid(fixtures.ConnectionHarborPausedRelayID), "letters@codebasics.dev"))

	_, err := owner.SiteIntegrationsCreate(t.Context(), form, params)

	message := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusConflict))
	assert.Contains(t, message, "paused")
}

func TestSiteIntegrationsCreateRefusesASenderOfAProviderThatSendsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSenderForm(gofakeit.New(1), genericEmailSender("shopify", eid(fixtures.ConnectionAcmeShopifyID), "news@codebasics.dev"))

	_, err := john.SiteIntegrationsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// A Provider whose manifest says one sender per account takes its sender with the account (ADR 0319).
func TestSiteConnectionsGetOfAOneSenderProviderTakesNoSecondSender(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborMailID)}

	read, err := owner.SiteConnectionsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, read.SenderChannels)
	assert.Equal(t, siteapi.NewNilConnectionSenderBlocker(siteapi.ConnectionSenderBlockerHasSender), read.SenderBlockedBy)
}

func TestSiteIntegrationsCreateRefusesASecondSenderOfAOneSenderProvider(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.HarborID)}
	form := fakeNewSenderForm(gofakeit.New(1), genericSender(eid(fixtures.ConnectionHarborMailID), siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"from": "second@example.com"}))

	_, err := owner.SiteIntegrationsCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields["config.connectionId"], "already has its sender")
	addresses := senderAddresses(accountSenders(t, env, fixtures.HarborID, fixtures.ConnectionHarborMailID))
	assert.Equal(t, []string{"hello@example.com"}, addresses, "the refusal saves nothing")
}

// A paused account takes no moved sender: it stays where it is, as it was.
func TestSiteIntegrationsSaveCredentialsRefusesAMoveToAPausedAccount(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: eid(fixtures.HarborID), IntegrationID: eid(fixtures.IntegrationHarborNewsID)}
	form := &siteapi.SiteSaveIntegrationCredentialsInput{Config: saveSMTPSettings(eid(fixtures.ConnectionHarborPausedRelayID), "letters@codebasics.dev")}

	_, err := owner.SiteIntegrationsSaveCredentials(t.Context(), form, params)

	message := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusConflict))
	assert.Contains(t, message, "paused")
	kept := accountSenders(t, env, fixtures.HarborID, fixtures.ConnectionHarborRelayID)
	assert.Equal(t, []string{"news@codebasics.dev"}, senderAddresses(kept))
}

// A sender on a paused account is edited there, and moves off it to an account that is not paused.
func TestSiteIntegrationsSaveCredentialsOfASenderOnAPausedAccount(t *testing.T) {
	for name, account := range map[string]int64{"stays": fixtures.ConnectionHarborPausedRelayID, "moves off": fixtures.ConnectionHarborRelayID} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
			params := siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: eid(fixtures.HarborID), IntegrationID: eid(fixtures.IntegrationHarborPausedNewsID)}
			form := &siteapi.SiteSaveIntegrationCredentialsInput{Config: saveSMTPSettings(eid(account), "letters@codebasics.dev")}

			saved, err := owner.SiteIntegrationsSaveCredentials(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.NewOptEntityID(eid(account)), saved.Config.OneOf.SiteGenericConfig.ConnectionID)
			assert.Equal(t, "letters@codebasics.dev", saved.Config.OneOf.SiteGenericConfig.Address)
			stored := storedSenderOf(t, env, fixtures.IntegrationHarborPausedNewsID)
			assert.Equal(t, account, stored.Connection)
			assert.Equal(t, "letters@codebasics.dev", stored.Values["from"])
		})
	}
}

func TestSiteIntegrationsUpdateRenamesASenderOnAPausedAccount(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.HarborID), IntegrationID: eid(fixtures.IntegrationHarborPausedNewsID)}
	form := &siteapi.SiteUpdateIntegrationInput{Name: siteapi.NewOptName("Renamed")}

	renamed, err := owner.SiteIntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Renamed", renamed.Name)
	stored := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationHarborPausedNewsID)
	assert.Equal(t, "Renamed", stored.Name)
}
