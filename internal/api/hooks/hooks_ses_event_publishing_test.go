package hooks_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The hook over HTTP for an Integration on the `ses` Inbound adapter, event-publishing form (ADR
// 0254): the EventBridge event that carries the SES event, verified by HTTP basic auth against the user name and the
// password the Integration holds. The mapping is the SNS form's.

// sesEvent is an SES event in its EventBridge envelope, detail its fields beside the type and the mail.
func sesEvent(eventType, id string, detail map[string]any) string {
	event := map[string]any{"eventType": eventType, "mail": map[string]any{"source": "News <hello@codebasics.dev>", "messageId": "m-" + id}}
	maps.Copy(event, detail)
	return eventBridge(id, wireJSON(event))
}

// eventBridge is the body an EventBridge API destination posts for an SES event: the whole EventBridge
// event, its shape and fields AWS's documented example's, with the SES event as its detail.
func eventBridge(id, event string) string {
	return wireJSON(map[string]any{
		"version": "0", "id": id, "detail-type": "Email Bounced", "source": "aws.ses", "account": "123456789012",
		"time": "2026-10-01T10:00:00Z", "region": "us-east-1",
		"resources": []string{"arn:aws:ses:us-east-1:123456789012:identity/codebasics.dev"},
		"detail":    json.RawMessage(event),
	})
}

// sesBounceOf is the `bounce` field of an SES event.
func sesBounceOf(bounceType, subType string, recipients ...map[string]any) map[string]any {
	return map[string]any{"bounceType": bounceType, "bounceSubType": subType, "bouncedRecipients": recipients}
}

// sesRecipient is a recipient of an SES bounce or complaint.
func sesRecipient(address string) map[string]any { return map[string]any{"emailAddress": address} }

// sesSource is the `mail` field of an SES event that names nothing but the sender.
var sesSource = map[string]any{"source": "hello@codebasics.dev"}

func postEvent(t *testing.T, env *testhelper.TestEnv, key, user, pass, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.HookEndpoint.Link(key).String(), strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if user != "" || pass != "" {
		req.SetBasicAuth(user, pass)
	}
	return env.Serve(req)
}

var bounceExtra = map[string]any{"bounce": sesBounceOf("Permanent", "General", sesRecipient("alice@example.com"))}

func TestSESEventPublishingHookRecordsWhatTheSNSFormWould(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeSesEventPublishingIngestKey

	statuses := []int{
		postEvent(t, env, key, "hook", "pw", sesEvent("Bounce", "e1", bounceExtra)).Code,
		postEvent(t, env, key, "hook", "pw", sesEvent("Complaint", "e2", map[string]any{"complaint": map[string]any{"complainedRecipients": []any{sesRecipient("carol@example.com")}}})).Code,
		postEvent(t, env, key, "hook", "pw", sesEvent("Delivery", "e3", map[string]any{"delivery": map[string]any{"recipients": []string{"dave@example.com"}}})).Code,
		postEvent(t, env, key, "hook", "pw", sesEvent("DeliveryDelay", "e4", map[string]any{"deliveryDelay": map[string]any{"delayType": "MailboxFull", "delayedRecipients": []any{sesRecipient("erin@example.com")}}})).Code,
		postEvent(t, env, key, "hook", "pw", sesEvent("Reject", "e5", map[string]any{"reject": map[string]any{"reason": "Bad content"}})).Code,
	}

	assert.Equal(t, []int{200, 200, 200, 200, 200}, statuses)
	bounced := deliveryActions(failuresFor(t, env, "alice@example.com"))
	complained := deliveryActions(failuresFor(t, env, "carol@example.com"))
	delivered := deliveryActions(failuresFor(t, env, "dave@example.com"))
	delayed := deliveryActions(failuresFor(t, env, "erin@example.com"))
	aliceSuppressed := suppressed(t, env, "alice@example.com")
	carolSuppressed := suppressed(t, env, "carol@example.com")
	assert.Equal(t, []string{systemevent.EmailBounced}, bounced)
	assert.Equal(t, []string{systemevent.EmailComplained}, complained)
	assert.Equal(t, []string{systemevent.MessageDelivered}, delivered)
	assert.Equal(t, []string{systemevent.EmailDelayed}, delayed)
	assert.True(t, aliceSuppressed, "a hard bounce suppresses")
	assert.True(t, carolSuppressed, "a complaint suppresses")
}

func TestSESEventPublishingHookAnswers2xxAndRecordsNothingForOtherEvents(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeSesEventPublishingIngestKey

	statuses := []int{
		postEvent(t, env, key, "hook", "pw", sesEvent("Send", "o1", nil)).Code,
		postEvent(t, env, key, "hook", "pw", sesEvent("Open", "o2", map[string]any{"open": map[string]any{"ipAddress": "1.2.3.4"}})).Code,
		postEvent(t, env, key, "hook", "pw", sesEvent("Click", "o3", map[string]any{"click": map[string]any{"link": "https://example.com"}})).Code,
		postEvent(t, env, key, "hook", "pw", sesEvent("Subscription", "o4", nil)).Code,
	}

	assert.Equal(t, []int{200, 200, 200, 200}, statuses)
	recorded := testhelper.Queued[*sendingevents.MessageDelivery](t, env, deliveryNames...)
	assert.Empty(t, recorded)
}

func TestSESEventPublishingHookRefusesBadCredentialsAndBodies(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeSesEventPublishingIngestKey
	good := sesEvent("Bounce", "e1", bounceExtra)

	statuses := map[string]int{
		"no credentials": postEvent(t, env, key, "", "", good).Code,
		"wrong password": postEvent(t, env, key, "hook", "wrong", good).Code,
		"wrong user":     postEvent(t, env, key, "other", "pw", good).Code,
		"no envelope":    postEvent(t, env, key, "hook", "pw", `{"eventType":"Bounce","mail":{}}`).Code,
		"not JSON":       postEvent(t, env, key, "hook", "pw", `nope`).Code,
	}

	assert.Equal(t, map[string]int{
		"no credentials": http.StatusForbidden, "wrong password": http.StatusForbidden, "wrong user": http.StatusForbidden,
		"no envelope": http.StatusBadRequest, "not JSON": http.StatusBadRequest,
	}, statuses)
	recorded := testhelper.Queued[*sendingevents.MessageDelivery](t, env, deliveryNames...)
	assert.Empty(t, recorded)
}

func TestSESEventPublishingHookRecordsARedeliveredEventOnce(t *testing.T) {
	for mode, options := range map[string][]testhelper.Option{
		"embedded": nil, "remote": {testhelper.RemoteProviderExecution()},
	} {
		t.Run(mode, func(t *testing.T) {
			env := testhelper.Setup(t, options...)
			body := sesEvent("Bounce", "same", bounceExtra)

			first := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", body)
			second := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", body)

			assert.Equal(t, http.StatusOK, first.Code)
			assert.Equal(t, http.StatusOK, second.Code)
			bounced := deliveryActions(failuresFor(t, env, "alice@example.com"))
			assert.Equal(t, []string{systemevent.EmailBounced}, bounced)
		})
	}
}

func TestSESEventPublishingHookAcceptsBothPasswordsWhileRotating(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeSesEventPublishingRotatingIngestKey

	statuses := []int{
		postEvent(t, env, key, "hook", "pw-new", sesEvent("Send", "a", nil)).Code,
		postEvent(t, env, key, "hook", "pw-old", sesEvent("Send", "b", nil)).Code,
		postEvent(t, env, key, "hook", "pw", sesEvent("Send", "c", nil)).Code,
	}

	assert.Equal(t, []int{http.StatusOK, http.StatusOK, http.StatusForbidden}, statuses)
}

func TestSESHooksRefuseTheOtherFormsBody(t *testing.T) {
	env := setupHooks(t)

	sns := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", snsNotification(t, "hard-bounce"))
	raw := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, sesEvent("Bounce", "e1", bounceExtra))

	assert.Equal(t, http.StatusBadRequest, sns.Code, "an SNS envelope is no EventBridge event")
	assert.Equal(t, http.StatusForbidden, raw.Code, "a raw event is no signed SNS message")
}

