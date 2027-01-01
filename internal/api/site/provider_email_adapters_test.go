package site_test

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	gosmtp "github.com/emersion/go-smtp"
	"github.com/getsphericon/integrations/providers/ses"
	"github.com/getsphericon/integrations/providers/smtp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
)

// takenMail is what the service behind an adapter took: the envelope and the MIME.
type takenMail struct {
	from string
	to   []string
	mime []byte
}

type journeyRelaySession struct {
	deliveries chan<- takenMail
	from       string
	to         []string
}

func (s *journeyRelaySession) Mail(from string, _ *gosmtp.MailOptions) error {
	s.from = from
	return nil
}

func (s *journeyRelaySession) Rcpt(to string, _ *gosmtp.RcptOptions) error {
	s.to = append(s.to, to)
	return nil
}

func (s *journeyRelaySession) Reset()      { s.from, s.to = "", nil }
func (*journeyRelaySession) Logout() error { return nil }

func (s *journeyRelaySession) Data(r io.Reader) error {
	data, err := io.ReadAll(r)
	if err == nil {
		s.deliveries <- takenMail{from: s.from, to: s.to, mime: data}
	}
	return err
}

// workspaceRelay runs a relay on a port the system allocates and returns the account settings that reach
// it.
func workspaceRelay(t *testing.T, deliveries chan<- takenMail) map[string]string {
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
	return map[string]string{"host": host, "port": port}
}

// sesAccount answers an SES client in place of AWS, as an account with a quota that may or may not
// send, and hands over the messages it takes.
type sesAccount struct {
	stopped    bool
	deliveries chan takenMail
}

