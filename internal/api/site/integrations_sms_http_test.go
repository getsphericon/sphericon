package site_test

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteSMSHTTPKeepsTheSecretOnlyForTheSavedEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.SqOwnerEmail)
	endpoint := "https://sms.example.com/send"
	// test writes: connecting and saving the Integration's credentials are the operations under test.
	row := createSMSHTTP(t, c, endpoint)
	assert.Equal(t, siteapi.IntegrationChannelSMS, row.Channel)
	assert.Equal(t, siteapi.IntegrationProviderSmsHttp, row.Provider)
	cfg, ok := row.Config.OneOf.GetSiteSmsHttpConfig()
	require.True(t, ok)
	assert.Empty(t, cfg.Secret)
	assert.Equal(t, endpoint, cfg.Endpoint)
	assert.Equal(t, "test-account", string(cfg.AccountId))
	assert.Equal(t, "Sphericon", string(cfg.From))

	save := func(endpoint, secret string) (*siteapi.SiteIntegrationResource, error) {
		update := siteapi.SiteSmsHttpConfigInput{
			Kind: siteapi.SiteSmsHttpConfigInputKindSmsHttp, Endpoint: endpoint,
			AccountId: "test-account", Secret: siteapi.KeptSecret(secret), From: "Example",
		}
		// test writes: saving the credentials is the operation under test.
		return c.SiteIntegrationsSaveCredentials(ctx, &siteapi.SiteSaveIntegrationCredentialsInput{
			Config: siteapi.SiteIntegrationConfigInput{
				OneOf: siteapi.NewSiteSmsHttpConfigInputSiteIntegrationConfigInputSum(update),
			},
		}, siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.SqListsID), ID: row.ID})
	}
	saved, err := save(endpoint, "")
	require.NoError(t, err)
	cfg, ok = saved.Config.OneOf.GetSiteSmsHttpConfig()
	require.True(t, ok)
	assert.Equal(t, "Example", string(cfg.From))
	assert.Empty(t, cfg.Secret)
	_, err = save("https://another.example.com/send", "")
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/config/secret")
	_, err = save("http://sms.example.com/send", "fresh-key")
	refused = testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/config/endpoint")
	_, err = save("https://another.example.com/send", "fresh-key")
	require.NoError(t, err)
	saved, err = c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.SqListsID), ID: row.ID,
	})
	require.NoError(t, err)
	cfg, ok = saved.Config.OneOf.GetSiteSmsHttpConfig()
	require.True(t, ok)
	assert.Equal(t, "https://another.example.com/send", cfg.Endpoint)
	assert.Empty(t, cfg.Secret)
}

func createSMSHTTP(t *testing.T, c *siteapi.Client, endpoint string) *siteapi.SiteIntegrationResource {
	t.Helper()
	cfg := siteapi.SiteCreateSmsHttpConfigInput{
		Kind: siteapi.SiteCreateSmsHttpConfigInputKindSmsHttp, Endpoint: endpoint,
		AccountId: "test-account", Secret: siteapi.NewSecret("test-secret"), From: "Sphericon",
	}
	// test writes: each caller observes the Integration it connects or sends through it.
	row, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{
			OneOf: siteapi.NewSiteCreateSmsHttpConfigInputSiteCreateIntegrationConfigInputSum(cfg),
		},
		IsDefault: siteapi.NewOptBool(true),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.SqListsID)})
	require.NoError(t, err)
	return row
}

func sendSMSHTTPTest(t *testing.T, c *siteapi.Client) error {
	t.Helper()
	// test writes: each caller observes the Test send's outcome or its translator connection.
	return c.SiteSmsBroadcastsTestSend(t.Context(), &siteapi.SiteTestSendSmsBroadcastInput{
		Phone: "+1 (415) 555-0199",
	}, siteapi.SiteSmsBroadcastsTestSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.SqListsID), ID: idStr(fixtures.BroadcastSqListsSmsOneID)})
}

func TestSiteSMSHTTPTestSendShowsTranslatorAnswer(t *testing.T) {
	var calls atomic.Int32
	translator := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/send", r.URL.Path)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Equal(t, "2026-12-10", r.Header.Get("Sphericon-Version"))
		account, secret, ok := r.BasicAuth()
		assert.True(t, ok)
		assert.Equal(t, "test-account", account)
		assert.Equal(t, "test-secret", secret)
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		assert.JSONEq(t, `{"outboundMessageId":null,"sender":"Sphericon","destination":"+14155550199","text":"Hello one","reportUrl":null,"latestDeliveryAt":null}`, string(body))
		w.Header().Set("Content-Type", "application/json")
		if calls.Add(1) == 1 {
			_, err = io.WriteString(w, `{"status":"accepted","providerMessageId":"provider-123"}`)
			assert.NoError(t, err)
			return
		}
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, err = io.WriteString(w, `{"status":"refused","reason":"destination","code":"INVALID_TO","explanation":"The number is invalid"}`)
		assert.NoError(t, err)
	}))
	t.Cleanup(translator.Close)
	env := testhelper.Setup(t, testhelper.WithSMSHTTPClient(translator.Client()))
	c := env.SiteActor(t, fixtures.SqOwnerEmail)
	// test writes: the Integration is the Test send's route, which the translator observes.
	createSMSHTTP(t, c, translator.URL+"/send")

	params := siteapi.SiteSmsBroadcastsGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.SqListsID), ID: idStr(fixtures.BroadcastSqListsSmsOneID),
	}
	before, err := c.SiteSmsBroadcastsGet(t.Context(), params)
	require.NoError(t, err)
	err = sendSMSHTTPTest(t, c)
	require.NoError(t, err)
	err = sendSMSHTTPTest(t, c)
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Value, "The number is invalid (error INVALID_TO)")
	assert.EqualValues(t, 2, calls.Load())
	after, err := c.SiteSmsBroadcastsGet(t.Context(), params)
	require.NoError(t, err)
	assert.Equal(t, before.Stats, after.Stats)
}

func TestSiteSMSHTTPTestSendDoesNotReachAnUnlistedPrivateHost(t *testing.T) {
	var connections atomic.Int32
	translator := httptest.NewUnstartedServer(http.NotFoundHandler())
	translator.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connections.Add(1)
		}
	}
	translator.StartTLS()
	t.Cleanup(translator.Close)
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SqOwnerEmail)
	// test writes: the Integration supplies the endpoint whose private address the Test send refuses.
	createSMSHTTP(t, c, translator.URL)

	err := sendSMSHTTPTest(t, c)
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Value, "could not reach the SMS translator")
	assert.Zero(t, connections.Load())
}

func TestSiteSMSHTTPTestSendDialsAnAllowlistedPrivateHost(t *testing.T) {
	var connections atomic.Int32
	translator := httptest.NewUnstartedServer(http.NotFoundHandler())
	translator.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connections.Add(1)
		}
	}
	translator.StartTLS()
	t.Cleanup(translator.Close)
	allow, err := webhook.ParseAllowlist(translator.Listener.Addr().String())
	require.NoError(t, err)
	env := testhelper.Setup(t, testhelper.WithConfig(func(cfg *config.Config) {
		cfg.OutboundAllow = allow
	}))
	c := env.SiteActor(t, fixtures.SqOwnerEmail)
	// test writes: the Integration supplies the private endpoint whose connection policy is under test.
	createSMSHTTP(t, c, translator.URL)

	// The production client has no trust root for the test certificate, so the TLS handshake fails.
	err = sendSMSHTTPTest(t, c)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Positive(t, connections.Load())
}