// notice is what a Delivery notice records of an event, without the ids that name where it came
// from: the same event read through the SNS form and the event-publishing form is the same notice.
type notice struct {
	Email, Action, BounceKind, StatusCode, Reason, SendingDomain, Provider string
}

func noticesOf(t *testing.T, env *testhelper.TestEnv) []notice {
	t.Helper()
	recorded := testhelper.Queued[*sendingevents.MessageDelivery](t, env, deliveryNames...)
	return lo.Map(recorded, func(e *sendingevents.MessageDelivery, _ int) notice {
		return notice{e.Email, e.Action, string(e.BounceKind), e.StatusCode, e.Reason, e.SendingDomain, e.Provider}
	})
}

// eventOf is the SES event a signed SNS sample of testdata/sns carries, as EventBridge posts it.
func eventOf(t *testing.T, sample, id string) string {
	t.Helper()
	var envelope struct {
		Message string `json:"Message"`
	}
	raw := snsNotification(t, sample)
	err := json.Unmarshal([]byte(raw), &envelope)
	require.NoError(t, err)
	return eventBridge(id, envelope.Message)
}

func TestSESEventPublishingHookRecordsTheSameNoticesAsTheSNSFormForTheSameEvent(t *testing.T) {
	files := []string{"hard-bounce.json", "soft-bounce.json", "mailboxfull.json", "general.json", "complaint.json", "delivery.json", "delay.json", "drop.json"}
	for _, file := range files {
		sample := strings.TrimSuffix(file, ".json")
		t.Run(sample, func(t *testing.T) {
			// Each form runs in an environment of its own, one after the other: two open
			// transactions would wait on each other's lock of the same Destination.
			var fromSNS, fromEventPublishing []notice
			t.Run("sns through remote executor", func(t *testing.T) {
				env := testhelper.Setup(t, testhelper.RemoteProviderExecution())
				rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, snsNotification(t, sample))
				require.Equal(t, http.StatusOK, rec.Code)
				fromSNS = noticesOf(t, env)
			})
			t.Run("event publishing", func(t *testing.T) {
				env := setupHooks(t)
				rec := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", eventOf(t, sample, "e-"+sample))
				require.Equal(t, http.StatusOK, rec.Code)
				fromEventPublishing = noticesOf(t, env)
			})

			assert.NotEmpty(t, fromSNS)
			assert.Equal(t, fromSNS, fromEventPublishing)
		})
	}
}

