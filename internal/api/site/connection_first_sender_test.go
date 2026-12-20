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

	t.Run("an account with no sender is refused at the sender and saves nothing", func(t *testing.T) {
		accounts, senders := counts()
		_, err := owner.SiteConnectionsCreate(ctx, input(siteapi.ConnectionSettings{"apiKey": "fixture-key"}, siteapi.OptFirstSenderInput{}), params)
		problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/sender")
		afterAccounts, afterSenders := counts()
		assert.Equal(t, accounts, afterAccounts)
		assert.Equal(t, senders, afterSenders)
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
