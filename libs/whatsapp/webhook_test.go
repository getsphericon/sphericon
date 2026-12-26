package whatsapp_test

import (
	"errors"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/libs/whatsapp"
)

func TestChallenge(t *testing.T) {
	query := url.Values{"hub.mode": {"subscribe"}, "hub.challenge": {"1158201444"}, "hub.verify_token": {"verify-1"}}

	challenge, err := whatsapp.Challenge(query, "verify-1")

	require.NoError(t, err)
	assert.Equal(t, "1158201444", challenge)
}

func TestChallengeRefused(t *testing.T) {
	cases := map[string]struct {
		query url.Values
		token string
		want  error
	}{
		"wrong token": {
			url.Values{"hub.mode": {"subscribe"}, "hub.challenge": {"1"}, "hub.verify_token": {"other"}},
			"verify-1", whatsapp.ErrVerifyToken,
		},
		"no token configured": {
			url.Values{"hub.mode": {"subscribe"}, "hub.challenge": {"1"}, "hub.verify_token": {""}},
			"", whatsapp.ErrVerifyToken,
		},
		"another mode": {
			url.Values{"hub.mode": {"unsubscribe"}, "hub.challenge": {"1"}, "hub.verify_token": {"verify-1"}},
			"verify-1", whatsapp.ErrNotChallenge,
		},
		"no challenge": {
			url.Values{"hub.mode": {"subscribe"}, "hub.verify_token": {"verify-1"}},
			"verify-1", whatsapp.ErrNotChallenge,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			challenge, err := whatsapp.Challenge(c.query, c.token)

			require.ErrorIs(t, err, c.want)
			assert.Empty(t, challenge)
		})
	}
}

func TestVerifySignature(t *testing.T) {
	// HMAC-SHA256 of the body under "app-secret", computed with openssl.
	const body = `{"object":"whatsapp_business_account","entry":[]}`
	const signature = "sha256=d3e4f9da0ce6c71ab3dba55929b8eeeee2455349e534924ead19f98d143e904f"
	cases := map[string]struct {
		body, header, secret string
		valid                bool
	}{
		"valid":         {body, signature, "app-secret", true},
		"tampered body": {body + " ", signature, "app-secret", false},
		"wrong secret":  {body, signature, "other-secret", false},
		"no prefix":     {body, signature[len("sha256="):], "app-secret", false},
		"not hex":       {body, "sha256=zz", "app-secret", false},
		"no header":     {body, "", "app-secret", false},
		"no secret":     {body, signature, "", false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			valid := whatsapp.VerifySignature([]byte(c.body), c.header, c.secret)

			assert.Equal(t, c.valid, valid)
		})
	}
}

// parseFixture reads one of Meta's documented webhook examples, kept as published.
func parseFixture(t *testing.T, name string) whatsapp.Webhook {
	t.Helper()
	body, err := os.ReadFile("testdata/" + name + ".json")
	require.NoError(t, err)
	webhook, err := whatsapp.ParseWebhook(body)
	require.NoError(t, err)
	return webhook
}

// change is what every documented example of a number's webhook holds.
func change(field string, filled whatsapp.Change) whatsapp.Webhook {
	filled.BusinessAccountID, filled.Field = "102290129340398", field
	filled.Number = whatsapp.Metadata{DisplayPhoneNumber: "15550783881", PhoneNumberID: "106540352242922"}
	return whatsapp.Webhook{Object: whatsapp.ObjectBusinessAccount, Changes: []whatsapp.Change{filled}}
}

func at(seconds int64) whatsapp.Timestamp {
	return whatsapp.Timestamp{Time: time.Unix(seconds, 0).UTC()}
}

const (
	userID    = "US.13491208655302741918"
	parentID  = "US.ENT.506847293015824"
	sheena    = "Sheena Nelson"
	messageID = "wamid.HBgLMTY1MDM4Nzk0MzkVAgASGBQzQUFERjg0NDEzNDdFODU3MUMxMAA="
)

