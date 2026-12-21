package jobs_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestVonageBroadcastUsesTheSelectedConnectionAfterEligibility(t *testing.T) {
	t.Run("embedded", func(t *testing.T) { checkVonageBroadcast(t, false, false) })
	t.Run("remote_replica_one", func(t *testing.T) { checkVonageBroadcast(t, true, false) })
	t.Run("remote_replica_two", func(t *testing.T) { checkVonageBroadcast(t, true, false) })
	t.Run("remote_response_lost", func(t *testing.T) { checkVonageBroadcast(t, true, true) })
}

func checkVonageBroadcast(t *testing.T, remote, dropResponse bool) {
	t.Helper()
	const providerID = "693d3144-8ba9-439c-af76-8d8da86e0552"
	type scenario struct {
		name       string
		status     int
		state      deliverystate.State
		messageID  *string
		useDefault bool
		disable    bool
	}
	cases := []scenario{
		{"accepted explicit override", http.StatusAccepted, deliverystate.Sent, new(providerID), false, false},
		{"accepted default", http.StatusAccepted, deliverystate.Sent, new(providerID), true, false},
		{"refused", http.StatusUnprocessableEntity, deliverystate.Failed, nil, false, false},
		{"unanswered", http.StatusServiceUnavailable, deliverystate.Unconfirmed, nil, false, false},
		{name: "unavailable override", disable: true},
	}
	if dropResponse {
		cases = []scenario{{name: "accepted", status: http.StatusAccepted, state: deliverystate.Unconfirmed}}
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			from := lo.Ternary(tc.useDefault, "Lacuna", "LacunaOps")
			var recipients []string
			var calls sync.Mutex
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				user, password, ok := r.BasicAuth()
				assert.True(t, ok)
				assert.Equal(t, "fixture-key", user)
				assert.Equal(t, "fixture-secret", password)
				var msg struct {
					To         string `json:"to"`
					From       string `json:"from"`
					Text       string `json:"text"`
					WebhookURL string `json:"webhook_url"`
				}
				if !assert.NoError(t, json.NewDecoder(r.Body).Decode(&msg)) {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				calls.Lock()
				recipients = append(recipients, msg.To)
				calls.Unlock()
				assert.Equal(t, from, msg.From)
				assert.Contains(t, msg.Text, "Sale:")
				// The Connection has no signature secret, so it takes no delivery reports.
				assert.Empty(t, msg.WebhookURL)
				w.WriteHeader(tc.status)
				if tc.status == http.StatusAccepted {
					assert.NoError(t, json.NewEncoder(w).Encode(map[string]string{"message_uuid": providerID}))
				}
			}))
			t.Cleanup(server.Close)
			executor := providerexec.NewRegistry()
			require.NoError(t, executor.Register(vonage.New(vonageClient(server), server.URL)))
			env := setupVonageBroadcast(t, executor, remote, dropResponse)
			ctx := t.Context()
			actor := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
			workspace := testhelper.EID[siteapi.EntityID](fixtures.LacunaID)
			primary, override := createVonageSenders(t, actor, workspace, "Lacuna", "LacunaOps")
			route := lo.Ternary(tc.useDefault, primary, override)
			selection := lo.Ternary(tc.useDefault, siteapi.NilEntityID{Null: true}, siteapi.NewNilEntityID(route.ID))

			id := int64(fixtures.BroadcastLacunaSmsLinksID)
			draft := testhelper.SiteSMSEdit(ctx, t, actor, fixtures.LacunaID, id, func(in *siteapi.SiteUpdateSMSBroadcastInput) {
				in.IntegrationID = selection
			})
			// test writes: choose the Vonage route and send the fixture Broadcast through its workers
			saved, err := actor.SiteSMSBroadcastsUpdate(ctx, draft, siteapi.SiteSMSBroadcastsUpdateParams{WorkspaceID: workspace, BroadcastID: testhelper.EID[siteapi.EntityID](id)})
			require.NoError(t, err)
			assert.Equal(t, selection, saved.IntegrationID)
			// test writes: queue dispatch, then disable the chosen sender before its worker starts.
			_, err = actor.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: saved.Revision},
				siteapi.SiteBroadcastsSendParams{WorkspaceID: workspace, BroadcastID: saved.ID})
			require.NoError(t, err)
			deliverVonageBroadcast(t, env, actor, workspace, saved.ID, route.ID, tc.disable)
			calls.Lock()
			gotRecipients := recipients
			calls.Unlock()
			wantRecipients := lo.Ternary(tc.disable, []string(nil), []string{strings.TrimPrefix(fixtures.ContactLacunaBeaPhone, "+")})
			assert.Equal(t, wantRecipients, gotRecipients)
			assertVonageBroadcastDelivery(t, env, id, route.ID, tc.disable, tc.state, tc.messageID)
			checkVonageHistoryAfterRemoval(t, env, actor, workspace, id, primary, override,
				tc.state, tc.messageID, !remote && tc.name == "accepted explicit override")
		})
	}
}

