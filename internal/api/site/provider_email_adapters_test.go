package site_test

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	gosmtp "github.com/emersion/go-smtp"
	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/providers/ses"
	"github.com/getsphericon/integrations/providers/smtp"
	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type journeyRelaySession struct {
	deliveries chan<- []byte
}

func (*journeyRelaySession) Mail(string, *gosmtp.MailOptions) error { return nil }
func (*journeyRelaySession) Rcpt(string, *gosmtp.RcptOptions) error { return nil }
func (*journeyRelaySession) Reset()                                 {}
func (*journeyRelaySession) Logout() error                          { return nil }

func (s *journeyRelaySession) Data(r io.Reader) error {
	data, err := io.ReadAll(r)
	if err == nil {
		s.deliveries <- data
	}
	return err
}

func workspaceRelay(t *testing.T, deliveries chan<- []byte) (providerexec.Provider, siteapi.ConnectionSettings) {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	relay := gosmtp.NewServer(gosmtp.BackendFunc(func(*gosmtp.Conn) (gosmtp.Session, error) {
		return &journeyRelaySession{deliveries: deliveries}, nil
	}))
	done := make(chan error, 1)
	go func() { done <- relay.Serve(listener) }()
	t.Cleanup(func() {
		assert.NoError(t, relay.Close())
		if err := listener.Close(); !errors.Is(err, net.ErrClosed) {
			assert.NoError(t, err)
		}
		if err := <-done; !errors.Is(err, gosmtp.ErrServerClosed) {
			assert.NoError(t, err)
		}
	})
	host, port, err := net.SplitHostPort(listener.Addr().String())
	require.NoError(t, err)
	return smtp.New(smtp.Connection{}, true), siteapi.ConnectionSettings{"host": host, "port": port}
}

