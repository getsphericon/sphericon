package hooks_test

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	mail "github.com/wneessen/go-mail"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/infra/messaging"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The provider Inbound adapters over HTTP, on the committed Acme Integrations that use them
// (fixtures/integrations.yml). Each case posts a provider's payload to the Integration's hook
// URL and asserts what it left behind: the response, the published events, Suppression.

// The credentials of the Postmark and Mailgun Integrations, spelled the way the fixtures do.
const (
	postmarkUser   = "postmark-user"
	postmarkToken  = "postmark-test-token-" + "0123456789"
	mailgunKey     = "mailgun-test-signing-key-" + "0123456789"
	wrongCredValue = "not-the-" + "credential"
)

func postmarkPost(t *testing.T, env *testhelper.TestEnv, key, user, password, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.HookEndpoint.Link(key).String(), strings.NewReader(body))
	if password != "" {
		req.SetBasicAuth(user, password)
	}
	return env.Serve(req)
}

// mailgunPost wraps eventData in Mailgun's envelope, signed with signingKey at the real time: the
// adapter bounds the signature's age by its own clock, not by the Instance's.
func mailgunPost(t *testing.T, env *testhelper.TestEnv, key, signingKey, eventData string) *httptest.ResponseRecorder {
	t.Helper()
	return mailgunPostSigned(t, env, key, signingKey, time.Now(), rand.Text(), eventData)
}

// mailgunPostSigned is mailgunPost with the time and the token the signature is made of, which Mailgun
// makes anew for each callback.
func mailgunPostSigned(t *testing.T, env *testhelper.TestEnv, key, signingKey string, signedAt time.Time, token, eventData string) *httptest.ResponseRecorder {
	t.Helper()
	timestamp := strconv.FormatInt(signedAt.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(signingKey))
	mac.Write([]byte(timestamp + token))
	body := wireJSON(map[string]any{
		"signature":  map[string]any{"token": token, "timestamp": timestamp, "signature": hex.EncodeToString(mac.Sum(nil))},
		"event-data": json.RawMessage(eventData),
	})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.HookEndpoint.Link(key).String(), strings.NewReader(body))
	return env.Serve(req)
}

// failuresFor is every delivery failure published for an address.
func failuresFor(t *testing.T, env *testhelper.TestEnv, email string) []sendingevents.MessageDelivery {
	t.Helper()
	var out []sendingevents.MessageDelivery
	for _, f := range testhelper.Queued[*sendingevents.MessageDelivery](t, env, deliveryNames...) {
		if f.Email == email {
			out = append(out, *f)
		}
	}
	return out
}

func deliveryActions(deliveries []sendingevents.MessageDelivery) []string {
	return lo.Map(deliveries, func(event sendingevents.MessageDelivery, _ int) string { return event.Action })
}

// postmarkNotice is a Postmark Bounce or SpamComplaint payload, whose ID is a number.
func postmarkNotice(recordType, id, typeName, email string) map[string]any {
	return map[string]any{"RecordType": recordType, "ID": json.Number(id), "Type": typeName, "Email": email, "From": "News <hello@Codebasics.dev>"}
}

func postmarkBody(recordType, id, typeName, email string) string {
	return wireJSON(postmarkNotice(recordType, id, typeName, email))
}

// postmarkBodyFor is a Postmark Bounce or SpamComplaint payload that names the message by
// Postmark's MessageID.
func postmarkBodyFor(recordType, id, typeName, email, messageID string) string {
	notice := postmarkNotice(recordType, id, typeName, email)
	notice["MessageID"] = messageID
	return wireJSON(notice)
}

// postmarkDelivery is a Postmark Delivery payload (it has Recipient and no From).
func postmarkDelivery(email, messageID string) string {
	return wireJSON(map[string]any{"RecordType": "Delivery", "MessageStream": "outbound", "MessageID": messageID, "Recipient": email})
}

func mailgunEvent(event, id, severity, email string) string {
	return mailgunEventFor(event, id, severity, email, "")
}

