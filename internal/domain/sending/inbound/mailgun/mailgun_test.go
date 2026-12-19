package mailgun_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/mailgun"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
)

const key = "mailgun-test-signing-" + "key-0123456789"

// signed wraps an event-data object in Mailgun's envelope, signed with signingKey.
func signed(signingKey, eventData string) string {
	const ts, token = "1767225600", "0123456789abcdefghijklmnopqrstuvwxyz0123456789ab"
	m := hmac.New(sha256.New, []byte(signingKey))
	m.Write([]byte(ts + token))
	sig := hex.EncodeToString(m.Sum(nil))
	return `{"signature":{"timestamp":"` + ts + `","token":"` + token + `","signature":"` + sig + `"},"event-data":` + eventData + `}`
}

func handle(t *testing.T, body string) (inboundfacts.Result, error) {
	t.Helper()
	return mailgun.New().Handle(t.Context(), inbound.Input{Request: inbound.Request{Body: []byte(body)}},
		inbound.MailgunSettings{SigningKey: inbound.NewSecret(key)})
}

func TestHandleMapsEvents(t *testing.T) {
	for _, tc := range []struct {
		name string
		data string
		want []inboundfacts.DeliveryNotice
	}{
		{
			name: "a permanent failure is a hard bounce",
			data: `{"event":"failed","id":"e1","recipient":"Bad@Sample.Mailgun.com","reason":"bounce","severity":"permanent","message":{"headers":{"from":"Sample Sender <sender@Sample.Mailgun.com>","message-id":"mg-1@sample.mailgun.com"}},"delivery-status":{"code":550,"description":"No such mailbox"},"domain":{"name":"other.mailgun.com"}}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "e1", Channel: "email", Destination: "bad@sample.mailgun.com", Kind: inboundfacts.Bounce, Hard: true,
				SendingDomain: "sample.mailgun.com", MessageID: "<mg-1@sample.mailgun.com>", Reason: "No such mailbox",
			}},
		},
		{
			name: "a temporary failure is a delay",
			data: `{"event":"failed","id":"e2","recipient":"t@sample.mailgun.com","severity":"temporary","message":{"headers":{"from":"sender@sample.mailgun.com"}},"delivery-status":{"description":"try again later"},"domain":{"name":"sample.mailgun.com"}}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "e2", Channel: "email", Destination: "t@sample.mailgun.com", Kind: inboundfacts.Delay, SendingDomain: "sample.mailgun.com", Reason: "try again later",
			}},
		},
		{
			name: "a complaint is a complaint",
			data: `{"event":"complained","id":"e3","recipient":"r@sample.mailgun.com","message":{"headers":{"from":"Sample Sender <sender@sample.mailgun.com>"}},"domain":{"name":"sample.mailgun.com"}}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "e3", Channel: "email", Destination: "r@sample.mailgun.com", Kind: inboundfacts.Complaint, SendingDomain: "sample.mailgun.com",
			}},
		},
		{
			name: "a delivered event is a delivery with the message id",
			data: `{"event":"delivered","id":"e4","recipient":"Alice@Sample.Mailgun.com","message":{"headers":{"from":"sender@sample.mailgun.com","message-id":"mg-1@sample.mailgun.com"}},"delivery-status":{"message":"OK"},"domain":{"name":"sample.mailgun.com"}}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "e4", Channel: "email", Destination: "alice@sample.mailgun.com", Kind: inboundfacts.Delivery,
				SendingDomain: "sample.mailgun.com", MessageID: "<mg-1@sample.mailgun.com>",
			}},
		},
		{
			name: "a rejected event is a drop with its reason",
			data: `{"event":"rejected","id":"e5","recipient":"a@sample.mailgun.com","reject":{"reason":"Sandbox only"},"message":{"headers":{"from":"sender@sample.mailgun.com"}},"domain":{"name":"sample.mailgun.com"}}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "e5", Channel: "email", Destination: "a@sample.mailgun.com", Kind: inboundfacts.Drop, SendingDomain: "sample.mailgun.com", Reason: "Sandbox only",
			}},
		},
		{
			name: "a failure refused because of a suppression list is a drop",
			data: `{"event":"failed","id":"e6","severity":"permanent","reason":"suppress-bounce","recipient":"a@sample.mailgun.com","message":{"headers":{"from":"sender@sample.mailgun.com"}},"delivery-status":{"description":"Not delivering"},"domain":{"name":"sample.mailgun.com"}}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "e6", Channel: "email", Destination: "a@sample.mailgun.com", Kind: inboundfacts.Drop, SendingDomain: "sample.mailgun.com", Reason: "suppress-bounce",
			}},
		},
		{
			name: "the user variable of a test send marks the notice",
			data: `{"event":"delivered","id":"e7","recipient":"a@sample.mailgun.com","user-variables":{"sphericon-origin":"test"},"domain":{"name":"sample.mailgun.com"}}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "e7", Channel: "email", Destination: "a@sample.mailgun.com", Kind: inboundfacts.Delivery, SendingDomain: "sample.mailgun.com", TestSend: true,
			}},
		},
		{name: "an opened event yields no notice", data: `{"event":"opened","id":"e8","recipient":"a@sample.mailgun.com"}`},
		{name: "a redacted recipient is skipped", data: `{"event":"delivered","id":"e9","recipient":"a1b2c3"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := handle(t, signed(key, tc.data))
			require.NoError(t, err)
			assert.Equal(t, tc.want, res.Notices)
		})
	}
}

func TestHandleRefusesBadSignatures(t *testing.T) {
	data := `{"event":"failed","id":"x","recipient":"v@example.com","severity":"permanent"}`
	good := signed(key, data)
	var env map[string]any
	require.NoError(t, json.Unmarshal([]byte(good), &env))
	env["signature"].(map[string]any)["signature"] = strings.Repeat("0", 64)
	zeroed, err := json.Marshal(env)
	require.NoError(t, err)
	for name, body := range map[string]string{
		"another key":       signed("mailgun-other-key", data),
		"a wrong signature": string(zeroed),
		"no signature":      `{"event-data":` + data + `}`,
		"not hex":           strings.Replace(good, `"signature":"`, `"signature":"zz`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := handle(t, body)
			require.ErrorIs(t, err, inboundfacts.ErrUnauthentic)
		})
	}
}

func TestHandleRefusesABodyThatIsNoJSON(t *testing.T) {
	_, err := handle(t, "not json")
	require.ErrorIs(t, err, inboundfacts.ErrMalformed)
}

func TestHandleRefusesABodyOverTheLimit(t *testing.T) {
	_, err := handle(t, strings.Repeat(" ", inboundfacts.MaxBodyBytes+1))
	require.ErrorIs(t, err, inboundfacts.ErrMalformed)
}
