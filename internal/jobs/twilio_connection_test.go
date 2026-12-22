package jobs_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/providers/twilio"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestTwilioConnectionClaimsSenderAndAppliesSTOP(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			accountSID := "AC" + strings.Repeat("01234567", 4)
			const sender = "+12025550102"
			const authToken = "fixture-token"
			const number = fixtures.ContactLacunaBeaPhone
			messageID := "SM" + strings.Repeat("01234567", 4)
			const numberID = "PN01234567012345670123456701234567"
			serviceID := "MG" + strings.Repeat("01234567", 4)
			sentCallback := make(chan string, 1)
			numberHooks := make(chan string, 2)
			serviceHooks := make(chan string, 1)
			var mu sync.Mutex
			var currentHook string
			fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				user, token, _ := r.BasicAuth()
				if user != accountSID || token != authToken {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				mu.Lock()
				defer mu.Unlock()
				accountPath := "/2010-04-01/Accounts/" + accountSID
				switch {
				case r.Method == http.MethodGet && r.URL.Path == accountPath+"/IncomingPhoneNumbers.json":
					_, _ = fmt.Fprintf(w, `{"incoming_phone_numbers":[{"sid":%q,"phone_number":%q,"sms_url":%q,"sms_method":"POST","capabilities":{"sms":true}}]}`, numberID, sender, currentHook)
				case r.Method == http.MethodGet && r.URL.Path == "/v1/Services":
					_, _ = fmt.Fprintf(w, `{"services":[{"sid":%q}]}`, serviceID)
				case r.Method == http.MethodGet && r.URL.Path == "/v1/Services/"+serviceID+"/PhoneNumbers":
					_, _ = fmt.Fprint(w, `{"phone_numbers":[]}`)
				case r.Method == http.MethodGet && r.URL.Path == "/v1/Services/"+serviceID:
					_, _ = fmt.Fprintf(w, `{"sid":%q,"friendly_name":"Support"}`, serviceID)
				case r.Method == http.MethodPost && r.URL.Path == accountPath+"/IncomingPhoneNumbers/"+numberID+".json":
					assert.Equal(t, http.MethodPost, r.PostFormValue("SmsMethod"))
					currentHook = r.PostFormValue("SmsUrl")
					numberHooks <- currentHook
					_, _ = fmt.Fprintf(w, `{"sid":%q}`, numberID)
				case r.Method == http.MethodPost && r.URL.Path == "/v1/Services/"+serviceID:
					hook := r.PostFormValue("InboundRequestUrl")
					assert.Equal(t, hook, r.PostFormValue("StatusCallback"))
					assert.Equal(t, "false", r.PostFormValue("UseInboundWebhookOnNumber"))
					serviceHooks <- hook
					_, _ = fmt.Fprintf(w, `{"sid":%q}`, serviceID)
				case r.Method == http.MethodPost && r.URL.Path == accountPath+"/Messages.json":
					assert.Equal(t, number, r.PostFormValue("To"))
					assert.Equal(t, sender, r.PostFormValue("From"))
					select {
					case sentCallback <- r.PostFormValue("StatusCallback"):
					default:
						t.Error("unexpected repeat send")
					}
					w.WriteHeader(http.StatusCreated)
					_, _ = fmt.Fprintf(w, `{"sid":%q}`, messageID)
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			t.Cleanup(fixture.Close)
			registry := providerexec.NewRegistry()
			require.NoError(t, registry.Register(twilio.New(fixture.Client(), fixture.URL)))
			env := setupSMSExecutor(t, registry, mode == "grpc", false, twilio.ID)
			ctx := t.Context()
			// The account is saved with its first sender, the number route.
			createConnection := func(actor *siteapi.Client, scope siteapi.EntityID) (siteapi.EntityID, error) {
				t.Helper()
				// test writes: authorize the Twilio account used by both routes under test.
				row, err := actor.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
					Name: "Twilio fixture", ProviderID: twilio.ID,
					Authorization: siteapi.ConnectionSettings{"accountSid": accountSID, "authToken": authToken},
					Sender:        firstSenderOf(twilio.ID, siteapi.IntegrationChannelSMS, siteapi.SiteSenderValues{"from": sender, "senderKind": "number"}),
				}, siteapi.SiteConnectionsCreateParams{WorkspaceID: scope})
				if err != nil {
					return "", err
				}
				return row.ID, nil
			}
			actor := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
			workspace := testhelper.EID[siteapi.EntityID](fixtures.LacunaID)
			account, err := createConnection(actor, workspace)
			require.NoError(t, err)
			route := senderOfAccount(t.Context(), t, actor, workspace, account)
			serviceRoute, err := createTwilioServiceSender(t, actor, workspace, account, serviceID)
			require.NoError(t, err)

			for _, saved := range []*siteapi.SiteIntegrationResource{route, serviceRoute} {
				cfg, ok := saved.Config.OneOf.GetSiteGenericConfig()
				require.True(t, ok)
				assert.Equal(t, siteapi.CallbackSetupRegistered, cfg.CallbackSetup.Or(""))
				assert.Equal(t, twilio.ID, saved.Provider)
			}
			require.NotEqual(t, route.ID, serviceRoute.ID)
			numberHook := testhelper.Receive(t, numberHooks, "Twilio registered the number callback")
			require.Equal(t, route.HookURL, numberHook)
			serviceHook := testhelper.Receive(t, serviceHooks, "Twilio registered the service callback")
			require.Equal(t, serviceRoute.HookURL, serviceHook)

			other := env.SiteActor(t, fixtures.OwnerJaneEmail)
			otherWorkspace := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
			_, err = createConnection(other, otherWorkspace)
			testhelper.SiteRefusal(t, err, http.StatusConflict)
			assert.NotContains(t, err.Error(), route.Name)

			id := int64(fixtures.BroadcastLacunaSmsLinksID)
			draft := testhelper.SiteSMSEdit(ctx, t, actor, fixtures.LacunaID, id, func(in *siteapi.SiteUpdateSMSBroadcastInput) {
				in.IntegrationID = siteapi.NewNilEntityID(route.ID)
			})
			// test writes: select the route whose accepted SMS will match the delivery callback.
			_, err = actor.SiteSMSBroadcastsUpdate(ctx, draft, siteapi.SiteSMSBroadcastsUpdateParams{
				WorkspaceID: workspace, BroadcastID: testhelper.EID[siteapi.EntityID](id),
			})
			require.NoError(t, err)
			// test writes: send through the selected route so the test can reconcile its delivery webhook.
			err = env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), id)
			require.NoError(t, err)
			hook := testhelper.Receive(t, sentCallback, "Twilio received the SMS")
			require.Equal(t, route.HookURL, hook)
			delivered := url.Values{"AccountSid": {accountSID}, "MessageSid": {messageID},
				"To": {number}, "From": {sender}, "MessageStatus": {"delivered"}}
			status := env.PostTwilioCallback(t, route.HookURL, authToken, delivered)
			require.Equal(t, http.StatusOK, status.Code, status.Body.String())
			env.QueuedOne(t, systemevent.MessageDelivered, map[string]any{"integrationId": testhelper.Key(route.ID)})

			beforeStop := canSendMarketingSMS(t, env, number)
			require.True(t, beforeStop)
			stop := url.Values{"AccountSid": {accountSID}, "MessageSid": {"SM" + strings.Repeat("76543210", 4)},
				"From": {number}, "To": {sender}, "Body": {"STOP"}}
			response := env.PostTwilioCallback(t, route.HookURL, authToken, stop)
			require.Equal(t, http.StatusOK, response.Code, response.Body.String())
			afterStop := canSendMarketingSMS(t, env, number)
			assert.False(t, afterStop)
			// test writes: assert that the rotated callback URL, and the previous one through its overlap, apply a reply.
			rotation, err := actor.SiteIntegrationsCreateKeyRotation(ctx, siteapi.SiteIntegrationsCreateKeyRotationParams{
				WorkspaceID: workspace, IntegrationID: route.ID,
			})
			require.NoError(t, err)
			rotated := rotation.Integration
			cfg, ok := rotated.Config.OneOf.GetSiteGenericConfig()
			require.True(t, ok)
			assert.Equal(t, siteapi.CallbackSetupRegistered, cfg.CallbackSetup.Or(""))
			rotatedHook := testhelper.Receive(t, numberHooks, "Twilio registered the rotated callback")
			require.Equal(t, rotated.HookURL, rotatedHook)
			// The previous hook URL keeps reading callbacks through the overlap (ADR 0344); its expiry is
			// the hooks suite's.
			subscriber := twilioSubscriber{authToken: authToken, accountSID: accountSID, number: number, sender: sender}
			subscriber.reply(t, env, route.HookURL, "abcdef01", "START")
			afterOldHook := canSendMarketingSMS(t, env, number)
			assert.True(t, afterOldHook)
			subscriber.reply(t, env, rotated.HookURL, "01234567", "STOP")
			afterRotatedStop := canSendMarketingSMS(t, env, number)
			assert.False(t, afterRotatedStop)
			subscriber.reply(t, env, rotated.HookURL, "89abcdef", "START")
			afterStart := canSendMarketingSMS(t, env, number)
			assert.True(t, afterStart)
		})
	}
}

