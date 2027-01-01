package hooks_test

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/testsendreceipt"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/testsendreceipts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The hook over HTTP for an Integration on the `ses` Inbound adapter, SNS form (ADR 0254): Amazon
// SNS posts the SES notification as text/plain. The notifications in testdata/sns are signed with
// the test certificate the test environment trusts (inbound.TestCertificates), for the topic the
// Acme SES Integration names in its settings. These tests hold what the hook answers and leaves
// behind.

// snsNotification reads a signed SNS body from testdata/sns.
func snsNotification(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "sns", name+".json"))
	require.NoError(t, err)
	return string(b)
}

// snsSigner signs SNS notifications with a key made for the test, and is the Certificates the
// test Instance trusts (testhelper.WithSNSCertificates), so a test posts any SES message through the
// SNS form without a signed fixture.
type snsSigner struct {
	key  *rsa.PrivateKey
	cert *x509.Certificate
}

const (
	snsTestCertURL = "https://sns.eu-west-1.amazonaws.com/SimpleNotificationService-signer.pem"
	// snsAcmeTopic is the topic the Acme SES Integration of the fixtures names.
	snsAcmeTopic = "arn:aws:sns:eu-west-1:123456789012:acme-ses-events"
)

func newSNSSigner(t *testing.T) *snsSigner {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "sns.eu-west-1.amazonaws.com"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	require.NoError(t, err)
	cert, err := x509.ParseCertificate(der)
	require.NoError(t, err)
	return &snsSigner{key: key, cert: cert}
}

// Certificate serves the signer's certificate.
func (s *snsSigner) Certificate(context.Context, string) (*x509.Certificate, error) {
	return s.cert, nil
}

// notification is the SNS body (signature version 2) of message, the SES event as JSON, for the
// Acme SES Integration's topic.
func (s *snsSigner) notification(t *testing.T, id, message string) string {
	t.Helper()
	n := map[string]string{
		"Message": message, "MessageId": id, "SignatureVersion": "2", "SigningCertURL": snsTestCertURL,
		"Timestamp": "2026-01-01T00:00:00.000Z", "TopicArn": snsAcmeTopic, "Type": "Notification",
	}
	toSign := "Message\n" + n["Message"] + "\nMessageId\n" + n["MessageId"] + "\nTimestamp\n" + n["Timestamp"] +
		"\nTopicArn\n" + n["TopicArn"] + "\nType\n" + n["Type"] + "\n"
	digest := sha256.Sum256([]byte(toSign))
	sig, err := rsa.SignPKCS1v15(rand.Reader, s.key, crypto.SHA256, digest[:])
	require.NoError(t, err)
	n["Signature"] = base64.StdEncoding.EncodeToString(sig)
	out, err := json.Marshal(n)
	require.NoError(t, err)
	return string(out)
}

func postSNS(t *testing.T, env *testhelper.TestEnv, key, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.HookEndpoint.Link(key).String(), strings.NewReader(body))
	req.Header.Set("Content-Type", "text/plain; charset=UTF-8")
	return env.Serve(req)
}

// A hard bounce for a known Contact publishes one failure linked to it, keyed by the
// SNS message id plus the recipient, with the From domain echoed, and suppresses it.
func TestSESHookSuppressesAHardBounce(t *testing.T) {
	env := setupHooks(t)

	rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, "hard-bounce"))
	require.Equal(t, http.StatusOK, rec.Code)

	got := failuresFor(t, env, fixtures.ContactAliceEmail)
	actions := deliveryActions(got)
	require.Equal(t, []string{systemevent.EmailBounced}, actions)
	assert.Equal(t, systemevent.EmailBounced, got[0].Action)
	assert.Equal(t, systemevent.BounceKindHard, got[0].BounceKind)
	assert.EqualValues(t, fixtures.ContactAliceID, got[0].ContactID)
	assert.Equal(t, "codebasics.dev", got[0].SendingDomain)
	assert.Equal(t, "ses", got[0].Provider)

	addressSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
	assert.True(t, addressSuppressed)
}

