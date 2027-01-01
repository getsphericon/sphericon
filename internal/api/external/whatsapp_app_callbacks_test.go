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

	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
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

func (e whatsAppEnv) deliverToApp(t *testing.T, changes ...string) int {
	t.Helper()
	return e.PostMetaWebhook(t, e.Meta.AppCallback(), testhelper.MetaAppSecret, appWebhook(changes...)).Code
}

func (e whatsAppEnv) optedOut(t *testing.T) bool {
	t.Helper()
	found, err := e.Unscoped.Unsubscribe.Query().
		Where(unsubscribe.ChannelEQ(channels.WhatsApp), unsubscribe.Destination(whatsAppRecipient)).Exist(t.Context())
	require.NoError(t, err)
	return found
}

func (e whatsAppEnv) accountCallback(t *testing.T, id externalapi.EntityID) externalapi.AccountCallback {
	t.Helper()
	cfg, ok := e.integration(t, id).Config.OneOf.GetGenericConfig()
	require.True(t, ok)
	got, ok := cfg.AccountCallback.Get()
	require.True(t, ok)
	return got
}

// challenge is Meta's check of a callback address with the verify token.
func (e whatsAppEnv) challenge(t *testing.T, address, verifyToken string) *httptest.ResponseRecorder {
	t.Helper()
	query := url.Values{"hub.mode": {"subscribe"}, "hub.verify_token": {verifyToken}, "hub.challenge": {"1158201444"}}
	return e.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, address+"?"+query.Encode(), nil))
}

func TestExternalWhatsAppRegistersTheAppsCallback(t *testing.T) {
	for name, opts := range map[string][]testhelper.Option{
		"embedded": nil, "remote": {testhelper.RemoteProviderExecution()},
	} {
		t.Run(name, func(t *testing.T) {
			env := connectWhatsApp(t, opts...)

			address, fields := env.Meta.AppCallback(), env.Meta.AppFields()
			first, second := env.accountCallback(t, env.first), env.accountCallback(t, env.second)
			accepted, refused := env.challenge(t, address, "fixture-verify-token"), env.challenge(t, address, "another-token")

			assert.Contains(t, address, "/hooks/connections/")
			assert.ElementsMatch(t, []string{"messages", "user_preferences"}, fields)
			assert.Equal(t, externalapi.CallbackSetupRegistered, first.Setup)
			assert.Equal(t, externalapi.CallbackSetupRegistered, second.Setup)
			assert.Equal(t, http.StatusOK, accepted.Code)
			assert.Equal(t, "1158201444", accepted.Body.String())
			assert.Equal(t, http.StatusForbidden, refused.Code)
		})
	}
}

func TestExternalWhatsAppLeavesAForeignAppCallbackAloneAndRepairsAFreeOne(t *testing.T) {
	env := connectWhatsApp(t)
	address := env.Meta.AppCallback()
	env.Meta.SetAppCallback(foreignCallback)
	env.Meta.SetNumber("3333333333", testhelper.MetaNumber{Status: "CONNECTED", Throughput: "HIGH", MessagingLimit: "TIER_10K"})

	third, err := env.addNumber(t.Context(), "Third number", "3333333333")
	require.NoError(t, err)

	held, manual := env.Meta.AppCallback(), env.accountCallback(t, third)
	assert.Equal(t, foreignCallback, held)
	assert.Equal(t, externalapi.CallbackSetupManual, manual.Setup)
	assert.Equal(t, externalapi.NewOptString(address), manual.URL)
	assert.Equal(t, externalapi.NewOptString("fixture-verify-token"), manual.VerifyToken)

	env.register(t, string(third))
	stillHeld := env.Meta.AppCallback()
	assert.Equal(t, foreignCallback, stillHeld)

	env.Meta.SetAppCallback("")
	env.register(t, string(third))
	repaired, setup, number := env.Meta.AppCallback(), env.accountCallback(t, third), env.Meta.NumberCallback("3333333333")
	row := env.integration(t, third)
	assert.Equal(t, address, repaired)
	assert.Equal(t, externalapi.CallbackSetupRegistered, setup.Setup)
	assert.Equal(t, row.HookURL, number)
}

