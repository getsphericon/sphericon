package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func firstSender(values siteapi.SiteSenderValues) siteapi.OptFirstSenderInput {
	return siteapi.NewOptFirstSenderInput(siteapi.FirstSenderInput{
		Config: siteapi.FirstSenderConfigInput{OneOf: siteapi.NewFirstSenderGenericConfigFirstSenderConfigInputSum(
			siteapi.FirstSenderGenericConfig{
				Kind: siteapi.FirstSenderGenericConfigKindGeneric, ProviderId: testhelper.FixtureSendingProviderID,
				Channel: siteapi.IntegrationChannelEmail, Values: values,
			},
		)},
	})
}

// An account of a Provider the app has never heard of is saved with its first sender in one request
// (ADR 0319, ADR 0299 as amended): a refusal of its authorization or of its sender saves nothing.
func TestSiteConnectionCreatesWithItsFirstSender(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	params := siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace}
	input := func(authorization siteapi.ConnectionSettings, sender siteapi.OptFirstSenderInput) *siteapi.SiteCreateConnectionInput {
		return &siteapi.SiteCreateConnectionInput{
			Name: "Fixture account", ProviderId: testhelper.FixtureSendingProviderID, Authorization: authorization, Sender: sender,
		}
	}
	counts := func() (connections, senders int) {
		accounts, err := owner.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceId: workspace})
		require.NoError(t, err)
		rows, err := owner.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceId: workspace})
		require.NoError(t, err)
		return len(accounts), len(rows)
	}
	accountsBefore, sendersBefore := counts()

	t.Run("a refused authorization is reported at its field and saves nothing", func(t *testing.T) {
		_, err := owner.SiteConnectionsCreate(ctx, input(siteapi.ConnectionSettings{}, firstSender(siteapi.SiteSenderValues{"from": "hello@example.com"})), params)
		problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/authorization/apiKey")
		accounts, senders := counts()
		assert.Equal(t, accountsBefore, accounts)
		assert.Equal(t, sendersBefore, senders)
	})

	t.Run("a refused sender is reported under the sender and takes the account with it", func(t *testing.T) {
		_, err := owner.SiteConnectionsCreate(ctx, input(siteapi.ConnectionSettings{"apiKey": "fixture-key"}, firstSender(siteapi.SiteSenderValues{"from": ""})), params)
		problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/sender/config/values/from")
		accounts, senders := counts()
		assert.Equal(t, accountsBefore, accounts, "no half-saved account")
		assert.Equal(t, sendersBefore, senders)
	})

	t.Run("the account and its first sender are saved together", func(t *testing.T) {
		created, err := owner.SiteConnectionsCreate(ctx, input(siteapi.ConnectionSettings{"apiKey": "fixture-key"}, firstSender(siteapi.SiteSenderValues{"from": " hello@example.com "})), params)
		require.NoError(t, err)
		accounts, senders := counts()
		assert.Equal(t, accountsBefore+1, accounts)
		assert.Equal(t, sendersBefore+1, senders)

		rows, err := owner.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceId: workspace})
		require.NoError(t, err)
		sent := lo.Filter(rows, func(row siteapi.SiteIntegrationResource, _ int) bool {
			config, ok := row.Config.OneOf.GetSiteGenericConfig()
			return ok && config.ConnectionId.Or("") == created.ID
		})
		addresses := lo.Map(sent, func(row siteapi.SiteIntegrationResource, _ int) string {
			config, _ := row.Config.OneOf.GetSiteGenericConfig()
			return row.Provider + " " + config.Address
		})
		assert.Equal(t, []string{testhelper.FixtureSendingProviderID + " hello@example.com"}, addresses,
			"the sender sends through the account the request created")
	})

	t.Run("an account of a sending Provider with no sender is refused at the sender", func(t *testing.T) {
		_, err := owner.SiteConnectionsCreate(ctx, input(siteapi.ConnectionSettings{"apiKey": "fixture-key"}, siteapi.OptFirstSenderInput{}), params)
		problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/sender")
		accounts, _ := counts()
		assert.Equal(t, accountsBefore+1, accounts, "only the account of the earlier subtest is there")
	})
}

