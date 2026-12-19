package ses_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/ses"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
)

// The event-publishing form of the SES adapter (ADR 0254): the EventBridge event that carries the
// SES event, verified by HTTP basic auth against the user name and the password the Integration holds.

const bounceEvent = `{"id":"evt-1","detail":{"eventType":"Bounce","mail":{"source":"hello@codebasics.dev","messageId":"m-1"},
"bounce":{"bounceType":"Permanent","bounceSubType":"General","bouncedRecipients":[{"emailAddress":"alice@example.com"}]}}}`

func handle(t *testing.T, settings inbound.SESEventPublishingForm, user, pass, body string) (inboundfacts.Result, error) {
	t.Helper()
	req := inbound.Request{Method: http.MethodPost, Header: http.Header{}, Body: []byte(body)}
	if user != "" || pass != "" {
		r, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://x", http.NoBody)
		require.NoError(t, err)
		r.SetBasicAuth(user, pass)
		req.Header = r.Header
	}
	return ses.New(inbound.NewTestCertificates()).Handle(t.Context(), inbound.Input{Request: req, Now: time.Now()}, inbound.SESSettings{Form: settings})
}

func creds(password string) inbound.SESEventPublishingForm {
	return inbound.SESEventPublishingForm{User: "hook", Secret: inbound.NewSecret(password)}
}

func TestEventPublishingFormReadsABounceWithTheRightCredentials(t *testing.T) {
	res, err := handle(t, creds("pw"), "hook", "pw", bounceEvent)

	require.NoError(t, err)
	type got struct {
		ID, Destination string
		Kind            inboundfacts.Kind
	}
	notices := make([]got, 0, len(res.Notices))
	for _, n := range res.Notices {
		notices = append(notices, got{n.ID, n.Destination, n.Kind})
	}
	assert.Equal(t, []got{{"evt-1", "alice@example.com", inboundfacts.Bounce}}, notices)
}

func TestEventPublishingFormRefusesWrongOrMissingCredentials(t *testing.T) {
	for name, c := range map[string][2]string{"none": {"", ""}, "wrong password": {"hook", "nope"}, "wrong user": {"other", "pw"}} {
		t.Run(name, func(t *testing.T) {
			_, err := handle(t, creds("pw"), c[0], c[1], bounceEvent)
			require.ErrorIs(t, err, inboundfacts.ErrUnauthentic)
		})
	}
}

func TestEventPublishingFormAcceptsBothPasswordsWhileRotating(t *testing.T) {
	values := inbound.SESEventPublishingForm{User: "hook", Secret: inbound.Secret{Current: "new", Retiring: "old"}}

	_, newErr := handle(t, values, "hook", "new", bounceEvent)
	_, oldErr := handle(t, values, "hook", "old", bounceEvent)

	require.NoError(t, newErr)
	require.NoError(t, oldErr)
}

func TestEventPublishingFormRefusesABodyThatIsNoEventBridgeEvent(t *testing.T) {
	_, err := handle(t, creds("pw"), "hook", "pw", `{"detail":{"eventType":"Bounce","mail":{}}}`)
	require.ErrorIs(t, err, inboundfacts.ErrMalformed, "no id to dedupe a retry by")

	_, err = handle(t, creds("pw"), "hook", "pw", `{"eventType":"Bounce","mail":{}}`)
	require.ErrorIs(t, err, inboundfacts.ErrMalformed, "an SES event on its own carries no id")

	_, err = handle(t, creds("pw"), "hook", "pw", `not json`)
	require.ErrorIs(t, err, inboundfacts.ErrMalformed)

	_, err = handle(t, creds("pw"), "hook", "pw", `{"Type":"Notification","MessageId":"x","Message":"{}"}`)
	require.ErrorIs(t, err, inboundfacts.ErrMalformed, "an SNS envelope is no SES event")
}

func TestEventPublishingFormAnswersTheOtherEventTypesWithNothing(t *testing.T) {
	for _, kind := range []string{"Send", "Open", "Click", "Subscription"} {
		res, err := handle(t, creds("pw"), "hook", "pw", `{"id":"e","detail":{"eventType":"`+kind+`","mail":{}}}`)
		require.NoError(t, err, kind)
		assert.True(t, res.Empty(), kind)
	}
}

// confirmationWithAcknowledgement answers a verified callback with a confirmation URL and an
// acknowledgement an SES callback cannot return.
type confirmationWithAcknowledgement struct{}

func (confirmationWithAcknowledgement) VerifyCallback(context.Context, *v1.VerifyCallbackRequest) (*v1.VerifyCallbackResponse, error) {
	return &v1.VerifyCallbackResponse{
		Outcome:         v1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED,
		Result:          &v1.VerifyCallbackResponse_ConfirmationUrl{ConfirmationUrl: "https://sns.us-east-1.amazonaws.com/confirm"},
		Acknowledgement: &v1.CallbackChallenge{Body: []byte("ok"), ContentType: "text/plain"},
	}, nil
}

func TestSESRefusesAConfirmationThatCarriesAnAcknowledgement(t *testing.T) {
	_, err := ses.Routed(confirmationWithAcknowledgement{}).Handle(t.Context(), inbound.Input{
		Request: inbound.Request{Method: http.MethodPost, Header: http.Header{}},
	}, inbound.SESSettings{Form: inbound.SESSNSForm{Topic: "arn:aws:sns:us-east-1:1:topic"}})

	require.ErrorIs(t, err, inboundfacts.ErrUnreadable)
}
