package contactconsent_test

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactconsent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// A telegram.unsubscribed names the Telegram user it is of: an opt-out of one of Dee's chats names the message of an Event of that chat's bot alone, never the
// Broadcast her later stop in her other chat, on another bot, answered. Both her users are opted
// out, so her Telegram state reads her first chat, the other bot's (fixtures/bindings.yml).
func TestATelegramOptOutNamesNoMessageOfAnotherChat(t *testing.T) {
	env := testhelper.Setup(t)

	consent, err := testhelper.Module[*contactconsent.Module](env).Read(t.Context(), scoped.New(env.DB, fixtures.LacunaID), fixtures.ContactLacunaTwoBotsID)

	require.NoError(t, err)
	telegram, ok := lo.Find(consent.Channels, func(c contactconsent.Channel) bool { return c.Channel == channels.Telegram })
	require.True(t, ok)
	assert.Equal(t, new("77409"), telegram.Destination)
	messages := lo.Map(telegram.OptOuts, func(o contactconsent.OptOut, _ int) *contactconsent.Message { return o.Message })
	assert.Equal(t, []*contactconsent.Message{nil}, messages, "the Broadcast is the message 77410's stop answered")
}

// A telegram.unsubscribed that names no bot still names its user: Bo's standing opt-out names the
// Broadcast of the Event, and the history shows it with Bo's user (fixtures/events.yml).
func TestATelegramEventWithoutABotNamesNoOptOutMessage(t *testing.T) {
	env := testhelper.Setup(t)

	consent, err := testhelper.Module[*contactconsent.Module](env).Read(t.Context(), scoped.New(env.DB, fixtures.LacunaID), fixtures.ContactLacunaBotlessStopID)

	require.NoError(t, err)
	telegram, ok := lo.Find(consent.Channels, func(c contactconsent.Channel) bool { return c.Channel == channels.Telegram })
	require.True(t, ok)
	messages := lo.Map(telegram.OptOuts, func(o contactconsent.OptOut, _ int) *contactconsent.Message { return o.Message })
	assert.Equal(t, []*contactconsent.Message{{BroadcastID: new(int64(fixtures.BroadcastLacunaTelegramHelloID))}}, messages)
	destinations := lo.Map(telegram.History, func(h contactconsent.DestinationHistory, _ int) *string { return h.Destination })
	assert.Equal(t, []*string{new("77411")}, destinations)
}

// A Contact Bound to two Telegram users shows each user's stop in the history of that user alone,
// the one that names no bot too (fixtures/events.yml).
func TestATelegramStopIsInTheHistoryOfItsUser(t *testing.T) {
	env := testhelper.Setup(t)

	consent, err := testhelper.Module[*contactconsent.Module](env).Read(t.Context(), scoped.New(env.DB, fixtures.LacunaID), fixtures.ContactLacunaTwoBotsID)

	require.NoError(t, err)
	telegram, ok := lo.Find(consent.Channels, func(c contactconsent.Channel) bool { return c.Channel == channels.Telegram })
	require.True(t, ok)
	byUser := map[string][]contactconsent.HistoryKind{}
	for _, h := range telegram.History {
		require.NotNil(t, h.Destination, "every stop names its user")
		byUser[*h.Destination] = lo.Map(h.Entries, func(e contactconsent.HistoryEntry, _ int) contactconsent.HistoryKind { return e.Kind })
	}
	assert.Equal(t, map[string][]contactconsent.HistoryKind{
		"77409": {contactconsent.HistoryOptedOut},
		"77410": {contactconsent.HistoryOptedOut},
	}, byUser)
}

// The consent read loads the consent rows once: the Channel states, the history and the tracking
// consents all come from them, so every table they are read from is queried once.
func TestTheConsentReadLoadsTheConsentRowsOnce(t *testing.T) {
	env := testhelper.Setup(t)
	var tracking, stamps, optOuts, confirmations, suppressions atomic.Int64
	env.DB.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			switch q.(type) {
			case *ent.EngagementTrackingConsentQuery:
				tracking.Add(1)
			case *ent.ConsentStampQuery:
				stamps.Add(1)
			case *ent.UnsubscribeQuery:
				optOuts.Add(1)
			case *ent.ConfirmationQuery:
				confirmations.Add(1)
			case *ent.SuppressionQuery:
				suppressions.Add(1)
			}
			return next.Query(ctx, q)
		})
	}))

	_, err := testhelper.Module[*contactconsent.Module](env).Read(t.Context(), scoped.New(env.DB, fixtures.LacunaID), fixtures.ContactLacunaTwoBotsID)

	require.NoError(t, err)
	assert.EqualValues(t, 1, tracking.Load(), "tracking consents")
	assert.EqualValues(t, 1, stamps.Load(), "consent stamps")
	assert.EqualValues(t, 1, optOuts.Load(), "opt-outs")
	assert.EqualValues(t, 1, confirmations.Load(), "confirmations")
	assert.EqualValues(t, 1, suppressions.Load(), "suppressions")
}
