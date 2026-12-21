package callbackinterpretation_test

import (
	"context"
	"net/http"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/twilio"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/testhelper"
)

// verifiedAs is a provider registry whose verified callback carries the response the test sets, as
// an executor that returns a kind of result the SMS hook does not accept.
type verifiedAs struct {
	*providerexec.Registry

	response *integrationv1.VerifyCallbackResponse
}

func (v verifiedAs) VerifyCallback(context.Context, *integrationv1.VerifyCallbackRequest) (*integrationv1.VerifyCallbackResponse, error) {
	return v.response, nil
}

func TestAnSmsHookRefusesAResultOfAKindItDoesNotAccept(t *testing.T) {
	challenge := &integrationv1.CallbackChallenge{Body: []byte("ok"), ContentType: "text/plain"}
	for name, response := range map[string]*integrationv1.VerifyCallbackResponse{
		"orders":            {Result: &integrationv1.VerifyCallbackResponse_Orders{Orders: &integrationv1.Orders{Orders: []*integrationv1.Order{{}}}}},
		"Telegram updates":  {Result: &integrationv1.VerifyCallbackResponse_TelegramUpdates{TelegramUpdates: &integrationv1.TelegramUpdates{Updates: []*integrationv1.TelegramUpdate{{}}}}},
		"WhatsApp events":   {Result: &integrationv1.VerifyCallbackResponse_Whatsapp{Whatsapp: &integrationv1.WhatsAppEvents{Updates: []*integrationv1.WhatsAppUpdate{{}}}}},
		"confirmation URL":  {Result: &integrationv1.VerifyCallbackResponse_ConfirmationUrl{ConfirmationUrl: "https://example.com"}},
		"acknowledged ping": {Result: &integrationv1.VerifyCallbackResponse_Challenge{Challenge: challenge}, Acknowledgement: challenge},
	} {
		t.Run(name, func(t *testing.T) {
			response.Outcome = integrationv1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED
			registry := providerexec.NewRegistry()
			require.NoError(t, registry.Register(twilio.New(nil, "")))
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(verifiedAs{Registry: registry, response: response}))
			sms := env.AcmeTwilio(t)

			posted := env.PostTwilioCallback(t, sms.Integration.HookURL, sms.Account.AuthToken,
				twilioInbound(sms, "SM0001", "+15550100", "hello"))

			require.Equal(t, http.StatusInternalServerError, posted.Code, posted.Body.String())
		})
	}
}
