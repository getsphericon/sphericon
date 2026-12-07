package contactconsent_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/contactconsent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A telegram.unsubscribed names the Contact and the bot it came through, not the Telegram user: an
// opt-out of one of Dee's chats names the message of an Event of that chat's bot alone, never the
// Broadcast her later stop in her other chat, on another bot, answered. Both her users are opted
// out, so her Telegram state reads her first chat, the other bot's (fixtures/bindings.yml).
func TestATelegramOptOutNamesNoMessageOfAnotherChat(t *testing.T) {
	env := testhelper.Setup(t)

	consent, err := testhelper.Module[*contactconsent.Module](env).Read(t.Context(), env.DB.Scoped(fixtures.LacunaID), fixtures.ContactLacunaTwoBotsID)

	require.NoError(t, err)
	telegram, ok := lo.Find(consent.Channels, func(c contactconsent.Channel) bool { return c.Channel == channels.Telegram })
	require.True(t, ok)
	assert.Equal(t, new("77409"), telegram.Destination)
	messages := lo.Map(telegram.OptOuts, func(o contactconsent.OptOut, _ int) *contactconsent.Message { return o.Message })
	assert.Equal(t, []*contactconsent.Message{nil}, messages, "the Broadcast is the message 77410's stop answered")
}

// A telegram.unsubscribed that names no bot is no one chat's opt-out: Bo's standing opt-out names
// no message from it, while the history shows it with Bo's one Telegram user, not apart as a user
// no one knows (fixtures/events.yml).
func TestATelegramEventWithoutABotNamesNoOptOutMessage(t *testing.T) {
	env := testhelper.Setup(t)

	consent, err := testhelper.Module[*contactconsent.Module](env).Read(t.Context(), env.DB.Scoped(fixtures.LacunaID), fixtures.ContactLacunaBotlessStopID)

	require.NoError(t, err)
	telegram, ok := lo.Find(consent.Channels, func(c contactconsent.Channel) bool { return c.Channel == channels.Telegram })
	require.True(t, ok)
	messages := lo.Map(telegram.OptOuts, func(o contactconsent.OptOut, _ int) *contactconsent.Message { return o.Message })
	assert.Equal(t, []*contactconsent.Message{nil}, messages, "the Event names no bot")
	destinations := lo.Map(telegram.History, func(h contactconsent.DestinationHistory, _ int) *string { return h.Destination })
	assert.Equal(t, []*string{new("77411")}, destinations)
}
