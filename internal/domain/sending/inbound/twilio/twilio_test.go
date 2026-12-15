package twilio_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/twilio"
)

const (
	token = "twilio-test-auth-token-0123456789"
	hook  = "https://sphericon.example/hooks/omik_test_twilio"

	// The bodies and signatures are Twilio's own scheme computed once, independently of the adapter.
	inboundBody = "ToCountry=US&ToState=CA&SmsMessageSid=SM9b7f3c2e1a0d4c5b8e6f7a8b9c0d1e2f&NumMedia=0&ToCity=SAN+FRANCISCO&FromZip=94105&SmsSid=SM9b7f3c2e1a0d4c5b8e6f7a8b9c0d1e2f&FromState=CA&SmsStatus=received&FromCity=SAN+FRANCISCO&Body=Yes%2C+see+you+at+5+%F0%9F%91%8D&FromCountry=US&To=%2B15017250604&MessagingServiceSid=MG2172dd2db502e20dd981ef0d67850e1a&ToZip=94105&NumSegments=1&MessageSid=SM9b7f3c2e1a0d4c5b8e6f7a8b9c0d1e2f&AccountSid=ACXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX&From=%2B14155552671&ApiVersion=2010-04-01"
	inboundSig  = "M6szQvEa49xZQtMObRCEpTDEmHg="

	undeliveredBody = "ErrorCode=30003&SmsSid=SM1342fe1b2c904d1ab04f0fc7a58abca9&SmsStatus=undelivered&MessageStatus=undelivered&To=%2B14155552671&MessagingServiceSid=MG2172dd2db502e20dd981ef0d67850e1a&MessageSid=SM1342fe1b2c904d1ab04f0fc7a58abca9&AccountSid=ACXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX&From=%2B15017250604&ApiVersion=2010-04-01&RawDlrDoneDate=2611031205"
	undeliveredSig  = "z2BJZS3s/lXaa7fFTvw9i9X4Y38="

	failedBody = "ErrorCode=30008&SmsSid=SM1342fe1b2c904d1ab04f0fc7a58abca9&SmsStatus=failed&MessageStatus=failed&To=%2B14155552671&MessagingServiceSid=MG2172dd2db502e20dd981ef0d67850e1a&MessageSid=SM1342fe1b2c904d1ab04f0fc7a58abca9&AccountSid=ACXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX&From=%2B15017250604&ApiVersion=2010-04-01"
	failedSig  = "cfFF1JXkhRrZiLywZ/ljJvMyYyg="

	deliveredBody = "SmsSid=SM1342fe1b2c904d1ab04f0fc7a58abca9&SmsStatus=delivered&MessageStatus=delivered&To=%2B14155552671&MessagingServiceSid=MG2172dd2db502e20dd981ef0d67850e1a&MessageSid=SM1342fe1b2c904d1ab04f0fc7a58abca9&AccountSid=ACXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX&From=%2B15017250604&ApiVersion=2010-04-01&RawDlrDoneDate=2611031204"
	deliveredSig  = "kU5TFF78uzd+uBQJDvulhS2bxEw="

	sentBody = "AccountSid=ACXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX&From=%2B15017250604&MessageSid=SM1342fe1b2c904d1ab04f0fc7a58abca9&MessageStatus=sent&SmsSid=SM1342fe1b2c904d1ab04f0fc7a58abca9&SmsStatus=sent&To=%2B14155552671&ApiVersion=2010-04-01"
	sentSig  = "r+zPH+GxwwPlSWDWrQtmOy7+zgY="

	canceledBody = "AccountSid=ACXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX&From=%2B15017250604&MessageSid=SM1342fe1b2c904d1ab04f0fc7a58abca9&MessageStatus=canceled&SmsSid=SM1342fe1b2c904d1ab04f0fc7a58abca9&SmsStatus=canceled&To=%2B14155552671&ApiVersion=2010-04-01"
	canceledSig  = "7PUPbs4vrD9D03SrDRXNsOockeY="

	queryHook = hook + "?region=ie1"
	querySig  = "C0uzQ+w6nhaMtieB+JmO7s1rO6U="
)

func handle(t *testing.T, secret, url, signature, body string) (inbound.Result, error) {
	t.Helper()
	return handleWith(t, inbound.TwilioSettings{AuthToken: inbound.NewSecret(secret)}, url, signature, body)
}

func handleWith(t *testing.T, settings inbound.TwilioSettings, url, signature, body string) (inbound.Result, error) {
	t.Helper()
	header := http.Header{"Content-Type": {"application/x-www-form-urlencoded"}}
	if signature != "" {
		header.Set("X-Twilio-Signature", signature)
	}
	return twilio.New().Handle(t.Context(), inbound.Input{
		Request: inbound.Request{URL: url, Method: http.MethodPost, Header: header, Body: []byte(body)},
	}, settings)
}

func TestTwilioReportsNeitherDeliveriesNorComplaints(t *testing.T) {
	assert.Equal(t, inbound.Reporting{}, twilio.New().Reporting(inbound.TwilioSettings{}))
}

