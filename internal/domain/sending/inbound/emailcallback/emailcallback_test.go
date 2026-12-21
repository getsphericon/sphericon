package emailcallback_test

import (
	"testing"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/emailcallback"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
)

func TestNoticesReadsTheNoticesOfAnEmailCallback(t *testing.T) {
	res, err := emailcallback.Notices(&v1.VerifyCallbackResponse{Result: &v1.VerifyCallbackResponse_Notices{Notices: &v1.DeliveryNotices{
		Notices: []*v1.DeliveryNotice{{
			EventId: "evt-1", MessageId: "m-1", Status: v1.DeliveryStatus_DELIVERY_STATUS_DELIVERED,
			Destination: "alice@example.com", Email: &v1.EmailDeliveryDetails{},
		}},
	}}})

	require.NoError(t, err)
	assert.Equal(t, []inboundfacts.DeliveryNotice{{
		ID: "evt-1", MessageID: "m-1", Kind: inboundfacts.Delivery, Channel: inboundfacts.EmailChannel, Destination: "alice@example.com",
	}}, res.Notices)
}

func TestNoticesReadsACallbackWithNothingToReportAsEmpty(t *testing.T) {
	res, err := emailcallback.Notices(&v1.VerifyCallbackResponse{Outcome: v1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED})

	require.NoError(t, err)
	assert.Empty(t, res.Notices)
}

func TestNoticesRefusesAResultOfAnotherKind(t *testing.T) {
	for name, response := range map[string]*v1.VerifyCallbackResponse{
		"challenge":        {Result: &v1.VerifyCallbackResponse_Challenge{Challenge: &v1.CallbackChallenge{Body: []byte("x")}}},
		"confirmation URL": {Result: &v1.VerifyCallbackResponse_ConfirmationUrl{ConfirmationUrl: "https://example.com"}},
		"orders":           {Result: &v1.VerifyCallbackResponse_BusinessEvents{BusinessEvents: &v1.BusinessEvents{}}},
		"SMS updates":      {Result: &v1.VerifyCallbackResponse_SmsUpdates{SmsUpdates: &v1.SMSUpdates{Updates: []*v1.SMSUpdate{{}}}}},
		"Telegram updates": {Result: &v1.VerifyCallbackResponse_TelegramUpdates{TelegramUpdates: &v1.TelegramUpdates{Updates: []*v1.TelegramUpdate{{}}}}},
		"WhatsApp events":  {Result: &v1.VerifyCallbackResponse_Whatsapp{Whatsapp: &v1.WhatsAppEvents{Updates: []*v1.WhatsAppUpdate{{}}}}},
		"acknowledgement":  {Acknowledgement: &v1.CallbackChallenge{Body: []byte("ok"), ContentType: "text/plain"}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := emailcallback.Notices(response)

			require.ErrorIs(t, err, inboundfacts.ErrUnreadable)
		})
	}
}
