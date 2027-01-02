package jobs_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestVonageDeliveryCallback(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			const messageID = "693d3144-8ba9-439c-af76-8d8da86e0552"
			const signatureSecret = "fixture-signature-secret"
			var sentHooks []string
			var sentMu sync.Mutex
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var sent struct {
					WebhookURL     string `json:"webhook_url"`
					WebhookVersion string `json:"webhook_version"`
				}
				if !assert.NoError(t, json.NewDecoder(r.Body).Decode(&sent)) {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				assert.Equal(t, "v1", sent.WebhookVersion)
				sentMu.Lock()
				sentHooks = append(sentHooks, sent.WebhookURL)
				sentMu.Unlock()
				w.WriteHeader(http.StatusAccepted)
				assert.NoError(t, json.NewEncoder(w).Encode(map[string]string{"message_uuid": messageID}))
			}))
			t.Cleanup(server.Close)
			executor := integrationexecutor.NewRegistry()
			require.NoError(t, executor.Register(vonage.New(vonageClient(server), server.URL)))
			env := setupVonageBroadcast(t, executor, mode == "grpc", false)
			ctx := t.Context()
			actor := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
			workspace := testhelper.EID[siteapi.EntityID](fixtures.LacunaID)
			// test writes: configure and use the callback-enabled Connection and a second route
			connection, err := actor.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
				ProviderID:    "vonage",
				Name:          "Callback account",
				Authorization: testhelper.SiteAccess(nil, map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret", "signatureSecret": signatureSecret}),
				Sender:        smsFirstSender("vonage", "Lacuna"),
			}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
			require.NoError(t, err)
			routeFor := func(from string) *siteapi.SiteIntegrationResource {
				t.Helper()
				// test writes: use this route to check callback correlation to the Sending integration
				route, err := actor.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
					Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
						smsSender("vonage", connection.ID, siteapi.SiteSenderValues{"from": from}),
					)},
				}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspace})
				require.NoError(t, err)
				return route
			}
			route := senderOfAccount(t.Context(), t, actor, workspace, connection.ID)
			other := routeFor("Other")
			id := int64(fixtures.BroadcastLacunaSmsLinksID)
			draft := testhelper.SiteSMSEdit(ctx, t, actor, fixtures.LacunaID, id, func(in *siteapi.SiteUpdateSMSBroadcastInput) {
				in.IntegrationID = siteapi.NewNilEntityID(route.ID)
			})
			// test writes: select the route whose provider message will receive the signed callback
			_, err = actor.SiteSMSBroadcastsUpdate(ctx, draft, siteapi.SiteSMSBroadcastsUpdateParams{WorkspaceID: workspace, BroadcastID: testhelper.EID[siteapi.EntityID](id)})
			require.NoError(t, err)
			// test writes: send the fixture Broadcast so the delivery callback can match its message
			err = env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), id)
			require.NoError(t, err)
			sentMu.Lock()
			hooks := append([]string(nil), sentHooks...)
			sentMu.Unlock()
			require.Equal(t, []string{route.HookURL}, hooks)

			body := testhelper.Document(t, map[string]any{"channel": "sms", "message_uuid": messageID, "status": "delivered"})
			hash := sha256.Sum256([]byte(body))
			token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
				"api_key": "fixture-key", "payload_hash": hex.EncodeToString(hash[:]),
			}).SignedString([]byte(signatureSecret))
			require.NoError(t, err)
			post := func(hook, payload string) int {
				req := httptest.NewRequestWithContext(ctx, http.MethodPost, hook, strings.NewReader(payload))
				req.Header.Set("Authorization", "Bearer "+token)
				return env.Serve(req).Code
			}
			forged := post(route.HookURL, body+"\n")
			require.Equal(t, http.StatusForbidden, forged)
			wrongRoute := post(other.HookURL, body)
			require.Equal(t, http.StatusOK, wrongRoute)
			before := env.QueuedMatching(t, systemevent.MessageDelivered, nil)
			assert.Empty(t, before)
			verified := post(route.HookURL, body)
			require.Equal(t, http.StatusOK, verified)
			repeated := post(route.HookURL, body)
			require.Equal(t, http.StatusOK, repeated)
			env.QueuedOne(t, systemevent.MessageDelivered, map[string]any{"integrationId": testhelper.Key(route.ID)})
		})
	}
}
