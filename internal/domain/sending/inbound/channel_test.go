package inbound_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

func TestChannelOfNamesEveryChannelByItsOwnText(t *testing.T) {
	for _, c := range channels.All() {
		got := inbound.ChannelOf(c)
		assert.True(t, inbound.IsChannel(got), "%s", c)
	}
	assert.Equal(t, inbound.Channel("email"), inbound.ChannelOf(channels.Email))
	assert.Equal(t, inbound.Channel("sms"), inbound.ChannelOf(channels.SMS))
	assert.Equal(t, inbound.Channel("telegram"), inbound.ChannelOf(channels.Telegram))
}
