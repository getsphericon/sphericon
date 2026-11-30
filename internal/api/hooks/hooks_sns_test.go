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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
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
	require.Len(t, got, 1)
	assert.Equal(t, systemevent.EmailBounced, got[0].Action)
	assert.Equal(t, systemevent.BounceKindHard, got[0].BounceKind)
	assert.EqualValues(t, fixtures.ContactAliceID, got[0].ContactID)
	assert.Equal(t, "codebasics.dev", got[0].SendingDomain)
	assert.Equal(t, "ses", got[0].Provider)

	assert.True(t, suppressed(t, env, fixtures.ContactAliceEmail))
}

// A soft bounce is published (the rates read it) and never suppresses.
func TestSESHookRecordsASoftBounceWithoutSuppressing(t *testing.T) {
	env := setupHooks(t)

	require.Equal(t, http.StatusOK, postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, "soft-bounce")).Code)

	got := failuresFor(t, env, "soft@example.com")
	require.Len(t, got, 1)
	assert.Equal(t, systemevent.BounceKindSoft, got[0].BounceKind)
	assert.False(t, suppressed(t, env, "soft@example.com"))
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
				WorkspaceId: fixtures.AcmePublicID, Email: siteapi.NewOptString(tc.address), Action: siteapi.NewOptString(systemevent.EmailBounced),
			})
			require.NoError(t, err)
			require.Len(t, page.Items, 1)
			assert.Equal(t, tc.wantJSON, string(page.Items[0].Properties.Value["statusCode"]))
		})
	}
}

// A complaint for an address that is no Contact is still published (so it is suppressed),
// without a Contact link.
func TestSESHookSuppressesAComplaintForAnUnknownAddress(t *testing.T) {
	env := setupHooks(t)

	require.Equal(t, http.StatusOK, postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, "complaint")).Code)

	got := failuresFor(t, env, "stranger@example.com")
	require.Len(t, got, 1)
	assert.Equal(t, systemevent.EmailComplained, got[0].Action)
	assert.Zero(t, got[0].ContactID)
	assert.True(t, suppressed(t, env, "stranger@example.com"))
}

// A signed notification from a topic the Integration did not name is refused and changes
// nothing: an SNS signature proves AWS sent it, not whose topic it came from.
func TestSESHookRefusesANotificationFromAnotherTopic(t *testing.T) {
	env := setupHooks(t)

	rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, "other-topic"))

	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Empty(t, failuresFor(t, env, "victim@example.com"))
	assert.False(t, suppressed(t, env, "victim@example.com"))
}

// An SES Integration that names no topic fails closed, even for a notification that is
// validly signed.
func TestSESHookFailsClosedWithoutATopic(t *testing.T) {
	env := setupHooks(t)

	rec := postSNS(t, env, fixtures.IntegrationGlobexSesNoTopicIngestKey, snsNotification(t, "hard-bounce"))

	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Empty(t, failuresFor(t, env, fixtures.ContactAliceEmail))
}

// A notification that is not signed by AWS, or is not SNS at all, changes nothing.
func TestSESHookRefusesAnUnsignedOrUnreadableRequest(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeSesIngestKey

	var notification map[string]string
	require.NoError(t, json.Unmarshal([]byte(snsNotification(t, "hard-bounce")), &notification))
	notification["Signature"] = "Ym9ndXM="
	forged, err := json.Marshal(notification)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, postSNS(t, env, key, string(forged)).Code)
	assert.Equal(t, http.StatusBadRequest, postSNS(t, env, key, "not json").Code)

	assert.Empty(t, failuresFor(t, env, fixtures.ContactAliceEmail))
}

// A subscription confirmation is performed; one that fails is a 5xx so SNS resends it.
func TestSESHookConfirmsASubscription(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeSesIngestKey
	body := snsNotification(t, "confirmation")

	require.Equal(t, http.StatusOK, postSNS(t, env, key, body).Code)
	require.Len(t, env.Confirmations.URLs(), 1)
	assert.Contains(t, env.Confirmations.URLs()[0], "Action=ConfirmSubscription")

	env.Confirmations.Fail(errors.New("down"))
	assert.Equal(t, http.StatusBadGateway, postSNS(t, env, key, body).Code)
}

// SES bounces and complaints are counted by provider and status, and an SNS redelivery
// of the same notification is persisted and counted once.
func TestSESHookCountsOutcomesAndDedupesRedelivery(t *testing.T) {
	env := setupHooks(t)
	metricstest.StartMetrics(t)
	key := fixtures.IntegrationAcmeSesIngestKey
	bounce := snsNotification(t, "hard-bounce")

	require.Equal(t, http.StatusOK, postSNS(t, env, key, bounce).Code)
	require.Equal(t, http.StatusOK, postSNS(t, env, key, bounce).Code)
	require.Equal(t, http.StatusOK, postSNS(t, env, key, snsNotification(t, "complaint")).Code)

	assert.Len(t, failuresFor(t, env, fixtures.ContactAliceEmail), 1)
	scrape := metricstest.ScrapeMetrics(t)
	assert.InDelta(t, 1, scrape.Value(t, "email_send_outcomes_total", map[string]string{"provider": "ses", "status": "complaint"}), 0)
}