func TestExternalWhatsAppStopAndResumeAtTheAppsAddressChangeTheConsent(t *testing.T) {
	env := confirmedWhatsApp(t)
	confirmed := env.StoredEvents(t, systemevent.WhatsappConfirmed)

	stopCode := env.deliverToApp(t, preferenceChange(firstWhatsAppNumber, "stop", inMinutes(1)))
	stopped, unsubscribed := env.optedOut(t), env.StoredEvents(t, systemevent.WhatsappUnsubscribed)
	resumeCode := env.deliverToApp(t, preferenceChange(firstWhatsAppNumber, "resume", inMinutes(2)))
	stillStopped, resubscribed := env.optedOut(t), env.StoredEvents(t, systemevent.WhatsappResubscribed)
	confirmedAfter := env.StoredEvents(t, systemevent.WhatsappConfirmed)

	assert.Equal(t, []int{http.StatusOK, http.StatusOK}, []int{stopCode, resumeCode})
	assert.True(t, stopped)
	require.NotEmpty(t, unsubscribed)
	assert.Equal(t, events.UnsubscribedByButton, unsubscribed[0].Properties[events.ViaProperty])
	assert.False(t, stillStopped)
	require.NotEmpty(t, resubscribed)
	// A resume is no consent: nothing confirms the number anew.
	assert.Equal(t, actionsOf(confirmed), actionsOf(confirmedAfter))
}

// What Meta sends to the app for a number that has no address of its own reaches that number's
// Integration, each change its own.
func TestExternalWhatsAppHandsEachChangeToItsNumber(t *testing.T) {
	env := confirmedWhatsApp(t)
	sent := env.send(t, "one", env.second, plainTemplate())
	status := webhookJSON(map[string]any{"field": "messages", "value": map[string]any{
		"messaging_product": "whatsapp", "metadata": map[string]any{"phone_number_id": secondWhatsAppNumber},
		"statuses": []any{map[string]any{"id": "wamid.fixture-1", "status": "delivered", "timestamp": inMinutes(1), "recipient_id": whatsAppRecipient[1:]}},
	}})

	code := env.deliverToApp(t, status, preferenceChange("9999999999", "stop", inMinutes(1)))

	message, err := env.Unscoped.OutboundMessage.Get(t.Context(), sent.MessageID)
	require.NoError(t, err)
	optedOut := env.optedOut(t)
	assert.Equal(t, http.StatusOK, code)
	assert.NotNil(t, message.DeliveredAt)
	assert.False(t, optedOut)
}

// A number of another Connection is none of this one's.
func TestExternalWhatsAppDropsAChangeOfAnotherConnectionsNumber(t *testing.T) {
	env := confirmedWhatsApp(t)
	env.Meta.SetNumber("4444444444", testhelper.MetaNumber{Status: "CONNECTED", Throughput: "HIGH", MessagingLimit: "TIER_10K"})
	sender := firstSenderOf(testhelper.MetaProviderID, externalapi.IntegrationChannelWhatsapp, testhelper.MetaSender("4444444444"))
	sender.Value.Name = "Another app's number"
	// test writes: a second Meta app with a number of its own, made through the API on purpose: the
	// save registers its callbacks, which a fixture row would not.
	_, err := env.c.ConnectionsCreate(t.Context(), &externalapi.CreateConnectionInput{
		Name: "Another Meta app", ProviderID: testhelper.MetaProviderID, Authorization: env.Meta.Account("another-token"),
		Sender: sender,
	}, externalapi.ConnectionsCreateParams{})
	require.NoError(t, err)

	code := env.deliverToApp(t, preferenceChange("4444444444", "stop", inMinutes(1)))

	optedOut := env.optedOut(t)
	assert.Equal(t, http.StatusOK, code)
	assert.False(t, optedOut)
}

func TestExternalWhatsAppAppAddressRefusesABadSignatureAndIgnoresTemplates(t *testing.T) {
	env := confirmedWhatsApp(t)

	forged := env.PostMetaWebhook(t, env.Meta.AppCallback(), "another-secret",
		appWebhook(preferenceChange(firstWhatsAppNumber, "stop", inMinutes(1))))
	template := env.deliverToApp(t, `{"field":"message_template_status_update","value":{"event":"PAUSED","message_template_id":1}}`)

	optedOut := env.optedOut(t)
	assert.Equal(t, http.StatusForbidden, forged.Code)
	assert.Equal(t, http.StatusOK, template)
	assert.False(t, optedOut)
}