func TestParseDocumentedWebhooks(t *testing.T) {
	pablo := whatsapp.Contact{WaID: "16505551234", UserID: userID, Profile: whatsapp.Profile{Name: "Pablo M."}}
	sheenaContact := whatsapp.Contact{WaID: "16505551234", UserID: userID, Profile: whatsapp.Profile{Name: sheena}}
	cases := map[string]whatsapp.Webhook{
		"status_sent": change(whatsapp.FieldMessages, whatsapp.Change{
			Contacts: []whatsapp.Contact{pablo},
			Statuses: []whatsapp.Status{{
				ID: messageID, Status: whatsapp.MessageSent, Timestamp: at(1750030073),
				RecipientID: "16505551234", RecipientUserID: userID,
			}},
		}),
		"status_delivered_user_id": change(whatsapp.FieldMessages, whatsapp.Change{
			Contacts: []whatsapp.Contact{{UserID: userID, Profile: whatsapp.Profile{Name: "Pablo M.", Username: "pablomorales"}}},
			Statuses: []whatsapp.Status{{
				ID: messageID, Status: whatsapp.MessageDelivered, Timestamp: at(1750030073), RecipientUserID: userID,
			}},
		}),
		"status_failed": change(whatsapp.FieldMessages, whatsapp.Change{
			Statuses: []whatsapp.Status{{
				ID: "wamid.HBgLMTY1MDM4Nzk0MzkVAgARGBI0QUQ2MjA4NEYyRkExNjMyREUA", Status: whatsapp.MessageFailed,
				Timestamp: at(1751142888), RecipientID: "16505551234",
				Errors: []whatsapp.StatusError{{
					Code:    131049,
					Title:   "This message was not delivered to maintain healthy ecosystem engagement.",
					Message: "This message was not delivered to maintain healthy ecosystem engagement.",
					Data:    whatsapp.ErrorData{Details: "In order to maintain a healthy ecosystem engagement, the message failed to be delivered."},
				}},
			}},
		}),
		"message_text": change(whatsapp.FieldMessages, whatsapp.Change{
			Contacts: []whatsapp.Contact{sheenaContact},
			Messages: []whatsapp.Message{{
				ID: "wamid.HBgLMTY1MDM4Nzk0MzkVAgASGBQzQTRBNjU5OUFFRTAzODEwMTQ0RgA=", From: "16505551234", FromUserID: userID,
				Timestamp: at(1749416383), Type: whatsapp.MessageText, Text: &whatsapp.Text{Body: "Does it come in another color?"},
			}},
		}),
		"message_text_username": change(whatsapp.FieldMessages, whatsapp.Change{
			Contacts: []whatsapp.Contact{{UserID: userID, Profile: whatsapp.Profile{Name: sheena, Username: "realsheenanelson"}}},
			Messages: []whatsapp.Message{{
				ID: "wamid.HBgLMTY1MDM4Nzk0MzkVAgASGBQzQTRBNjU5OUFFRTAzODEwMTQ0RgA=", FromUserID: userID,
				Timestamp: at(1749416383), Type: whatsapp.MessageText, Text: &whatsapp.Text{Body: "Does it come in another color?"},
			}},
		}),
		"message_button": change(whatsapp.FieldMessages, whatsapp.Change{
			Contacts: []whatsapp.Contact{sheenaContact},
			Messages: []whatsapp.Message{{
				ID: messageID, From: "16505551234", FromUserID: userID, Timestamp: at(1750091045), Type: whatsapp.MessageButton,
				Button:  &whatsapp.ButtonReply{Payload: "Unsubscribe", Text: "Unsubscribe"},
				Context: &whatsapp.MessageContext{From: "15550783881", ID: "wamid.HBgLMTQxMjU1NTA4MjkVAgASGBQzQUNCNjk5RDUwNUZGMUZEM0VBRAA="},
			}},
		}),
		"system_user_changed_number": change(whatsapp.FieldMessages, whatsapp.Change{
			Messages: []whatsapp.Message{{
				ID: "wamid.HBgLMTk4MzU1NTE5NzQVAgASGAoxMTgyMDg2MjY3AA==", From: "16505551234", Timestamp: at(1750269342),
				Type: whatsapp.MessageSystem,
				System: &whatsapp.System{
					Type: whatsapp.UserChangedNumber, Body: "User Sheena Nelson changed from 16505551234 to 12195555358",
					WaID: "12195555358", UserID: userID, ParentUserID: parentID,
					PreviousUserID: "US.10230984751029384756", PreviousParentUserID: "US.ENT.918273645500112",
				},
			}},
		}),
		"system_user_changed_user_id": change(whatsapp.FieldMessages, whatsapp.Change{
			Messages: []whatsapp.Message{{
				ID: "wamid.HBgLMTk4MzU1NTE5NzQVAgASGAoxMTgyMDg2MjY3AA==", Timestamp: at(1750269342), Type: whatsapp.MessageSystem,
				System: &whatsapp.System{
					Type: whatsapp.UserChangedUserID, Body: "User changed from US.10230984751029384756 to US.13491208655302741918",
					UserID: userID, ParentUserID: parentID,
					PreviousUserID: "US.10230984751029384756", PreviousParentUserID: "US.ENT.918273645500112",
				},
			}},
		}),
		"user_preferences": change(whatsapp.FieldUserPreferences, whatsapp.Change{
			Contacts: []whatsapp.Contact{{WaID: "16505551234", UserID: userID, ParentUserID: parentID}},
			Preferences: []whatsapp.UserPreference{{
				WaID: "16505551234", UserID: userID, ParentUserID: parentID,
				Detail: "User requested to resume marketing messages", Category: whatsapp.CategoryMarketingMessages,
				Value: whatsapp.PreferenceResume, Timestamp: at(1731705721),
			}},
		}),
		// A field the library does not read is named and nothing else.
		"phone_number_quality_update": {Object: whatsapp.ObjectBusinessAccount, Changes: []whatsapp.Change{
			{BusinessAccountID: "102290129340398", Field: "phone_number_quality_update"},
		}},
	}
	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			got := parseFixture(t, name)

			assert.Equal(t, want, got)
		})
	}
}