func TestSESEventPublishingHookRecordsARenderingFailureAndARejectAsDrops(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeSesEventPublishingIngestKey
	rendering := eventBridge("r1", `{"eventType":"Rendering Failure","mail":{"source":"hello@codebasics.dev","destination":["bob@example.com","cy@example.com"]},"failure":{"errorMessage":"Missing variable: name"}}`)
	reject := eventBridge("r2", `{"eventType":"Reject","mail":{"source":"hello@codebasics.dev","destination":["dee@example.com"]},"reject":{"reason":"Bad content"}}`)

	failure := postEvent(t, env, key, "hook", "pw", rendering)
	rejected := postEvent(t, env, key, "hook", "pw", reject)

	require.Equal(t, http.StatusOK, failure.Code)
	require.Equal(t, http.StatusOK, rejected.Code)
	recorded := noticesOf(t, env)
	assert.Equal(t, []notice{
		{"bob@example.com", systemevent.EmailDropped, "", "", "Missing variable: name", "codebasics.dev", "ses"},
		{"cy@example.com", systemevent.EmailDropped, "", "", "Missing variable: name", "codebasics.dev", "ses"},
		{"dee@example.com", systemevent.EmailDropped, "", "", "Bad content", "codebasics.dev", "ses"},
	}, recorded)
}