// mailgunEventFor names the message by its Message-ID header, which Mailgun reports without
// angle brackets (messageID "" leaves the header out).
func mailgunEventFor(event, id, severity, email, messageID string) string {
	return wireJSON(mailgunData(event, id, severity, email, messageID))
}

// mailgunData is Mailgun's event-data; severity "" leaves the severity out.
func mailgunData(event, id, severity, email, messageID string) map[string]any {
	headers := map[string]any{"from": "News <hello@Codebasics.dev>"}
	if messageID != "" {
		headers["message-id"] = messageID
	}
	data := map[string]any{
		"event": event, "id": id, "recipient": email,
		"message": map[string]any{"headers": headers}, "domain": map[string]any{"name": "codebasics.dev"},
	}
	if severity != "" {
		data["severity"] = severity
	}
	return data
}

func messageOf(t *testing.T, env *testhelper.TestEnv, id int64) *ent.OutboundMessage {
	t.Helper()
	m, err := env.Unscoped.OutboundMessage.Get(t.Context(), id)
	require.NoError(t, err)
	return m
}

func TestPostmarkIntegrationSuppressesHardBouncesAndComplaintsOnly(t *testing.T) {
	for _, tc := range []struct {
		recordType, typeName, action, kind string
		suppressed                         bool
	}{
		{"Bounce", "HardBounce", systemevent.EmailBounced, "hard", true},
		{"Bounce", "SoftBounce", systemevent.EmailBounced, "soft", false},
		{"SpamComplaint", "SpamComplaint", systemevent.EmailComplained, "", true},
	} {
		t.Run(tc.typeName, func(t *testing.T) {
			env := setupHooks(t)
			body := postmarkBody(tc.recordType, "101", tc.typeName, strings.ToUpper(fixtures.ContactAliceEmail))

			rec := postmarkPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, postmarkUser, postmarkToken, body)

			require.Equal(t, http.StatusOK, rec.Code)
			got := failuresFor(t, env, fixtures.ContactAliceEmail)
			actions := deliveryActions(got)
			isSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
			require.Equal(t, []string{tc.action}, actions)
			assert.Equal(t, tc.kind, string(got[0].BounceKind))
			assert.EqualValues(t, fixtures.ContactAliceID, got[0].ContactID)
			assert.Equal(t, "postmark", got[0].Provider, "the Provider the relay sends through")
			assert.Equal(t, "codebasics.dev", got[0].SendingDomain)
			assert.Equal(t, "email:20:101/"+events.RecipientKey(fixtures.ContactAliceEmail), got[0].DedupID)
			assert.Equal(t, tc.suppressed, isSuppressed)
		})
	}
}

// An unsubscribe request is not a delivery failure.
func TestPostmarkUnsubscribeIsNoDeliveryFailure(t *testing.T) {
	env := setupHooks(t)
	body := postmarkBody("Bounce", "104", "Unsubscribe", "gone@example.com")

	rec := postmarkPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, postmarkUser, postmarkToken, body)

	require.Equal(t, http.StatusOK, rec.Code)
	failures := failuresFor(t, env, "gone@example.com")
	isSuppressed := suppressed(t, env, "gone@example.com")
	assert.Empty(t, failures)
	assert.False(t, isSuppressed)
}

func TestPostmarkIntegrationRefusesWrongCredentialsAndChangesNothing(t *testing.T) {
	for _, tc := range []struct{ name, user, password string }{
		{"a wrong password", postmarkUser, wrongCredValue},
		{"a wrong user", wrongCredValue, postmarkToken},
		{"no credentials", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupHooks(t)
			body := postmarkBody("Bounce", "201", "HardBounce", fixtures.ContactAliceEmail)

			rec := postmarkPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, tc.user, tc.password, body)

			assert.Equal(t, http.StatusForbidden, rec.Code)
			failures := failuresFor(t, env, fixtures.ContactAliceEmail)
			aliceSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
			assert.Empty(t, failures)
			assert.False(t, aliceSuppressed)
		})
	}
}

