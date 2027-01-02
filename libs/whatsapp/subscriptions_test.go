package whatsapp_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/libs/whatsapp"
)

func TestNumberWebhook(t *testing.T) {
	// Meta's documented answer.
	api, received := graphAPI(t, ok(`{"webhook_configuration": {
	  "phone_number": "https://my-phone-alternate-callback.com/webhook",
	  "whatsapp_business_account": "https://my-waba-alternate-callback.com/webhook",
	  "application": "https://my-production-callback.com/webhook"},
	  "id": "106540352242922"}`))

	callbacks, err := api.NumberWebhook(t.Context(), "token-1", "106540352242922")

	require.NoError(t, err)
	assert.Equal(t, whatsapp.NumberWebhook{
		PhoneNumber:     "https://my-phone-alternate-callback.com/webhook",
		BusinessAccount: "https://my-waba-alternate-callback.com/webhook",
		Application:     "https://my-production-callback.com/webhook",
	}, callbacks)
	assert.Equal(t, []request{{
		Method: "GET", Path: "/v27.0/106540352242922", Query: "fields=webhook_configuration", Authorization: "Bearer token-1",
	}}, *received)
}

func TestSetNumberWebhook(t *testing.T) {
	api, received := graphAPI(t, ok(`{"success": true}`))

	err := api.SetNumberWebhook(t.Context(), "token-1", "106540352242922",
		whatsapp.Callback{URL: "https://example.com/hooks/1", VerifyToken: "verify-1"})

	require.NoError(t, err)
	assert.Equal(t, []request{{
		Method: "POST", Path: "/v27.0/106540352242922", Authorization: "Bearer token-1", ContentType: "application/json",
		Body: `{"webhook_configuration":{"override_callback_uri":"https://example.com/hooks/1","verify_token":"verify-1"}}`,
	}}, *received)
}

func TestSubscribeApp(t *testing.T) {
	api, received := graphAPI(t, ok(`{"success": true}`))

	err := api.SubscribeApp(t.Context(), "token-1", "102290129340398")

	require.NoError(t, err)
	assert.Equal(t, []request{{
		Method: "POST", Path: "/v27.0/102290129340398/subscribed_apps", Authorization: "Bearer token-1",
	}}, *received)
}

func TestAppSubscriptions(t *testing.T) {
	api, received := graphAPI(t, ok(`{"data": [
	  {"object": "user", "callback_url": "https://example.com/users", "active": true, "fields": [{"name": "photos", "version": "v27.0"}]},
	  {"object": "whatsapp_business_account", "callback_url": "https://example.com/whatsapp", "active": true,
	   "fields": [{"name": "messages", "version": "v27.0"}, "user_preferences"]}
	]}`))

	subscriptions, err := api.AppSubscriptions(t.Context(), whatsapp.AppToken("670843887433847", "secret"), "670843887433847")

	require.NoError(t, err)
	assert.Equal(t, []whatsapp.AppSubscription{
		{Object: "user", CallbackURL: "https://example.com/users", Active: true, Fields: []string{"photos"}},
		{
			Object: whatsapp.ObjectBusinessAccount, CallbackURL: "https://example.com/whatsapp", Active: true,
			Fields: []string{whatsapp.FieldMessages, whatsapp.FieldUserPreferences},
		},
	}, subscriptions)
	assert.Equal(t, []request{{
		Method: "GET", Path: "/v27.0/670843887433847/subscriptions", Authorization: "Bearer 670843887433847|secret",
	}}, *received)
}

// An answer without its list does not say that the app has no address, which a caller would then write over.
func TestAppSubscriptionsRefusesAnAnswerWithoutAList(t *testing.T) {
	for name, body := range map[string]string{"null": `{"data": null}`, "no list": `{}`} {
		t.Run(name, func(t *testing.T) {
			api, _ := graphAPI(t, ok(body))

			subscriptions, err := api.AppSubscriptions(t.Context(), "1|secret", "1")

			var unusable *whatsapp.ResponseError
			require.ErrorAs(t, err, &unusable)
			assert.Equal(t, http.StatusOK, unusable.Status)
			assert.Empty(t, subscriptions)
		})
	}
}

func TestAppSubscriptionsOfAnAppWithoutAny(t *testing.T) {
	api, _ := graphAPI(t, ok(`{"data": []}`))

	subscriptions, err := api.AppSubscriptions(t.Context(), "1|secret", "1")

	require.NoError(t, err)
	assert.Empty(t, subscriptions)
}

func TestSubscribeAppWebhooks(t *testing.T) {
	// Meta's example answers with a string, its reference with a boolean.
	for name, success := range map[string]string{"boolean": `{"success": true}`, "string": `{"success": "true"}`} {
		t.Run(name, func(t *testing.T) {
			api, received := graphAPI(t, ok(success))

			err := api.SubscribeAppWebhooks(t.Context(), "1|secret", "1",
				whatsapp.Callback{URL: "https://example.com/whatsapp", VerifyToken: "verify-1"},
				whatsapp.FieldMessages, whatsapp.FieldUserPreferences)

			require.NoError(t, err)
			assert.Equal(t, []request{{
				Method: "POST", Path: "/v27.0/1/subscriptions", Authorization: "Bearer 1|secret",
				ContentType: "application/x-www-form-urlencoded",
				Body:        "callback_url=https%3A%2F%2Fexample.com%2Fwhatsapp&fields=messages%2Cuser_preferences&include_values=true&object=whatsapp_business_account&verify_token=verify-1",
			}}, *received)
		})
	}
}

func TestAWriteMetaDoesNotConfirm(t *testing.T) {
	api, _ := graphAPI(t, ok(`{"success": false}`))

	err := api.SubscribeApp(t.Context(), "token-1", "1")

	var unusable *whatsapp.ResponseError
	require.ErrorAs(t, err, &unusable)
	assert.Equal(t, http.StatusOK, unusable.Status)
}
