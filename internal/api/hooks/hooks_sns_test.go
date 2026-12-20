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

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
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
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/hooks/"+key, strings.NewReader(body))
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

// The Event log exposes the recipient's code, the mapped subtype, or the first code
// in the diagnostic. A notice without any of these keeps the property absent.
func TestSESBounceStatusCodeInEventLog(t *testing.T) {
	for _, tc := range []struct{ sample, address, wantJSON string }{
		{"mailboxfull", "soft@example.com", `"4.2.2"`},
		{"mailboxfull", "override@example.com", `"4.7.1"`},
		{"general", "soft@example.com", `"4.2.2"`},
		{"soft-bounce", "soft@example.com", ""},
	} {
		t.Run(tc.sample+"/"+tc.address, func(t *testing.T) {
			env := setupHooks(t)
			rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, tc.sample))
			require.Equal(t, http.StatusOK, rec.Code)
			page, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
				WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Email: siteapi.NewOptString(tc.address), Action: siteapi.NewOptString(systemevent.EmailBounced),
			})
			require.NoError(t, err)
			recipients := lo.Map(page.Items, func(event siteapi.SiteEventResource, _ int) string { return event.Email.Value })
			require.Equal(t, []string{tc.address}, recipients)
			assert.Equal(t, systemevent.EmailBounced, page.Items[0].Action)
			assert.Equal(t, tc.wantJSON, string(page.Items[0].Properties.Value["statusCode"]))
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
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeSesIngestKey

	var notification map[string]string
	body := snsNotification(t, "hard-bounce")
	require.NoError(t, json.Unmarshal([]byte(body), &notification))
	notification["Signature"] = "Ym9ndXM="
	forged, err := json.Marshal(notification)
	require.NoError(t, err)
	unsigned := postSNS(t, env, key, string(forged))
	assert.Equal(t, http.StatusForbidden, unsigned.Code)
	invalidJSON := postSNS(t, env, key, "not json")
	assert.Equal(t, http.StatusBadRequest, invalidJSON.Code)

	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	assert.Empty(t, failures)
}

// A subscription confirmation is performed; one that fails is a 5xx so SNS resends it.
func TestSESHookConfirmsASubscription(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeSesIngestKey
	body := snsNotification(t, "confirmation")

	confirmation := postSNS(t, env, key, body)
	require.Equal(t, http.StatusOK, confirmation.Code)
	urls := env.Confirmations.URLs()
	assert.Equal(t, []string{"https://sns.eu-west-1.amazonaws.com/?Action=ConfirmSubscription&TopicArn=arn:aws:sns:eu-west-1:123456789012:acme-ses-events&Token=abc"}, urls)

	env.Confirmations.Fail(errors.New("down"))
	retry := postSNS(t, env, key, body)
	assert.Equal(t, http.StatusBadGateway, retry.Code)
}

