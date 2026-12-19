package integrations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
)

// A stored config names its kind: an SES config by whether it has an endpoint (ADR 0234).
func TestRedactedConfigKind(t *testing.T) {
	cases := map[string]struct {
		config integrations.RedactedConfig
		want   integrations.ConfigKind
	}{
		"an SMTP server":            {integrations.RedactedConfig{SMTP: &integrations.RedactedSMTP{}}, integrations.KindSMTP},
		"Amazon SES":                {integrations.RedactedConfig{SES: &integrations.RedactedSES{}}, integrations.KindSES},
		"an SES-compatible service": {integrations.RedactedConfig{SES: &integrations.RedactedSES{Endpoint: "https://ses.example.com"}}, integrations.KindSESCompatible},
		"a generic sender":          {integrations.RedactedConfig{Generic: &integrations.RedactedGeneric{}}, integrations.KindGeneric},
		"a Telegram bot":            {integrations.RedactedConfig{Telegram: &integrations.RedactedTelegram{}}, integrations.KindTelegram},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.want, c.config.Kind())
		})
	}
}
