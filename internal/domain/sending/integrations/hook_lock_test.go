package integrations_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/hookownership"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// The Provider is asked about a sender's hook while no transaction is open and the Workspace lock is
// free, and what it was asked about is compared again when the answer is saved.

// hookEnv is Acme on a database that commits, with a made-up Provider that registers hook URLs.
type hookEnv struct {
	env      *testhelper.TestEnv
	module   *integrations.Module
	acme     *ent.Scoped
	hooks    *testhelper.FixtureHookRecorder
	provider providers.ID
	channel  channels.Channel
	// field is the setting that names the sender, and first a value of it.
	field, first string
}

func newAccountHookEnv(t *testing.T) hookEnv {
	t.Helper()
	executor, hooks := testhelper.FixtureHookedExecutor(t, false)
	return newHookEnv(t, hookEnv{hooks: hooks, provider: testhelper.FixtureHookedProviderID, channel: channels.Email, field: "username", first: "news@example.com"}, testhelper.WithProviderExecutor(executor))
}

func newSMSHookEnv(t *testing.T) hookEnv {
	t.Helper()
	executor, hooks := testhelper.FixtureSMSHookExecutor(t, false)
	return newHookEnv(t, hookEnv{hooks: hooks, provider: testhelper.FixtureSMSHookProviderID, channel: channels.SMS, field: "from", first: "NUMBER1"}, testhelper.WithProviderExecutor(executor))
}

func newHookEnv(t *testing.T, h hookEnv, opt testhelper.Option) hookEnv {
	t.Helper()
	h.env = testhelper.Setup(t, testhelper.Committed(), opt)
	h.module = testhelper.Module[*integrations.Module](h.env)
	h.acme = h.env.DB.Scoped(fixtures.AcmeID)
	return h
}

func (h hookEnv) sender(connection *int64, value string) integrations.ConfigInput {
	return integrations.ConfigInput{Generic: &integrations.GenericConfig{
		ProviderID: h.provider, ConnectionID: connection, Channel: h.channel, Values: map[string]string{h.field: value},
	}}
}

// create saves an account under apiKey with its first sender.
func (h hookEnv) create(t *testing.T, apiKey, value string, enabled bool) (connections.Account, error) {
	t.Helper()
	// test writes: the account and its sender are what the operation under test acts on
	return h.module.CreateAccount(t.Context(), h.acme,
		connections.CreateInput{Name: apiKey, ProviderID: h.provider, Authorization: map[string]string{"apiKey": apiKey}},
		&integrations.CreateInput{Name: value, Config: h.sender(nil, value), Enabled: &enabled})
}

// saved is the sender of the account under apiKey with the given name.
func (h hookEnv) saved(t *testing.T, apiKey, value string, enabled bool) *ent.Integration {
	t.Helper()
	account, err := h.create(t, apiKey, value, enabled)
	require.NoError(t, err)
	rows, err := h.acme.Integration().Query().All(t.Context())
	require.NoError(t, err)
	for _, row := range rows {
		if row.ConnectionID != nil && *row.ConnectionID == account.Connection.ID {
			return row
		}
	}
	require.FailNow(t, "the account has no sender")
	return nil
}