// A verified request our adapter cannot read is our failure, not the provider's: 5xx, so the
// provider retries once the adapter is fixed, and nothing is published.
func TestAVerifiedRequestTheAdapterCannotReadAnswers5xxAndChangesNothing(t *testing.T) {
	env := setupHooks(t)
	body := `{"RecordType":"Bounce","ID":202,"Type":"HardBounce","From":"News <hello@Codebasics.dev>"}`

	rec := postmarkPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, postmarkUser, postmarkToken, body)

	assert.GreaterOrEqual(t, rec.Code, http.StatusInternalServerError)
	queued := env.QueuedEvents(t, deliveryNames...)
	assert.Empty(t, queued)
}

func TestMailgunIntegrationSuppressesPermanentFailuresAndComplaintsOnly(t *testing.T) {
	for _, tc := range []struct {
		name, event, severity, action, kind string
		suppressed                          bool
	}{
		{"a permanent failure", "failed", "permanent", systemevent.EmailBounced, "hard", true},
		{"a temporary failure", "failed", "temporary", systemevent.EmailDelayed, "", false},
		{"a complaint", "complained", "", systemevent.EmailComplained, "", true},
		{"a delivery", "delivered", "", systemevent.MessageDelivered, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupHooks(t)
			body := mailgunEvent(tc.event, "evt-1", tc.severity, strings.ToUpper(fixtures.ContactAliceEmail))

			rec := mailgunPost(t, env, fixtures.IntegrationAcmeMailgunIngestKey, mailgunKey, body)

			require.Equal(t, http.StatusOK, rec.Code)
			got := failuresFor(t, env, fixtures.ContactAliceEmail)
			actions := deliveryActions(got)
			isSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
			require.Equal(t, []string{tc.action}, actions)
			assert.Equal(t, tc.kind, string(got[0].BounceKind))
			assert.EqualValues(t, fixtures.ContactAliceID, got[0].ContactID)
			assert.Equal(t, "mailgun", got[0].Provider, "the Provider the relay sends through")
			assert.Equal(t, "codebasics.dev", got[0].SendingDomain)
			assert.Equal(t, "email:21:evt-1/"+events.RecipientKey(fixtures.ContactAliceEmail), got[0].DedupID)
			assert.Equal(t, tc.suppressed, isSuppressed)
		})
	}
}

func TestMailgunIntegrationRefusesAWrongSigningKeyAndChangesNothing(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeMailgunIngestKey

	rec := mailgunPost(t, env, key, wrongCredValue, mailgunEvent("failed", "evt-1", "permanent", fixtures.ContactAliceEmail))

	assert.Equal(t, http.StatusForbidden, rec.Code)
	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	assert.Empty(t, failures)
	aliceSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
	assert.False(t, aliceSuppressed)
}

// A signature may leave the body out: one someone saw is good for the body it came with, whose retry is
// taken again, and for no other. The app holds it for any adapter that names what was signed;
// Mailgun's is the one that does today.
//
// request sequence: what a signature was first seen on is the rule: the second request replays it.
func TestASignatureThatLeavesTheBodyOutIsGoodForOneBody(t *testing.T) {
	bounced := "bounced@example.com"
	report := mailgunEvent("failed", "evt-report", "permanent", bounced)
	forged := mailgunEvent("failed", "evt-forged", "permanent", fixtures.ContactAliceEmail)
	for _, tc := range []struct {
		name, first, second string
		status              int
		recorded            []string
	}{
		{"the retry of the body", report, report, http.StatusOK, []string{systemevent.EmailBounced}},
		{"another body", report, forged, http.StatusForbidden, []string{systemevent.EmailBounced}},
		{"another body than one that reports nothing", mailgunEvent("opened", "evt-opened", "", bounced), forged, http.StatusForbidden, []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupHooks(t)
			key := fixtures.IntegrationAcmeMailgunIngestKey
			signedAt := time.Now()

			first := mailgunPostSigned(t, env, key, mailgunKey, signedAt, "seen-token", tc.first)
			second := mailgunPostSigned(t, env, key, mailgunKey, signedAt, "seen-token", tc.second)

			require.Equal(t, http.StatusOK, first.Code)
			assert.Equal(t, tc.status, second.Code)
			recorded := deliveryActions(failuresFor(t, env, bounced))
			aliceSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
			assert.ElementsMatch(t, tc.recorded, recorded, "the retry records nothing twice")
			assert.False(t, aliceSuppressed, "a forged bounce suppresses no one")
		})
	}
}