// The access of an account that is not saved lists the choices of its second step, and nothing is stored.
func TestSiteConnectionPreviewSenderOptionsStoresNothing(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	before, err := owner.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceId: workspace})
	require.NoError(t, err)

	// The made-up Provider lists no options: the refusal is the app's, not a stored account's.
	_, err = owner.SiteConnectionsPreviewSenderOptions(ctx, &siteapi.PreviewSenderOptionsInput{
		ProviderId: testhelper.FixtureSendingProviderID, Authorization: siteapi.ConnectionSettings{}, Lookup: siteapi.ConnectionOptionsInput{},
	}, siteapi.SiteConnectionsPreviewSenderOptionsParams{WorkspaceId: workspace})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/authorization/apiKey", "the access is checked as a save would")

	after, err := owner.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceId: workspace})
	require.NoError(t, err)
	assert.Equal(t, before, after)
}

// firstSenderOf is the first sender of the Provider on the Channel with the values.
func firstSenderOf(provider string, channel siteapi.IntegrationChannel, values siteapi.SiteSenderValues) siteapi.OptFirstSenderInput {
	return siteapi.NewOptFirstSenderInput(siteapi.FirstSenderInput{
		Config: siteapi.FirstSenderConfigInput{OneOf: siteapi.NewFirstSenderGenericConfigFirstSenderConfigInputSum(
			siteapi.FirstSenderGenericConfig{Kind: siteapi.FirstSenderGenericConfigKindGeneric, ProviderId: provider, Channel: channel, Values: values},
		)},
	})
}

func telegramFirstSender() siteapi.OptFirstSenderInput {
	return firstSenderOf(testhelper.FixtureSendingProviderID, siteapi.IntegrationChannelTelegram, siteapi.SiteSenderValues{"chat": "fixture-chat"})
}

// A Provider whose manifest says one sender per account takes its sender with the account, and the
// server refuses a second one on that account (ADR 0319).
func TestSiteAccountOfAOneSenderProviderTakesNoSecondSender(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	// test writes: an account with its first sender is the precondition of the refusal.
	account, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		Name: "One sender", ProviderId: testhelper.FixtureSendingProviderID,
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key"}, Sender: firstSender(siteapi.SiteSenderValues{"from": "first@example.com"}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	sendersOf := func() int {
		rows, err := owner.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceId: workspace})
		require.NoError(t, err)
		return len(lo.Filter(rows, func(row siteapi.SiteIntegrationResource, _ int) bool {
			return row.Provider == testhelper.FixtureSendingProviderID
		}))
	}
	require.Equal(t, 1, sendersOf())

	// test writes: the second sender is the operation under test.
	_, err = owner.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			genericSender(account.ID, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"from": "second@example.com"}),
		)},
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/config/connectionId")
	assert.Equal(t, 1, sendersOf(), "the refusal saves nothing")
}

// The server decides what needs a Member's attention, so the console does not: a sender with an
// unfinished setup step reports it, on the sender and on its account, and a healthy one does not.
func TestSiteSenderAndAccountReportWhatNeedsAttention(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	account := func(name string, sender siteapi.OptFirstSenderInput) siteapi.EntityId {
		// test writes: an account with its first sender is the fixture of the attention it reports.
		created, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
			Name: siteapi.Name(name), ProviderId: testhelper.FixtureSendingProviderID,
			Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key"}, Sender: sender,
		}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
		require.NoError(t, err)
		return created.ID
	}
	unfinished := account("Email without notifications", firstSender(siteapi.SiteSenderValues{"from": "hello@example.com"}))
	healthy := account("Telegram bot", telegramFirstSender())

	rows, err := owner.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceId: workspace})
	require.NoError(t, err)
	attention := func(channel siteapi.IntegrationChannel) bool {
		row, ok := lo.Find(rows, func(row siteapi.SiteIntegrationResource) bool {
			return row.Provider == testhelper.FixtureSendingProviderID && row.Channel == channel
		})
		require.True(t, ok)
		return row.NeedsAttention
	}
	assert.True(t, attention(siteapi.IntegrationChannelEmail), "an email sender with no Inbound adapter and an unverified sending domain")
	assert.False(t, attention(siteapi.IntegrationChannelTelegram), "a sender with nothing left to set up")

	details := func(id siteapi.EntityId) bool {
		got, err := owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceId: workspace, ConnectionId: id})
		require.NoError(t, err)
		return got.NeedsAttention
	}
	assert.True(t, details(unfinished))
	assert.False(t, details(healthy))
}
