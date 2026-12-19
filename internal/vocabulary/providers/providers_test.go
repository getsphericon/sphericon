package providers_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Every Provider sends on one Channel, and each Channel lists exactly the Providers that send on it.
func TestEveryProviderSendsOnOneChannel(t *testing.T) {
	for _, v := range providers.Provider("").Values() {
		p := providers.Provider(v)
		ch := p.Channel()
		assert.NotEmpty(t, ch, "provider %s", p)
		assert.Contains(t, providers.OnChannel(ch), p)
	}
	assert.Equal(t, channels.Email, providers.SES.Channel())
	assert.Equal(t, channels.SMS, providers.Twilio.Channel())
	assert.Empty(t, providers.Provider("carrier-pigeon").Channel())
}

func TestParseReadsAProviderAndRefusesAnyOtherValue(t *testing.T) {
	got, ok := providers.Parse("ses")
	assert.True(t, ok)
	assert.Equal(t, providers.SES, got)

	_, ok = providers.Parse("carrier-pigeon")
	assert.False(t, ok)
}