func TestVonageAutomationChoosesASenderOnTheSharedConnection(t *testing.T) {
	for _, tc := range []struct {
		name          string
		explicit      bool
		disable       bool
		pauseAccount  bool
		resumeAccount bool
		wantFrom      string
	}{
		{name: "default", wantFrom: "Acme"},
		{name: "explicit override", explicit: true, wantFrom: "AcmeOps"},
		{name: "unavailable override", explicit: true, disable: true},
		{name: "paused default", pauseAccount: true},
		{name: "paused override", explicit: true, pauseAccount: true},
		{name: "resumed default", pauseAccount: true, resumeAccount: true, wantFrom: "Acme"},
		{name: "resumed account keeps disabled override unavailable", explicit: true, disable: true, pauseAccount: true, resumeAccount: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sent []string
			var mu sync.Mutex
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				key, secret, ok := r.BasicAuth()
				assert.True(t, ok)
				assert.Equal(t, "fixture-key", key)
				assert.Equal(t, "fixture-secret", secret)
				var msg struct {
					To   string `json:"to"`
					From string `json:"from"`
				}
				if !assert.NoError(t, json.NewDecoder(r.Body).Decode(&msg)) {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				assert.Equal(t, strings.TrimPrefix(fixtures.ContactTexterConfirmedPhone, "+"), msg.To)
				mu.Lock()
				sent = append(sent, msg.From)
				mu.Unlock()
				w.WriteHeader(http.StatusAccepted)
				assert.NoError(t, json.NewEncoder(w).Encode(map[string]string{"message_uuid": "693d3144-8ba9-439c-af76-8d8da86e0552"}))
			}))
			t.Cleanup(server.Close)
			executor := providerexec.NewRegistry()
			require.NoError(t, executor.Register(vonage.New(vonageClient(server), server.URL)))
			env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithProviderExecutor(executor))
			member := env.SiteActor(t, fixtures.OwnerJohnEmail)
			workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
			primary, override := createVonageSenders(t, member, workspace, "Acme", "AcmeOps")
			actor := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish)
			selected := lo.Ternary(tc.explicit, override.ID, primary.ID)
			step := externalapi.SMSStepInput{
				Text:          "Your cart is waiting. Stop: {{ unsubscribe_url }}",
				IntegrationID: lo.Ternary(tc.explicit, externalapi.NewOptNilEntityID(externalapi.EntityID(selected)), externalapi.OptNilEntityID{}),
			}
			id := publishSMSAutomation(t, actor, step)
			enrollSMSAutomation(t, env)
			disableVonageSender(t, member, workspace, selected, tc.disable)
			setVonageAutomationAccountPause(t, member, workspace, primary.Config.OneOf.SiteGenericConfig.ConnectionID.Or(""),
				selected, tc.pauseAccount, tc.resumeAccount)
			env.PerformEnqueuedJobs(t, automations.RunStepArgs{})
			mu.Lock()
			gotSenders := sent
			mu.Unlock()
			unavailable := tc.disable || (tc.pauseAccount && !tc.resumeAccount)
			assert.Equal(t, lo.Ternary(unavailable, []string(nil), []string{tc.wantFrom}), gotSenders)
			assertVonageAutomationDelivery(t, env, actor, id, selected, unavailable)
		})
	}
}

