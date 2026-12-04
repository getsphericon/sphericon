package hooks_test

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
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

	"github.com/getsphericon/sphericon/config"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
	"github.com/getsphericon/sphericon/internal/usecase/messageretention"
)

// The hook over HTTP for an Integration on the `ses` Preset (ADR 0037): Amazon SNS posts
// the SES notification as text/plain. The notifications in testdata/sns are signed with
// the test certificate the test environment trusts (preset.TestCertificates),
// for the topic the Acme SES Integration names in its params. The Preset's own `tests` hold
// the transform and verification cases; these tests hold what the hook leaves behind.

// snsNotification reads a signed SNS body from testdata/sns.
func snsNotification(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "sns", name+".json"))
	require.NoError(t, err)
	return string(b)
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
				WorkspaceId: fixtures.AcmeID, Email: siteapi.NewOptString(tc.address), Action: siteapi.NewOptString(systemevent.EmailBounced),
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

// An SES Integration that names no Preset reads its callbacks with `ses`: the Preset is implied by
// the provider.
func TestSESHookIsImpliedForAnSESIntegrationWithNoPreset(t *testing.T) {
	env := setupHooks(t)

	rec := postSNS(t, env, fixtures.IntegrationAcmeSesImpliedIngestKey, snsNotification(t, "hard-bounce"))
	require.Equal(t, http.StatusOK, rec.Code)

	got := failuresFor(t, env, fixtures.ContactAliceEmail)
	actions := deliveryActions(got)
	require.Equal(t, []string{systemevent.EmailBounced}, actions)
	assert.Equal(t, "ses", got[0].Provider)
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

// A callback authentic for one Preset is refused at an Integration of the other, both ways.
func TestSESAndGenericIntegrationsRefuseEachOthersCallbacks(t *testing.T) {
	env := setupHooks(t)
	generic := fixtures.IntegrationAcmeGenericAIngestKey
	ses := fixtures.IntegrationAcmeSesIngestKey

	snsAtGeneric := postSNS(t, env, generic, snsNotification(t, "hard-bounce"))
	assert.Equal(t, http.StatusForbidden, snsAtGeneric.Code)
	genericAtSES := signedPost(t, env, ses, secretA, "msg_1", failureBody("evt_1", fixtures.ContactAliceEmail, true))
	assert.Equal(t, http.StatusForbidden, genericAtSES.Code)
	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	assert.Empty(t, failures)

	snsAtSES := postSNS(t, env, ses, snsNotification(t, "hard-bounce"))
	require.Equal(t, http.StatusOK, snsAtSES.Code)
	genericAtGeneric := signedPost(t, env, generic, secretA, "msg_2", failureBody("evt_2", fixtures.ContactAliceEmail, true))
	require.Equal(t, http.StatusOK, genericAtGeneric.Code)
	accepted := failuresFor(t, env, fixtures.ContactAliceEmail)
	providers := lo.Map(accepted, func(e events.EmailDelivery, _ int) string { return e.Provider })
	assert.ElementsMatch(t, []string{"ses", "generic"}, providers)
}

// Real sends use the clock the fixture Workspace's Staff holds have already lapsed at.
func setupPreviewHooks(t *testing.T, opts ...testhelper.Option) (*testhelper.TestEnv, *testhelper.Clock) {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, append(opts, testhelper.WithClock(clock.Now))...)
	clock.Set(env.FixturesNow())
	return env, clock
}

func sendSESPreview(t *testing.T, env *testhelper.TestEnv, address string) {
	t.Helper()
	env.DB.Integration.UpdateOneID(fixtures.IntegrationAcmeSesID).SetEnabled(true).ExecX(t.Context())
	env.DB.Broadcast.UpdateOneID(fixtures.BroadcastDraftID).SetIntegrationID(fixtures.IntegrationAcmeSesID).ExecX(t.Context())
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsTestSend(t.Context(),
		&siteapi.TestSendBroadcastInput{Email: siteapi.NewOptEmailAddress(siteapi.EmailAddress(address))},
		siteapi.SiteBroadcastsTestSendParams{WorkspaceId: fixtures.AcmeID, ID: siteapi.EntityId(fixtures.BroadcastDraftID)})
	require.NoError(t, err)
	sent := env.CustomerMail.Messages()
	recipients := lo.Map(sent, func(mail messaging.EmailMessage, _ int) string { return mail.To })
	require.Equal(t, []string{address}, recipients)
}