func (a *sesAccount) Do(r *http.Request) (*http.Response, error) {
	answer := httptest.NewRecorder()
	answer.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/v2/email/account":
		account := map[string]any{
			"SendingEnabled": !a.stopped, "ProductionAccessEnabled": true,
			"SendQuota": map[string]any{"MaxSendRate": 7, "Max24HourSend": 500},
		}
		if err := json.NewEncoder(answer).Encode(account); err != nil {
			return nil, err
		}
	case "/v2/email/outbound-emails":
		var request struct {
			Content struct {
				Raw struct {
					Data []byte `json:"Data"`
				} `json:"Raw"`
			} `json:"Content"`
			FromEmailAddress string `json:"FromEmailAddress"`
			Destination      struct {
				ToAddresses []string `json:"ToAddresses"`
			} `json:"Destination"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			return nil, err
		}
		a.deliveries <- takenMail{from: request.FromEmailAddress, to: request.Destination.ToAddresses, mime: request.Content.Raw.Data}
		if err := json.NewEncoder(answer).Encode(map[string]string{"MessageId": "accepted"}); err != nil {
			return nil, err
		}
	default:
		answer.WriteHeader(http.StatusNotFound)
	}
	return answer.Result(), nil
}

// bundledMail is a Workspace whose default sender goes through an adapter of the catalog, and the
// messages the service behind it took.
type bundledMail struct {
	env                        *testhelper.TestEnv
	deliveries                 <-chan takenMail
	email, bearer, domain      string
	workspace, account, sender int64
	template                   int64
}

func setupSESMail(t *testing.T, mode string, account *sesAccount) *bundledMail {
	t.Helper()
	account.deliveries = make(chan takenMail, 10)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(journeyExecutor(t, ses.NewWithHTTPClient(account), mode)), testhelper.WorkspaceMailThroughExecutor())
	return &bundledMail{
		env: env, deliveries: account.deliveries, email: fixtures.PressroomOwnerEmail, domain: "mail.pressroom.test",
		bearer:    pressBearer(fixtures.PressroomTokenPrefix, fixtures.PressroomID),
		workspace: fixtures.PressroomID, account: fixtures.ConnectionPressroomSesID, sender: fixtures.IntegrationPressroomSesID, template: fixtures.TemplatePressroomReceiptID,
	}
}

func setupRelayMail(t *testing.T, mode string) *bundledMail {
	t.Helper()
	deliveries := make(chan takenMail, 10)
	settings := workspaceRelay(t, deliveries)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(journeyExecutor(t, smtp.New(smtp.Connection{}, true), mode)), testhelper.WorkspaceMailThroughExecutor())
	raw, err := json.Marshal(settings)
	require.NoError(t, err)
	sealed, err := env.Cipher.Encrypt(raw)
	require.NoError(t, err)
	// test writes: the port of the relay is allocated when it starts, so no row can hold the account's address
	err = env.Unscoped.Connection.UpdateOneID(fixtures.ConnectionPressrouteRelayID).SetAuthorizationEncrypted(sealed).Exec(t.Context())
	require.NoError(t, err)
	return &bundledMail{
		env: env, deliveries: deliveries, email: fixtures.PressrouteOwnerEmail, domain: "mail.pressroute.test",
		bearer:    pressBearer(fixtures.PressrouteTokenPrefix, fixtures.PressrouteID),
		workspace: fixtures.PressrouteID, account: fixtures.ConnectionPressrouteRelayID, sender: fixtures.IntegrationPressrouteRelayID, template: fixtures.TemplatePressrouteReceiptID,
	}
}

// bundledMails are the two adapters of the catalog under test, each run in the server and behind the
// remote executor.
func bundledMails() map[string]func(*testing.T) *bundledMail {
	return map[string]func(*testing.T) *bundledMail{
		"embedded/smtp": func(t *testing.T) *bundledMail { t.Helper(); return setupRelayMail(t, "embedded") },
		"remote/smtp":   func(t *testing.T) *bundledMail { t.Helper(); return setupRelayMail(t, "remote") },
		"embedded/ses":  func(t *testing.T) *bundledMail { t.Helper(); return setupSESMail(t, "embedded", &sesAccount{}) },
		"remote/ses":    func(t *testing.T) *bundledMail { t.Helper(); return setupSESMail(t, "remote", &sesAccount{}) },
	}
}

// received takes the one message the service took.
func (m *bundledMail) received(t *testing.T) takenMail {
	t.Helper()
	select {
	case delivered := <-m.deliveries:
		assert.Empty(t, m.deliveries, "the message was attempted once")
		return delivered
	default:
		t.Fatal("provider received no message")
		return takenMail{}
	}
}

// Checking an account says that its feature is available and sends no mail.
func TestSiteBundledEmailAccountIsChecked(t *testing.T) {
	for name, setup := range bundledMails() {
		t.Run(name, func(t *testing.T) {
			mail := setup(t)
			owner := mail.env.SiteActor(t, mail.email)
			params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(mail.workspace), ConnectionID: eid(mail.account)}

			check, err := owner.SiteConnectionsCheck(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, check.Access)
			assert.Contains(t, check.Features, siteapi.ConnectionFeatureCheck{
				Capability: siteapi.ProviderCapabilityEmailSend, Availability: siteapi.ConnectionCheckStateAvailable,
			})
			assert.Empty(t, mail.deliveries)
		})
	}
}

// An SES account that may not send is reached, and its feature is refused.
func TestSiteBundledEmailAccountThatMayNotSendIsChecked(t *testing.T) {
	for _, mode := range []string{"embedded", "remote"} {
		t.Run(mode, func(t *testing.T) {
			mail := setupSESMail(t, mode, &sesAccount{stopped: true})
			owner := mail.env.SiteActor(t, mail.email)
			params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(mail.workspace), ConnectionID: eid(mail.account)}

			check, err := owner.SiteConnectionsCheck(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, check.Access)
			assert.Contains(t, check.Features, siteapi.ConnectionFeatureCheck{
				Capability: siteapi.ProviderCapabilityEmailSend, Availability: siteapi.ConnectionCheckStateUnavailable,
				Issue: siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssuePermissionDenied),
			})
			assert.Empty(t, mail.deliveries, "checking an unavailable feature does not send mail")
		})
	}
}

// The quota is read through the adapter: SES reports one. A relay has none to read
// (TestRefreshQuotaIgnoresProvidersThatCannotReportOne).
func TestSiteBundledEmailAccountQuotaIsRead(t *testing.T) {
	for name, tc := range map[string]struct {
		setup             func(*testing.T) *bundledMail
		perSecond, perDay *int
	}{
		"embedded/ses": {bundledMails()["embedded/ses"], new(7), new(500)},
		"remote/ses":   {bundledMails()["remote/ses"], new(7), new(500)},
	} {
		t.Run(name, func(t *testing.T) {
			mail := tc.setup(t)
			owner := mail.env.SiteActor(t, mail.email)
			params := siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: eid(mail.workspace), IntegrationID: eid(mail.sender)}
			stored := integrationConfig(t, mail.env, mail.sender)
			form := fakeIntegrationConfigForm(gofakeit.New(1), string(stored.ProviderID), mail.account)
			form.Config.OneOf.SiteGenericConfigInput.Values["from"] = "desk@" + mail.domain

			_, err := owner.SiteIntegrationsSaveCredentials(t.Context(), form, params)

			require.NoError(t, err)
			mail.env.PerformEnqueuedJobs(t, integrations.RefreshQuotaArgs{})
			quota := quotaRead(t, mail.env, mail.account)
			assert.Equal(t, tc.perSecond, quota.ProviderMaxPerSecond)
			assert.Equal(t, tc.perDay, quota.ProviderMaxPerDay)
		})
	}
}

// The adapter delivers the MIME the app built, under the envelope of its sender and recipient.
func TestSiteBundledEmailAdapterSendsATest(t *testing.T) {
	for name, setup := range bundledMails() {
		t.Run(name, func(t *testing.T) {
			mail := setup(t)
			owner := mail.env.SiteActor(t, mail.email)
			params := siteapi.SiteIntegrationsTestSendParams{WorkspaceID: eid(mail.workspace), IntegrationID: eid(mail.sender)}

			result, err := owner.SiteIntegrationsTestSend(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.TestSendSenderIntegration, result.Sender)
			taken := mail.received(t)
			assert.Equal(t, "news@"+mail.domain, taken.from)
			assert.Equal(t, []string{mail.email}, taken.to)
			assertSignedMIME(t, taken.mime, "[Test] Sender setup", "Press Gazette", mail.domain)
		})
	}
}

func TestExternalEmailsSendGoesThroughABundledAdapter(t *testing.T) {
	for name, setup := range bundledMails() {
		t.Run(name, func(t *testing.T) {
			mail := setup(t)
			api := mail.env.ExternalWithToken(t, mail.bearer)
			form := pressReceipt(mail.template, "subscriber@example.com")

			// test writes: the send is the operation under test
			sent, err := api.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

			require.NoError(t, err)
			assert.Equal(t, externalapi.MessageDeliveryStateSent, sent.DeliveryState)
			stored, err := mail.env.Unscoped.OutboundMessage.Get(t.Context(), testhelper.Key(sent.ID))
			require.NoError(t, err)
			assert.Equal(t, deliverystate.Sent, stored.DeliveryState)
			taken := mail.received(t)
			assert.Equal(t, "news@"+mail.domain, taken.from)
			assert.Equal(t, []string{"subscriber@example.com"}, taken.to)
			assertSignedMIME(t, taken.mime, "Hello Ada", "Press Gazette", mail.domain)
		})
	}
}
