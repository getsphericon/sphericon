package inboundfacts_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
)

const notUTF8 = "\xff"

// address254 is an email address of 254 bytes, the longest one a notice may name.
var address254 = strings.Repeat("a", 64) + "@" + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." + strings.Repeat("d", 57) + ".com"

// bounce is a valid Delivery notice on email with change applied.
func bounce(change func(*inboundfacts.DeliveryNotice)) inboundfacts.DeliveryNotice {
	n := inboundfacts.DeliveryNotice{ID: "evt-1", Channel: "email", Kind: inboundfacts.Bounce, Destination: "ann@example.com"}
	change(&n)
	return n
}

func TestANoticeIsReadInItsNormalForm(t *testing.T) {
	got, err := inboundfacts.NormalizeNotice(inboundfacts.DeliveryNotice{
		ID: "evt-1", Kind: inboundfacts.Bounce, Hard: true, Destination: "Ann <Ann@Example.COM>",
		SendingDomain: " Mail.Example.com ", Reason: "  mailbox full\n", StatusCode: "4.2.2", Status: "Failed", ErrorCode: "30003", MessageID: "m-1",
	})

	require.NoError(t, err)
	assert.Equal(t, inboundfacts.DeliveryNotice{
		ID: "evt-1", Channel: "email", Kind: inboundfacts.Bounce, Hard: true, Destination: "ann@example.com",
		SendingDomain: "mail.example.com", Reason: "mailbox full", StatusCode: "4.2.2", Status: "Failed", ErrorCode: "30003", MessageID: "m-1",
	}, got)
}

func TestANoticeAtItsBoundsIsTaken(t *testing.T) {
	domain253 := strings.Repeat("a", 249) + ".com"
	tests := map[string]inboundfacts.DeliveryNotice{
		"an id of 255 bytes":             bounce(func(n *inboundfacts.DeliveryNotice) { n.ID = strings.Repeat("i", 255) }),
		"an address of 254 bytes":        bounce(func(n *inboundfacts.DeliveryNotice) { n.Destination = address254 }),
		"a status of 255 bytes":          bounce(func(n *inboundfacts.DeliveryNotice) { n.Status = strings.Repeat("s", 255) }),
		"an error code of 255 bytes":     bounce(func(n *inboundfacts.DeliveryNotice) { n.ErrorCode = strings.Repeat("e", 255) }),
		"a message id of 255 bytes":      bounce(func(n *inboundfacts.DeliveryNotice) { n.MessageID = strings.Repeat("m", 255) }),
		"a domain of 253 bytes":          bounce(func(n *inboundfacts.DeliveryNotice) { n.SendingDomain = domain253 }),
		"a domain of every kind of byte": bounce(func(n *inboundfacts.DeliveryNotice) { n.SendingDomain = "az-09.example" }),
		"a reason of 500 characters":     bounce(func(n *inboundfacts.DeliveryNotice) { n.Reason = strings.Repeat("é", 500) }),
		"the shortest status code":       bounce(func(n *inboundfacts.DeliveryNotice) { n.StatusCode = "2.0.0" }),
		"the longest status code":        bounce(func(n *inboundfacts.DeliveryNotice) { n.StatusCode = "5.999.999" }),
		"a text's report with no number": bounce(func(n *inboundfacts.DeliveryNotice) {
			n.Channel, n.Kind, n.Destination = "sms", inboundfacts.Undelivered, ""
		}),
	}
	for name, n := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := inboundfacts.NormalizeNotice(n)
			require.NoError(t, err)
			assert.Equal(t, n, got)
		})
	}
}

func TestANoticeThatIsNotOneIsRefusedByWhatIsWrong(t *testing.T) {
	long := strings.Repeat("x", 256)
	tests := map[string]struct {
		notice inboundfacts.DeliveryNotice
		names  string
	}{
		"no id":                        {bounce(func(n *inboundfacts.DeliveryNotice) { n.ID = "" }), "id must be"},
		"an id over its bound":         {bounce(func(n *inboundfacts.DeliveryNotice) { n.ID = long }), "id must be"},
		"an id that is no text":        {bounce(func(n *inboundfacts.DeliveryNotice) { n.ID = notUTF8 }), "id must be"},
		"a Channel nobody has":         {bounce(func(n *inboundfacts.DeliveryNotice) { n.Channel = "pigeon" }), `channel "pigeon"`},
		"no kind":                      {bounce(func(n *inboundfacts.DeliveryNotice) { n.Kind = "" }), `kind ""`},
		"a kind nobody has":            {bounce(func(n *inboundfacts.DeliveryNotice) { n.Kind = "opened" }), `kind "opened"`},
		"undelivered on email":         {bounce(func(n *inboundfacts.DeliveryNotice) { n.Kind = inboundfacts.Undelivered }), "undelivered is not a kind on email"},
		"no address on email":          {bounce(func(n *inboundfacts.DeliveryNotice) { n.Destination = "" }), "destination is not an address"},
		"no email address":             {bounce(func(n *inboundfacts.DeliveryNotice) { n.Destination = "+15550100" }), "destination is not an address"},
		"an address over its bound":    {bounce(func(n *inboundfacts.DeliveryNotice) { n.Destination = "a" + address254 }), "destination is too long"},
		"no Telegram user":             {bounce(func(n *inboundfacts.DeliveryNotice) { n.Channel, n.Destination = "telegram", "" }), "destination must be"},
		"a blank number of a text":     {bounce(func(n *inboundfacts.DeliveryNotice) { n.Channel, n.Destination = "sms", "  " }), "destination must be"},
		"a status over its bound":      {bounce(func(n *inboundfacts.DeliveryNotice) { n.Status = long }), "status must be"},
		"a status that is no text":     {bounce(func(n *inboundfacts.DeliveryNotice) { n.Status = notUTF8 }), "status must be"},
		"an error code over its bound": {bounce(func(n *inboundfacts.DeliveryNotice) { n.ErrorCode = long }), "error_code must be"},
		"a message id over its bound":  {bounce(func(n *inboundfacts.DeliveryNotice) { n.MessageID = long }), "message_id must be"},
		"a domain over its bound":      {bounce(func(n *inboundfacts.DeliveryNotice) { n.SendingDomain = strings.Repeat("a", 250) + ".com" }), "sending_domain"},
		"a blank domain":               {bounce(func(n *inboundfacts.DeliveryNotice) { n.SendingDomain = " " }), "sending_domain"},
		"a reason that is no text":     {bounce(func(n *inboundfacts.DeliveryNotice) { n.Reason = notUTF8 }), "reason is not valid"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := inboundfacts.NormalizeNotice(tt.notice)
			require.ErrorContains(t, err, tt.names)
			assert.Zero(t, got)
		})
	}
}

