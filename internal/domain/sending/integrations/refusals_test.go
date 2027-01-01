package integrations_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// A new default clears the channel's current one first; a default another request saves after
// that clear breaks the index that keeps one default per channel.
func TestCreateRefusesADefaultSavedMeanwhile(t *testing.T) {
	env := testhelper.Setup(t)
	env.DB.Use(defaultSavedJustBefore())

	// test writes: the refused Create is the operation under test
	_, err := testhelper.Module[*integrations.Module](env).Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), integrations.CreateInput{
		Name:      "New default",
		IsDefault: true,
		Config:    emailSender(providers.ID("smtp"), fixtures.ConnectionAcmeSmtpID, "news@mail.acme.com"),
	})

	require.ErrorIs(t, err, integrations.ErrDefaultConflict)
}

// defaultSavedJustBefore is a hook of the bus that saves a default email Integration of Acme just
// before the first Integration created through it, in that transaction: the default a concurrent
// request saves between this one's clear of the old default and its insert. The save it makes runs
// through the hook too, so it fires once.
func defaultSavedJustBefore() ent.Hook {
	raced := false
	return func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			im, ok := m.(*ent.IntegrationMutation)
			if ok && im.Op().Is(ent.OpCreate) && !raced {
				raced = true
				// test writes: the default a concurrent request saves between this one's clear and its insert
				testhelper.UnscopedOf(im.Client()).Integration.Create().SetWorkspaceID(fixtures.AcmeID).SetName("Saved meanwhile").
					SetChannel(channels.Email).SetConfigEncrypted("{}").
					SetIngestKey("omik_test_savedmeanwhile").SetEnabled(true).SetIsDefault(true).ExecX(ctx)
			}
			return next.Mutate(ctx, m)
		})
	}
}

// The sender has not armed any work when it is saved as a secondary sender.
// Promoting it or changing its From must check the new address.
func TestAnUnverifiedFromCannotBecomeTheDefaultOrReplaceAStoredAddress(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := scoped.New(env.DB, fixtures.AcmeID)
	module := testhelper.Module[*integrations.Module](env)
	unverified := emailSender(providers.ID("smtp"), fixtures.ConnectionAcmeSmtpID, "news@"+fixtures.SendingDomainUnverifiedDomain)
	// test writes: choosing this sender as the default is the operation under test.
	_, err := module.Create(ctx, scope, integrations.CreateInput{Name: "News", IsDefault: true, Config: unverified})
	require.ErrorIs(t, err, integrations.ErrFromNotVerified)
	require.ErrorContains(t, err, fixtures.SendingDomainUnverifiedDomain)
	err = editConfig(env, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID, unverified)
	require.ErrorIs(t, err, integrations.ErrFromNotVerified)
	require.ErrorContains(t, err, fixtures.SendingDomainUnverifiedDomain)
}