// An SES Integration that names no Preset reads its callbacks with `ses`: the Preset is implied by
// the provider.
func TestSESHookIsImpliedForAnSESIntegrationWithNoPreset(t *testing.T) {
	env := setupHooks(t)

	rec := postSNS(t, env, fixtures.IntegrationAcmeSesImpliedIngestKey, snsNotification(t, "hard-bounce"))
	require.Equal(t, http.StatusOK, rec.Code)

	got := failuresFor(t, env, fixtures.ContactAliceEmail)
	require.Len(t, got, 1)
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
	assert.Empty(t, failuresFor(t, env, fixtures.ContactAliceEmail))
}

// A signing certificate on a host that is not Amazon's is the sender's fault: 4xx, and the
// certificate is never fetched.
func TestSESHookRefusesACertificateOnAnotherHost(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithSNSCertificates(unreachable{errors.New("must not be fetched")}))
	var notification map[string]string
	require.NoError(t, json.Unmarshal([]byte(snsNotification(t, "hard-bounce")), &notification))
	notification["SigningCertURL"] = "https://evil.example.com/SimpleNotificationService.pem"
	forged, err := json.Marshal(notification)
	require.NoError(t, err)

	rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, string(forged))

	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Empty(t, failuresFor(t, env, fixtures.ContactAliceEmail))
}

// A callback authentic for one Preset is refused at an Integration of the other, both ways.
func TestSESAndGenericIntegrationsRefuseEachOthersCallbacks(t *testing.T) {
	env := setupHooks(t)
	generic := fixtures.IntegrationAcmeGenericAIngestKey
	ses := fixtures.IntegrationAcmeSesIngestKey

	assert.Equal(t, http.StatusForbidden, postSNS(t, env, generic, snsNotification(t, "hard-bounce")).Code)
	assert.Equal(t, http.StatusForbidden, signedPost(t, env, ses, secretA, "msg_1", failureBody("evt_1", fixtures.ContactAliceEmail, true)).Code)
	assert.Empty(t, failuresFor(t, env, fixtures.ContactAliceEmail))

	require.Equal(t, http.StatusOK, postSNS(t, env, ses, snsNotification(t, "hard-bounce")).Code)
	require.Equal(t, http.StatusOK, signedPost(t, env, generic, secretA, "msg_2", failureBody("evt_2", fixtures.ContactAliceEmail, true)).Code)
	assert.Len(t, failuresFor(t, env, fixtures.ContactAliceEmail), 2)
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
		siteapi.SiteBroadcastsTestSendParams{WorkspaceId: fixtures.AcmePublicID, ID: siteapi.EntityId(fixtures.BroadcastDraftID)})
	require.NoError(t, err)
	require.Len(t, env.CustomerMail.Messages(), 1)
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
	require.Len(t, got, 1)
	assert.Equal(t, "test", got[0].Surface)
}

func TestSESRecognizesTestSendMetadataWithoutAMessageID(t *testing.T) {
	for _, name := range []string{"test-headers", "test-tags"} {
		t.Run(name, func(t *testing.T) {
			env := setupHooks(t)
			rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, name))
			require.Equal(t, http.StatusOK, rec.Code)
			got := failuresFor(t, env, "preview@example.com")
			require.Len(t, got, 1)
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
	require.Len(t, got, 1)
	assert.Empty(t, got[0].Surface)
}

func TestMessageRetentionExpiresTestSendReceipts(t *testing.T) {
	env, _ := setupPreviewHooks(t)
	sendSESPreview(t, env, "preview@example.com")
	const window = 400 * 24 * time.Hour
	ref := outboundmessages.EmailCallbackReference{IntegrationID: fixtures.IntegrationAcmeSesID, Address: "preview@example.com", MessageID: "<test-1@sphericon.test>"}
	for _, tc := range []struct {
		age  time.Duration
		want outboundmessages.TestSendMatch
	}{{window - time.Hour, outboundmessages.ConfirmedTestSend}, {window + time.Hour, outboundmessages.NoTestSend}} {
		now := env.FixturesNow().Add(tc.age)
		u := messageretention.New(env.DB, env.Bus, testhelper.Module[*broadcasts.Module](env), window, messageretention.Batch, func() time.Time { return now })
		_, err := u.Prune(t.Context(), fixtures.AcmeID, messageretention.Budget)
		require.NoError(t, err)
		match, err := env.OutboundModule().MatchTestSend(t.Context(), env.DB.Scoped(fixtures.AcmeID), ref)
		require.NoError(t, err)
		assert.Equal(t, tc.want, match)
	}
}

func TestSESReceiptsPreserveLinkedDeliveriesAndImmediateSuppressions(t *testing.T) {
	env, _ := setupPreviewHooks(t)
	sendSESPreview(t, env, fixtures.ContactAliceEmail)
	postNotice(t, env, "delivery")
	postNotice(t, env, "delivery-unmatched")
	postNotice(t, env, "hard-bounce")
	facts := failuresFor(t, env, fixtures.ContactAliceEmail)
	require.Len(t, facts, 3)
	require.EqualValues(t, fixtures.OutboundMessageSesAliceID, facts[0].OutboundMessageID)
	require.False(t, facts[0].EmailRunAt.IsZero())
	require.True(t, facts[1].EmailRunAt.IsZero())
	require.Empty(t, facts[1].Surface)
	require.True(t, suppressed(t, env, fixtures.ContactAliceEmail))
}