// A soft bounce is published (the rates read it) and never suppresses.
func TestSESHookRecordsASoftBounceWithoutSuppressing(t *testing.T) {
	env := setupHooks(t)

	softBounce := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, "soft-bounce"))
	require.Equal(t, http.StatusOK, softBounce.Code)

	got := failuresFor(t, env, "soft@example.com")
	actions := deliveryActions(got)
	require.Equal(t, []string{systemevent.EmailBounced}, actions)
	assert.Equal(t, systemevent.BounceKindSoft, got[0].BounceKind)
	addressSuppressed := suppressed(t, env, "soft@example.com")
	assert.False(t, addressSuppressed)
}

// A stored bounce carries the recipient's code, the mapped subtype, or the first code
// in the diagnostic. A notice without any of these keeps the property absent.
func TestSESBounceStatusCodeInEventLog(t *testing.T) {
	for _, tc := range []struct{ sample, address, want string }{
		{"mailboxfull", "soft@example.com", "4.2.2"},
		{"mailboxfull", "override@example.com", "4.7.1"},
		{"general", "soft@example.com", "4.2.2"},
		{"soft-bounce", "soft@example.com", ""},
	} {
		t.Run(tc.sample+"/"+tc.address, func(t *testing.T) {
			env := setupHooks(t)

			rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, tc.sample))

			require.Equal(t, http.StatusOK, rec.Code)
			got := failuresFor(t, env, tc.address)
			actions := deliveryActions(got)
			require.Equal(t, []string{systemevent.EmailBounced}, actions)
			assert.Equal(t, tc.want, got[0].StatusCode)
		})
	}
}

// A complaint for an address that is no Contact is still published (so it is suppressed),
// without a Contact link.
func TestSESHookSuppressesAComplaintForAnUnknownAddress(t *testing.T) {
	env := setupHooks(t)

	complaint := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, "complaint"))
	require.Equal(t, http.StatusOK, complaint.Code)

	got := failuresFor(t, env, "stranger@example.com")
	actions := deliveryActions(got)
	require.Equal(t, []string{systemevent.EmailComplained}, actions)
	assert.Equal(t, systemevent.EmailComplained, got[0].Action)
	assert.Zero(t, got[0].ContactID)
	addressSuppressed := suppressed(t, env, "stranger@example.com")
	assert.True(t, addressSuppressed)
}

// A signed notification from a topic the Integration did not name is refused and changes
// nothing: an SNS signature proves AWS sent it, not whose topic it came from.
func TestSESHookRefusesANotificationFromAnotherTopic(t *testing.T) {
	env := setupHooks(t)

	rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, "other-topic"))

	assert.Equal(t, http.StatusForbidden, rec.Code)
	failures := failuresFor(t, env, "victim@example.com")
	assert.Empty(t, failures)
	addressSuppressed := suppressed(t, env, "victim@example.com")
	assert.False(t, addressSuppressed)
}

// An SES Integration that names no topic fails closed, even for a notification that is
// validly signed.
func TestSESHookFailsClosedWithoutATopic(t *testing.T) {
	env := setupHooks(t)

	rec := postSNS(t, env, fixtures.IntegrationGlobexSesNoTopicIngestKey, snsNotification(t, "hard-bounce"))

	assert.Equal(t, http.StatusForbidden, rec.Code)
	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	assert.Empty(t, failures)
}

// A notification that is not signed by AWS, or is not SNS at all, changes nothing.
func TestSESHookRefusesAnUnsignedOrUnreadableRequest(t *testing.T) {
	var notification map[string]string
	signed := []byte(snsNotification(t, "hard-bounce"))
	require.NoError(t, json.Unmarshal(signed, &notification))
	notification["Signature"] = "Ym9ndXM="
	forged := wireJSON(notification)
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"a forged signature", forged, http.StatusForbidden},
		{"no JSON", "not json", http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupHooks(t)

			rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, tc.body)

			assert.Equal(t, tc.status, rec.Code)
			failures := failuresFor(t, env, fixtures.ContactAliceEmail)
			assert.Empty(t, failures)
		})
	}
}