// A request authentic for one Integration is refused at another's URL, whatever the adapter.
func TestACallbackAuthenticForOneIntegrationIsRefusedAtAnother(t *testing.T) {
	postmark := func(t *testing.T, env *testhelper.TestEnv, key string) *httptest.ResponseRecorder {
		t.Helper()
		return postmarkPost(t, env, key, postmarkUser, postmarkToken, postmarkBody("Bounce", "301", "HardBounce", fixtures.ContactAliceEmail))
	}
	mailgun := func(t *testing.T, env *testhelper.TestEnv, key string) *httptest.ResponseRecorder {
		t.Helper()
		return mailgunPost(t, env, key, mailgunKey, mailgunEvent("failed", "evt-301", "permanent", fixtures.ContactAliceEmail))
	}
	for _, tc := range []struct {
		name, key string
		post      func(*testing.T, *testhelper.TestEnv, string) *httptest.ResponseRecorder
	}{
		{"postmark at mailgun", fixtures.IntegrationAcmeMailgunIngestKey, postmark},
		{"mailgun at postmark", fixtures.IntegrationAcmePostmarkIngestKey, mailgun},
		{"mailgun at event publishing", fixtures.IntegrationAcmeGenericAIngestKey, mailgun},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupHooks(t)

			rec := tc.post(t, env, tc.key)

			assert.Equal(t, http.StatusForbidden, rec.Code)
			failures := failuresFor(t, env, fixtures.ContactAliceEmail)
			assert.Empty(t, failures)
		})
	}
}

// Postmark and Mailgun produce the same Events and stamps as SES (hooks_delivery_test.go): a
// notice that names a sent message links to it and stamps its delivery result once.

func TestPostmarkDeliveryNoticeLinksAndStampsTheMessage(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmePostmarkIngestKey

	body := wireJSON(map[string]any{
		"RecordType": "Delivery", "MessageID": "opaque-postmark-id", "Recipient": fixtures.ContactAliceEmail,
		"Metadata": map[string]any{"sphericon-message-id": "pm-msg-alice-1"},
	})
	delivered := postmarkPost(t, env, key, postmarkUser, postmarkToken, body)
	require.Equal(t, http.StatusOK, delivered.Code)

	got := failuresFor(t, env, fixtures.ContactAliceEmail)
	gotActions := deliveryActions(got)
	require.Equal(t, []string{systemevent.MessageDelivered}, gotActions)
	assert.Equal(t, systemevent.MessageDelivered, got[0].Action)
	assert.Equal(t, "postmark", got[0].Provider, "the Provider the relay sends through")
	assert.Equal(t, "pm-msg-alice-1", got[0].ProviderMessageID)
	assert.EqualValues(t, fixtures.OutboundMessagePostmarkAliceID, got[0].OutboundMessageID)
	assert.EqualValues(t, fixtures.ContactAliceID, got[0].ContactID)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	m := messageOf(t, env, fixtures.OutboundMessagePostmarkAliceID)
	require.NotNil(t, m.DeliveredAt)
	assert.True(t, hookClock.Equal(*m.DeliveredAt))
	assert.Nil(t, m.BouncedAt)
	assert.Nil(t, m.ComplainedAt)
}

