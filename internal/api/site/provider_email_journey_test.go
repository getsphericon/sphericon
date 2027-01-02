package site_test

import (
	"bytes"
	"context"
	"fmt"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// journeySchema is the use schema of an email adapter that names the sender's address and name by the
// two fields given.
func journeySchema(t *testing.T, address, name string) string {
	t.Helper()
	text := map[string]any{"type": "string"}
	return testhelper.Document(t, map[string]any{
		"type": "object", "required": []string{address}, "x-identity": []string{address}, "x-sender-name": name,
		"properties": map[string]any{address: text, name: text},
	})
}

// mailProvider is one made-up email Provider: its adapter, the fields its senders are described by, and
// a fixture sender of Press that goes through it.
type mailProvider struct {
	id, address, name string
	senderID          int64
}

func mailProviders() []mailProvider {
	return []mailProvider{
		{"fixture-paper", "alias", "label", fixtures.IntegrationPressPaperID},
		{"fixture-journal", "mailbox", "byline", fixtures.IntegrationPressJournalID},
	}
}

func (p mailProvider) adapter(t *testing.T) *integrationstest.Email {
	t.Helper()
	return integrationstest.NewEmail(p.id, journeySchema(t, p.address, p.name), false)
}

// addressesOn are the addresses the kept senders of the Connection send from.
func addressesOn(t *testing.T, env *testhelper.TestEnv, connectionID int64) []string {
	t.Helper()
	ids := integrationsOn(t, env, connectionID)
	return lo.Map(ids, func(id int64, _ int) string { return integrationConfig(t, env, id).Address })
}

// A Provider known by its manifest alone sends the app's mail in both execution modes: the catalog
// offers it, whatever fields it names a sender by.
func TestSiteMadeUpEmailProviderIsOffered(t *testing.T) {
	for _, mode := range []string{"embedded", "remote"} {
		for _, provider := range mailProviders() {
			t.Run(mode+"/"+provider.id, func(t *testing.T) {
				env := testhelper.Setup(t, journeyExecution(t, provider.adapter(t), mode))
				pia := env.SiteActor(t, fixtures.PressOwnerEmail)
				params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.PressID)}

				catalog, err := pia.SiteConnectionsCatalog(t.Context(), params)

				require.NoError(t, err)
				names := lo.SliceToMap(catalog, func(entry siteapi.SiteProviderCatalogEntry) (string, string) {
					return entry.ProviderID, entry.DisplayName
				})
				assert.Equal(t, "Fixture mail", names[provider.id])
			})
		}
	}
}

// An account of it is connected with its first sender, whose address is the field the schema names and is
// kept in lower case.
func TestSiteMadeUpEmailProviderIsConnectedWithItsSender(t *testing.T) {
	for _, mode := range []string{"embedded", "remote"} {
		for _, provider := range mailProviders() {
			t.Run(mode+"/"+provider.id, func(t *testing.T) {
				env := testhelper.Setup(t, journeyExecution(t, provider.adapter(t), mode))
				pia := env.SiteActor(t, fixtures.PressOwnerEmail)
				params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.PressID)}
				values := siteapi.SiteSenderValues{provider.address: "Desk@MAIL.PRESS.TEST", provider.name: "Press Gazette"}
				form := fakeIntegrationAccountForm(gofakeit.New(1), provider.id, testhelper.SiteAccess(nil, map[string]string{"key": "another"}),
					firstSenderOf(provider.id, siteapi.IntegrationChannelEmail, values))

				account, err := pia.SiteConnectionsCreate(t.Context(), form, params)

				require.NoError(t, err)
				addresses := addressesOn(t, env, testhelper.Key(account.ID))
				assert.Equal(t, []string{"desk@mail.press.test"}, addresses)
			})
		}
	}
}

func TestSiteMadeUpEmailProviderIsChecked(t *testing.T) {
	for _, mode := range []string{"embedded", "remote"} {
		t.Run(mode, func(t *testing.T) {
			env := testhelper.Setup(t, journeyExecution(t, mailProviders()[0].adapter(t), mode))
			pia := env.SiteActor(t, fixtures.PressOwnerEmail)
			params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.PressID), ConnectionID: eid(fixtures.ConnectionPressPaperID)}

			check, err := pia.SiteConnectionsCheck(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, check.Access)
		})
	}
}

