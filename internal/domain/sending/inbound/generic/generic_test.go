package generic_test

import (
	"context"
	"encoding/base64"
	"net/http"
	"strconv"
	"testing"
	"time"

	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/generic"
)

// signingSecret is a whsec_ secret over a plain seed, as the Standard Webhooks library reads one.
func signingSecret(seed string) string {
	return "whsec_" + base64.StdEncoding.EncodeToString([]byte("sphericon-test-"+seed))
}

var (
	secret    = signingSecret("secret-0123456789")
	otherSeed = signingSecret("other-0123456789")
)

var clock = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func signed(t *testing.T, secret, body string, at time.Time) inbound.Request {
	t.Helper()
	wh, err := standardwebhooks.NewWebhook(secret)
	require.NoError(t, err)
	sig, err := wh.Sign("msg_1", at, []byte(body))
	require.NoError(t, err)
	h := http.Header{}
	h.Set("Webhook-Id", "msg_1")
	h.Set("Webhook-Timestamp", strconv.FormatInt(at.Unix(), 10))
	h.Set("Webhook-Signature", sig)
	return inbound.Request{Method: http.MethodPost, Header: h, Body: []byte(body)}
}

func handle(req inbound.Request, s inbound.GenericSettings) (inbound.Result, error) {
	return generic.New().Handle(context.Background(), inbound.Input{Request: req, Now: clock}, s)
}

var settings = inbound.GenericSettings{Secret: inbound.NewSecret(secret)}

func TestASignedNoticeBecomesADeliveryNotice(t *testing.T) {
	body := `{"id":"evt_1","destination":"Alice@Example.com","kind":"bounce","hard":true,"sending_domain":"News.Example.com"}`
	res, err := handle(signed(t, secret, body, clock), settings)
	require.NoError(t, err)
	assert.Equal(t, []inbound.DeliveryNotice{{
		ID: "evt_1", Channel: inbound.EmailChannel, Destination: "alice@example.com",
		Kind: inbound.Bounce, Hard: true, SendingDomain: "news.example.com",
	}}, res.Notices)
}

func TestAnArrayBodyIsManyNotices(t *testing.T) {
	body := `[{"id":"a","destination":"a@example.com","kind":"delivery"},{"id":"b","destination":"b@example.com","kind":"complaint"}]`
	res, err := handle(signed(t, secret, body, clock), settings)
	require.NoError(t, err)
	assert.Equal(t, []inbound.DeliveryNotice{
		{ID: "a", Channel: inbound.EmailChannel, Destination: "a@example.com", Kind: inbound.Delivery},
		{ID: "b", Channel: inbound.EmailChannel, Destination: "b@example.com", Kind: inbound.Complaint},
	}, res.Notices)
}

func TestARetiringSecretStillVerifies(t *testing.T) {
	body := `{"id":"evt_1","destination":"a@example.com","kind":"drop"}`
	_, err := handle(signed(t, secret, body, clock), inbound.GenericSettings{Secret: inbound.Secret{Current: otherSeed, Retiring: secret}})
	require.NoError(t, err)
}

func TestARequestThatIsNotAuthenticIsRefusedBeforeItsBodyIsParsed(t *testing.T) {
	// The body is not JSON: were it parsed first, the refusal would be 400, not 403.
	garbage := `not json`
	for name, req := range map[string]inbound.Request{
		"unsigned":     {Body: []byte(garbage)},
		"other secret": signed(t, otherSeed, garbage, clock),
		"stale":        signed(t, secret, garbage, clock.Add(-10*time.Minute)),
		"other body":   func() inbound.Request { r := signed(t, secret, `{}`, clock); r.Body = []byte(garbage); return r }(),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := handle(req, settings)
			require.ErrorIs(t, err, inbound.ErrUnauthentic)
		})
	}
}

func TestAnIntegrationWithoutASecretVerifiesNothing(t *testing.T) {
	_, err := handle(signed(t, secret, `{}`, clock), inbound.GenericSettings{})
	require.ErrorIs(t, err, inbound.ErrUnauthentic)
}

func TestASignedBodyThatIsNoJSONIsMalformed(t *testing.T) {
	_, err := handle(signed(t, secret, `not json`, clock), settings)
	require.ErrorIs(t, err, inbound.ErrMalformed)
}

func TestASignedNoticeThatIsInvalidIsUnreadable(t *testing.T) {
	_, err := handle(signed(t, secret, `{"id":"x","destination":"a@example.com","kind":"nope"}`, clock), settings)
	require.ErrorIs(t, err, inbound.ErrUnreadable)
}

func TestItReportsWhatItsIntegrationDeclared(t *testing.T) {
	a := generic.New()
	for name, tc := range map[string]struct {
		declared []inbound.Report
		want     inbound.Reporting
	}{
		"nothing":  {[]inbound.Report{}, inbound.Reporting{}},
		"both":     {[]inbound.Report{inbound.ReportComplaint, inbound.ReportDelivery}, inbound.Reporting{Deliveries: true, Complaints: true}},
		"delivery": {[]inbound.Report{inbound.ReportDelivery}, inbound.Reporting{Deliveries: true}},
		"unset":    {nil, inbound.Reporting{}},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, a.Reporting(inbound.GenericSettings{Reports: tc.declared}))
		})
	}
}
