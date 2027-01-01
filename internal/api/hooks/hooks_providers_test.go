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

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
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
	env := setupHooks(t)
	key := fixtures.IntegrationAcmePostmarkIngestKey
	alice := strings.ToUpper(fixtures.ContactAliceEmail)

	hardBounce := postmarkPost(t, env, key, postmarkUser, postmarkToken, postmarkBody("Bounce", "101", "HardBounce", alice))
	require.Equal(t, http.StatusOK, hardBounce.Code)
	softBounce := postmarkPost(t, env, key, postmarkUser, postmarkToken, postmarkBody("Bounce", "102", "SoftBounce", "soft@example.com"))
	require.Equal(t, http.StatusOK, softBounce.Code)
	complaintResponse := postmarkPost(t, env, key, postmarkUser, postmarkToken, postmarkBody("SpamComplaint", "103", "SpamComplaint", "angry@example.com"))
	require.Equal(t, http.StatusOK, complaintResponse.Code)
	unsubscribe := postmarkPost(t, env, key, postmarkUser, postmarkToken, postmarkBody("Bounce", "104", "Unsubscribe", "gone@example.com"))
	require.Equal(t, http.StatusOK, unsubscribe.Code)

	hard := failuresFor(t, env, fixtures.ContactAliceEmail)
	hardActions := deliveryActions(hard)
	require.Equal(t, []string{systemevent.EmailBounced}, hardActions)
	assert.Equal(t, systemevent.EmailBounced, hard[0].Action)
	assert.Equal(t, systemevent.BounceKindHard, hard[0].BounceKind)
	assert.EqualValues(t, fixtures.ContactAliceID, hard[0].ContactID)
	assert.Equal(t, "postmark", hard[0].Provider, "the Provider the relay sends through")
	assert.Equal(t, "codebasics.dev", hard[0].SendingDomain)
	assert.Equal(t, "email:20:101/"+events.RecipientKey(fixtures.ContactAliceEmail), hard[0].DedupID)

	soft := failuresFor(t, env, "soft@example.com")
	softActions := deliveryActions(soft)
	require.Equal(t, []string{systemevent.EmailBounced}, softActions)
	assert.Equal(t, systemevent.BounceKindSoft, soft[0].BounceKind)
	complaint := failuresFor(t, env, "angry@example.com")
	complaintActions := deliveryActions(complaint)
	require.Equal(t, []string{systemevent.EmailComplained}, complaintActions)
	assert.Equal(t, systemevent.EmailComplained, complaint[0].Action)
	unsubscribedFailures := failuresFor(t, env, "gone@example.com")
	assert.Empty(t, unsubscribedFailures, "an unsubscribe request is not a delivery failure")

	aliceSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
	assert.True(t, aliceSuppressed)
	complainantSuppressed := suppressed(t, env, "angry@example.com")
	assert.True(t, complainantSuppressed)
	softBounceSuppressed := suppressed(t, env, "soft@example.com")
	assert.False(t, softBounceSuppressed)
	unsubscribedSuppressed := suppressed(t, env, "gone@example.com")
	assert.False(t, unsubscribedSuppressed)
}