// A subscription confirmation is performed.
func TestSESHookConfirmsASubscription(t *testing.T) {
	env := setupHooks(t)

	rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, "confirmation"))

	require.Equal(t, http.StatusOK, rec.Code)
	urls := env.Confirmations.URLs()
	assert.Equal(t, []string{"https://sns.eu-west-1.amazonaws.com/?Action=ConfirmSubscription&TopicArn=arn:aws:sns:eu-west-1:123456789012:acme-ses-events&Token=abc"}, urls)
}

// A confirmation that fails is a 5xx, so SNS resends it.
func TestSESHookAnswers5xxWhenTheConfirmationFails(t *testing.T) {
	env := setupHooks(t)
	env.Confirmations.Fail(errors.New("down"))

	rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, "confirmation"))

	assert.Equal(t, http.StatusBadGateway, rec.Code)
}

// An SNS redelivery of a notification whose fact was taken (fixtures/event_receipts.yml) records
// nothing.
func TestSESHookDedupesRedelivery(t *testing.T) {
	signer := newSNSSigner(t)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return hookClock }), testhelper.WithSNSCertificates(signer))
	message := wireJSON(map[string]any{
		"notificationType": "Bounce", "mail": sesSource,
		"bounce": sesBounceOf("Permanent", "General", sesRecipient(fixtures.ContactAliceEmail)),
	})

	rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, signer.notification(t, "taken-sns", message))

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	assert.Empty(t, failures)
}

// SES complaints and bounces are counted by provider and status.
func TestSESHookCountsAComplaint(t *testing.T) {
	for _, tc := range []struct {
		sample, status string
		recipients     float64
	}{{"complaint", "complaint", 1}, {"hard-bounce", "bounce", 2}} {
		t.Run(tc.status, func(t *testing.T) {
			env := setupHooks(t)
			metricstest.StartMetrics(t)

			rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, tc.sample))

			require.Equal(t, http.StatusOK, rec.Code)
			scrape := metricstest.ScrapeMetrics(t)
			outcomes := scrape.Value(t, "email_send_outcomes_total", map[string]string{"provider": "ses", "status": tc.status})
			assert.InDelta(t, tc.recipients, outcomes, 0)
		})
	}
}

// An SES Integration that names no adapter has no hook that reads SNS callbacks: the
// provider implies none, so a notice posted to its key is refused and changes nothing.
func TestSESIntegrationWithNoAdapterReadsNoSNSCallbacks(t *testing.T) {
	env := setupHooks(t)

	rec := postSNS(t, env, fixtures.IntegrationAcmeSesNoAdapterIngestKey, snsNotification(t, "hard-bounce"))

	require.Equal(t, http.StatusNotFound, rec.Code)
	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	assert.Empty(t, failures)
}

// unreachable is a certificate host that fails every fetch with err.
type unreachable struct{ err error }

func (u unreachable) Certificate(context.Context, string) (*x509.Certificate, error) {
	return nil, u.err
}

// A certificate we cannot fetch is our failure, not an unauthentic request: 5xx, so SNS
// retries, and nothing is published.
func TestSESHookAnswers5xxWhenTheCertificateIsUnavailable(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithSNSCertificates(unreachable{errors.New("certificate host unreachable")}))

	rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, "hard-bounce"))

	assert.Equal(t, http.StatusBadGateway, rec.Code)
	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	assert.Empty(t, failures)
}

// A signing certificate on a host that is not Amazon's is the sender's fault: 4xx, and the
// certificate is never fetched.
func TestSESHookRefusesACertificateOnAnotherHost(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithSNSCertificates(unreachable{errors.New("must not be fetched")}))
	var notification map[string]string
	body := snsNotification(t, "hard-bounce")
	require.NoError(t, json.Unmarshal([]byte(body), &notification))
	notification["SigningCertURL"] = "https://evil.example.com/SimpleNotificationService.pem"
	forged, err := json.Marshal(notification)
	require.NoError(t, err)

	rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, string(forged))

	assert.Equal(t, http.StatusForbidden, rec.Code)
	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	assert.Empty(t, failures)
}

