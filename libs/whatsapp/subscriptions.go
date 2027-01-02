package whatsapp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// Callback is an address Meta delivers webhooks to and the verify token it sends when it checks the
// address (Challenge).
type Callback struct {
	URL         string
	VerifyToken string
}

// NumberWebhook is where the webhooks of a business phone number go. Meta takes the first that is
// set: the number's alternate callback, the Messaging account's, the app's.
type NumberWebhook struct {
	PhoneNumber     string `json:"phone_number"`
	BusinessAccount string `json:"whatsapp_business_account"`
	Application     string `json:"application"`
}

// NumberWebhook reads the callback addresses that apply to a business phone number.
func (c *Client) NumberWebhook(ctx context.Context, token, phoneNumberID string) (NumberWebhook, error) {
	var answer struct {
		Configuration NumberWebhook `json:"webhook_configuration"`
	}
	err := c.do(ctx, call{
		method: http.MethodGet, token: token, id: phoneNumberID,
		query: url.Values{fieldsParam: {"webhook_configuration"}},
	}, &answer)
	return answer.Configuration, err
}

// SetNumberWebhook sets the number's alternate callback. Meta verifies the address before it
// answers, and requires the app to be subscribed to the Messaging account (SubscribeApp).
func (c *Client) SetNumberWebhook(ctx context.Context, token, phoneNumberID string, callback Callback) error {
	type configuration struct {
		URL         string `json:"override_callback_uri"`
		VerifyToken string `json:"verify_token,omitempty"`
	}
	return c.write(ctx, call{
		method: http.MethodPost, token: token, id: phoneNumberID,
		json: struct {
			Configuration configuration `json:"webhook_configuration"`
		}{configuration(callback)},
	})
}

// SubscribeApp subscribes the token's app to the webhooks of a Messaging account. It also removes
// an alternate callback of the Messaging account, if one is set: NumberWebhook reports it.
func (c *Client) SubscribeApp(ctx context.Context, token, businessAccountID string) error {
	return c.write(ctx, call{method: http.MethodPost, token: token, id: businessAccountID, edge: "subscribed_apps"})
}

// ObjectBusinessAccount is the webhook object of WhatsApp.
const ObjectBusinessAccount = "whatsapp_business_account"

// The webhook fields ParseWebhook reads.
const (
	FieldMessages        = "messages"
	FieldUserPreferences = "user_preferences"
)

// AppSubscription is an app's webhook subscription to one object.
type AppSubscription struct {
	Object      string
	CallbackURL string
	Active      bool
	Fields      []string
}

// AppToken is the access token of the app itself, which the app's webhook subscription needs.
func AppToken(appID, appSecret string) string {
	return appID + "|" + appSecret
}

// fieldName reads a subscribed field, which Meta writes as its name or as an object that holds it.
type fieldName string

// UnmarshalJSON implements json.Unmarshaler.
func (f *fieldName) UnmarshalJSON(data []byte) error {
	var name string
	if json.Unmarshal(data, &name) == nil {
		*f = fieldName(name)
		return nil
	}
	var field struct {
		Name string `json:"name"`
	}
	err := json.Unmarshal(data, &field)
	*f = fieldName(field.Name)
	return err
}

// AppSubscriptions reads the app's webhook subscriptions, of every object.
func (c *Client) AppSubscriptions(ctx context.Context, appToken, appID string) ([]AppSubscription, error) {
	var answer struct {
		Data []struct {
			Object      string      `json:"object"`
			CallbackURL string      `json:"callback_url"`
			Active      bool        `json:"active"`
			Fields      []fieldName `json:"fields"`
		} `json:"data"`
	}
	err := c.do(ctx, call{method: http.MethodGet, token: appToken, id: appID, edge: "subscriptions"}, &answer)
	if err != nil {
		return nil, err
	}
	if answer.Data == nil {
		return nil, errNoList
	}
	var subscriptions []AppSubscription
	for _, s := range answer.Data {
		subscription := AppSubscription{Object: s.Object, CallbackURL: s.CallbackURL, Active: s.Active}
		for _, field := range s.Fields {
			subscription.Fields = append(subscription.Fields, string(field))
		}
		subscriptions = append(subscriptions, subscription)
	}
	return subscriptions, nil
}

// SubscribeAppWebhooks sets the app's callback address for WhatsApp and the fields it receives
// there, replacing the address that was set. Meta verifies the address before it answers.
func (c *Client) SubscribeAppWebhooks(ctx context.Context, appToken, appID string, callback Callback, fields ...string) error {
	return c.write(ctx, call{
		method: http.MethodPost, token: appToken, id: appID, edge: "subscriptions",
		form: url.Values{
			"object":         {ObjectBusinessAccount},
			"callback_url":   {callback.URL},
			"verify_token":   {callback.VerifyToken},
			"fields":         {strings.Join(fields, ",")},
			"include_values": {"true"},
		},
	})
}

// write performs a call that Meta confirms with success.
func (c *Client) write(ctx context.Context, request call) error {
	var answer struct {
		Success any `json:"success"`
	}
	if err := c.do(ctx, request, &answer); err != nil {
		return err
	}
	if answer.Success != true && answer.Success != "true" {
		return &ResponseError{Status: http.StatusOK, Err: errors.New("the answer does not confirm the change")}
	}
	return nil
}
