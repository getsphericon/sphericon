package postmark_test

import (
	"encoding/base64"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/postmark"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
)

var settings = inbound.PostmarkSettings{User: "pm-user", Secret: inbound.NewSecret("pm-token")}

func basic(user, pass string) http.Header {
	h := http.Header{}
	h.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(user+":"+pass)))
	return h
}

func handle(t *testing.T, header http.Header, body string) (inboundfacts.Result, error) {
	t.Helper()
	return postmark.New().Handle(t.Context(), inbound.Input{Request: inbound.Request{Header: header, Body: []byte(body)}}, settings)
}

func TestHandleMapsEvents(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want []inboundfacts.DeliveryNotice
	}{
		{
			name: "a HardBounce is a hard bounce",
			body: `{"RecordType":"Bounce","ID":4323372036854775807,"Type":"HardBounce","MessageID":"pm-1","Details":"smtp; 550 5.1.1 user unknown","Email":"Alice@Example.com","From":"News <Hello@News.Example.com>"}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "4323372036854775807", Channel: "email", Destination: "alice@example.com", Kind: inboundfacts.Bounce, Hard: true,
				SendingDomain: "news.example.com", MessageID: "pm-1", Reason: "smtp; 550 5.1.1 user unknown",
			}},
		},
		{
			name: "a BadEmailAddress is a hard bounce",
			body: `{"RecordType":"Bounce","ID":7,"Type":"BadEmailAddress","Email":"bad@example.com","From":"hello@news.example.com"}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "7", Channel: "email", Destination: "bad@example.com", Kind: inboundfacts.Bounce, Hard: true, SendingDomain: "news.example.com",
			}},
		},
		{
			name: "a SoftBounce is a soft bounce with its status",
			body: `{"RecordType":"Bounce","ID":2,"Type":"SoftBounce","Email":"bob@example.com","From":"hello@news.example.com"}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "2", Channel: "email", Destination: "bob@example.com", Kind: inboundfacts.Bounce, StatusCode: "4.2.0", SendingDomain: "news.example.com",
			}},
		},
		{
			name: "DnsError is a soft bounce",
			body: `{"RecordType":"Bounce","ID":2,"Type":"DnsError","Email":"bob@example.com","From":"hello@news.example.com"}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "2", Channel: "email", Destination: "bob@example.com", Kind: inboundfacts.Bounce, StatusCode: "4.4.0", SendingDomain: "news.example.com",
			}},
		},
		{
			name: "Blocked is a soft bounce",
			body: `{"RecordType":"Bounce","ID":2,"Type":"Blocked","Email":"bob@example.com","From":"hello@news.example.com"}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "2", Channel: "email", Destination: "bob@example.com", Kind: inboundfacts.Bounce, StatusCode: "4.7.0", SendingDomain: "news.example.com",
			}},
		},
		{
			name: "DMARCPolicy is a soft bounce",
			body: `{"RecordType":"Bounce","ID":2,"Type":"DMARCPolicy","Email":"bob@example.com","From":"hello@news.example.com"}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "2", Channel: "email", Destination: "bob@example.com", Kind: inboundfacts.Bounce, StatusCode: "4.7.0", SendingDomain: "news.example.com",
			}},
		},
		{
			name: "Unknown is a soft bounce with no status",
			body: `{"RecordType":"Bounce","ID":2,"Type":"Unknown","Email":"bob@example.com","From":"hello@news.example.com"}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "2", Channel: "email", Destination: "bob@example.com", Kind: inboundfacts.Bounce, SendingDomain: "news.example.com",
			}},
		},
		{
			name: "a Transient bounce is a delay",
			body: `{"RecordType":"Bounce","ID":5,"Type":"Transient","MessageID":"pm-1","Details":"Mailbox temporarily unavailable","Email":"alice@example.com","From":"hello@news.example.com"}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "5", Channel: "email", Destination: "alice@example.com", Kind: inboundfacts.Delay, SendingDomain: "news.example.com",
				MessageID: "pm-1", Reason: "Mailbox temporarily unavailable",
			}},
		},
		{
			name: "a delivery carries the message id and no sending domain",
			body: `{"RecordType":"Delivery","MessageID":"pm-1","Recipient":"Alice@Example.com","Details":"Test delivery webhook details"}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "pm-1", Channel: "email", Destination: "alice@example.com", Kind: inboundfacts.Delivery, MessageID: "pm-1", Reason: "Test delivery webhook details",
			}},
		},
		{
			name: "a spam complaint is a complaint",
			body: `{"RecordType":"SpamComplaint","ID":692560174,"Type":"SpamComplaint","Email":"m@nasa.com","From":"alanturing@computers.com"}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "692560174", Channel: "email", Destination: "m@nasa.com", Kind: inboundfacts.Complaint, SendingDomain: "computers.com",
			}},
		},
		{
			name: "the metadata of a test send marks the notice",
			body: `{"RecordType":"Bounce","ID":42,"Type":"SoftBounce","Email":"p@example.com","Metadata":{"Sphericon-Origin":"test"}}`,
			want: []inboundfacts.DeliveryNotice{{
				ID: "42", Channel: "email", Destination: "p@example.com", Kind: inboundfacts.Bounce, StatusCode: "4.2.0", TestSend: true,
			}},
		},
		{name: "an unsubscribe yields no notice", body: `{"RecordType":"Bounce","ID":3,"Type":"Unsubscribe","Email":"c@example.com"}`},
		{name: "an open yields no notice", body: `{"RecordType":"Open","MessageID":"x","Recipient":"c@example.com"}`},
		{name: "an unknown record type yields no notice", body: `{"RecordType":"Whatever"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := handle(t, basic("pm-user", "pm-token"), tc.body)
			require.NoError(t, err)
			assert.Equal(t, tc.want, res.Notices)
		})
	}
}

func TestHandleRefusesBadCredentials(t *testing.T) {
	body := `{"RecordType":"Bounce","ID":1,"Type":"HardBounce","Email":"v@example.com"}`
	for name, header := range map[string]http.Header{
		"none":           {},
		"wrong password": basic("pm-user", "other"),
		"wrong user":     basic("other", "pm-token"),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := handle(t, header, body)
			require.ErrorIs(t, err, inboundfacts.ErrUnauthentic)
		})
	}
}

func TestHandleAcceptsTheRetiringSecret(t *testing.T) {
	_, err := postmark.New().Handle(t.Context(), inbound.Input{
		Request: inbound.Request{Header: basic("pm-user", "old"), Body: []byte(`{"RecordType":"Open"}`)},
	}, inbound.PostmarkSettings{User: "pm-user", Secret: inbound.Secret{Current: "new", Retiring: "old"}})
	require.NoError(t, err)
}

func TestHandleRefusesAnUnreadableBodyAfterVerifying(t *testing.T) {
	_, err := handle(t, basic("pm-user", "pm-token"), `not json`)
	require.ErrorIs(t, err, inboundfacts.ErrMalformed)
}