func TestSESEventPublishingHookReadsATransientBouncesSubTypeAsItsStatusCode(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeSesEventPublishingIngestKey
	transient := func(id, subType, address string) string {
		return eventBridge(id, wireJSON(map[string]any{"eventType": "Bounce", "mail": sesSource, "bounce": sesBounceOf("Transient", subType, sesRecipient(address))}))
	}

	statuses := []int{
		postEvent(t, env, key, "hook", "pw", transient("t1", "MailboxFull", "full@example.com")).Code,
		postEvent(t, env, key, "hook", "pw", transient("t2", "MessageTooLarge", "large@example.com")).Code,
		postEvent(t, env, key, "hook", "pw", transient("t3", "ContentRejected", "content@example.com")).Code,
		postEvent(t, env, key, "hook", "pw", transient("t4", "General", "general@example.com")).Code,
	}

	require.Equal(t, []int{200, 200, 200, 200}, statuses)
	recorded := noticesOf(t, env)
	codes := lo.Map(recorded, func(n notice, _ int) string { return n.StatusCode })
	kinds := lo.Map(recorded, func(n notice, _ int) string { return n.BounceKind })
	assert.Equal(t, []string{"4.2.2", "4.3.4", "4.6.0", ""}, codes)
	assert.Equal(t, []string{"soft", "sender", "sender", "soft"}, kinds)
	addressSuppressed := suppressed(t, env, "full@example.com")
	assert.False(t, addressSuppressed, "a transient bounce never suppresses")
}

func TestSESEventPublishingHookRecordsOneNoticePerRecipientOnceAcrossRedeliveries(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeSesEventPublishingIngestKey
	body := eventBridge("two", `{"eventType":"Bounce","mail":{"source":"hello@codebasics.dev"},"bounce":{"bounceType":"Permanent","bounceSubType":"General","bouncedRecipients":[{"emailAddress":"a@example.com"},{"emailAddress":"b@example.com"}]}}`)

	first := postEvent(t, env, key, "hook", "pw", body)
	second := postEvent(t, env, key, "hook", "pw", body)

	require.Equal(t, http.StatusOK, first.Code)
	require.Equal(t, http.StatusOK, second.Code)
	recorded := testhelper.Queued[*sendingevents.MessageDelivery](t, env, deliveryNames...)
	recipients := lo.Map(recorded, func(e *sendingevents.MessageDelivery, _ int) string { return e.Email })
	assert.Equal(t, []string{"a@example.com", "b@example.com"}, recipients, "one notice per recipient, none again for the redelivery")
}

func TestSESEventPublishingHookRecognizesATestSendByTagOrHeaderWithoutAMessageID(t *testing.T) {
	bodies := map[string]string{
		"by tag":    eventBridge("o1", `{"eventType":"Bounce","mail":{"tags":{"sphericon-origin":["test"]}},"bounce":{"bounceType":"Transient","bounceSubType":"General","bouncedRecipients":[{"emailAddress":"preview@example.com"}]}}`),
		"by header": eventBridge("o2", `{"eventType":"Bounce","mail":{"headers":[{"name":"X-Sphericon-Origin","value":"test"}]},"bounce":{"bounceType":"Transient","bounceSubType":"General","bouncedRecipients":[{"emailAddress":"preview@example.com"}]}}`),
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			env := setupHooks(t)

			rec := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", body)

			require.Equal(t, http.StatusOK, rec.Code)
			got := failuresFor(t, env, "preview@example.com")
			surfaces := lo.Map(got, func(e sendingevents.MessageDelivery, _ int) string { return string(e.Surface) })
			assert.Equal(t, []string{"test"}, surfaces)
		})
	}
}