// The adapter takes the compiled MIME of a Test send, signed for the Sending domain and tracked, with the
// name its schema's `x-sender-name` holds.
func TestSiteMadeUpEmailProviderSendsATest(t *testing.T) {
	for _, mode := range []string{"embedded", "remote"} {
		for _, provider := range mailProviders() {
			t.Run(mode+"/"+provider.id, func(t *testing.T) {
				adapter := provider.adapter(t)
				env := testhelper.Setup(t, journeyExecution(t, adapter, mode), testhelper.WorkspaceMailThroughExecutor())
				pia := env.SiteActor(t, fixtures.PressOwnerEmail)
				params := siteapi.SiteIntegrationsTestSendParams{WorkspaceID: eid(fixtures.PressID), IntegrationID: eid(provider.senderID)}

				sent, err := pia.SiteIntegrationsTestSend(t.Context(), params)

				require.NoError(t, err)
				assert.False(t, sent.Captured)
				message := assertPressMessage(t, adapter.Sends(), fixtures.PressOwnerEmail, "[Test] Sender setup")
				assert.NotEmpty(t, message.Header.Get("List-Unsubscribe"))
				assert.Contains(t, message.HTML, "/e/o/")
			})
		}
	}
}

// pressReceipt is the Transactional email of the Template to the address.
func pressReceipt(template int64, destination string) *externalapi.SendTransactionalEmailInput {
	return &externalapi.SendTransactionalEmailInput{
		TemplateID:  testhelper.EID[externalapi.EntityID](template),
		Destination: externalapi.EmailAddress(destination),
		Track:       externalapi.NewOptBool(true),
		Variables:   externalapi.NewOptJSONObject(externalapi.JSONObject{"name": jx.Raw(`"Ada"`), "code": jx.Raw(`123456`)}),
	}
}

// pressBearer is the API token of the fixture Workspace, whose secret the fixture makes from its id.
func pressBearer(prefix string, workspaceID int64) string {
	return credentials.APIToken.Value(prefix, fmt.Sprintf("press-token-secret-%021d", workspaceID))
}

// A Transactional email carries no unsubscribe link, and is tracked when the call asks.
func TestExternalEmailsSendGoesThroughAMadeUpProvider(t *testing.T) {
	for _, mode := range []string{"embedded", "remote"} {
		t.Run(mode, func(t *testing.T) {
			adapter := mailProviders()[0].adapter(t)
			env := testhelper.Setup(t, journeyExecution(t, adapter, mode), testhelper.WorkspaceMailThroughExecutor())
			api := env.ExternalWithToken(t, pressBearer(fixtures.PressTokenPrefix, fixtures.PressID))
			form := pressReceipt(fixtures.TemplatePressReceiptID, "reader@example.com")

			// test writes: the send is the operation under test
			sent, err := api.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

			require.NoError(t, err)
			assert.Equal(t, externalapi.MessageDeliveryStateSent, sent.DeliveryState)
			message := assertPressMessage(t, adapter.Sends(), "reader@example.com", "Hello Ada")
			assert.Empty(t, message.Header.Get("List-Unsubscribe"))
			assert.Contains(t, message.HTML, "/e/o/")
			assert.Contains(t, message.Text, "123456")
			assert.Contains(t, message.HTML, "123456")
		})
	}
}

// The answer of a remote executor lost after the adapter took the message leaves it Unconfirmed: it may
// have gone out, so it is never sent again
// (TestExternalEmailsSendRetryOfAnUnconfirmedSendMakesNoSecondProviderCall).
func TestExternalEmailsSendWhoseExecutorsAnswerIsLostIsUnconfirmed(t *testing.T) {
	adapter := mailProviders()[0].adapter(t)
	env := testhelper.Setup(t, journeyExecution(t, adapter, "remote"), testhelper.WorkspaceMailThroughExecutor())
	api := env.ExternalWithToken(t, pressBearer(fixtures.PressTokenPrefix, fixtures.PressID))
	form := pressReceipt(fixtures.TemplatePressReceiptID, "unanswered@example.com")

	// test writes: the send is the operation under test
	sent, err := api.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateUnconfirmed, sent.DeliveryState)
	assertPressMessage(t, adapter.Sends(), "unanswered@example.com", "Hello Ada")
}