// A callback authenticated for either SES form is refused by the other form, and taken by its
// own.
func TestSESFormsRefuseEachOthersCallbacks(t *testing.T) {
	sns := func(t *testing.T, env *testhelper.TestEnv, key string) *httptest.ResponseRecorder {
		t.Helper()
		return postSNS(t, env, key, snsNotification(t, "hard-bounce"))
	}
	eventPublishing := func(t *testing.T, env *testhelper.TestEnv, key string) *httptest.ResponseRecorder {
		t.Helper()
		return postFeedback(t, env, key, secretA, failureBody("evt_1", fixtures.ContactAliceEmail, true))
	}
	for _, tc := range []struct {
		name, key string
		post      func(*testing.T, *testhelper.TestEnv, string) *httptest.ResponseRecorder
		status    int
		providers []string
	}{
		{"sns at event publishing", fixtures.IntegrationAcmeGenericAIngestKey, sns, http.StatusForbidden, []string{}},
		{"event publishing at sns", fixtures.IntegrationAcmeSesIngestKey, eventPublishing, http.StatusForbidden, []string{}},
		{"sns at sns", fixtures.IntegrationAcmeSesIngestKey, sns, http.StatusOK, []string{string(providers.ID("ses"))}},
		{"event publishing at event publishing", fixtures.IntegrationAcmeGenericAIngestKey, eventPublishing, http.StatusOK, []string{string(providers.ID("ses"))}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupHooks(t)

			rec := tc.post(t, env, tc.key)

			require.Equal(t, tc.status, rec.Code)
			recorded := lo.Map(failuresFor(t, env, fixtures.ContactAliceEmail), func(e sendingevents.MessageDelivery, _ int) string { return e.Provider })
			assert.Equal(t, tc.providers, recorded)
		})
	}
}

// Real sends use the clock the fixture Workspace's Staff holds have already lapsed at.
func setupPreviewHooks(t *testing.T, opts ...testhelper.Option) (*testhelper.TestEnv, *testhelper.Clock) {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, append(opts, testhelper.WithClock(clock.Now))...)
	clock.Set(env.FixturesNow())
	return env, clock
}

// The callback that arrives while the Test send is still in flight is retried, then matched to the
// id the send returned. The test sends to an address no stored receipt names, so the early callback
// meets only the pending receipt.
//
// request sequence: the callback racing its own Test send, and SNS retrying it, is the rule.
func TestSESRecognizesTheReceiptOfATestSendWithoutHeadersOrTags(t *testing.T) {
	const address = "in-flight@example.com"
	signer := newSNSSigner(t)
	body := signer.notification(t, "in-flight", wireJSON(map[string]any{
		"notificationType": "Bounce", "mail": map[string]any{"messageId": "<test-1@sphericon.test>"},
		"bounce": sesBounceOf("Transient", "General", sesRecipient(address)),
	}))
	var env *testhelper.TestEnv
	var earlyStatus int
	env, _ = setupPreviewHooks(t, testhelper.Committed(), testhelper.WithSNSCertificates(signer),
		testhelper.DuringCustomerSend(func() {
			earlyStatus = postSNS(t, env, fixtures.IntegrationAcmeSesLiveIngestKey, body).Code
		}))
	// test writes: the Test send is the operation the race is run against; its receipt must be pending while the send runs
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteEmailBroadcastsTestSend(t.Context(),
		&siteapi.SiteTestSendEmailBroadcastInput{Email: siteapi.EmailAddress(address)},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastDraftOnSesID)})
	require.NoError(t, err)
	sent := env.CustomerMail.Messages()
	recipients := lo.Map(sent, func(mail messaging.EmailMessage, _ int) string { return mail.To })
	require.Equal(t, []string{address}, recipients)
	assert.GreaterOrEqual(t, earlyStatus, http.StatusInternalServerError)
	// The receiver of this simulated Test send returns <test-1@sphericon.test>. SES then
	// reports that assigned id alone in the signed identity notification.
	rec := postSNS(t, env, fixtures.IntegrationAcmeSesLiveIngestKey, body)
	require.Equal(t, http.StatusOK, rec.Code)
	got := failuresFor(t, env, address)
	actions := deliveryActions(got)
	require.Equal(t, []string{systemevent.EmailBounced}, actions)
	assert.Equal(t, "test", string(got[0].Surface))
}

