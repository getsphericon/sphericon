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
	return sesEventFrom(fixtures.SendingDomainCodebasicsDomain, eventType, id, detail)
}

// sesEventFrom is sesEvent of mail from the domain.
func sesEventFrom(domain, eventType, id string, detail map[string]any) string {
	event := map[string]any{"eventType": eventType, "mail": map[string]any{"source": "News <hello@" + domain + ">", "messageId": "m-" + id}}
	maps.Copy(event, detail)
	return eventBridgeFrom(domain, id, wireJSON(event))
}

// eventBridge is the body an EventBridge API destination posts for an SES event: the whole EventBridge
// event, its shape and fields AWS's documented example's, with the SES event as its detail.
func eventBridge(id, event string) string {
	return eventBridgeFrom(fixtures.SendingDomainCodebasicsDomain, id, event)
}

// eventBridgeFrom is eventBridge of the SES identity of the domain.
func eventBridgeFrom(domain, id, event string) string {
	return wireJSON(map[string]any{
		"version": "0", "id": id, "detail-type": "Email Bounced", "source": "aws.ses", "account": "123456789012",
		"time": "2026-10-01T10:00:00Z", "region": "us-east-1",
		"resources": []string{"arn:aws:ses:us-east-1:123456789012:identity/" + domain},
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
	for _, tc := range []struct {
		name, eventType, address, action string
		detail                           map[string]any
		suppressed                       bool
	}{
		{"a hard bounce suppresses", "Bounce", "alice@example.com", systemevent.EmailBounced, bounceExtra, true},
		{"a complaint suppresses", "Complaint", "carol@example.com", systemevent.EmailComplained,
			map[string]any{"complaint": map[string]any{"complainedRecipients": []any{sesRecipient("carol@example.com")}}}, true},
		{"a delivery", "Delivery", "dave@example.com", systemevent.MessageDelivered,
			map[string]any{"delivery": map[string]any{"recipients": []string{"dave@example.com"}}}, false},
		{"a delay", "DeliveryDelay", "erin@example.com", systemevent.EmailDelayed,
			map[string]any{"deliveryDelay": map[string]any{"delayType": "MailboxFull", "delayedRecipients": []any{sesRecipient("erin@example.com")}}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupHooks(t)

			rec := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", sesEvent(tc.eventType, "e1", tc.detail))

			assert.Equal(t, http.StatusOK, rec.Code)
			actions := deliveryActions(failuresFor(t, env, tc.address))
			isSuppressed := suppressed(t, env, tc.address)
			assert.Equal(t, []string{tc.action}, actions)
			assert.Equal(t, tc.suppressed, isSuppressed)
		})
	}
}

func TestSESEventPublishingHookAnswers2xxAndRecordsNothingForOtherEvents(t *testing.T) {
	for eventType, detail := range map[string]map[string]any{
		"Send":         nil,
		"Open":         {"open": map[string]any{"ipAddress": "1.2.3.4"}},
		"Click":        {"click": map[string]any{"link": "https://example.com"}},
		"Subscription": nil,
	} {
		t.Run(eventType, func(t *testing.T) {
			env := setupHooks(t)

			rec := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", sesEvent(eventType, "o1", detail))

			assert.Equal(t, http.StatusOK, rec.Code)
			recorded := testhelper.Queued[*sendingevents.MessageDelivery](t, env, deliveryNames...)
			assert.Empty(t, recorded)
		})
	}
}

func TestSESEventPublishingHookRefusesBadCredentialsAndBodies(t *testing.T) {
	good := sesEvent("Bounce", "e1", bounceExtra)
	for _, tc := range []struct {
		name, user, pass, body string
		status                 int
	}{
		{"no credentials", "", "", good, http.StatusForbidden},
		{"wrong password", "hook", "wrong", good, http.StatusForbidden},
		{"wrong user", "other", "pw", good, http.StatusForbidden},
		{"no envelope", "hook", "pw", `{"eventType":"Bounce","mail":{}}`, http.StatusBadRequest},
		{"not JSON", "hook", "pw", `nope`, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupHooks(t)

			rec := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, tc.user, tc.pass, tc.body)

			assert.Equal(t, tc.status, rec.Code)
			recorded := testhelper.Queued[*sendingevents.MessageDelivery](t, env, deliveryNames...)
			assert.Empty(t, recorded)
		})
	}
}

// A redelivered event, whose receipt is taken (fixtures/event_receipts.yml), records nothing.
func TestSESEventPublishingHookRecordsARedeliveredEventOnce(t *testing.T) {
	for mode, options := range map[string][]testhelper.Option{
		"embedded": nil, "remote": {testhelper.RemoteProviderExecution()},
	} {
		t.Run(mode, func(t *testing.T) {
			env := testhelper.Setup(t, options...)
			body := sesEvent("Bounce", "taken-bounce", bounceExtra)

			rec := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", body)

			assert.Equal(t, http.StatusOK, rec.Code)
			bounced := failuresFor(t, env, "alice@example.com")
			assert.Empty(t, bounced)
		})
	}
}

func TestSESEventPublishingHookAcceptsBothPasswordsWhileRotating(t *testing.T) {
	for _, tc := range []struct {
		password string
		status   int
	}{{"pw-new", http.StatusOK}, {"pw-old", http.StatusOK}, {"pw", http.StatusForbidden}} {
		t.Run(tc.password, func(t *testing.T) {
			env := setupHooks(t)

			rec := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingRotatingIngestKey, "hook", tc.password, sesEvent("Send", "a", nil))

			assert.Equal(t, tc.status, rec.Code)
		})
	}
}