// A refusal of the Connection's authorization is recorded on the Connection, which holds what sends
// through it from then on.
func TestExternalEmailsSendRefusedByTheProviderHoldsItsConnection(t *testing.T) {
	for _, mode := range []string{"embedded", "remote"} {
		t.Run(mode, func(t *testing.T) {
			adapter := mailProviders()[0].adapter(t)
			env := testhelper.Setup(t, journeyExecution(t, adapter, mode), testhelper.WorkspaceMailThroughExecutor())
			api := env.ExternalWithToken(t, pressBearer(fixtures.PressTokenPrefix, fixtures.PressID))
			form := pressReceipt(fixtures.TemplatePressReceiptID, "revoked@example.com")

			// test writes: the send is the operation under test
			_, err := api.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

			testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assertPressMessage(t, adapter.Sends(), "revoked@example.com", "Hello Ada")
			state := quotaRead(t, env, fixtures.ConnectionPressPaperID)
			assert.NotNil(t, state.ProviderRefusedAt)
		})
	}
}

// A Connection whose authorization the Provider refused is asked for no delivery.
func TestExternalEmailsSendThroughARefusedConnectionMakesNoAttempt(t *testing.T) {
	adapter := mailProviders()[0].adapter(t)
	env := testhelper.Setup(t, journeyExecution(t, adapter, "remote"), testhelper.WorkspaceMailThroughExecutor())
	api := env.ExternalWithToken(t, pressBearer(fixtures.PressheldTokenPrefix, fixtures.PressheldID))
	form := pressReceipt(fixtures.TemplatePressheldReceiptID, "held@example.com")

	// test writes: the refused send is the operation under test
	_, err := api.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	attempts := adapter.Sends()
	assert.Empty(t, attempts)
	messages, err := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.WorkspaceID(fixtures.PressheldID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, messages, "a hold records nothing")
}

// postPressReport posts a delivery report of the made-up Provider to the hook of Press's sender, with
// the secret, and returns the status of the answer.
func postPressReport(t *testing.T, env *testhelper.TestEnv, secret string) int {
	t.Helper()
	report := httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.HookEndpoint.Link(fixtures.IntegrationPressPaperIngestKey).String(), strings.NewReader(`{}`))
	report.Header.Set("Content-Type", "application/json")
	report.Header.Set("X-Fixture-Signature", secret)
	return env.Serve(report).Code
}

// pressBounces are the Messages the queued notices of a bounce are about, with the Provider's id of each.
func pressBounces(t *testing.T, env *testhelper.TestEnv) map[int64]string {
	t.Helper()
	notices := testhelper.Queued[*sendingevents.MessageDelivery](t, env, systemevent.EmailBounced)
	return lo.SliceToMap(notices, func(n *sendingevents.MessageDelivery) (int64, string) {
		return n.OutboundMessageID, n.ProviderMessageID
	})
}

// A report is matched to the Message it is about by the Provider's id of it.
func TestAReportOfAMadeUpProviderIsMatchedToItsMessage(t *testing.T) {
	for _, mode := range []string{"embedded", "remote"} {
		t.Run(mode, func(t *testing.T) {
			env := testhelper.Setup(t, journeyExecution(t, mailProviders()[0].adapter(t), mode))

			answered := postPressReport(t, env, "fixture-hook-secret")

			assert.Equal(t, http.StatusOK, answered)
			bounces := pressBounces(t, env)
			assert.Equal(t, map[int64]string{fixtures.OutboundMessagePressReceiptID: "receipt-123"}, bounces)
		})
	}
}

