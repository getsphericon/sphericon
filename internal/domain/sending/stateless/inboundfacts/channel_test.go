package inboundfacts_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

func TestChannelOfNamesEveryChannelByItsOwnText(t *testing.T) {
	for _, c := range channels.All() {
		got := inboundfacts.ChannelOf(c)
		assert.True(t, inboundfacts.IsChannel(got), "%s", c)
	}
	assert.Equal(t, inboundfacts.Channel("email"), inboundfacts.ChannelOf(channels.Email))
	assert.Equal(t, inboundfacts.Channel("sms"), inboundfacts.ChannelOf(channels.SMS))
	assert.Equal(t, inboundfacts.Channel("telegram"), inboundfacts.ChannelOf(channels.Telegram))
}
