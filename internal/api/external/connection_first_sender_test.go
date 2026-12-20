package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An account of a Provider the app has never heard of is saved with its first sender in one request
// (ADR 0319): a refusal of its sender saves nothing, and an account of a Provider that sends needs one.
func TestExternalConnectionCreatesWithItsFirstSender(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	ctx := t.Context()
	input := func(sender externalapi.OptConnectionFirstSenderInput) *externalapi.CreateConnectionInput {
		return &externalapi.CreateConnectionInput{
			Name: "Fixture account", ProviderId: testhelper.FixtureSendingProviderID,
			Authorization: externalapi.ConnectionSettings{"apiKey": "fixture-key"}, Sender: sender,
		}
	}
	counts := func() (connections, senders int) {
		accounts, err := c.ConnectionsList(ctx, externalapi.ConnectionsListParams{})
		require.NoError(t, err)
		rows, err := c.IntegrationsList(ctx, externalapi.IntegrationsListParams{})
		require.NoError(t, err)
		return len(accounts.Items), len(rows.Items)
	}
	accountsBefore, sendersBefore := counts()

	t.Run("a refused sender is reported under the sender and takes the account with it", func(t *testing.T) {
		_, err := c.ConnectionsCreate(ctx, input(firstSenderOf(testhelper.FixtureSendingProviderID, externalapi.IntegrationChannelEmail, externalapi.SenderValues{"from": ""})), externalapi.ConnectionsCreateParams{})
		problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/sender/config/values/from")
		accounts, senders := counts()
		assert.Equal(t, accountsBefore, accounts, "no half-saved account")
		assert.Equal(t, sendersBefore, senders)
	})

	t.Run("the account and its first sender are saved together", func(t *testing.T) {
		created, err := c.ConnectionsCreate(ctx, input(firstSenderOf(testhelper.FixtureSendingProviderID, externalapi.IntegrationChannelEmail, externalapi.SenderValues{"from": "hello@example.com"})), externalapi.ConnectionsCreateParams{})
		require.NoError(t, err)
		accounts, senders := counts()
		assert.Equal(t, accountsBefore+1, accounts)
		assert.Equal(t, sendersBefore+1, senders)

		rows, err := c.IntegrationsList(ctx, externalapi.IntegrationsListParams{})
		require.NoError(t, err)
		sent := lo.Filter(rows.Items, func(row externalapi.IntegrationResource, _ int) bool {
			config, ok := row.Config.OneOf.GetGenericConfig()
			return ok && config.ConnectionId.Or("") == created.Response.ID
		})
		assert.Equal(t, []string{"First sender"}, lo.Map(sent, func(row externalapi.IntegrationResource, _ int) string { return string(row.Name) }), "the sender sends through the account the request created")
	})

	t.Run("an account of a sending Provider with no sender is refused at the sender", func(t *testing.T) {
		_, err := c.ConnectionsCreate(ctx, input(externalapi.OptConnectionFirstSenderInput{}), externalapi.ConnectionsCreateParams{})
		problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/sender")
		accounts, _ := counts()
		assert.Equal(t, accountsBefore+1, accounts, "only the account of the earlier subtest is there")
	})
}
