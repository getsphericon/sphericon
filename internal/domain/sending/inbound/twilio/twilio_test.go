package twilio_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/twilio"
)

func TestAnIntegrationWithoutAnAuthTokenReadsNothingAsAuthentic(t *testing.T) {
	_, err := twilio.New(nil).Handle(t.Context(), inbound.Input{
		Request: inbound.Request{Method: http.MethodPost, Body: []byte("MessageSid=SM1")},
	}, inbound.TwilioSettings{})

	require.ErrorIs(t, err, inbound.ErrUnauthentic)
}