func TestPostmarkIntegrationRefusesWrongCredentialsAndChangesNothing(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmePostmarkIngestKey
	body := postmarkBody("Bounce", "201", "HardBounce", fixtures.ContactAliceEmail)

	badPassword := postmarkPost(t, env, key, postmarkUser, wrongCredValue, body)
	assert.Equal(t, http.StatusForbidden, badPassword.Code)
	badUser := postmarkPost(t, env, key, wrongCredValue, postmarkToken, body)
	assert.Equal(t, http.StatusForbidden, badUser.Code)
	anonymous := postmarkPost(t, env, key, "", "", body)
	assert.Equal(t, http.StatusForbidden, anonymous.Code)

	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	assert.Empty(t, failures)
	aliceSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
	assert.False(t, aliceSuppressed)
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
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeMailgunIngestKey
	alice := strings.ToUpper(fixtures.ContactAliceEmail)

	permanent := mailgunPost(t, env, key, mailgunKey, mailgunEvent("failed", "evt-hard", "permanent", alice))
	require.Equal(t, http.StatusOK, permanent.Code)
	temporary := mailgunPost(t, env, key, mailgunKey, mailgunEvent("failed", "evt-soft", "temporary", "soft@example.com"))
	require.Equal(t, http.StatusOK, temporary.Code)
	complaintResponse := mailgunPost(t, env, key, mailgunKey, mailgunEvent("complained", "evt-spam", "", "angry@example.com"))
	require.Equal(t, http.StatusOK, complaintResponse.Code)
	delivered := mailgunPost(t, env, key, mailgunKey, mailgunEvent("delivered", "evt-ok", "", "fine@example.com"))
	require.Equal(t, http.StatusOK, delivered.Code)

	hard := failuresFor(t, env, fixtures.ContactAliceEmail)
	hardActions := deliveryActions(hard)
	require.Equal(t, []string{systemevent.EmailBounced}, hardActions)
	assert.Equal(t, systemevent.BounceKindHard, hard[0].BounceKind)
	assert.EqualValues(t, fixtures.ContactAliceID, hard[0].ContactID)
	assert.Equal(t, "mailgun", hard[0].Provider, "the Provider the relay sends through")
	assert.Equal(t, "codebasics.dev", hard[0].SendingDomain)
	assert.Equal(t, "email:21:evt-hard/"+events.RecipientKey(fixtures.ContactAliceEmail), hard[0].DedupID)

	soft := failuresFor(t, env, "soft@example.com")
	softActions := deliveryActions(soft)
	require.Equal(t, []string{systemevent.EmailDelayed}, softActions)
	assert.Equal(t, systemevent.EmailDelayed, soft[0].Action)
	complaint := failuresFor(t, env, "angry@example.com")
	complaintActions := deliveryActions(complaint)
	require.Equal(t, []string{systemevent.EmailComplained}, complaintActions)
	assert.Equal(t, systemevent.EmailComplained, complaint[0].Action)
	fine := failuresFor(t, env, "fine@example.com")
	fineActions := deliveryActions(fine)
	require.Equal(t, []string{systemevent.MessageDelivered}, fineActions)
	assert.Equal(t, systemevent.MessageDelivered, fine[0].Action)

	aliceSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
	assert.True(t, aliceSuppressed)
	complainantSuppressed := suppressed(t, env, "angry@example.com")
	assert.True(t, complainantSuppressed)
	softBounceSuppressed := suppressed(t, env, "soft@example.com")
	assert.False(t, softBounceSuppressed)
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
// taken again, and for no other, one seen on a callback that reports nothing included. The app holds it
// for any adapter that names what was signed; Mailgun's is the one that does today.
func TestASignatureThatLeavesTheBodyOutIsGoodForOneBody(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeMailgunIngestKey
	alice, bounced := fixtures.ContactAliceEmail, "bounced@example.com"
	forged := mailgunEvent("failed", "evt-forged", "permanent", alice)
	signedAt := time.Now()

	report := mailgunEvent("failed", "evt-report", "permanent", bounced)
	reported := mailgunPostSigned(t, env, key, mailgunKey, signedAt, "report-token", report)
	retried := mailgunPostSigned(t, env, key, mailgunKey, signedAt, "report-token", report)
	onReport := mailgunPostSigned(t, env, key, mailgunKey, signedAt, "report-token", forged)
	opened := mailgunPostSigned(t, env, key, mailgunKey, signedAt, "opened-token", mailgunEvent("opened", "evt-opened", "", bounced))
	onOpened := mailgunPostSigned(t, env, key, mailgunKey, signedAt, "opened-token", forged)

	assert.Equal(t, http.StatusOK, reported.Code)
	assert.Equal(t, http.StatusOK, retried.Code)
	assert.Equal(t, http.StatusOK, opened.Code)
	assert.Equal(t, http.StatusForbidden, onReport.Code)
	assert.Equal(t, http.StatusForbidden, onOpened.Code)
	recorded := deliveryActions(failuresFor(t, env, bounced))
	assert.Equal(t, []string{"email.bounced"}, recorded, "the retry records nothing twice")
	aliceSuppressed := suppressed(t, env, alice)
	assert.False(t, aliceSuppressed, "a forged bounce suppresses no one")
}

// A request authentic for one Integration is refused at another's URL, whatever the adapter.
func TestACallbackAuthenticForOneIntegrationIsRefusedAtAnother(t *testing.T) {
	env := setupHooks(t)
	body := postmarkBody("Bounce", "301", "HardBounce", fixtures.ContactAliceEmail)
	event := mailgunEvent("failed", "evt-301", "permanent", fixtures.ContactAliceEmail)

	postmarkAtMailgun := postmarkPost(t, env, fixtures.IntegrationAcmeMailgunIngestKey, postmarkUser, postmarkToken, body)
	assert.Equal(t, http.StatusForbidden, postmarkAtMailgun.Code)
	mailgunAtPostmark := mailgunPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, mailgunKey, event)
	assert.Equal(t, http.StatusForbidden, mailgunAtPostmark.Code)
	mailgunAtGeneric := mailgunPost(t, env, fixtures.IntegrationAcmeGenericAIngestKey, mailgunKey, event)
	assert.Equal(t, http.StatusForbidden, mailgunAtGeneric.Code)

	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	assert.Empty(t, failures)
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

func TestPostmarkTransientIsADelayAndBounceAndComplaintStamp(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmePostmarkIngestKey

	delayed := postmarkPost(t, env, key, postmarkUser, postmarkToken, postmarkBodyFor("Bounce", "401", "Transient", fixtures.ContactAliceEmail, "pm-msg-alice-1"))
	require.Equal(t, http.StatusOK, delayed.Code)
	got := failuresFor(t, env, fixtures.ContactAliceEmail)
	gotActions := deliveryActions(got)
	require.Equal(t, []string{systemevent.EmailDelayed}, gotActions)
	assert.Equal(t, systemevent.EmailDelayed, got[0].Action)
	assert.EqualValues(t, fixtures.OutboundMessagePostmarkAliceID, got[0].OutboundMessageID)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	m := messageOf(t, env, fixtures.OutboundMessagePostmarkAliceID)
	assert.Nil(t, m.DeliveredAt)
	assert.Nil(t, m.BouncedAt)

	bounced := postmarkPost(t, env, key, postmarkUser, postmarkToken, postmarkBodyFor("Bounce", "402", "HardBounce", fixtures.ContactAliceEmail, "pm-msg-alice-1"))
	require.Equal(t, http.StatusOK, bounced.Code)
	complained := postmarkPost(t, env, key, postmarkUser, postmarkToken, postmarkBodyFor("SpamComplaint", "403", "SpamComplaint", fixtures.ContactAliceEmail, "pm-msg-alice-1"))
	require.Equal(t, http.StatusOK, complained.Code)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	m = messageOf(t, env, fixtures.OutboundMessagePostmarkAliceID)
	assert.NotNil(t, m.BouncedAt)
	assert.NotNil(t, m.ComplainedAt)
	aliceSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
	assert.True(t, aliceSuppressed)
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
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeMailgunIngestKey
	const mid = "mg-msg-alice-1@codebasics.dev"

	delivered := mailgunPost(t, env, key, mailgunKey, mailgunEventFor("delivered", "evt-d", "", fixtures.ContactAliceEmail, mid))
	require.Equal(t, http.StatusOK, delivered.Code)
	got := failuresFor(t, env, fixtures.ContactAliceEmail)
	gotActions := deliveryActions(got)
	require.Equal(t, []string{systemevent.MessageDelivered}, gotActions)
	assert.Equal(t, systemevent.MessageDelivered, got[0].Action)
	assert.Equal(t, "mailgun", got[0].Provider, "the Provider the relay sends through")
	assert.Equal(t, "<"+mid+">", got[0].ProviderMessageID)
	assert.EqualValues(t, fixtures.OutboundMessageMailgunAliceID, got[0].OutboundMessageID)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	m := messageOf(t, env, fixtures.OutboundMessageMailgunAliceID)
	require.NotNil(t, m.DeliveredAt)
	assert.True(t, hookClock.Equal(*m.DeliveredAt))

	bounced := mailgunPost(t, env, key, mailgunKey, mailgunEventFor("failed", "evt-b", "permanent", fixtures.ContactAliceEmail, mid))
	require.Equal(t, http.StatusOK, bounced.Code)
	complained := mailgunPost(t, env, key, mailgunKey, mailgunEventFor("complained", "evt-c", "", fixtures.ContactAliceEmail, mid))
	require.Equal(t, http.StatusOK, complained.Code)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	m = messageOf(t, env, fixtures.OutboundMessageMailgunAliceID)
	assert.NotNil(t, m.BouncedAt)
	assert.NotNil(t, m.ComplainedAt)
}

func TestMailgunDelayAndDropAreEventsAndStampNothing(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeMailgunIngestKey
	const mid = "mg-msg-alice-1@codebasics.dev"

	temporary := mailgunPost(t, env, key, mailgunKey, mailgunEventFor("failed", "evt-t", "temporary", fixtures.ContactAliceEmail, mid))
	require.Equal(t, http.StatusOK, temporary.Code)
	rejected := mailgunPost(t, env, key, mailgunKey, mailgunEventFor("rejected", "evt-r", "", fixtures.ContactAliceEmail, mid))
	require.Equal(t, http.StatusOK, rejected.Code)

	deliveries := failuresFor(t, env, fixtures.ContactAliceEmail)
	actions := deliveryActions(deliveries)
	require.ElementsMatch(t, []string{systemevent.EmailDelayed, systemevent.EmailDropped}, actions)
	for _, ev := range deliveries {
		assert.EqualValues(t, fixtures.OutboundMessageMailgunAliceID, ev.OutboundMessageID)
	}
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	m := messageOf(t, env, fixtures.OutboundMessageMailgunAliceID)
	assert.Nil(t, m.DeliveredAt)
	assert.Nil(t, m.BouncedAt)
	assert.Nil(t, m.ComplainedAt)
	aliceSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
	assert.False(t, aliceSuppressed)
}

func TestPostmarkRecognizesTheMetadataOfATestSend(t *testing.T) {
	env, _ := setupPreviewHooks(t)
	// test writes: the test send produces the mail whose metadata the Postmark hook is asserted to recognize
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteEmailBroadcastsTestSend(t.Context(),
		&siteapi.SiteTestSendEmailBroadcastInput{Email: "preview@example.com"},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastDraftOnPostmarkID)})
	require.NoError(t, err)
	sent := env.CustomerMail.Messages()
	recipients := lo.Map(sent, func(mail messaging.EmailMessage, _ int) string { return mail.To })
	require.Equal(t, []string{"preview@example.com"}, recipients)
	wire, err := messaging.BuildMIME(sent[0])
	require.NoError(t, err)
	metadata := wire.GetGenHeader("X-PM-Metadata-Sphericon-Origin")
	require.Equal(t, []string{"test"}, metadata)
	body := wireJSON(map[string]any{
		"ID": 42, "RecordType": "Bounce", "Type": "SoftBounce", "Email": "preview@example.com",
		"Metadata": map[string]any{"sphericon-origin": metadata[0]},
	})
	rec := postmarkPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, postmarkUser, postmarkToken, body)
	require.Equal(t, http.StatusOK, rec.Code)
	got := failuresFor(t, env, "preview@example.com")
	gotActions := deliveryActions(got)
	require.Equal(t, []string{systemevent.EmailBounced}, gotActions)
	assert.Equal(t, "test", string(got[0].Surface))
}