func workspaceSES(t *testing.T, deliveries chan<- []byte, sending *atomic.Bool) (providerexec.Provider, siteapi.ConnectionSettings) {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v2/email/account":
			err := json.NewEncoder(w).Encode(map[string]any{
				"SendingEnabled": sending.Load(), "ProductionAccessEnabled": true,
				"SendQuota": map[string]int{"MaxSendRate": 7, "Max24HourSend": 500},
			})
			assert.NoError(t, err)
		case "/v2/email/outbound-emails":
			var request struct {
				Content struct {
					Raw struct {
						Data []byte `json:"Data"`
					} `json:"Raw"`
				} `json:"Content"`
				Destination struct {
					ToAddresses []string `json:"ToAddresses"`
				} `json:"Destination"`
				FromEmailAddress string `json:"FromEmailAddress"`
			}
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Error(err)
				http.Error(w, "bad request", http.StatusBadRequest)
				return
			}
			assert.Equal(t, "news@mail.acme.com", request.FromEmailAddress)
			assert.Subset(t, []string{fixtures.OwnerJohnEmail, "subscriber@example.com"}, request.Destination.ToAddresses)
			deliveries <- request.Content.Raw.Data
			_, _ = w.Write([]byte(`{"MessageId":"accepted"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return ses.New(server.Client()), siteapi.ConnectionSettings{
		"region": "eu-west-1", "accessKeyId": "fixture", "secretAccessKey": "fixture-secret", "endpoint": server.URL,
	}
}

func TestSiteProviderEmailBundledAdapters(t *testing.T) {
	for _, mode := range []string{"embedded", "remote"} {
		t.Run(mode+"/smtp", func(t *testing.T) {
			deliveries := make(chan []byte, 10)
			adapter, settings := workspaceRelay(t, deliveries)
			// test writes: the test send exercises the configured relay with no provider quota.
			limit, _ := workspaceAdapterTestSend(t, adapter, settings, mode, deliveries)
			assert.True(t, limit.PerSecond.Limit.IsNull())
			assert.Equal(t, []siteapi.ProviderLimitWarning{siteapi.ProviderLimitWarningUnlimited}, limit.Warnings)
		})
		t.Run(mode+"/ses", func(t *testing.T) {
			deliveries := make(chan []byte, 10)
			var sending atomic.Bool
			sending.Store(true)
			adapter, settings := workspaceSES(t, deliveries, &sending)
			// test writes: the test send exercises the configured account and reads its quota.
			limit, check := workspaceAdapterTestSend(t, adapter, settings, mode, deliveries)
			assert.Equal(t, int32(7), limit.PerSecond.Limit.Or(0))
			assert.Equal(t, int32(500), limit.PerDay.Limit.Or(0))

			sending.Store(false)
			assert.Contains(t, check().Features, siteapi.ConnectionFeatureCheck{
				Capability: siteapi.ProviderCapabilityEmailSend, Availability: siteapi.ConnectionCheckStateUnavailable,
				Issue: siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssuePermissionDenied),
			})
			assert.Empty(t, deliveries, "checking an unavailable feature does not send mail")
		})
	}
}

func workspaceAdapterTestSend(t *testing.T, adapter providerexec.Provider, settings siteapi.ConnectionSettings, mode string, deliveries <-chan []byte) (status siteapi.ProviderLimitStatus, recheck func() *siteapi.ConnectionCheck) {
	t.Helper()
	providerID := adapter.Manifest().GetProviderId()
	executor := journeyExecutor(t, adapter, mode)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor), testhelper.WorkspaceMailThroughExecutor())
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	firstSender := firstSenderOf(providerID, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{
		"from": "news@mail.acme.com", "fromName": "Acme Gazette",
	})
	firstSender.Value.IsDefault = siteapi.NewOptBool(true)
	// test writes: verify the saved identity and quota of the adapter at its allocated endpoint.
	account, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		Name: "Offline account", ProviderID: providerID, Authorization: settings,
		Sender: firstSender,
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
	require.Equal(t, providerID, account.ProviderID)
	require.EqualValues(t, adapter.Manifest().GetSettingsVersion(), account.SettingsVersion)
	sender := senderOfAccount(ctx, t, owner, acme(), account.ID)
	require.True(t, sender.IsDefault)
	cfg, ok := sender.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	require.Equal(t, "news@mail.acme.com", cfg.Address)
	check := func() *siteapi.ConnectionCheck {
		t.Helper()
		// test writes: observe account health before and after the fixture denies sending.
		out, err := owner.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceID: acme(), ConnectionID: account.ID})
		require.NoError(t, err)
		assert.Equal(t, siteapi.ConnectionCheckStateAvailable, out.Access)
		return out
	}
	assert.Contains(t, check().Features, siteapi.ConnectionFeatureCheck{
		Capability: siteapi.ProviderCapabilityEmailSend, Availability: siteapi.ConnectionCheckStateAvailable,
	})
	require.Empty(t, deliveries, "account checks do not send mail")
	_, details := reread(t, env, owner, sender.ID)
	// test writes: deliver the app-built MIME through the configured adapter.
	result, err := owner.SiteIntegrationsTestSend(ctx, siteapi.SiteIntegrationsTestSendParams{WorkspaceID: acme(), IntegrationID: sender.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.TestSendSenderIntegration, result.Sender)
	assertJourneyMIME(t, receivedAdapterMail(t, deliveries), "[Test] Sender setup")
	assert.Empty(t, deliveries, "the test message was attempted once")

	api := env.ExternalScoped(t, apitokens.ScopeEmailsSend, apitokens.ScopeMessagesRead)
	// test writes: verify a normal transactional send through the same adapter.
	sent, err := api.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateID: testhelper.EID[externalapi.EntityID](fixtures.TemplateWithVariablesID), Destination: "subscriber@example.com",
		Variables: externalapi.NewOptJSONObject(externalapi.JSONObject{"name": jx.Raw(`"Ada"`)}),
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSent, sent.DeliveryState)
	history, err := api.MessagesGet(ctx, externalapi.MessagesGetParams{MessageID: sent.ID})
	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSent, history.DeliveryState)
	assertJourneyMIME(t, receivedAdapterMail(t, deliveries), "Hello Ada")
	assert.Empty(t, deliveries, "the transactional message was attempted once")
	return details.ProviderLimit, check
}

func receivedAdapterMail(t *testing.T, deliveries <-chan []byte) []byte {
	t.Helper()
	select {
	case delivered := <-deliveries:
		return delivered
	default:
		t.Fatal("provider received no message")
		return nil
	}
}