func TestAReportSignedWithAnotherSecretIsRefused(t *testing.T) {
	for _, mode := range []string{"embedded", "remote"} {
		t.Run(mode, func(t *testing.T) {
			env := testhelper.Setup(t, journeyExecution(t, mailProviders()[0].adapter(t), mode))

			answered := postPressReport(t, env, "invalid")

			assert.Equal(t, http.StatusForbidden, answered)
			bounces := pressBounces(t, env)
			assert.Empty(t, bounces)
		})
	}
}

// A Provider repeats a report whose answer it did not get: the second one is taken and adds no notice.
func TestARepeatedReportIsTakenOnce(t *testing.T) {
	for _, mode := range []string{"embedded", "remote"} {
		t.Run(mode, func(t *testing.T) {
			env := testhelper.Setup(t, journeyExecution(t, mailProviders()[0].adapter(t), mode))
			// test writes: the first report is what the second repeats: the order is the rule under test
			first := postPressReport(t, env, "fixture-hook-secret")
			require.Equal(t, http.StatusOK, first)

			answered := postPressReport(t, env, "fixture-hook-secret")

			assert.Equal(t, http.StatusOK, answered)
			notices := testhelper.Queued[*sendingevents.MessageDelivery](t, env, systemevent.EmailBounced)
			messages := lo.Map(notices, func(n *sendingevents.MessageDelivery, _ int) int64 { return n.OutboundMessageID })
			assert.Equal(t, []int64{fixtures.OutboundMessagePressReceiptID}, messages)
		})
	}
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
		return testhelper.ConfiguredProviderExecution(t, adapter.Provider(), grpc.UnaryInterceptor(dropJourneyAcknowledgement))
	}
	return testhelper.WithEmbeddedProvider(adapter.Provider())
}

func journeyExecutor(t *testing.T, adapter providerexec.Provider, mode string) providerexec.Executor {
	t.Helper()
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(adapter))
	if mode == "remote" {
		return integrationstest.Remote(t, registry)
	}
	return registry
}

// assertJourneyMessage takes the one delivery attempt made and checks that it is Acme's mail to the
// recipient.
func assertJourneyMessage(t *testing.T, sends <-chan *v1.SendEmailRequest, to, subject string) {
	t.Helper()
	assertDeliveryAttempt(t, sends, to, subject, "Acme Gazette", "mail.acme.com")
}

// assertPressMessage is assertJourneyMessage for the mail of Press.
func assertPressMessage(t *testing.T, sends <-chan *v1.SendEmailRequest, to, subject string) testhelper.SunkMail {
	t.Helper()
	message := assertDeliveryAttempt(t, sends, to, subject, "Press Gazette", "mail.press.test")
	assert.Empty(t, sends, "the message was attempted once")
	return message
}

func assertDeliveryAttempt(t *testing.T, sends <-chan *v1.SendEmailRequest, to, subject, sender, domain string) testhelper.SunkMail {
	t.Helper()
	var req *v1.SendEmailRequest
	select {
	case req = <-sends:
	default:
		t.Fatal("no delivery attempt")
	}
	assert.Equal(t, "news@"+domain, req.GetEnvelopeFrom())
	assert.Equal(t, []string{to}, req.GetEnvelopeTo())
	assertSignedMIME(t, req.GetMime(), subject, sender, domain)
	message, err := testhelper.ReadMail(req.GetMime())
	require.NoError(t, err)
	return message
}

// assertSignedMIME checks a message from news@ of the Sending domain: its headers, its signature and its
// two alternative parts.
func assertSignedMIME(t *testing.T, raw []byte, subject, sender, domain string) {
	t.Helper()
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	require.NoError(t, err)
	from, err := msg.Header.AddressList("From")
	require.NoError(t, err)
	assert.Equal(t, []*mail.Address{{Name: sender, Address: "news@" + domain}}, from)
	replyTo, err := msg.Header.AddressList("Reply-To")
	require.NoError(t, err)
	assert.Equal(t, []*mail.Address{{Address: "help@" + domain}}, replyTo)
	assert.Equal(t, subject, msg.Header.Get("Subject"))
	assert.Contains(t, msg.Header.Get("DKIM-Signature"), "d="+domain)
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
