package unsubscribes_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestPreferenceSourceReturnRequiresAnOfferedSourceAndFreshProof(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	optOuts := testhelper.Module[*unsubscribes.Module](env)
	key := unsubscribes.Key{Channel: channels.Email, Destination: fixtures.ContactBobEmail, Source: sendingsource.Broadcasts()}
	in := unsubscribes.PreferenceReturn{Key: key, ContactID: fixtures.ContactBobID, At: env.FixturesNow()}
	proof := env.PreferenceProof(t, s, linktarget.Preference{WorkspaceID: s.WorkspaceID(), Channel: key.Channel, Destination: key.Destination})

	attempt := func(in unsubscribes.PreferenceReturn, proof destinationproof.Proof) error {
		return env.Bus.WithinScopedTx(ctx, s, func(sc *ent.Scoped, _ events.Publisher) error {
			return optOuts.LiftFromPreference(ctx, sc, in, proof)
		})
	}
	require.ErrorIs(t, attempt(in, proof), unsubscribes.ErrPreferenceSourceUnavailable)
	in.Offered = []sendingsource.Source{key.Source}
	require.Error(t, attempt(in, destinationproof.Proof{}))

	// test writes: returning to the offered source deletes its existing opt-out and records the return.
	require.NoError(t, attempt(in, proof))
	require.NoError(t, attempt(in, proof))
	_, err := optOuts.Get(ctx, s, key)
	assert.True(t, ent.IsNotFound(err))
	env.QueuedOne(t, systemevent.EmailResubscribed, map[string]any{"contactId": int64(fixtures.ContactBobID), "source": "broadcasts", "via": "page"})
}

func TestPreferenceTelegramReturnNamesTheBotAndHolder(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := env.DB.Scoped(fixtures.LacunaID)
	optOuts := testhelper.Module[*unsubscribes.Module](env)
	optOut, err := optOuts.Read(ctx, scope, fixtures.UnsubscribeLacunaStoppedID)
	require.NoError(t, err)
	require.NotNil(t, optOut.ContactID)
	key := unsubscribes.Key{Channel: channels.Telegram, Destination: fixtures.UnsubscribeLacunaStoppedDestination, Source: sendingsource.Broadcasts()}
	proof := env.PreferenceProof(t, scope, linktarget.Preference{WorkspaceID: scope.WorkspaceID(), Channel: key.Channel, Destination: key.Destination, IntegrationID: fixtures.IntegrationLacunaTelegramID})
	in := unsubscribes.PreferenceReturn{
		Key: key, Offered: []sendingsource.Source{key.Source}, ContactID: *optOut.ContactID,
		At: env.FixturesNow(),
		ResolveIntegration: func(context.Context, *ent.Scoped) (int64, error) {
			return fixtures.IntegrationLacunaTelegramID, nil
		},
	}
	// test writes: the Telegram return lifts the fixture opt-out and publishes the bot and current holder.
	require.NoError(t, env.Bus.WithinScopedTx(ctx, scope, func(sc *ent.Scoped, _ events.Publisher) error {
		return optOuts.LiftFromPreference(ctx, sc, in, proof)
	}))
	env.QueuedOne(t, systemevent.TelegramResubscribed, map[string]any{
		"contactId": *optOut.ContactID, "integrationId": fixtures.IntegrationLacunaTelegramID, "source": "broadcasts", "via": "page",
	})
}