func TestPublishNamesEverySMSStepMissingItsUnsubscribeTag(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	_, route := createVonageSenders(t, member, workspace, "Acme", "AcmeOps")
	actor := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish)
	// test writes: the author can save unfinished text, including a literal lookalike tag, and get a refusal for every affected Step when publishing.
	draft, err := actor.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		PublicName: externalapi.NewOptName("Account text messages"),
		Name:       "Cart reminder", Trigger: testhelper.ExternalTrigger("sms_cart_reminder"),
		Steps: testhelper.ExternalPathEdit(
			externalapi.SMSStepInput{Text: "Your cart is waiting"},
			externalapi.SMSStepInput{Text: "{% raw %}{{ unsubscribe_url }}{% endraw %}"},
			externalapi.SMSStepInput{Text: "Stop: {{ unsubscribe_url }}"},
			externalapi.SMSStepInput{Text: " ", IntegrationID: externalapi.NewOptNilEntityID(externalapi.EntityID(route.ID))},
		),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)

	// test writes: Publish refuses the draft and identifies each SMS step missing its unsubscribe tag.
	_, err = actor.AutomationsPublish(t.Context(), externalapi.AutomationsPublishParams{AutomationID: draft.Response.ID, IfMatch: draft.ETag})
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	fields := testhelper.FieldDetails(refused.Errors)
	assert.ElementsMatch(t, []string{"/steps/steps/0/text", "/steps/steps/1/text", "/steps/steps/3/text"}, lo.Keys(fields))
	for _, i := range []int{0, 1, 3} {
		step := draft.Response.Draft.Value.Steps.Steps[i].OneOf.SMSStep
		assert.Contains(t, refused.Detail.Value, uuid.UUID(step.ID).String())
	}
	for _, pointer := range []string{"/steps/steps/0/text", "/steps/steps/1/text", "/steps/steps/3/text"} {
		require.NotEmpty(t, fields[pointer])
		assert.Contains(t, fields[pointer][0], "{{ unsubscribe_url }}")
	}
}

const smsAutomationTrigger = "sms_automation_entry"

func publishSMSAutomation(t *testing.T, actor *externalapi.Client, step externalapi.SMSStepInput) externalapi.EntityID {
	t.Helper()
	// test writes: the author creates and publishes the SMS Step the worker will execute.
	draft, err := actor.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		PublicName: externalapi.NewOptName("Account text messages"),
		Name:       "Cart reminder", Trigger: testhelper.ExternalTrigger(smsAutomationTrigger),
		Steps: testhelper.ExternalPathEdit(step),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)
	// test writes: Publish activates the SMS step that the worker sends.
	_, err = actor.AutomationsPublish(t.Context(), externalapi.AutomationsPublishParams{AutomationID: draft.Response.ID, IfMatch: draft.ETag})
	require.NoError(t, err)
	return draft.Response.ID
}

func enrollSMSAutomation(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	shop := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	// test writes: a recorded Event enrolls the confirmed Contact on the published version.
	require.NoError(t, testhelper.RecordEvents(t.Context(), shop, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{{
		SubjectID: "sms-subscriber",
		Phone:     externalapi.NewOptNilString(fixtures.ContactTexterConfirmedPhone),
		Action:    smsAutomationTrigger,
	}}}))
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
}

func checkVonageHistoryAfterRemoval(
	t *testing.T, env *testhelper.TestEnv, actor *siteapi.Client, workspace siteapi.EntityID,
	broadcastID int64, primary, override *siteapi.SiteIntegrationResource,
	state deliverystate.State, messageID *string, remove bool,
) {
	t.Helper()
	if !remove {
		return
	}
	ctx := t.Context()
	for _, sender := range []*siteapi.SiteIntegrationResource{primary, override} {
		// test writes: archive the routes so the account can be removed after sending.
		require.NoError(t, actor.SiteIntegrationsDelete(ctx,
			siteapi.SiteIntegrationsDeleteParams{WorkspaceID: workspace, IntegrationID: sender.ID}))
	}
	// test writes: remove the account and verify the delivery history remains.
	require.NoError(t, actor.SiteConnectionsDelete(ctx, siteapi.SiteConnectionsDeleteParams{
		WorkspaceID: workspace, ConnectionID: override.Config.OneOf.SiteGenericConfig.ConnectionID.Or(""),
	}))
	assertVonageBroadcastDelivery(t, env, broadcastID, override.ID, false, state, messageID)
}

func setVonageAutomationAccountPause(t *testing.T, actor *siteapi.Client, workspace, account, sender siteapi.EntityID, pause, resume bool) {
	t.Helper()
	if !pause {
		return
	}
	ctx := t.Context()
	pauseParams := siteapi.SiteConnectionsPauseParams{WorkspaceID: workspace, ConnectionID: account}
	// test writes: pause the account and exercise removal while the Automation still uses it.
	paused, err := actor.SiteConnectionsPause(ctx, pauseParams)
	require.NoError(t, err)
	assert.True(t, paused.Paused)
	// test writes: the account removal is refused while the Automation still has a route.
	testhelper.SiteRefusal(t, actor.SiteConnectionsDelete(ctx,
		siteapi.SiteConnectionsDeleteParams{WorkspaceID: workspace, ConnectionID: account}), http.StatusConflict)
	// test writes: an active Automation keeps its sender in use while the account is paused.
	testhelper.SiteRefusal(t, actor.SiteIntegrationsDelete(ctx,
		siteapi.SiteIntegrationsDeleteParams{WorkspaceID: workspace, IntegrationID: sender}), http.StatusConflict)
	if resume {
		// test writes: resume the account before the worker resolves the route.
		resumed, err := actor.SiteConnectionsResume(ctx, siteapi.SiteConnectionsResumeParams(pauseParams))
		require.NoError(t, err)
		assert.False(t, resumed.Paused)
	}
}