func TestSMTPFeedbackRejectsInvalidReportsAndDeduplicatesInBothModes(t *testing.T) {
	for _, mode := range []struct {
		name string
		opts []testhelper.Option
	}{
		{name: "embedded"},
		{name: "remote", opts: []testhelper.Option{testhelper.RemoteProviderExecution()}},
	} {
		t.Run(mode.name, func(t *testing.T) {
			email := fixtures.ContactAliceEmail
			for _, provider := range []struct {
				name, secret string
				post         func(*testing.T, *testhelper.TestEnv, string) int
			}{
				{name: "postmark", secret: postmarkToken, post: func(t *testing.T, env *testhelper.TestEnv, secret string) int {
					t.Helper()
					body := postmarkBody("Bounce", "901", "HardBounce", email)
					return postmarkPost(t, env, fixtures.IntegrationAcmePostmarkIngestKey, postmarkUser, secret, body).Code
				}},
				{name: "mailgun", secret: mailgunKey, post: func(t *testing.T, env *testhelper.TestEnv, secret string) int {
					t.Helper()
					body := mailgunEvent("failed", "feedback-901", "permanent", email)
					return mailgunPost(t, env, fixtures.IntegrationAcmeMailgunIngestKey, secret, body).Code
				}},
			} {
				t.Run(provider.name, func(t *testing.T) {
					options := append([]testhelper.Option{testhelper.WithClock(func() time.Time { return hookClock })}, mode.opts...)
					env := testhelper.Setup(t, options...)
					invalid := provider.post(t, env, wrongCredValue)
					assert.Equal(t, http.StatusForbidden, invalid)
					invalidReports := failuresFor(t, env, email)
					assert.Empty(t, invalidReports)
					suppressedBefore := suppressed(t, env, email)
					assert.False(t, suppressedBefore)

					verified := provider.post(t, env, provider.secret)
					require.Equal(t, http.StatusOK, verified)
					duplicate := provider.post(t, env, provider.secret)
					require.Equal(t, http.StatusOK, duplicate)
					actions := deliveryActions(failuresFor(t, env, email))
					assert.Equal(t, []string{systemevent.EmailBounced}, actions)
					suppressedAfter := suppressed(t, env, email)
					assert.True(t, suppressedAfter)
				})
			}
		})
	}
}