func TestSESRecognizesTestSendMetadataWithoutAMessageID(t *testing.T) {
	for _, name := range []string{"test-headers", "test-tags"} {
		t.Run(name, func(t *testing.T) {
			env := setupHooks(t)
			rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, name))
			require.Equal(t, http.StatusOK, rec.Code)
			got := failuresFor(t, env, "preview@example.com")
			actions := deliveryActions(got)
			require.Equal(t, []string{systemevent.EmailBounced}, actions)
			assert.Equal(t, "test", string(got[0].Surface))
		})
	}
}

func TestErasureForgetsATestSendReceiptEvenWithoutAContact(t *testing.T) {
	env, _ := setupPreviewHooks(t)
	sender := env.ExternalScoped(t, apitokens.ScopeContactsErase)
	form := &externalapi.PrivacyErasureInput{Address: "preview@example.com"}
	receipts := env.Unscoped.TestSendReceipt.Query().Where(testsendreceipt.WorkspaceID(fixtures.AcmeID),
		testsendreceipt.DestinationDigest(testsendreceipts.Destination(fixtures.AcmeID, "preview@example.com")))
	before, err := receipts.Clone().Exist(t.Context())
	require.NoError(t, err)

	// test writes: the erasure, and what it does to the Test send receipts, is the operation under test
	err = sender.PrivacyErasuresCreate(t.Context(), form, externalapi.PrivacyErasuresCreateParams{})

	require.NoError(t, err)
	after, err := receipts.Clone().Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, before)
	assert.False(t, after)
}

// A Test send's receipt is kept as the send it identifies is (ADR 0215): its bounce, a thousand
// days late, is still a Test send's.
func TestSESRecognizesTheReceiptOfATestSendHoweverOld(t *testing.T) {
	env, clock := setupPreviewHooks(t)
	clock.Advance(1000 * 24 * time.Hour)

	rec := postSNS(t, env, fixtures.IntegrationAcmeSesLiveIngestKey, snsNotification(t, "test-receipt"))
	require.Equal(t, http.StatusOK, rec.Code)

	got := failuresFor(t, env, "preview@example.com")
	actions := deliveryActions(got)
	require.Equal(t, []string{systemevent.EmailBounced}, actions)
	assert.Equal(t, "test", string(got[0].Surface))
}

func TestSESReceiptsPreserveLinkedDeliveriesAndImmediateSuppressions(t *testing.T) {
	for _, tc := range []struct {
		notice, action string
		messageID      int64
		ordered        bool
		suppressed     bool
		surface        string
	}{
		{"delivery", systemevent.MessageDelivered, fixtures.OutboundMessageSesAliceLiveID, true, false, "transactional"},
		{"delivery-unmatched", systemevent.MessageDelivered, 0, false, false, ""},
		{"hard-bounce", systemevent.EmailBounced, 0, false, true, ""},
	} {
		t.Run(tc.notice, func(t *testing.T) {
			env, _ := setupPreviewHooks(t)

			rec := postSNS(t, env, fixtures.IntegrationAcmeSesLiveIngestKey, snsNotification(t, tc.notice))

			require.Equal(t, http.StatusOK, rec.Code)
			facts := failuresFor(t, env, fixtures.ContactAliceEmail)
			actions := deliveryActions(facts)
			addressSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
			require.Equal(t, []string{tc.action}, actions)
			assert.Equal(t, tc.messageID, facts[0].OutboundMessageID)
			assert.Equal(t, tc.ordered, !facts[0].EmailRunAt.IsZero())
			assert.Equal(t, tc.surface, string(facts[0].Surface))
			assert.Equal(t, tc.suppressed, addressSuppressed)
		})
	}
}