func TestSESHooksRefuseTheOtherFormsBody(t *testing.T) {
	t.Run("an SNS envelope is no EventBridge event", func(t *testing.T) {
		env := setupHooks(t)

		rec := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", snsNotification(t, "hard-bounce"))

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		queued := queuedNames(t, env)
		assert.Empty(t, queued)
	})
	t.Run("a raw event is no signed SNS message", func(t *testing.T) {
		env := setupHooks(t)

		rec := postSNS(t, env, fixtures.IntegrationAcmeSesIngestKey, sesEvent("Bounce", "e1", bounceExtra))

		assert.Equal(t, http.StatusForbidden, rec.Code)
		queued := queuedNames(t, env)
		assert.Empty(t, queued)
	})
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
	for _, tc := range []struct {
		name, event string
		want        []notice
	}{
		{"a rendering failure", `{"eventType":"Rendering Failure","mail":{"source":"hello@codebasics.dev","destination":["bob@example.com","cy@example.com"]},"failure":{"errorMessage":"Missing variable: name"}}`,
			[]notice{
				{"bob@example.com", systemevent.EmailDropped, "", "", "Missing variable: name", "codebasics.dev", "ses"},
				{"cy@example.com", systemevent.EmailDropped, "", "", "Missing variable: name", "codebasics.dev", "ses"},
			}},
		{"a reject", `{"eventType":"Reject","mail":{"source":"hello@codebasics.dev","destination":["dee@example.com"]},"reject":{"reason":"Bad content"}}`,
			[]notice{{"dee@example.com", systemevent.EmailDropped, "", "", "Bad content", "codebasics.dev", "ses"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupHooks(t)

			rec := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", eventBridge("r1", tc.event))

			require.Equal(t, http.StatusOK, rec.Code)
			recorded := noticesOf(t, env)
			assert.Equal(t, tc.want, recorded)
		})
	}
}

func TestSESEventPublishingHookReadsATransientBouncesSubTypeAsItsStatusCode(t *testing.T) {
	for _, tc := range []struct{ subType, code, kind string }{
		{"MailboxFull", "4.2.2", "soft"},
		{"MessageTooLarge", "4.3.4", "sender"},
		{"ContentRejected", "4.6.0", "sender"},
		{"General", "", "soft"},
	} {
		t.Run(tc.subType, func(t *testing.T) {
			env := setupHooks(t)
			body := eventBridge("t1", wireJSON(map[string]any{"eventType": "Bounce", "mail": sesSource, "bounce": sesBounceOf("Transient", tc.subType, sesRecipient("full@example.com"))}))

			rec := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", body)

			require.Equal(t, http.StatusOK, rec.Code)
			recorded := noticesOf(t, env)
			codes := lo.Map(recorded, func(n notice, _ int) string { return n.StatusCode })
			kinds := lo.Map(recorded, func(n notice, _ int) string { return n.BounceKind })
			addressSuppressed := suppressed(t, env, "full@example.com")
			assert.Equal(t, []string{tc.code}, codes)
			assert.Equal(t, []string{tc.kind}, kinds)
			assert.False(t, addressSuppressed, "a transient bounce never suppresses")
		})
	}
}

// A callback is deduplicated per recipient: the first recipient's receipt is taken
// (fixtures/event_receipts.yml), so the redelivery records the others alone, one notice each.
func TestSESEventPublishingHookRecordsOneNoticePerRecipientOnceAcrossRedeliveries(t *testing.T) {
	env := setupHooks(t)
	body := eventBridge("two", `{"eventType":"Bounce","mail":{"source":"hello@codebasics.dev"},"bounce":{"bounceType":"Permanent","bounceSubType":"General","bouncedRecipients":[{"emailAddress":"a@example.com"},{"emailAddress":"b@example.com"},{"emailAddress":"c@example.com"}]}}`)

	rec := postEvent(t, env, fixtures.IntegrationAcmeSesEventPublishingIngestKey, "hook", "pw", body)

	require.Equal(t, http.StatusOK, rec.Code)
	recorded := testhelper.Queued[*sendingevents.MessageDelivery](t, env, deliveryNames...)
	recipients := lo.Map(recorded, func(e *sendingevents.MessageDelivery, _ int) string { return e.Email })
	assert.ElementsMatch(t, []string{"b@example.com", "c@example.com"}, recipients)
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

// Retiring leaves the hook the new password alone to check a callback against.
func TestRetiringASecretKeepsTheNewPasswordAlone(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	id := int64(fixtures.IntegrationAcmeSesEventPublishingRotatingID)
	params := externalapi.IntegrationsUpdateParams{
		IntegrationID: testhelper.EID[externalapi.EntityID](id), IfMatch: testhelper.ETag(env.IntegrationRevision(t.Context(), t, id)),
	}
	form := &externalapi.UpdateIntegrationInput{RetireSecrets: externalapi.NewOptBool(true)}

	// test writes: retiring the previous topic is the operation under test
	res, err := c.IntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	retiring := retiringOf(t, &res.Response)
	stored := inboundSettingsOf(t, env, id)
	assert.Empty(t, retiring)
	assert.JSONEq(t, `{"values":{"user":"hook"},"secrets":{"password":{"current":"pw-new"}}}`, stored)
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
