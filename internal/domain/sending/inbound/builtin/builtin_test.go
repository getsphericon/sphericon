package builtin_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/builtin"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

// The stored settings of every adapter the vocabulary names decode, including both SES forms.
func TestStoredAdapterSettingsDecode(t *testing.T) {
	registry := builtin.Registry(inbound.NewTestCertificates(), nil)
	sns, eventPublishing := inboundadapter.SNS, inboundadapter.EventPublishing
	stored := map[inboundadapter.Adapter][]*inboundadapter.Form{
		inboundadapter.SES:      {&sns, &eventPublishing},
		inboundadapter.Postmark: {nil},
		inboundadapter.Mailgun:  {nil},
		inboundadapter.Telegram: {nil},
		inboundadapter.Twilio:   {nil},
	}

	for _, name := range inboundadapter.Adapter("").Values() {
		adapter := inboundadapter.Adapter(name)
		forms, named := stored[adapter]
		require.True(t, named, "the test names the stored forms of %s", name)
		for _, form := range forms {
			settings, err := inbound.Decode(adapter, form, []byte(`{}`))

			require.NoError(t, err, name)
			assert.Equal(t, adapter, settings.Adapter())
			_, err = registry.Reporting(settings)
			assert.Equal(t, adapter != inboundadapter.Twilio, err == nil, "Twilio SMS callbacks run through the provider executor")
		}
	}
}