func createTwilioServiceSender(t *testing.T, actor *siteapi.Client, scope, account siteapi.EntityID, serviceID string) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	// test writes: register the service callback separately from the number callback.
	return actor.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			smsSender(twilio.ID, account, siteapi.SiteSenderValues{"from": serviceID, "senderKind": "service"}),
		)},
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: scope})
}

func canSendMarketingSMS(t *testing.T, env *testhelper.TestEnv, number string) bool {
	t.Helper()
	state, err := eligibility.New().Check(t.Context(), env.DB.Scoped(fixtures.LacunaID), eligibility.CheckInput{
		Channel: channels.SMS, Destination: number, Mode: eligibility.Marketing(sendingsource.Broadcasts()),
	})
	require.NoError(t, err)
	return state.Eligible
}

// twilioSubscriber is a subscriber's number and the Twilio account and sender it writes to.
type twilioSubscriber struct{ authToken, accountSID, number, sender string }

// reply posts the subscriber's reply (STOP or START) to a callback URL and requires it read.
func (c twilioSubscriber) reply(t *testing.T, env *testhelper.TestEnv, hook, sidTail, body string) {
	t.Helper()
	reply := url.Values{"AccountSid": {c.accountSID}, "MessageSid": {"SM" + strings.Repeat(sidTail, 4)},
		"From": {c.number}, "To": {c.sender}, "Body": {body}}
	response := env.PostTwilioCallback(t, hook, c.authToken, reply)
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
}