// The parent user ids of Meta's documented syntax, which no published example carries; a batch that
// names two numbers; and unknown members and message types.
func TestParseWebhookBeyondTheExamples(t *testing.T) {
	body := `{"object": "whatsapp_business_account", "new": true, "entry": [{"id": "1", "changes": [
	  {"field": "messages", "value": {"metadata": {"phone_number_id": "11"}, "unknown": {},
	    "statuses": [{"id": "wamid.1", "status": "read", "timestamp": 1750030073,
	      "recipient_user_id": "US.1", "recipient_parent_user_id": "US.ENT.1"}]}},
	  {"field": "messages", "value": {"metadata": {"phone_number_id": "22"},
	    "messages": [{"id": "wamid.2", "type": "hologram", "from_user_id": "US.2", "from_parent_user_id": "US.ENT.2",
	      "timestamp": "1750030074", "hologram": {}}]}}
	]}]}`

	webhook, err := whatsapp.ParseWebhook([]byte(body))

	require.NoError(t, err)
	assert.Equal(t, []whatsapp.Change{
		{
			BusinessAccountID: "1", Field: whatsapp.FieldMessages, Number: whatsapp.Metadata{PhoneNumberID: "11"},
			Statuses: []whatsapp.Status{{
				ID: "wamid.1", Status: whatsapp.MessageRead, Timestamp: at(1750030073),
				RecipientUserID: "US.1", RecipientParentUserID: "US.ENT.1",
			}},
		},
		{
			BusinessAccountID: "1", Field: whatsapp.FieldMessages, Number: whatsapp.Metadata{PhoneNumberID: "22"},
			Messages: []whatsapp.Message{{
				ID: "wamid.2", Type: "hologram", FromUserID: "US.2", FromParentUserID: "US.ENT.2", Timestamp: at(1750030074),
			}},
		},
	}, webhook.Changes)
}

func TestParseWebhookOfAnotherObject(t *testing.T) {
	webhook, err := whatsapp.ParseWebhook([]byte(`{"object": "page", "entry": [{"id": "1", "messaging": []}]}`))

	require.NoError(t, err)
	assert.Equal(t, whatsapp.Webhook{Object: "page"}, webhook)
}

func TestParseWebhookWithoutEntries(t *testing.T) {
	webhook, err := whatsapp.ParseWebhook([]byte(`{"object": "whatsapp_business_account"}`))

	require.NoError(t, err)
	assert.Equal(t, whatsapp.Webhook{Object: whatsapp.ObjectBusinessAccount}, webhook)
}

func TestParseWebhookMalformed(t *testing.T) {
	cases := map[string]string{
		"not JSON":              `{`,
		"entries that are none": `{"object": "whatsapp_business_account", "entry": {}}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := whatsapp.ParseWebhook([]byte(body))

			require.ErrorContains(t, err, "whatsapp: webhook")
		})
	}
}

// What cannot be read is reported on its change, and costs neither its neighbours nor other changes.
func TestParseWebhookKeepsWhatItCanRead(t *testing.T) {
	body := `{"object": "whatsapp_business_account", "entry": [{"id": "1", "changes": [
	  {"field": "messages", "value": []},
	  {"field": "messages", "value": {"metadata": {"phone_number_id": "11"}, "statuses": [
	    {"id": "wamid.1", "status": "sent", "timestamp": "soon"},
	    {"id": "wamid.2", "status": "read", "timestamp": "1750030073"}]}},
	  {"field": "user_preferences", "value": {"metadata": [], "user_preferences": [
	    {"user_id": "US.1", "value": "stop", "timestamp": 1750030074}]}}
	]}]}`

	webhook, err := whatsapp.ParseWebhook([]byte(body))

	require.NoError(t, err)
	var unread error
	for i := range webhook.Changes {
		unread = errors.Join(unread, webhook.Changes[i].Err)
		webhook.Changes[i].Err = nil
	}
	require.ErrorContains(t, unread, "field messages")
	require.ErrorContains(t, unread, "statuses[0]")
	require.ErrorContains(t, unread, "metadata")
	assert.Equal(t, []whatsapp.Change{
		{BusinessAccountID: "1", Field: whatsapp.FieldMessages},
		{
			BusinessAccountID: "1", Field: whatsapp.FieldMessages, Number: whatsapp.Metadata{PhoneNumberID: "11"},
			Statuses: []whatsapp.Status{{ID: "wamid.2", Status: whatsapp.MessageRead, Timestamp: at(1750030073)}},
		},
		{
			BusinessAccountID: "1", Field: whatsapp.FieldUserPreferences,
			Preferences: []whatsapp.UserPreference{{
				UserID: "US.1", Value: whatsapp.PreferenceStop, Timestamp: at(1750030074),
			}},
		},
	}, webhook.Changes)
}