// soon bounds a write made while a call waits: one that would have to wait for the save under test
// fails instead of holding the test for ever.
func soon(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// writes fails the test unless another write of the Workspace commits now.
func (h hookEnv) writes(t *testing.T, err *error) func() {
	return func() {
		*err = h.env.Bus.WithinWorkspaceLockTx(soon(t), h.acme, func(*ent.WorkspaceLocked, events.Publisher) error { return nil })
	}
}

func (h hookEnv) enable(t *testing.T, id int64) error {
	t.Helper()
	_, err := h.module.Update(t.Context(), h.acme, id, integrations.UpdateInput{Enabled: patch.Set(true)})
	return err
}

func (h hookEnv) edit(t *testing.T, id int64, value string) error {
	t.Helper()
	row, err := h.module.Get(t.Context(), h.acme, id)
	require.NoError(t, err)
	_, err = h.module.Update(soon(t), h.acme, id, integrations.UpdateInput{Config: patch.Set(h.sender(row.ConnectionID, value))})
	return err
}

func (h hookEnv) url(t *testing.T, id int64) string {
	t.Helper()
	row, err := h.module.Get(t.Context(), h.acme, id)
	require.NoError(t, err)
	return h.module.HookURL(row)
}

// held is the hook URL the Provider holds for the sender: an SMS Provider holds one per number, the
// other one per account.
func (h hookEnv) held(account, number string) string {
	if h.channel != channels.SMS {
		number = ""
	}
	return h.hooks.URL(account, number)
}

func TestAnotherWriteTakesTheWorkspaceLockWhileTheHookOfANewSenderIsRegistered(t *testing.T) {
	for name, build := range map[string]func(*testing.T) hookEnv{"account hook": newAccountHookEnv, "SMS callback": newSMSHookEnv} {
		t.Run(name, func(t *testing.T) {
			h := build(t)
			locked := context.Canceled
			h.hooks.OnNextConfigure(h.writes(t, &locked))

			_, err := h.create(t, "key", h.first, true)

			require.NoError(t, err)
			require.NoError(t, locked)
		})
	}
}

func TestAnotherWriteTakesTheWorkspaceLockWhileAnEditRegistersTheHook(t *testing.T) {
	h := newAccountHookEnv(t)
	row := h.saved(t, "key", "news@example.com", false)
	locked := context.Canceled
	h.hooks.OnNextConfigure(h.writes(t, &locked))

	// test writes: the edit that enables the sender is the operation under test
	err := h.enable(t, row.ID)

	require.NoError(t, err)
	require.NoError(t, locked)
}

func TestAnotherWriteTakesTheWorkspaceLockWhileARotationMovesTheHook(t *testing.T) {
	for name, build := range map[string]func(*testing.T) hookEnv{"account hook": newAccountHookEnv, "SMS callback": newSMSHookEnv} {
		t.Run(name, func(t *testing.T) {
			h := build(t)
			row := h.saved(t, "key", h.first, true)
			locked := context.Canceled
			h.hooks.OnNextConfigure(h.writes(t, &locked))

			// test writes: the rotation is the operation under test
			_, err := h.module.RotateKey(t.Context(), h.acme, row.ID)

			require.NoError(t, err)
			require.NoError(t, locked)
		})
	}
}

func TestAnotherWriteTakesTheWorkspaceLockWhileAMemberChangesTheHook(t *testing.T) {
	h := newSMSHookEnv(t)
	row := h.saved(t, "key", "NUMBER1", true)
	inspecting, changing := context.Canceled, context.Canceled
	h.hooks.OnNextInspect(h.writes(t, &inspecting))
	h.hooks.OnNextConfigure(h.writes(t, &changing))

	// test writes: releasing the hook is the operation under test
	status, err := h.module.ConfigureHook(t.Context(), h.acme, row.ID, hookownership.HookRelease)

	require.NoError(t, err)
	assert.Equal(t, hookownership.HookFree, status.Ownership)
	require.NoError(t, inspecting)
	require.NoError(t, changing)
}

func TestASaveIsRefusedWhenTheSenderChangedWhileItsHookWasAsked(t *testing.T) {
	t.Run("edit", func(t *testing.T) {
		h := newAccountHookEnv(t)
		row := h.saved(t, "key", "news@example.com", false)
		var meanwhile error
		h.hooks.OnNextConfigure(func() { meanwhile = h.edit(t, row.ID, "offers@example.com") })

		// test writes: enabling the sender while another edit of it lands is the operation under test
		err := h.enable(t, row.ID)

		require.NoError(t, meanwhile)
		require.ErrorIs(t, err, integrations.ErrRevisionChanged)
		assert.False(t, h.env.Unscoped.Integration.GetX(t.Context(), row.ID).Enabled)
		assert.Empty(t, h.hooks.URL("key", ""), "the hook of a sender that stays disabled is let go")
	})

	t.Run("rotation", func(t *testing.T) {
		h := newSMSHookEnv(t)
		row := h.saved(t, "key", "NUMBER1", true)
		var meanwhile error
		h.hooks.OnNextConfigure(func() { meanwhile = h.edit(t, row.ID, "NUMBER2") })

		// test writes: a rotation while an edit lands is the operation under test
		_, err := h.module.RotateKey(t.Context(), h.acme, row.ID)

		require.NoError(t, meanwhile)
		require.ErrorIs(t, err, integrations.ErrRevisionChanged)
		assert.Equal(t, row.IngestKey, h.env.Unscoped.Integration.GetX(t.Context(), row.ID).IngestKey)
		assert.NotEqual(t, h.module.HookURL(row), h.hooks.URL("key", "NUMBER1"), "the number the sender left is not pointed at the refused key")
	})

	t.Run("rotation of a sender that keeps its hook", func(t *testing.T) {
		h := newAccountHookEnv(t)
		row := h.saved(t, "key", "news@example.com", true)
		var meanwhile error
		h.hooks.OnNextConfigure(func() { meanwhile = h.edit(t, row.ID, "offers@example.com") })

		// test writes: a rotation while an edit lands is the operation under test
		_, err := h.module.RotateKey(t.Context(), h.acme, row.ID)

		require.NoError(t, meanwhile)
		require.ErrorIs(t, err, integrations.ErrRevisionChanged)
		stored, pointed := h.url(t, row.ID), h.held("key", "")
		assert.Equal(t, stored, pointed, "the hook is moved back to the stored key")
	})

	t.Run("member's change", func(t *testing.T) {
		h := newSMSHookEnv(t)
		row := h.saved(t, "key", "NUMBER1", true)
		var meanwhile error
		h.hooks.OnNextInspect(func() { meanwhile = h.edit(t, row.ID, "NUMBER2") })

		// test writes: releasing the hook while an edit lands is the operation under test
		_, err := h.module.ConfigureHook(t.Context(), h.acme, row.ID, hookownership.HookRelease)

		require.NoError(t, meanwhile)
		require.ErrorIs(t, err, integrations.ErrRevisionChanged)
	})
}

func TestASaveIsRefusedWhenTheAccountChangedWhileTheHookWasAsked(t *testing.T) {
	replace := func(t *testing.T, h hookEnv, id int64) error {
		t.Helper()
		_, err := h.module.UpdateConnection(soon(t), h.acme, id, connections.UpdateInput{Name: "key", Authorization: map[string]string{"apiKey": "key", "token": "replaced"}})
		return err
	}

	t.Run("edit", func(t *testing.T) {
		h := newSMSHookEnv(t)
		row := h.saved(t, "key", "NUMBER1", true)
		var meanwhile error
		h.hooks.OnNextConfigure(func() { meanwhile = replace(t, h, *row.ConnectionID) })

		// test writes: an edit while the account is authorized again is the operation under test
		err := h.edit(t, row.ID, "NUMBER2")

		require.NoError(t, meanwhile)
		require.ErrorIs(t, err, integrations.ErrRevisionChanged)
		assert.Empty(t, h.hooks.URL("key", "NUMBER2"))
	})

	t.Run("rotation", func(t *testing.T) {
		h := newSMSHookEnv(t)
		row := h.saved(t, "key", "NUMBER1", true)
		var meanwhile error
		h.hooks.OnNextConfigure(func() { meanwhile = replace(t, h, *row.ConnectionID) })

		// test writes: a rotation while the account is authorized again is the operation under test
		_, err := h.module.RotateKey(t.Context(), h.acme, row.ID)

		require.NoError(t, meanwhile)
		require.ErrorIs(t, err, integrations.ErrRevisionChanged)
		assert.Equal(t, h.module.HookURL(row), h.hooks.URL("key", "NUMBER1"))
	})

	t.Run("member's change", func(t *testing.T) {
		h := newSMSHookEnv(t)
		row := h.saved(t, "key", "NUMBER1", true)
		var meanwhile error
		h.hooks.OnNextInspect(func() { meanwhile = replace(t, h, *row.ConnectionID) })

		// test writes: releasing the hook while the account is authorized again is the operation under test
		_, err := h.module.ConfigureHook(t.Context(), h.acme, row.ID, hookownership.HookRelease)

		require.NoError(t, meanwhile)
		require.ErrorIs(t, err, integrations.ErrRevisionChanged)
	})
}

func TestASaveThatFailsAfterTheHookWasRegisteredLetsItGo(t *testing.T) {
	h := newSMSHookEnv(t)
	other := h.saved(t, "other", "NUMBER1", false)
	var meanwhile error
	// Another sender takes the number between the registration and the save that would claim it.
	h.hooks.OnNextConfigure(func() { meanwhile = h.edit(t, other.ID, "NUMBER2") })

	_, err := h.create(t, "key", "NUMBER2", true)

	require.NoError(t, meanwhile)
	require.Error(t, err)
	assert.Empty(t, h.hooks.URL("key", "NUMBER2"))
}

func TestTwoRotationsOfOneKeyStoreTheKeyTheProviderWasPointedAt(t *testing.T) {
	for name, build := range map[string]func(*testing.T) hookEnv{"account hook": newAccountHookEnv, "SMS callback": newSMSHookEnv} {
		t.Run(name, func(t *testing.T) {
			h := build(t)
			row := h.saved(t, "key", h.first, true)
			var second error
			h.hooks.OnNextConfigure(func() {
				_, second = h.module.RotateKey(soon(t), h.acme, row.ID)
			})

			// test writes: the two rotations are the operation under test
			_, first := h.module.RotateKey(t.Context(), h.acme, row.ID)

			assert.NotEqual(t, first == nil, second == nil, "one rotation succeeds: %v, %v", first, second)
			assert.NotEqual(t, row.IngestKey, h.env.Unscoped.Integration.GetX(t.Context(), row.ID).IngestKey)
			stored, pointed := h.url(t, row.ID), h.held("key", "NUMBER1")
			assert.Equal(t, stored, pointed)
		})
	}
}
