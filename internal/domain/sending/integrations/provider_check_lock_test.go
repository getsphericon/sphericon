package integrations_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// The Provider is asked about a sender's account before the save takes the Workspace lock, and what
// it was asked about is compared again when the save holds it.

func TestAnotherWriteTakesTheWorkspaceLockWhileTheProviderIsAsked(t *testing.T) {
	env := testhelper.Setup(t)
	var locked error
	env.SES.OnAccountCheck(func() {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		locked = env.Bus.WithinWorkspaceLockTx(ctx, env.DB.Scoped(fixtures.AcmeID), func(*ent.WorkspaceLocked, events.Publisher) error { return nil })
	})

	// test writes: Create is the save that asks the Provider about the account
	_, err := testhelper.Module[*integrations.Module](env).Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), integrations.CreateInput{
		Name:   "Marketing",
		Config: emailSender(providers.ID("ses"), fixtures.ConnectionAcmeSesID, "news@acme.test"),
	})

	require.NoError(t, err)
	require.NoError(t, locked)
}

func TestAnEditIsRefusedWhenTheSenderChangedWhileTheProviderWasAsked(t *testing.T) {
	env := testhelper.Setup(t)
	module := testhelper.Module[*integrations.Module](env)
	acme := env.DB.Scoped(fixtures.AcmeID)
	// test writes: a disabled sender is what the edit under test enables, which asks the Provider
	created, err := module.Create(t.Context(), acme, integrations.CreateInput{
		Name:    "Marketing",
		Config:  emailSender(providers.ID("ses"), fixtures.ConnectionAcmeSesID, "news@acme.test"),
		Enabled: new(false),
	})
	require.NoError(t, err)
	var meanwhile error
	env.SES.OnAccountCheck(func() {
		meanwhile = editConfig(env, fixtures.AcmeID, created.Row.ID, emailSender(providers.ID("ses"), fixtures.ConnectionAcmeSesID, "offers@acme.test"))
	})

	// test writes: enabling the sender while another edit of it lands is the operation under test
	_, err = module.Update(t.Context(), acme, created.Row.ID, integrations.UpdateInput{Enabled: patch.Set(true)})

	require.NoError(t, meanwhile)
	require.ErrorIs(t, err, integrations.ErrRevisionChanged)
	assert.False(t, env.Unscoped.Integration.GetX(t.Context(), created.Row.ID).Enabled)
}