// A transient bounce is a delay and stamps nothing; a hard bounce and a complaint stamp the
// message and suppress.
func TestPostmarkTransientIsADelayAndBounceAndComplaintStamp(t *testing.T) {
	for _, tc := range []struct {
		recordType, typeName, action    string
		bounced, complained, suppressed bool
	}{
		{"Bounce", "Transient", systemevent.EmailDelayed, false, false, false},
		{"Bounce", "HardBounce", systemevent.EmailBounced, true, false, true},
		{"SpamComplaint", "SpamComplaint", systemevent.EmailComplained, false, true, true},
	} {
		t.Run(tc.typeName, func(t *testing.T) {
			env := setupHooks(t)
			body := postmarkBodyFor(tc.recordType, "401", tc.typeName, fixtures.ContactAliceEmail, "pm-msg-alice-1")

			rec := postmarkPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, postmarkUser, postmarkToken, body)

			require.Equal(t, http.StatusOK, rec.Code)
			got := failuresFor(t, env, fixtures.ContactAliceEmail)
			actions := deliveryActions(got)
			require.Equal(t, []string{tc.action}, actions)
			assert.EqualValues(t, fixtures.OutboundMessagePostmarkAliceID, got[0].OutboundMessageID)
			env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
			m := messageOf(t, env, fixtures.OutboundMessagePostmarkAliceID)
			isSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
			assert.Nil(t, m.DeliveredAt)
			assert.Equal(t, tc.bounced, m.BouncedAt != nil)
			assert.Equal(t, tc.complained, m.ComplainedAt != nil)
			assert.Equal(t, tc.suppressed, isSuppressed)
		})
	}
}

func TestPostmarkDeliveryWithoutAMatchingMessageStaysAtTheAddress(t *testing.T) {
	env := setupHooks(t)

	unknown := postmarkPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, postmarkUser, postmarkToken, postmarkDelivery(fixtures.ContactAliceEmail, "pm-msg-unknown"))
	require.Equal(t, http.StatusOK, unknown.Code)

	got := failuresFor(t, env, fixtures.ContactAliceEmail)
	gotActions := deliveryActions(got)
	require.Equal(t, []string{systemevent.MessageDelivered}, gotActions)
	assert.Zero(t, got[0].OutboundMessageID)
	message := messageOf(t, env, fixtures.OutboundMessagePostmarkAliceID)
	assert.Nil(t, message.DeliveredAt)
}

func TestMailgunNoticesLinkToTheMessageByItsMessageIDAndStampIt(t *testing.T) {
	const mid = "mg-msg-alice-1@codebasics.dev"
	for _, tc := range []struct {
		event, severity, action        string
		delivered, bounced, complained bool
	}{
		{"delivered", "", systemevent.MessageDelivered, true, false, false},
		{"failed", "permanent", systemevent.EmailBounced, false, true, false},
		{"complained", "", systemevent.EmailComplained, false, false, true},
		{"failed", "temporary", systemevent.EmailDelayed, false, false, false},
		{"rejected", "", systemevent.EmailDropped, false, false, false},
	} {
		t.Run(tc.event+tc.severity, func(t *testing.T) {
			env := setupHooks(t)
			body := mailgunEventFor(tc.event, "evt-1", tc.severity, fixtures.ContactAliceEmail, mid)

			rec := mailgunPost(t, env, fixtures.IntegrationAcmeMailgunIngestKey, mailgunKey, body)

			require.Equal(t, http.StatusOK, rec.Code)
			got := failuresFor(t, env, fixtures.ContactAliceEmail)
			actions := deliveryActions(got)
			require.Equal(t, []string{tc.action}, actions)
			assert.Equal(t, "mailgun", got[0].Provider, "the Provider the relay sends through")
			assert.Equal(t, "<"+mid+">", got[0].ProviderMessageID)
			assert.EqualValues(t, fixtures.OutboundMessageMailgunAliceID, got[0].OutboundMessageID)
			env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
			m := messageOf(t, env, fixtures.OutboundMessageMailgunAliceID)
			stamped := lo.FromPtr(m.DeliveredAt)
			want := lo.Ternary(tc.delivered, hookClock, time.Time{})
			assert.Equal(t, tc.delivered, m.DeliveredAt != nil)
			assert.True(t, want.Equal(stamped), "stamped by the hooks' clock: %s", stamped)
			assert.Equal(t, tc.bounced, m.BouncedAt != nil)
			assert.Equal(t, tc.complained, m.ComplainedAt != nil)
		})
	}
}