func TestSESEventPublishingHookLinksANoticeToTheOutboundMessageItNames(t *testing.T) {
	env := setupHooks(t)
	body := eventBridge("link", `{"eventType":"Bounce","mail":{"source":"hello@codebasics.dev","messageId":"ses-msg-alice-1"},"bounce":{"bounceType":"Permanent","bounceSubType":"General","bouncedRecipients":[{"emailAddress":"alice@example.com"}]}}`)

	rec := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", body)

	require.Equal(t, http.StatusOK, rec.Code)
	got := failuresFor(t, env, fixtures.ContactAliceEmail)
	linked := lo.Map(got, func(e sendingevents.MessageDelivery, _ int) [2]int64 {
		return [2]int64{e.OutboundMessageID, e.ContactID}
	})
	assert.Equal(t, [][2]int64{{fixtures.OutboundMessageSesAliceEventPublishingID, fixtures.ContactAliceID}}, linked)
}

// A bounce or a complaint of a copy is of its own address: Suppression holds that address, and neither
// the Message nor its Destination takes it (ADR 0397).
func TestSESEventPublishingHookLeavesTheMessageAloneOnANoticeOfACopy(t *testing.T) {
	for name, notice := range map[string]map[string]any{
		"a hard bounce": {"eventType": "Bounce", "bounce": sesBounceOf("Permanent", "General", sesRecipient("books@copies.example"))},
		"a complaint":   {"eventType": "Complaint", "complaint": map[string]any{"complainedRecipients": []any{sesRecipient("books@copies.example")}}},
	} {
		t.Run(name, func(t *testing.T) {
			env := setupHooks(t)
			event := map[string]any{"mail": map[string]any{"source": "hello@codebasics.dev", "messageId": "ses-msg-alice-1"}}
			maps.Copy(event, notice)
			body := eventBridge("copy", wireJSON(event))

			rec := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", body)

			require.Equal(t, http.StatusOK, rec.Code)
			linked := lo.Map(failuresFor(t, env, "books@copies.example"), func(e sendingevents.MessageDelivery, _ int) int64 { return e.OutboundMessageID })
			copySuppressed, destinationSuppressed := suppressed(t, env, "books@copies.example"), suppressed(t, env, fixtures.ContactAliceEmail)
			assert.Equal(t, []int64{0}, linked, "the notice names no Message")
			assert.True(t, copySuppressed)
			assert.False(t, destinationSuppressed)
		})
	}
}

func TestSESEventPublishingHookAcceptsOnlyTheNewPasswordOnceTheOldOneIsRetired(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeSesEventPublishingRotatingIngestKey
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)

	before := []int{
		postEvent(t, env, key, "hook", "pw-new", sesEvent("Send", "a", nil)).Code,
		postEvent(t, env, key, "hook", "pw-old", sesEvent("Send", "b", nil)).Code,
	}
	updateIntegration(t, c, fixtures.IntegrationAcmeSesEventPublishingRotatingID, &externalapi.UpdateIntegrationInput{RetireSecrets: externalapi.NewOptBool(true)})
	after := []int{
		postEvent(t, env, key, "hook", "pw-new", sesEvent("Send", "c", nil)).Code,
		postEvent(t, env, key, "hook", "pw-old", sesEvent("Send", "d", nil)).Code,
	}

	assert.Equal(t, []int{http.StatusOK, http.StatusOK}, before)
	assert.Equal(t, []int{http.StatusOK, http.StatusForbidden}, after)
}

func TestSESEventPublishingHookStillSuppressesOtherPermanentBounces(t *testing.T) {
	for _, subType := range []string{"General", "NoEmail"} {
		t.Run(subType, func(t *testing.T) {
			env := setupHooks(t)
			extra := map[string]any{"bounce": sesBounceOf("Permanent", subType, map[string]any{"emailAddress": "alice@example.com", "status": "5.1.1"})}

			rec := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", sesEvent("Bounce", "e1", extra))
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

			got := failuresFor(t, env, "alice@example.com")
			require.Equal(t, []string{systemevent.EmailBounced}, deliveryActions(got))
			aliceSuppressed := suppressed(t, env, "alice@example.com")
			assert.True(t, aliceSuppressed)
		})
	}
}
