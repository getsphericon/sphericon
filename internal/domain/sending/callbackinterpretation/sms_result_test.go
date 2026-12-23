package callbackinterpretation_test

import (
	"net/http"
	"testing"

	"github.com/getsphericon/integrations/catalog"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestAnSmsHookRefusesAResultOfAKindItDoesNotAccept(t *testing.T) {
	challenge := &integrationv1.CallbackChallenge{Body: []byte("ok"), ContentType: "text/plain"}
	for name, response := range map[string]*integrationv1.VerifyCallbackResponse{
		"orders":            {Result: &integrationv1.VerifyCallbackResponse_BusinessEvents{BusinessEvents: &integrationv1.BusinessEvents{}}},
		"Telegram updates":  {Result: &integrationv1.VerifyCallbackResponse_TelegramUpdates{TelegramUpdates: &integrationv1.TelegramUpdates{Updates: []*integrationv1.TelegramUpdate{{}}}}},
		"WhatsApp events":   {Result: &integrationv1.VerifyCallbackResponse_Whatsapp{Whatsapp: &integrationv1.WhatsAppEvents{Updates: []*integrationv1.WhatsAppUpdate{{}}}}},
		"confirmation URL":  {Result: &integrationv1.VerifyCallbackResponse_ConfirmationUrl{ConfirmationUrl: "https://example.com"}},
		"acknowledged ping": {Result: &integrationv1.VerifyCallbackResponse_Challenge{Challenge: challenge}, Acknowledgement: challenge},
	} {
		t.Run(name, func(t *testing.T) {
			response.Outcome = integrationv1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED
			registry, err := catalog.New(catalog.Options{})
			require.NoError(t, err)
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.VerifiedAs{Registry: registry, Response: response}))
			sms := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)

			posted := env.PostText(t, sms.HookURL, "SM0001", "+15550100", "hello")

			require.Equal(t, http.StatusInternalServerError, posted.Code, posted.Body.String())
		})
	}
}