// The Test send's mail echoes the metadata the notice carries here
// (internal/infra/messaging/mime_test.go).
func TestPostmarkRecognizesTheMetadataOfATestSend(t *testing.T) {
	env, _ := setupPreviewHooks(t)
	body := wireJSON(map[string]any{
		"ID": 42, "RecordType": "Bounce", "Type": "SoftBounce", "Email": "preview@example.com",
		"Metadata": map[string]any{"sphericon-origin": "test"},
	})

	rec := postmarkPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, postmarkUser, postmarkToken, body)

	require.Equal(t, http.StatusOK, rec.Code)
	got := failuresFor(t, env, "preview@example.com")
	actions := deliveryActions(got)
	require.Equal(t, []string{systemevent.EmailBounced}, actions)
	assert.Equal(t, "test", string(got[0].Surface))
}

// smtpFeedback are the two relays whose callbacks an SMTP Integration reads.
var smtpFeedback = []struct {
	name, secret string
	post         func(*testing.T, *testhelper.TestEnv, string) int
}{
	{name: "postmark", secret: postmarkToken, post: func(t *testing.T, env *testhelper.TestEnv, secret string) int {
		t.Helper()
		body := postmarkBody("Bounce", "901", "HardBounce", fixtures.ContactAliceEmail)
		return postmarkPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, postmarkUser, secret, body).Code
	}},
	{name: "mailgun", secret: mailgunKey, post: func(t *testing.T, env *testhelper.TestEnv, secret string) int {
		t.Helper()
		body := mailgunEvent("failed", "feedback-901", "permanent", fixtures.ContactAliceEmail)
		return mailgunPost(t, env, fixtures.IntegrationAcmeMailgunIngestKey, secret, body).Code
	}},
}

// executionModes are where an adapter runs.
var executionModes = []struct {
	name string
	opts []testhelper.Option
}{
	{name: "embedded"},
	{name: "remote", opts: []testhelper.Option{testhelper.RemoteProviderExecution()}},
}

func setupExecution(t *testing.T, opts []testhelper.Option) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, append([]testhelper.Option{testhelper.WithClock(func() time.Time { return hookClock })}, opts...)...)
}

func TestSMTPFeedbackRejectsInvalidReportsInBothModes(t *testing.T) {
	for _, mode := range executionModes {
		for _, relay := range smtpFeedback {
			t.Run(mode.name+"/"+relay.name, func(t *testing.T) {
				env := setupExecution(t, mode.opts)

				status := relay.post(t, env, wrongCredValue)

				assert.Equal(t, http.StatusForbidden, status)
				reports := failuresFor(t, env, fixtures.ContactAliceEmail)
				isSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
				assert.Empty(t, reports)
				assert.False(t, isSuppressed)
			})
		}
	}
}

// request sequence: the repeat of a report is the rule.
func TestSMTPFeedbackDeduplicatesInBothModes(t *testing.T) {
	for _, mode := range executionModes {
		for _, relay := range smtpFeedback {
			t.Run(mode.name+"/"+relay.name, func(t *testing.T) {
				env := setupExecution(t, mode.opts)

				verified := relay.post(t, env, relay.secret)
				duplicate := relay.post(t, env, relay.secret)

				require.Equal(t, http.StatusOK, verified)
				require.Equal(t, http.StatusOK, duplicate)
				actions := deliveryActions(failuresFor(t, env, fixtures.ContactAliceEmail))
				isSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
				assert.Equal(t, []string{systemevent.EmailBounced}, actions)
				assert.True(t, isSuppressed)
			})
		}
	}
}

// A Test send's mail on Postmark carries the metadata that Postmark echoes in its notices.
func TestATestSendOnPostmarkCarriesTheOriginItsNoticesEcho(t *testing.T) {
	env, _ := setupPreviewHooks(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: "echo@example.com"}
	params := siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastDraftOnPostmarkID)}

	// test writes: the Test send is the operation under test
	_, err := john.SiteEmailBroadcastsTestSend(t.Context(), form, params)

	require.NoError(t, err)
	sent := env.CustomerMail.Messages()
	recipients := lo.Map(sent, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{"echo@example.com"}, recipients)
	built, err := messaging.BuildMIME(sent[0])
	require.NoError(t, err)
	origin := built.GetGenHeader(mail.Header("X-PM-Metadata-Sphericon-Origin"))
	assert.Equal(t, []string{"test"}, origin)
}