func createVonageSenders(t *testing.T, actor *siteapi.Client, workspace siteapi.EntityID, primary, override string) (defaultRoute, explicitRoute *siteapi.SiteIntegrationResource) {
	t.Helper()
	ctx := t.Context()
	// test writes: authorize one account and set up its two independent send routes.
	connection, err := actor.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderID:    "vonage",
		Name:          "Shared SMS account",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		Sender:        smsFirstSender("vonage", primary),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	first := senderOfAccount(t.Context(), t, actor, workspace, connection.ID)
	create := func(from string, isDefault bool) *siteapi.SiteIntegrationResource {
		// test writes: configure the two competing send routes each worker selects from.
		route, err := actor.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
			Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
				smsSender("vonage", connection.ID, siteapi.SiteSenderValues{"from": from}),
			)},
			IsDefault: siteapi.NewOptBool(isDefault),
		}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspace})
		require.NoError(t, err)
		require.Equal(t, connection.ID, route.Config.OneOf.SiteGenericConfig.ConnectionID.Or(""))
		assert.Equal(t, from, route.Config.OneOf.SiteGenericConfig.Values["from"])
		return route
	}
	if !first.IsDefault {
		var err error
		// test writes: the account's first sender is the default route the test selects from.
		first, err = actor.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{IsDefault: siteapi.NewOptBool(true)},
			siteapi.SiteIntegrationsUpdateParams{WorkspaceID: workspace, IntegrationID: first.ID})
		require.NoError(t, err)
	}
	return first, create(override, false)
}

func deliverVonageBroadcast(t *testing.T, env *testhelper.TestEnv, actor *siteapi.Client, workspace, broadcast, route siteapi.EntityID, disable bool) {
	t.Helper()
	disableVonageSender(t, actor, workspace, route, disable)
	err := env.TryDeliverQueuedBroadcasts(t)
	if !disable {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
	read, err := actor.SiteSMSBroadcastsGet(t.Context(), siteapi.SiteSMSBroadcastsGetParams{WorkspaceID: workspace, BroadcastID: broadcast})
	require.NoError(t, err)
	assert.Equal(t, siteapi.HoldReasonNoIntegration, read.HoldReason.Value)
}

func assertVonageBroadcastDelivery(t *testing.T, env *testhelper.TestEnv, id int64, route siteapi.EntityID, unavailable bool, state deliverystate.State, messageID *string) {
	t.Helper()
	if unavailable {
		return
	}
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastID(id)).OnlyX(t.Context())
	assert.Equal(t, state, msg.DeliveryState, "%+v", msg)
	assert.Equal(t, new(testhelper.Key(route)), msg.IntegrationID)
	assert.Equal(t, messageID, msg.ProviderMessageID)
}

func assertVonageAutomationDelivery(t *testing.T, env *testhelper.TestEnv, actor *externalapi.Client, id externalapi.EntityID, route siteapi.EntityID, unavailable bool) {
	t.Helper()
	if unavailable {
		figures, err := actor.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{AutomationID: id})
		require.NoError(t, err)
		assert.EqualValues(t, 1, figures.Results.Current.Entered)
		assert.Zero(t, figures.Results.Current.Completed)
		assert.Zero(t, figures.Results.Current.Failed)
		return
	}
	env.QueuedOne(t, systemevent.MessageSent, map[string]any{
		"automationId": testhelper.Key(id), "integrationId": testhelper.Key(route),
	})
}

func disableVonageSender(t *testing.T, actor *siteapi.Client, workspace, id siteapi.EntityID, disable bool) {
	t.Helper()
	if !disable {
		return
	}
	// test writes: disable only the selected sender after its work was queued.
	_, err := actor.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{
		Enabled: siteapi.NewOptBool(false),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceID: workspace, IntegrationID: id})
	require.NoError(t, err)
}

