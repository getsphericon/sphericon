package destkey_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/destkey"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
)

func TestAnSMSRowIsKeptByTheNumberOrItsHash(t *testing.T) {
	assert.Equal(t, []string{"+15551234567", phone.Hash("+15551234567")}, destkey.Keys(channels.SMS, "+15551234567"))
}

func TestAnotherChannelsRowIsKeptByTheDestinationAlone(t *testing.T) {
	assert.Equal(t, []string{"alice@example.com"}, destkey.Keys(channels.Email, "alice@example.com"))
	assert.Equal(t, []string{"42"}, destkey.Keys(channels.Telegram, "42"))
}
