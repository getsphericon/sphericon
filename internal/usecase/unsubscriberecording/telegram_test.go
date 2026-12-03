package unsubscriberecording_test

import (
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
)

// A Telegram opt-out is keyed by the user id, so the link's stop covers every Contact the user is
// Bound to, as a stop in the chat does (channelstop.StopTelegram): each records telegram.unsubscribed,
// and only the link's own Contact's names the Broadcast. The opt-out holds the link's Contact,
// whichever Contact the user was Bound to first.
func TestATelegramLinkStopRecordsTheUnsubscribeOfEveryContactTheUserIsBoundTo(t *testing.T) {
	const user = 4111
	env := testhelper.Setup(t)
	env.BindTelegram(t, env.AcmeTelegram(t), fixtures.ContactAliceID, user, 900)
	env.BindTelegram(t, env.AcmeSecondTelegram(t), fixtures.ContactBobID, user, 901)
	link := linktarget.Unsubscribe{
		Channel: channels.Telegram, Source: eligibility.SourceEverything, Destination: strconv.Itoa(user),
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactBobID, BroadcastID: fixtures.BroadcastArchivedID,
	}

	err := testhelper.Module[*unsubscriberecording.UseCase](env).RecordLink(t.Context(), env.DB.Scoped(fixtures.AcmeID), link)

	require.NoError(t, err)
	optOut := env.DB.Unsubscribe.Query().Where(unsubscribe.ChannelEQ(channels.Telegram), unsubscribe.Destination(link.Destination)).OnlyX(t.Context())
	assert.Equal(t, int64(fixtures.ContactBobID), lo.FromPtr(optOut.ContactID), "the opt-out holds the link's Contact, though Alice was Bound first")
	unsubscribed := testhelper.Queued[*events.TelegramUnsubscribed](t, env, systemevent.TelegramUnsubscribed)
	byContact := lo.KeyBy(unsubscribed, func(e *events.TelegramUnsubscribed) int64 { return e.ContactID })
	require.ElementsMatch(t, []int64{fixtures.ContactAliceID, fixtures.ContactBobID}, lo.Keys(byContact))
	assert.Equal(t, int64(fixtures.BroadcastArchivedID), byContact[fixtures.ContactBobID].BroadcastID, "the link's Contact's Event names its Broadcast")
	assert.Zero(t, byContact[fixtures.ContactAliceID].BroadcastID, "another Contact's names none")
	assert.Equal(t, events.UnsubscribedByLink, byContact[fixtures.ContactAliceID].Via)
}
