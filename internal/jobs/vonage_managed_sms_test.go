package jobs_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
)

func TestVonageBroadcastKeepsManagedAttributionAfterDefaultChanges(t *testing.T) {
	for _, tc := range []struct {
		name    string
		managed bool
		key     string
		from    string
	}{
		{name: "managed default", managed: true, key: "managed-key", from: "Lacuna"},
		{name: "workspace override", key: "workspace-key", from: "LacunaOps"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const providerMessageID = "693d3144-8ba9-439c-af76-8d8da86e0552"
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				user, _, ok := r.BasicAuth()
				assert.True(t, ok)
				assert.Equal(t, tc.key, user)
				var payload struct {
					From string `json:"from"`
				}
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
				assert.Equal(t, tc.from, payload.From)
				w.WriteHeader(http.StatusAccepted)
				assert.NoError(t, json.NewEncoder(w).Encode(map[string]string{"message_uuid": providerMessageID}))
			}))
			t.Cleanup(server.Close)
			executor := providerexec.NewRegistry()
			require.NoError(t, executor.Register(vonage.New(vonageClient(server), server.URL)))
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
			ctx := t.Context()
			actor := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
			workspace := testhelper.EID[siteapi.EntityId](fixtures.LacunaID)
			// test writes: provision a managed default and authorize a Workspace's explicit override.
			primary, override := provisionVonageBroadcastSenders(t, env, actor, workspace)
			route := lo.Ternary(tc.managed, primary, override)
			selection := lo.Ternary(tc.managed, siteapi.NilEntityId{Null: true}, siteapi.NewNilEntityId(override.ID))
			broadcastID := int64(fixtures.BroadcastLacunaSmsLinksID)
			draft := testhelper.SiteSMSEdit(ctx, t, actor, fixtures.LacunaID, broadcastID, func(in *siteapi.SiteUpdateSmsBroadcastInput) {
				in.IntegrationId = selection
			})
			// test writes: choose the Vonage route and send the fixture Broadcast through its workers.
			saved, err := actor.SiteSmsBroadcastsUpdate(ctx, draft, siteapi.SiteSmsBroadcastsUpdateParams{WorkspaceId: workspace, ID: testhelper.EID[siteapi.EntityId](broadcastID)})
			require.NoError(t, err)
			// test writes: exercise the selected managed or Workspace route in Broadcast delivery.
			_, err = actor.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: saved.Revision},
				siteapi.SiteBroadcastsSendParams{WorkspaceId: workspace, ID: saved.ID})
			require.NoError(t, err)
			err = env.TryDeliverQueuedBroadcasts(t)
			require.NoError(t, err)

			// test writes: promote the override before reading the accepted message's attribution.
			promoted, err := actor.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
				IsDefault: siteapi.NewOptBool(true),
			}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: workspace, ID: override.ID})
			require.NoError(t, err)
			require.True(t, promoted.IsDefault)
			scope := env.DB.Scoped(fixtures.LacunaID)
			msg := scope.OutboundMessage().Query().Where(outboundmessage.BroadcastID(broadcastID)).OnlyX(ctx)
			assert.Equal(t, deliverystate.Sent, msg.DeliveryState)
			assert.Equal(t, new(providerMessageID), msg.ProviderMessageID)
			assert.Equal(t, new(testhelper.Key(route.Config.OneOf.SiteGenericConfig.ConnectionId.Or(""))), msg.AcceptedConnectionID)
			assert.Equal(t, tc.managed, msg.AcceptedConnectionManaged)
		})
	}
}

func provisionVonageBroadcastSenders(t *testing.T, env *testhelper.TestEnv, actor *siteapi.Client, workspace siteapi.EntityId) (managed, override *siteapi.SiteIntegrationResource) {
	t.Helper()
	ctx := t.Context()
	// test writes: provision the default sender and a separate Connection for the explicit route.
	primary, err := testhelper.Module[*integrations.Module](env).ProvisionManaged(ctx, env.DB.Scoped(fixtures.LacunaID),
		integrations.ManagedInput{
			IsDefault: true,
			Channel:   channels.SMS,
			Sender:    map[string]string{"from": "Lacuna"},
			Account: connections.ManagedInput{CreateInput: connections.CreateInput{
				Name:          "Approved SMS account",
				ProviderID:    "vonage",
				Authorization: map[string]string{"apiKey": "managed-key", "apiSecret": "fixture-secret"},
			}},
		})
	require.NoError(t, err)
	managed, err = actor.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{
		WorkspaceId: workspace, ID: testhelper.EID[siteapi.EntityId](primary.Row.ID),
	})
	require.NoError(t, err)
	// test writes: authorize the separate Workspace account whose attribution is asserted.
	account, err := actor.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderId:    "vonage",
		Name:          "Workspace SMS account",
		Authorization: siteapi.ConnectionSettings{"apiKey": "workspace-key", "apiSecret": "fixture-secret"},
		Sender:        testhelper.FirstSenderOf(smsSender("vonage", "", siteapi.SiteSenderValues{"from": "Acme"})),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	// test writes: enable the explicit route contrasted with the managed default.
	override, err = actor.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			smsSender("vonage", account.ID, siteapi.SiteSenderValues{"from": "LacunaOps"}),
		)},
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	assert.True(t, managed.IsDefault)
	assert.False(t, override.IsDefault)
	assert.NotEqual(t, managed.Config.OneOf.SiteGenericConfig.ConnectionId.Or(""), override.Config.OneOf.SiteGenericConfig.ConnectionId.Or(""))
	return managed, override
}
