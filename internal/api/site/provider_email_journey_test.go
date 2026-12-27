package site_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/getsphericon/sphericon/config"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestSiteProviderEmailJourney(t *testing.T) {
	for _, scenario := range []struct {
		mode, id, addressField, nameField string
	}{
		{mode: "embedded", id: "fixture-paper", addressField: "alias", nameField: "label"},
		{mode: "remote", id: "fixture-paper", addressField: "alias", nameField: "label"},
		{mode: "embedded", id: "fixture-journal", addressField: "mailbox", nameField: "byline"},
		{mode: "remote", id: "fixture-journal", addressField: "mailbox", nameField: "byline"},
	} {
		t.Run(scenario.mode+"/"+scenario.id, func(t *testing.T) {
			address, name := scenario.addressField, scenario.nameField
			schema := fmt.Sprintf(`{"type":"object","required":[%[1]q],"x-identity":[%[1]q],"x-sender-name":%[2]q,"properties":{%[1]q:{"type":"string"},%[2]q:{"type":"string"}}}`, address, name)
			provider := integrationstest.NewEmail(scenario.id, schema, scenario.mode == "embedded")
			env := testhelper.Setup(t, journeyExecution(t, provider, scenario.mode), testhelper.WorkspaceMailThroughExecutor())
			emailJourney(t, env, provider, address, name)
		})
	}
}

func emailJourney(t *testing.T, env *testhelper.TestEnv, provider *integrationstest.Email, address, name string) {
	t.Helper()
	site := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	entries, err := site.SiteConnectionsCatalog(ctx, siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme()})
	require.NoError(t, err)
	entry, offered := lo.Find(entries, func(entry siteapi.SiteProviderCatalogEntry) bool {
		return entry.ProviderID == provider.ID
	})
	require.True(t, offered)
	assert.Equal(t, "Fixture mail", entry.DisplayName)

	// test writes: create and select the account's first sender, then send and observe MIME at the executor.
	account, err := site.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		Name: "Fixture account", ProviderID: provider.ID, Authorization: siteapi.ConnectionSettings{"key": "fixture"},
		Sender: firstSenderOf(provider.ID, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{address: "News@MAIL.ACME.COM", name: "Acme Gazette"}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
	// test writes: verify access through the installed adapter.
	check, err := site.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceID: acme(), ConnectionID: account.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, check.Access)

	sender := senderOfAccount(ctx, t, site, acme(), account.ID)
	assert.Equal(t, "news@mail.acme.com", sender.Config.OneOf.SiteGenericConfig.Address)
	const hookSecret = "fixture-hook-secret"
	// test writes: save the default route and callback adapter used by the delivery journey.
	updated, err := site.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
		IsDefault: siteapi.NewOptBool(true),
		Inbound:   siteapi.NewOptNilSiteInboundInput(inboundOf("delivery-report", map[string]string{"secret": hookSecret})),
	},
		siteapi.SiteIntegrationsUpdateParams{WorkspaceID: acme(), IntegrationID: sender.ID})
	require.NoError(t, err)

	// test writes: test delivery exposes compiled MIME and signing to the offline adapter.
	testSend, err := site.SiteIntegrationsTestSend(ctx, siteapi.SiteIntegrationsTestSendParams{WorkspaceID: acme(), IntegrationID: sender.ID})
	require.NoError(t, err)
	assert.False(t, testSend.Captured)
	testMIME := assertJourneyMessage(t, provider.Sends(), fixtures.OwnerJohnEmail, "[Test] Sender setup")
	assert.Contains(t, testMIME, "List-Unsubscribe")
	assert.Contains(t, testMIME, "/e/o/")

	api := env.ExternalScoped(t, apitokens.ScopeEmailsSend, apitokens.ScopeMessagesRead)
	input := &externalapi.SendTransactionalEmailInput{
		TemplateID:  testhelper.EID[externalapi.EntityID](fixtures.TemplateWithVariablesID),
		Destination: "subscriber@example.com",
		Track:       externalapi.NewOptBool(true),
		Variables:   externalapi.NewOptJSONObject(externalapi.JSONObject{"name": jx.Raw(`"Ada"`), "code": jx.Raw(`123456`)}),
	}
	// test writes: the real transactional send is the message later correlated with the provider report.
	accepted, err := api.EmailsSend(ctx, input, externalapi.EmailsSendParams{})
	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSent, accepted.DeliveryState)
	sentMIME := assertJourneyMessage(t, provider.Sends(), "subscriber@example.com", "Hello Ada")
	assert.NotContains(t, sentMIME, "List-Unsubscribe")
	assert.Contains(t, sentMIME, "/e/o/")
	assert.Contains(t, sentMIME, "123456")

	hook, err := url.Parse(updated.HookURL)
	require.NoError(t, err)
	callback := func(secret string) int {
		r := httptest.NewRequestWithContext(ctx, http.MethodPost, hook.Path, strings.NewReader(`{}`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Fixture-Signature", secret)
		return env.Serve(r).Code
	}
	assert.Equal(t, http.StatusForbidden, callback("invalid"))
	require.Equal(t, http.StatusOK, callback(hookSecret))
	require.Equal(t, http.StatusOK, callback(hookSecret))
	notices := testhelper.Queued[*sendingevents.MessageDelivery](t, env, systemevent.EmailBounced)
	assert.Equal(t, []externalapi.EntityID{accepted.ID}, lo.Map(notices, func(n *sendingevents.MessageDelivery, _ int) externalapi.EntityID {
		return testhelper.EID[externalapi.EntityID](n.OutboundMessageID)
	}))
	assert.Equal(t, []string{"receipt-123"}, lo.Map(notices, func(n *sendingevents.MessageDelivery, _ int) string {
		return n.ProviderMessageID
	}))
	// test writes: verify that the bounced destination is skipped by the next send.
	suppressed, err := api.EmailsSend(ctx, input, externalapi.EmailsSendParams{})
	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSkipped, suppressed.DeliveryState)
	assert.Empty(t, provider.Sends(), "the bounce prevents another delivery attempt")

	input.Destination = "unanswered@example.com"
	// The idempotency key binds the exact request body. A single map entry encodes in stable order.
	input.Variables = externalapi.NewOptJSONObject(externalapi.JSONObject{"name": jx.Raw(`"Ada"`)})
	params := externalapi.EmailsSendParams{IdempotencyKey: externalapi.NewOptString("unanswered")}
	// test writes: the lost delivery response leaves an Unconfirmed message.
	first, err := api.EmailsSend(ctx, input, params)
	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateUnconfirmed, first.DeliveryState)
	assertJourneyMessage(t, provider.Sends(), "unanswered@example.com", "Hello Ada")
	// test writes: replaying the idempotency key must return that message without a send.
	retry, err := api.EmailsSend(ctx, input, params)
	require.NoError(t, err)
	assert.Equal(t, first.ID, retry.ID)
	assert.Equal(t, first.DeliveryState, retry.DeliveryState)
	history, err := api.MessagesGet(ctx, externalapi.MessagesGetParams{MessageID: first.ID})
	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateUnconfirmed, history.DeliveryState)
	assert.Empty(t, provider.Sends())

	input.Destination = "revoked@example.com"
	// test writes: a refusal of the Connection's authorization holds the Integration.
	_, err = api.EmailsSend(ctx, input, externalapi.EmailsSendParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assertJourneyMessage(t, provider.Sends(), "revoked@example.com", "Hello Ada")
	_, named := testhelper.AttentionItemAbout(attentionOf(t, site, acme()), siteapi.AttentionKindConnectionProviderRefused, testhelper.Key(account.ID))
	assert.True(t, named)
	// test writes: another request must stop at the hold.
	_, err = api.EmailsSend(ctx, input, externalapi.EmailsSendParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Empty(t, provider.Sends(), "a held Integration makes no delivery attempt")
}

// dropJourneyAcknowledgement simulates a broken connection after the adapter accepted the message.
func dropJourneyAcknowledgement(ctx context.Context, req any, _ *grpc.UnaryServerInfo, call grpc.UnaryHandler) (any, error) {
	result, err := call(ctx, req)
	send, ok := req.(*v1.SendEmailRequest)
	if ok && err == nil && send.GetEnvelopeTo()[0] == "unanswered@example.com" {
		return nil, status.Error(codes.Unavailable, "response lost")
	}
	return result, err
}

func journeyExecution(t *testing.T, adapter *integrationstest.Email, mode string) testhelper.Option {
	t.Helper()
	if mode == "remote" {
		return configuredProviderExecution(t, adapter.Provider(), grpc.UnaryInterceptor(dropJourneyAcknowledgement))
	}
	return testhelper.WithEmbeddedProvider(adapter.Provider())
}

func configuredProviderExecution(t *testing.T, adapter providerexec.Provider, options ...grpc.ServerOption) testhelper.Option {
	t.Helper()
	service, _ := testhelper.ProviderExecutorServer(t, adapter, options...)
	execution, err := json.Marshal(struct {
		Services map[string]config.RemoteExecutor `json:"services"`
		Routes   map[string]string                `json:"routes"`
	}{
		Services: map[string]config.RemoteExecutor{"fixture-service": service},
		Routes:   map[string]string{adapter.Manifest.GetProviderId(): "fixture-service"},
	})
	require.NoError(t, err)
	cache := filepath.Join(t.TempDir(), "providers.json")
	return testhelper.WithConfig(func(cfg *config.Config) {
		cfg.ProviderExecution = string(execution)
		cfg.ProviderCatalogCache = cache
	})
}

func journeyExecutor(t *testing.T, adapter providerexec.Provider, mode string) providerexec.Executor {
	t.Helper()
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(adapter))
	if mode == "remote" {
		return integrationstest.Remote(t, registry)
	}
	return registry
}

