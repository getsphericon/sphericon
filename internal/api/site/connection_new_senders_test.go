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

// offeredSenders is where the Connection says a sender can be added now, read from its page and
// from the list, which answer alike: the Channels, or why on none.
func offeredSenders(t *testing.T, c *siteapi.Client, id siteapi.EntityID) ([]siteapi.IntegrationChannel, siteapi.ConnectionSenderBlocker) {
	t.Helper()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	got, err := c.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: workspace, ConnectionID: id})
	require.NoError(t, err)
	all, err := c.SiteConnectionsList(t.Context(), siteapi.SiteConnectionsListParams{WorkspaceID: workspace})
	require.NoError(t, err)
	listed, ok := lo.Find(all, func(row siteapi.ConnectionResource) bool { return row.ID == id })
	require.True(t, ok)
	assert.Equal(t, got.SenderChannels, listed.SenderChannels)
	assert.Equal(t, got.SenderBlockedBy, listed.SenderBlockedBy)
	return got.SenderChannels, got.SenderBlockedBy.Or("")
}

// refusedSender asserts that the creation of the sender is refused with the status, in words that
// hold reason.
func refusedSender(t *testing.T, c *siteapi.Client, config siteapi.SiteCreateIntegrationConfigInput, status int, reason string) {
	t.Helper()
	// test writes: the refused sender is the operation under test.
	_, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{Config: config},
		siteapi.SiteIntegrationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	problem := testhelper.SiteRefusal(t, err, status)
	said := testhelper.SiteMessage(problem)
	assert.Contains(t, said, reason)
}

// The Connection says where it takes a new sender, and the creation of one refuses where it says
// none (ADR 0305).
func TestSiteConnectionSaysWhereItTakesASender(t *testing.T) {
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	t.Run("an account takes one on its Provider's Channels until it is paused", func(t *testing.T) {
		env := testhelper.Setup(t)
		owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
		smtp := testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeSmtpID)

		channels, blockedBy := offeredSenders(t, owner, smtp)
		assert.Equal(t, []siteapi.IntegrationChannel{siteapi.IntegrationChannelEmail}, channels)
		assert.Empty(t, blockedBy)

		// test writes: the pause is what the answer and the refusal are about.
		paused, err := owner.SiteConnectionsPause(t.Context(), siteapi.SiteConnectionsPauseParams{WorkspaceID: workspace, ConnectionID: smtp})
		require.NoError(t, err)
		assert.Empty(t, paused.SenderChannels)
		channels, blockedBy = offeredSenders(t, owner, smtp)
		assert.Empty(t, channels)
		assert.Equal(t, siteapi.ConnectionSenderBlockerPaused, blockedBy)
		refusedSender(t, owner, smtpSenderInput(smtp, "news@codebasics.dev"), http.StatusConflict, "paused")
	})

	t.Run("an account of a one-sender Provider that has its sender takes no other", func(t *testing.T) {
		env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
		owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
		// test writes: an account with its first sender is the precondition of the answer.
		account, err := owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
			Name: "One sender", ProviderID: testhelper.FixtureSendingProviderID,
			Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key"}, Sender: firstSender(siteapi.SiteSenderValues{"from": "first@example.com"}),
		}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
		require.NoError(t, err)
		assert.Empty(t, account.SenderChannels)

		channels, blockedBy := offeredSenders(t, owner, account.ID)
		assert.Empty(t, channels)
		assert.Equal(t, siteapi.ConnectionSenderBlockerHasSender, blockedBy)
		refusedSender(t, owner, siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			genericSender(account.ID, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"from": "second@example.com"}),
		)}, http.StatusBadRequest, "already has its sender")
	})

	t.Run("an account of a Provider that is not available for senders takes none", func(t *testing.T) {
		env := testhelper.Setup(t)
		owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
		store := testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeShopifyID)

		channels, blockedBy := offeredSenders(t, owner, store)
		assert.Empty(t, channels)
		assert.Equal(t, siteapi.ConnectionSenderBlockerProviderUnavailable, blockedBy)
		_, err := owner.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{Config: emailSenderInput("shopify", store, "news@codebasics.dev")},
			siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspace})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	})
}
