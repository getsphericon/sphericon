package external_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// appWebhook is a webhook of the Meta app holding the changes.
func appWebhook(changes ...string) string {
	return webhookJSON(map[string]any{
		"object": "whatsapp_business_account",
		"entry": []any{map[string]any{
			"id":      "2000000001",
			"changes": lo.Map(changes, func(change string, _ int) json.RawMessage { return json.RawMessage(change) }),
		}},
	})
}

// preferenceChange is the recipient's choice about the marketing of the number.
func preferenceChange(number, choice, at string) string {
	return userPreferences(number, map[string]any{"wa_id": whatsAppRecipient[1:]}, choice, at)
}

// userPreferences is the change telling the choice of the person, named by the members of who,
// about the marketing of the number.
func userPreferences(number string, who map[string]any, choice, at string) string {
	return webhookJSON(map[string]any{"field": "user_preferences", "value": map[string]any{
		"messaging_product": "whatsapp", "metadata": map[string]any{"phone_number_id": number},
		"user_preferences": []any{lo.Assign(who, map[string]any{"category": "marketing_messages", "value": choice, "timestamp": at})},
	}})
}

// challenge is Meta's check of a callback address with the verify token.
func (e whatsAppEnv) challenge(t *testing.T, address, verifyToken string) *httptest.ResponseRecorder {
	t.Helper()
	query := url.Values{"hub.mode": {"subscribe"}, "hub.verify_token": {verifyToken}, "hub.challenge": {"1158201444"}}
	return e.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, address+"?"+query.Encode(), nil))
}

func TestExternalWhatsAppAppAddressAnswersMetasCheck(t *testing.T) {
	env := chatline(t)

	res := env.challenge(t, env.ingest("connections", chatAppKey), "fixture-verify-token")

	assert.Equal(t, http.StatusOK, res.Code)
	assert.Equal(t, "1158201444", res.Body.String())
}

func TestExternalWhatsAppAppAddressRefusesAnotherVerifyToken(t *testing.T) {
	env := chatline(t)

	res := env.challenge(t, env.ingest("connections", chatAppKey), "another-token")

	assert.Equal(t, http.StatusForbidden, res.Code)
}

// STOP at the app's address opts the number out; a resume lifts the opt-out and is no consent:
// nothing confirms the number anew.
func TestExternalWhatsAppStopAndResumeAtTheAppsAddressChangeTheConsent(t *testing.T) {
	for name, tc := range map[string]struct {
		number, choice, announced string
		optedOut                  bool
	}{
		"stop":   {fixtures.ContactChatlineTessPhone, "stop", systemevent.WhatsappUnsubscribed, true},
		"resume": {fixtures.ContactChatlineButtonStoppedPhone, "resume", systemevent.WhatsappResubscribed, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			code := env.postToApp(t, userPreferences(chatFirstNumber, map[string]any{"wa_id": tc.number[1:]}, tc.choice, inMinutes(1)))

			optedOut := env.optedOutOf(t, tc.number)
			announced := actionsOf(env.StoredEvents(t, systemevent.WhatsappUnsubscribed, systemevent.WhatsappResubscribed, systemevent.WhatsappConfirmed))
			assert.Equal(t, http.StatusOK, code)
			assert.Equal(t, tc.optedOut, optedOut)
			assert.Equal(t, []string{tc.announced}, announced)
		})
	}
}

func TestExternalWhatsAppAStopAtTheAppsAddressIsByButton(t *testing.T) {
	env := chatline(t)

	code := env.postToApp(t, preferenceChange(firstWhatsAppNumber, "stop", inMinutes(1)))

	unsubscribed := env.StoredEvents(t, systemevent.WhatsappUnsubscribed)
	assert.Equal(t, http.StatusOK, code)
	require.NotEmpty(t, unsubscribed)
	assert.Equal(t, events.UnsubscribedByButton, unsubscribed[0].Properties[events.ViaProperty])
}

// What Meta sends to the app for a number that has no address of its own reaches that number's
// Integration, each change its own.
func TestExternalWhatsAppHandsEachChangeToItsNumber(t *testing.T) {
	env := chatline(t)
	status := webhookJSON(map[string]any{"field": "messages", "value": map[string]any{
		"messaging_product": "whatsapp", "metadata": map[string]any{"phone_number_id": chatSecondNumber},
		"statuses": []any{map[string]any{"id": "wamid.chat-4", "status": "delivered", "timestamp": inMinutes(1), "recipient_id": fixtures.ContactChatlineUmaPhone[1:]}},
	}})

	code := env.postToApp(t, status, preferenceChange("9999999999", "stop", inMinutes(1)))

	message, err := env.Unscoped.OutboundMessage.Get(t.Context(), fixtures.OutboundMessageChatlineSecondNumberID)
	require.NoError(t, err)
	optedOut := env.optedOutOf(t, fixtures.ContactChatlineTessPhone)
	assert.Equal(t, http.StatusOK, code)
	assert.NotNil(t, message.DeliveredAt)
	assert.False(t, optedOut)
}

// A number of another Connection is none of this one's, and templates' own changes are not read.
func TestExternalWhatsAppAppAddressDropsWhatIsNotItsOwn(t *testing.T) {
	for name, change := range map[string]string{
		"a number of another Connection": preferenceChange("4844444444", "stop", inMinutes(1)),
		"a template's status":            `{"field":"message_template_status_update","value":{"event":"PAUSED","message_template_id":1}}`,
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			code := env.postToApp(t, change)

			optedOut := env.optedOutOf(t, fixtures.ContactChatlineTessPhone)
			assert.Equal(t, http.StatusOK, code)
			assert.False(t, optedOut)
		})
	}
}

func TestExternalWhatsAppAppAddressRefusesABadSignature(t *testing.T) {
	env := chatline(t)
	body := chatBody(appWebhook(preferenceChange(firstWhatsAppNumber, "stop", inMinutes(1))))

	forged := env.PostMetaWebhook(t, env.ingest("connections", chatAppKey), "another-secret", body)

	optedOut := env.optedOutOf(t, fixtures.ContactChatlineTessPhone)
	assert.Equal(t, http.StatusForbidden, forged.Code)
	assert.False(t, optedOut)
}