func assertJourneyMessage(t *testing.T, sends <-chan *v1.SendEmailRequest, to, subject string) string {
	t.Helper()
	var req *v1.SendEmailRequest
	select {
	case req = <-sends:
	default:
		t.Fatal("no delivery attempt")
	}
	assert.Equal(t, "news@mail.acme.com", req.GetEnvelopeFrom())
	assert.Equal(t, []string{to}, req.GetEnvelopeTo())
	assertJourneyMIME(t, req.GetMime(), subject)
	return string(req.GetMime())
}

func assertJourneyMIME(t *testing.T, raw []byte, subject string) {
	t.Helper()
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	require.NoError(t, err)
	from, err := msg.Header.AddressList("From")
	require.NoError(t, err)
	assert.Equal(t, []*mail.Address{{Name: "Acme Gazette", Address: "news@mail.acme.com"}}, from)
	replyTo, err := msg.Header.AddressList("Reply-To")
	require.NoError(t, err)
	assert.Equal(t, []*mail.Address{{Address: "help@mail.acme.com"}}, replyTo)
	assert.Equal(t, subject, msg.Header.Get("Subject"))
	assert.Contains(t, msg.Header.Get("DKIM-Signature"), "d=mail.acme.com")
	mediaType, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	require.NoError(t, err)
	require.Equal(t, "multipart/alternative", mediaType)
	parts := multipart.NewReader(msg.Body, params["boundary"])
	plain, err := parts.NextPart()
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(plain.Header.Get("Content-Type"), "text/plain"))
	html, err := parts.NextPart()
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(html.Header.Get("Content-Type"), "text/html"))
}