func TestSESRecognizesTheReceiptOfATestSendWithoutHeadersOrTags(t *testing.T) {
	var env *testhelper.TestEnv
	var earlyStatus int
	body := snsNotification(t, "test-receipt")
	env, _ = setupPreviewHooks(t, testhelper.Committed(),
		testhelper.DuringCustomerSend(func() {
			earlyStatus = postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, body).Code
		}))
	sendSESPreview(t, env, "preview@example.com")
	assert.GreaterOrEqual(t, earlyStatus, http.StatusInternalServerError)
	// The receiver of this simulated Test send returns <test-1@sphericon.test>. SES then
	// reports that assigned id alone in the signed identity notification.
	rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, "test-receipt"))
	require.Equal(t, http.StatusOK, rec.Code)
	got := failuresFor(t, env, "preview@example.com")
	actions := deliveryActions(got)
	require.Equal(t, []string{systemevent.EmailBounced}, actions)
	assert.Equal(t, "test", got[0].Surface)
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
			assert.Equal(t, "test", got[0].Surface)
		})
	}
}

func TestErasureForgetsATestSendReceiptEvenWithoutAContact(t *testing.T) {
	env, _ := setupPreviewHooks(t)
	sendSESPreview(t, env, "preview@example.com")
	err := env.ExternalScoped(t, apitokens.ScopeContactsErase).ContactsEraseBy(t.Context(), externalapi.ContactsEraseByParams{
		Email: externalapi.NewOptEmailAddress("preview@example.com"),
	})
	require.NoError(t, err)
	rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, "test-receipt"))
	require.Equal(t, http.StatusOK, rec.Code)
	got := failuresFor(t, env, "preview@example.com")
	actions := deliveryActions(got)
	require.Equal(t, []string{systemevent.EmailBounced}, actions)
	assert.Empty(t, got[0].Surface)
}

func TestMessageRetentionExpiresTestSendReceipts(t *testing.T) {
	const window = 400 * 24 * time.Hour
	env, clock := setupPreviewHooks(t, testhelper.WithConfig(func(c *config.Config) { c.MessagesRetention = window }))
	sendSESPreview(t, env, "preview@example.com")
	ctx := t.Context()
	ref := outboundmessages.EmailCallbackReference{IntegrationID: fixtures.IntegrationAcmeSesID, Address: "preview@example.com", MessageID: "<test-1@sphericon.test>"}
	retention := testhelper.Module[*messageretention.UseCase](env)
	outbound := testhelper.Module[*outboundmessages.Module](env)
	s := env.DB.Scoped(fixtures.AcmeID)

	clock.Advance(window - time.Hour)
	inside, err := retention.Prune(ctx, fixtures.AcmeID, messageretention.Budget)
	require.NoError(t, err)
	insideMatch, err := outbound.MatchTestSend(ctx, s, ref)
	require.NoError(t, err)
	clock.Advance(2 * time.Hour)
	past, err := retention.Prune(ctx, fixtures.AcmeID, messageretention.Budget)
	require.NoError(t, err)
	pastMatch, err := outbound.MatchTestSend(ctx, s, ref)
	require.NoError(t, err)

	assert.Equal(t, 1, inside.TestReceipts, "Acme's fixture receipt, a day older, is past the window first")
	assert.Equal(t, outboundmessages.ConfirmedTestSend, insideMatch)
	assert.Equal(t, 1, past.TestReceipts, "the receipt is deleted past the window")
	assert.Equal(t, outboundmessages.NoTestSend, pastMatch)
}

func TestSESReceiptsPreserveLinkedDeliveriesAndImmediateSuppressions(t *testing.T) {
	env, _ := setupPreviewHooks(t)
	sendSESPreview(t, env, fixtures.ContactAliceEmail)
	postNotice(t, env, "delivery")
	postNotice(t, env, "delivery-unmatched")
	postNotice(t, env, "hard-bounce")
	facts := failuresFor(t, env, fixtures.ContactAliceEmail)
	actions := deliveryActions(facts)
	require.Equal(t, []string{systemevent.EmailDelivered, systemevent.EmailDelivered, systemevent.EmailBounced}, actions)
	assert.Equal(t, "ses-msg-unknown", facts[1].ProviderMessageID)
	require.EqualValues(t, fixtures.OutboundMessageSesAliceID, facts[0].OutboundMessageID)
	require.False(t, facts[0].EmailRunAt.IsZero())
	require.True(t, facts[1].EmailRunAt.IsZero())
	require.Empty(t, facts[1].Surface)
	addressSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
	require.True(t, addressSuppressed)
}
