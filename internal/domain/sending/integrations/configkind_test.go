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
		"smtp":              {integrations.RedactedConfig{SMTP: &integrations.RedactedSMTP{}}, integrations.KindSMTP},
		"amazon ses":        {integrations.RedactedConfig{SES: &integrations.RedactedSES{}}, integrations.KindSES},
		"ses compatible":    {integrations.RedactedConfig{SES: &integrations.RedactedSES{Endpoint: "https://ses.example.com"}}, integrations.KindSESCompatible},
		"inbox":             {integrations.RedactedConfig{Inbox: &integrations.RedactedInbox{}}, integrations.KindInbox},
		"telegram":          {integrations.RedactedConfig{Telegram: &integrations.RedactedTelegram{}}, integrations.KindTelegram},
		"twilio api key":    {integrations.RedactedConfig{Twilio: &integrations.RedactedTwilio{APIKeySID: "SKxx"}}, integrations.KindTwilioAPIKey},
		"twilio auth token": {integrations.RedactedConfig{Twilio: &integrations.RedactedTwilio{}}, integrations.KindTwilioAuthToken},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.want, c.config.Kind())
		})
	}
}