func TestASendingDomainHoldsOnlyTheBytesOfADomain(t *testing.T) {
	// The neighbors in ASCII of each range a domain may use, and what a sender's address would bring.
	for _, b := range []string{"`", "{", "/", ":", "_", ",", "@", " ", "ä"} {
		t.Run(b, func(t *testing.T) {
			_, err := inboundfacts.NormalizeNotice(bounce(func(n *inboundfacts.DeliveryNotice) { n.SendingDomain = "mail" + b + "example.com" }))
			require.ErrorContains(t, err, "sending_domain")
		})
	}
}

// RFC 3463: a class of 2, 4 or 5, then a subject and a detail of one to three digits without leading
// zeroes.
func TestAStatusCodeOfAnotherFormIsRefused(t *testing.T) {
	for _, code := range []string{"3.1.1", "5.1", "5.1.1.1", "5.01.1", "5.1.01", "5.1000.1", "5.1.1000", " 5.1.1", "550"} {
		t.Run(code, func(t *testing.T) {
			_, err := inboundfacts.NormalizeNotice(bounce(func(n *inboundfacts.DeliveryNotice) { n.StatusCode = code }))
			require.ErrorContains(t, err, "status_code")
		})
	}
}

func TestAProvidersReasonIsCutByCharacters(t *testing.T) {
	got, err := inboundfacts.NormalizeNotice(bounce(func(n *inboundfacts.DeliveryNotice) { n.Reason = strings.Repeat("é", 500) + "!" }))

	require.NoError(t, err)
	assert.Equal(t, strings.Repeat("é", 500), got.Reason)
}

func TestAReasonCutAfterAWordEndsWithTheWord(t *testing.T) {
	got, err := inboundfacts.NormalizeNotice(bounce(func(n *inboundfacts.DeliveryNotice) { n.Reason = strings.Repeat("x", 499) + " more" }))

	require.NoError(t, err)
	assert.Equal(t, strings.Repeat("x", 499), got.Reason)
}

func TestABouncesStatusCodeIsTheAdaptersElseTheDiagnostics(t *testing.T) {
	tests := []struct {
		name   string
		code   string
		reason string
		want   string
	}{
		{"the adapter's before the diagnostic's", "4.2.2", "550 5.1.1 no such user", "4.2.2"},
		{"inside the diagnostic", "", "550 5.1.1 no such user", "5.1.1"},
		{"at the start", "", "5.1.1 no such user", "5.1.1"},
		{"at the end of a sentence", "", "Refused with 5.7.26.", "5.7.26"},
		{"in brackets", "", "refused (5.7.1)", "5.7.1"},
		{"the first of two", "", "4.4.1 then 5.4.7", "4.4.1"},
		{"an IPv4 address", "", "connect to 5.1.1.10 refused", ""},
		{"the end of an IPv4 address", "", "connect to 10.5.1.1 refused", ""},
		{"a version of a program", "", "postfix-v5.1.1", ""},
		{"an SMTP code alone", "", "550 no such user", ""},
		{"nothing to read", "", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := inboundfacts.DeliveryNotice{StatusCode: tt.code, Reason: tt.reason}
			assert.Equal(t, tt.want, n.BounceStatusCode())
		})
	}
}

// What the core stores of a notice is a fixed point: a notice read again (a late reconciliation) is
// taken and is the same notice.
func TestANormalizedNoticeIsItsOwnNormalForm(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		blank := rapid.SampledFrom([]string{"", " ", "\t", "\n "})
		once, err := inboundfacts.NormalizeNotice(bounce(func(n *inboundfacts.DeliveryNotice) {
			n.Destination = rapid.StringMatching(`[A-Za-z0-9]{1,20}@[A-Za-z0-9]{1,20}\.(com|ORG)`).Draw(rt, "destination")
			n.SendingDomain = blank.Draw(rt, "before the domain") + rapid.StringMatching(`[A-Za-z0-9-]{1,20}\.com`).Draw(rt, "domain")
			n.Reason = blank.Draw(rt, "before the reason") + rapid.StringN(0, 600, -1).Draw(rt, "reason")
		}))
		require.NoError(rt, err)

		twice, err := inboundfacts.NormalizeNotice(once)

		require.NoError(rt, err)
		assert.Equal(rt, once, twice)
	})
}
