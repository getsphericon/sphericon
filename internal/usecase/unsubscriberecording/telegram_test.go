package unsubscriberecording_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Telegram opt-out is keyed by the user id, so the link's stop covers every Contact the user is
// Bound to, as a stop in the chat does (channelstop.StopTelegram): each records telegram.unsubscribed,
// and only the link's own Contact's names the Broadcast. The opt-out holds the link's Contact,
// whichever Contact the user was Bound to first.
func TestATelegramLinkStopRecordsTheUnsubscribeOfEveryContactTheUserIsBoundTo(t *testing.T) {
	env := testhelper.Setup(t)
	first, linked := int64(fixtures.ContactJtTelegramUserFirstID), int64(fixtures.ContactJtTelegramUserLinkedID)
	link := linktarget.Unsubscribe{
		Channel: channels.Telegram, Source: sendingsource.Everything(), Destination: fixtures.BindingJtTelegramUserLinkedDestination,
		WorkspaceID: fixtures.JtTelegramID, ContactID: linked, BroadcastID: fixtures.BroadcastJtTelegramSentID,
	}

	err := testhelper.Module[*unsubscriberecording.UseCase](env).RecordLink(t.Context(), env.DB.Scoped(fixtures.JtTelegramID), link)

	require.NoError(t, err)
	optOut := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.ChannelEQ(channels.Telegram), unsubscribe.Destination(link.Destination)).OnlyX(t.Context())
	assert.Equal(t, linked, lo.FromPtr(optOut.ContactID), "the opt-out holds the link's Contact, though the user was Bound as the other first")
	unsubscribed := testhelper.Queued[*contactevents.TelegramUnsubscribed](t, env, systemevent.TelegramUnsubscribed)
	byContact := lo.KeyBy(unsubscribed, func(e *contactevents.TelegramUnsubscribed) int64 { return e.ContactID })
	require.ElementsMatch(t, []int64{first, linked}, lo.Keys(byContact))
	assert.Equal(t, int64(fixtures.BroadcastJtTelegramSentID), byContact[linked].BroadcastID, "the link's Contact's Event names its Broadcast")
	assert.Zero(t, byContact[first].BroadcastID, "another Contact's names none")
	assert.Equal(t, events.UnsubscribedByLink, byContact[first].Via)
}