func setupVonageBroadcast(t *testing.T, executor providerexec.Executor, remote, dropResponse bool) *testhelper.TestEnv {
	t.Helper()
	return setupSMSExecutor(t, executor, remote, dropResponse, "vonage")
}

func setupSMSExecutor(t *testing.T, executor providerexec.Executor, remote, dropResponse bool, provider string) *testhelper.TestEnv {
	t.Helper()
	if !remote {
		return testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	}
	remoteConfig := startVonageReplica(t, executor, dropResponse)
	settings := struct {
		Services map[string]config.RemoteExecutor `json:"services"`
		Routes   map[string]string                `json:"routes"`
	}{
		Services: map[string]config.RemoteExecutor{"sms": remoteConfig},
		Routes:   map[string]string{provider: "sms"},
	}
	encoded, err := json.Marshal(settings)
	require.NoError(t, err)
	cachePath := filepath.Join(t.TempDir(), "provider-catalog.json")
	env := testhelper.Setup(t, testhelper.WithConfig(func(cfg *config.Config) {
		cfg.ProviderExecution = string(encoded)
		cfg.ProviderCatalogCache = cachePath
	}))
	conn, ok := testhelper.Module[providerexec.Executor](env).(interface{ Shutdown() error })
	require.True(t, ok)
	t.Cleanup(func() { assert.NoError(t, conn.Shutdown()) })
	return env
}

func startVonageReplica(t *testing.T, executor providerexec.Executor, dropResponse bool) config.RemoteExecutor {
	t.Helper()
	serverPEM, serverKey := executorCertificate(t, x509.ExtKeyUsageServerAuth)
	clientPEM, clientKey := executorCertificate(t, x509.ExtKeyUsageClientAuth)
	clientCAs := x509.NewCertPool()
	require.True(t, clientCAs.AppendCertsFromPEM(clientPEM))
	serverCert, err := tls.X509KeyPair(serverPEM, serverKey)
	require.NoError(t, err)

	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	var server *grpc.Server
	server = grpc.NewServer(grpc.Creds(credentials.NewTLS(&tls.Config{
		Certificates: []tls.Certificate{serverCert},
		ClientCAs:    clientCAs,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		MinVersion:   tls.VersionTLS12,
	})), grpc.UnaryInterceptor(func(ctx context.Context, request any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if info.FullMethod == integrationv1.ExecutorV3Service_SendSMS_FullMethodName {
			deadline, ok := ctx.Deadline()
			assert.True(t, ok)
			assert.LessOrEqual(t, time.Until(deadline), 16*time.Second)
			response, err := handler(ctx, request)
			if dropResponse {
				server.Stop()
			}
			return response, err
		}
		return handler(ctx, request)
	}))
	providerexec.RegisterServer(server, executor)
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		assert.NoError(t, server.Serve(listener))
	}()
	t.Cleanup(func() {
		server.Stop()
		<-exited
	})

	dir := t.TempDir()
	caPath := filepath.Join(dir, "server.pem")
	certPath := filepath.Join(dir, "client.pem")
	keyPath := filepath.Join(dir, "client-key.pem")
	require.NoError(t, os.WriteFile(caPath, serverPEM, 0o600))
	require.NoError(t, os.WriteFile(certPath, clientPEM, 0o600))
	require.NoError(t, os.WriteFile(keyPath, clientKey, 0o600))
	return config.RemoteExecutor{Address: listener.Addr().String(), CAFile: caPath, CertFile: certPath, KeyFile: keyPath}
}

func executorCertificate(t *testing.T, usage x509.ExtKeyUsage) (certPEM, keyPEM []byte) {
	t.Helper()
	publicKey, key, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    time.Now().Add(-time.Minute),
		NotAfter:     time.Now().Add(time.Hour),
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{usage},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, publicKey, key)
	require.NoError(t, err)
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
}

// vonageClient is the client of an adapter that sends to server. Its connection check, made when an
// account is saved, goes to Vonage's own host: it is answered here, so no test reaches the network.
func vonageClient(server *httptest.Server) *http.Client {
	return &http.Client{Transport: vonageCheckTransport{next: server.Client().Transport}}
}

type vonageCheckTransport struct{ next http.RoundTripper }

func (t vonageCheckTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Path == "/account/get-balance" {
		return &http.Response{
			StatusCode: http.StatusOK, Header: make(http.Header), Request: r,
			Body: io.NopCloser(strings.NewReader(`{"value":10}`)),
		}, nil
	}
	return t.next.RoundTrip(r)
}