func TestAnInboundMessageIsTheSendersMessageWithTheirCountry(t *testing.T) {
	res, err := handle(t, token, hook, inboundSig, inboundBody)

	require.NoError(t, err)
	assert.Empty(t, res.Notices)
	assert.Equal(t, []inbound.InboundMessage{{
		ID: "SM9b7f3c2e1a0d4c5b8e6f7a8b9c0d1e2f", Channel: "sms", Destination: "+14155552671", Country: "US",
		MessageID: "SM9b7f3c2e1a0d4c5b8e6f7a8b9c0d1e2f", Text: "Yes, see you at 5 👍",
	}}, res.InboundMessages)
}

func TestTheQueryOfTheURLIsPartOfWhatIsSigned(t *testing.T) {
	res, err := handle(t, token, queryHook, querySig, inboundBody)
	require.NoError(t, err)
	assert.Equal(t, "+14155552671", res.InboundMessages[0].Destination)

	_, err = handle(t, token, hook+"?region=us1", querySig, inboundBody)
	require.ErrorIs(t, err, inbound.ErrUnauthentic)
}

func TestAFinalStatusIsADeliveryNoticeWithTwilioStatusAndErrorCode(t *testing.T) {
	const sid = "SM1342fe1b2c904d1ab04f0fc7a58abca9"
	tests := []struct {
		name, signature, body string
		want                  inbound.DeliveryNotice
	}{
		{"undelivered", undeliveredSig, undeliveredBody, inbound.DeliveryNotice{
			ID: sid + "/undelivered", Channel: "sms", Destination: "+14155552671", Kind: inbound.Undelivered,
			MessageID: sid, Status: "undelivered", ErrorCode: "30003",
		}},
		{"failed", failedSig, failedBody, inbound.DeliveryNotice{
			ID: sid + "/failed", Channel: "sms", Destination: "+14155552671", Kind: inbound.Undelivered,
			MessageID: sid, Status: "failed", ErrorCode: "30008",
		}},
		{"delivered", deliveredSig, deliveredBody, inbound.DeliveryNotice{
			ID: sid + "/delivered", Channel: "sms", Destination: "+14155552671", Kind: inbound.Delivery,
			MessageID: sid, Status: "delivered",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := handle(t, token, hook, tt.signature, tt.body)

			require.NoError(t, err)
			assert.Equal(t, []inbound.DeliveryNotice{tt.want}, res.Notices)
			assert.Empty(t, res.InboundMessages)
		})
	}
}

func TestAStatusOnTheWayYieldsNothing(t *testing.T) {
	for name, c := range map[string][2]string{"sent": {sentSig, sentBody}, "canceled": {canceledSig, canceledBody}} {
		t.Run(name, func(t *testing.T) {
			res, err := handle(t, token, hook, c[0], c[1])

			require.NoError(t, err)
			assert.True(t, res.Empty())
		})
	}
}

// Twilio's published example ("Webhooks security"): a voice callback, which verifies and yields nothing.
func TestTwilioPublishedExampleVerifiesWithItsTokenOnly(t *testing.T) {
	const (
		example = "https://example.com/myapp.php?foo=1&bar=2"
		sig     = "L/OH5YylLD5NRKLltdqwSvS0BnU="
		body    = "CallSid=CA1234567890ABCDE&Caller=%2B14158675310&Digits=1234&From=%2B14158675310&To=%2B18005551212"
	)

	res, err := handle(t, "12345", example, sig, body)
	require.NoError(t, err)
	assert.True(t, res.Empty())

	_, err = handle(t, "54321", example, sig, body)
	require.ErrorIs(t, err, inbound.ErrUnauthentic)
}

func TestARotatingSecretAcceptsTheRetiringOneToo(t *testing.T) {
	res, err := handleWith(t, inbound.TwilioSettings{AuthToken: inbound.Secret{Current: "newer-token", Retiring: token}}, hook, deliveredSig, deliveredBody)

	require.NoError(t, err)
	assert.Equal(t, inbound.Delivery, res.Notices[0].Kind)
}

func TestARequestThatIsNotTwilioSForTheIntegrationIsUnauthentic(t *testing.T) {
	tests := []struct {
		name, secret, url, signature, body string
	}{
		{"a wrong signature", token, hook, deliveredSig, undeliveredBody},
		{"another token", "another-token", hook, deliveredSig, deliveredBody},
		{"no signature header", token, hook, "", deliveredBody},
		{"a signature that is not base64", token, hook, "%%%", deliveredBody},
		{"another URL", token, "https://sphericon.example/hooks/omik_test_another", deliveredSig, deliveredBody},
		{"no URL", token, "", deliveredSig, deliveredBody},
		{"a changed parameter", token, hook, inboundSig, strings.Replace(inboundBody, "Body=Yes%2C+see+you+at+5+%F0%9F%91%8D", "Body=STOP", 1)},
		{"no secret stored", "", hook, deliveredSig, deliveredBody},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := handle(t, tt.secret, tt.url, tt.signature, tt.body)

			require.ErrorIs(t, err, inbound.ErrUnauthentic)
			assert.True(t, res.Empty())
		})
	}
}

func TestABodyThatIsNotFormEncodedIsMalformed(t *testing.T) {
	_, err := handle(t, token, hook, deliveredSig, "MessageSid=%zz")

	require.ErrorIs(t, err, inbound.ErrMalformed)
}

func TestABodyOverTheLimitIsMalformed(t *testing.T) {
	big := "Body=" + strings.Repeat("a", inbound.MaxBodyBytes+1)

	_, err := handle(t, token, hook, deliveredSig, big)

	require.ErrorIs(t, err, inbound.ErrMalformed)
}
