package integrations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
)

// A stored config names its kind: an SES config by whether it has an endpoint, a Twilio config by
// whether it has an API key SID (ADR 0234).
func TestRedactedConfigKind(t *testing.T) {
	cases := map[string]struct {
		config integrations.RedactedConfig
		want   integrations.ConfigKind
	}{
		"an SMTP server":             {integrations.RedactedConfig{SMTP: &integrations.RedactedSMTP{}}, integrations.KindSMTP},
		"Amazon SES":                 {integrations.RedactedConfig{SES: &integrations.RedactedSES{}}, integrations.KindSES},
		"an SES-compatible service":  {integrations.RedactedConfig{SES: &integrations.RedactedSES{Endpoint: "https://ses.example.com"}}, integrations.KindSESCompatible},
		"an inbox":                   {integrations.RedactedConfig{Inbox: &integrations.RedactedInbox{}}, integrations.KindInbox},
		"a Telegram bot":             {integrations.RedactedConfig{Telegram: &integrations.RedactedTelegram{}}, integrations.KindTelegram},
		"Twilio with an API key":     {integrations.RedactedConfig{Twilio: &integrations.RedactedTwilio{APIKeySID: "SKxx"}}, integrations.KindTwilioAPIKey},
		"Twilio with the Auth Token": {integrations.RedactedConfig{Twilio: &integrations.RedactedTwilio{}}, integrations.KindTwilioAuthToken},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.want, c.config.Kind())
		})
	}
}
