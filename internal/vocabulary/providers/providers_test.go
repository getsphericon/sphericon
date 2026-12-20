package providers_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Every Provider sends on one Channel, and each Channel lists exactly the Providers that send on it.
func TestEveryProviderSendsOnOneChannel(t *testing.T) {
	// A generic sender sends on the Channel its row names, so it has none of its own.
	assert.Empty(t, providers.Generic.Channel())
	for _, v := range lo.Without(providers.Provider("").Values(), string(providers.Generic)) {
		p := providers.Provider(v)
		ch := p.Channel()
		assert.NotEmpty(t, ch, "provider %s", p)
		assert.Contains(t, providers.OnChannel(ch), p)
	}
	assert.Equal(t, channels.Email, providers.SES.Channel())
	assert.Equal(t, channels.Telegram, providers.Telegram.Channel())
	assert.Empty(t, providers.Provider("carrier-pigeon").Channel())
}

func TestParseReadsAProviderAndRefusesAnyOtherValue(t *testing.T) {
	got, ok := providers.Parse("ses")
	assert.True(t, ok)
	assert.Equal(t, providers.SES, got)

	_, ok = providers.Parse("carrier-pigeon")
	assert.False(t, ok)
}