// SES bounces and complaints are counted by provider and status, and an SNS redelivery
// of the same notification is persisted and counted once.
func TestSESHookCountsOutcomesAndDedupesRedelivery(t *testing.T) {
	env := setupHooks(t)
	metricstest.StartMetrics(t)
	key := fixtures.IntegrationAcmeSesIngestKey
	bounce := snsNotification(t, "hard-bounce")

	initial := postSNS(t, env, key, bounce)
	require.Equal(t, http.StatusOK, initial.Code)
	repeated := postSNS(t, env, key, bounce)
	require.Equal(t, http.StatusOK, repeated.Code)
	complaint := postSNS(t, env, key, snsNotification(t, "complaint"))
	require.Equal(t, http.StatusOK, complaint.Code)

	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	actions := deliveryActions(failures)
	assert.Equal(t, []string{systemevent.EmailBounced}, actions)
	scrape := metricstest.ScrapeMetrics(t)
	complaints := scrape.Value(t, "email_send_outcomes_total", map[string]string{"provider": "ses", "status": "complaint"})
	assert.InDelta(t, 1, complaints, 0)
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

// A callback authenticated for either SES form is refused by the other form.
func TestSESFormsRefuseEachOthersCallbacks(t *testing.T) {
	env := setupHooks(t)
	eventPublishing := fixtures.IntegrationAcmeGenericAIngestKey
	ses := fixtures.IntegrationAcmeSesIngestKey

	snsAtEventPublishing := postSNS(t, env, eventPublishing, snsNotification(t, "hard-bounce"))
	assert.Equal(t, http.StatusForbidden, snsAtEventPublishing.Code)
	eventPublishingAtSNS := postFeedback(t, env, ses, secretA, failureBody("evt_1", fixtures.ContactAliceEmail, true))
	assert.Equal(t, http.StatusForbidden, eventPublishingAtSNS.Code)
	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	assert.Empty(t, failures)

	snsAtSES := postSNS(t, env, ses, snsNotification(t, "hard-bounce"))
	require.Equal(t, http.StatusOK, snsAtSES.Code)
	eventPublishingAtEventPublishing := postFeedback(t, env, eventPublishing, secretA, failureBody("evt_2", fixtures.ContactAliceEmail, true))
	require.Equal(t, http.StatusOK, eventPublishingAtEventPublishing.Code)
	accepted := failuresFor(t, env, fixtures.ContactAliceEmail)
	senders := lo.Map(accepted, func(e sendingevents.MessageDelivery, _ int) string { return e.Provider })
	assert.ElementsMatch(t, []string{string(providers.ID("ses")), string(providers.ID("ses"))}, senders)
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
func TestSESRecognizesTheReceiptOfATestSendWithoutHeadersOrTags(t *testing.T) {
	const address = "in-flight@example.com"
	signer := newSNSSigner(t)
	body := signer.notification(t, "in-flight", `{"notificationType":"Bounce","mail":{"messageId":"<test-1@sphericon.test>"},`+
		`"bounce":{"bounceType":"Transient","bounceSubType":"General","bouncedRecipients":[{"emailAddress":"`+address+`"}]}}`)
	var env *testhelper.TestEnv
	var earlyStatus int
	env, _ = setupPreviewHooks(t, testhelper.Committed(), testhelper.WithSNSCertificates(signer),
		testhelper.DuringCustomerSend(func() {
			earlyStatus = postSNS(t, env, fixtures.IntegrationAcmeSesLiveIngestKey, body).Code
		}))
	// test writes: the Test send is the operation the race is run against; its receipt must be pending while the send runs
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteEmailBroadcastsTestSend(t.Context(),
		&siteapi.SiteTestSendEmailBroadcastInput{Email: siteapi.EmailAddress(address)},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: testhelper.EID[siteapi.EntityId](fixtures.BroadcastDraftOnSesID)})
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
	// test writes: the erasure is the operation whose forgetting of the receipt the test asserts
	err := env.ExternalScoped(t, apitokens.ScopeContactsErase).ContactErasuresCreate(t.Context(), &externalapi.ContactErasureInput{
		Email: externalapi.NewOptEmailAddress("preview@example.com"),
	}, externalapi.ContactErasuresCreateParams{})
	require.NoError(t, err)
	rec := postSNS(t, env, fixtures.IntegrationAcmeSesLiveIngestKey, snsNotification(t, "test-receipt"))
	require.Equal(t, http.StatusOK, rec.Code)
	got := failuresFor(t, env, "preview@example.com")
	actions := deliveryActions(got)
	require.Equal(t, []string{systemevent.EmailBounced}, actions)
	assert.Empty(t, got[0].Surface)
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
	env, _ := setupPreviewHooks(t)
	for _, notice := range []string{"delivery", "delivery-unmatched", "hard-bounce"} {
		rec := postSNS(t, env, fixtures.IntegrationAcmeSesLiveIngestKey, snsNotification(t, notice))
		require.Equal(t, http.StatusOK, rec.Code)
	}
	facts := failuresFor(t, env, fixtures.ContactAliceEmail)
	actions := deliveryActions(facts)
	require.Equal(t, []string{systemevent.MessageDelivered, systemevent.MessageDelivered, systemevent.EmailBounced}, actions)
	assert.Equal(t, "ses-msg-unknown", facts[1].ProviderMessageID)
	require.EqualValues(t, fixtures.OutboundMessageSesAliceLiveID, facts[0].OutboundMessageID)
	require.False(t, facts[0].EmailRunAt.IsZero())
	require.True(t, facts[1].EmailRunAt.IsZero())
	require.Empty(t, facts[1].Surface)
	addressSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
	require.True(t, addressSuppressed)
}
