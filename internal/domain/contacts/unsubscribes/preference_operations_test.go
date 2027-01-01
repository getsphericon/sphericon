package unsubscribes_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/fixtures"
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
	s := scoped.New(env.DB, fixtures.AcmeID)
	optOuts := testhelper.Module[*unsubscribes.Module](env)
	key := unsubscribes.Key{Channel: channels.Email, Destination: fixtures.ContactBobEmail, Source: sendingsource.Broadcasts()}
	returns := testhelper.Module[*unsubscribes.Returns](env)
	in := unsubscribes.PreferenceSourceReturn{
		Target:  linktarget.Unsubscribe{WorkspaceID: s.WorkspaceID(), Channel: key.Channel, Destination: key.Destination},
		Source:  key.Source,
		Offered: func(context.Context, *scoped.Scoped) ([]sendingsource.Source, error) { return nil, nil },
	}
	proof := env.PreferenceProof(t, s, linktarget.Preference{WorkspaceID: s.WorkspaceID(), Channel: key.Channel, Destination: key.Destination})

	attempt := func(in unsubscribes.PreferenceSourceReturn, proof destinationproof.Proof) error {
		return returns.LiftPreference(ctx, s, in, proof)
	}
	require.ErrorIs(t, attempt(in, proof), unsubscribes.ErrPreferenceSourceUnavailable)
	in.Offered = func(context.Context, *scoped.Scoped) ([]sendingsource.Source, error) {
		return []sendingsource.Source{key.Source}, nil
	}
	require.ErrorContains(t, attempt(in, destinationproof.Proof{}), "a fresh link is required")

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
	scope := scoped.New(env.DB, fixtures.LacunaID)
	optOuts := testhelper.Module[*unsubscribes.Module](env)
	optOut, err := optOuts.Read(ctx, scope, fixtures.UnsubscribeLacunaStoppedID)
	require.NoError(t, err)
	require.NotNil(t, optOut.ContactID)
	key := unsubscribes.Key{Channel: channels.Telegram, Destination: fixtures.UnsubscribeLacunaStoppedDestination, Source: sendingsource.Broadcasts()}
	proof := env.PreferenceProof(t, scope, linktarget.Preference{WorkspaceID: scope.WorkspaceID(), Channel: key.Channel, Destination: key.Destination, IntegrationID: fixtures.IntegrationLacunaTelegramID})
	in := unsubscribes.PreferenceSourceReturn{
		Target: linktarget.Unsubscribe{WorkspaceID: scope.WorkspaceID(), Channel: key.Channel, Destination: key.Destination},
		Source: key.Source,
		Offered: func(context.Context, *scoped.Scoped) ([]sendingsource.Source, error) {
			return []sendingsource.Source{key.Source}, nil
		},
		ResolveIntegration: func(context.Context, *scoped.Scoped) (int64, error) {
			return fixtures.IntegrationLacunaTelegramID, nil
		},
	}
	// test writes: the Telegram return lifts the fixture opt-out and publishes the bot and current holder.
	require.NoError(t, testhelper.Module[*unsubscribes.Returns](env).LiftPreference(ctx, scope, in, proof))
	env.QueuedOne(t, systemevent.TelegramResubscribed, map[string]any{
		"contactId": *optOut.ContactID, "integrationId": fixtures.IntegrationLacunaTelegramID, "source": "broadcasts", "via": "page",
	})
}
