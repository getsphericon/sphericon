package passkeys_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	entuser "github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A registration takes the User's row lock before it checks the ceremony's session epoch, so a
// Second factor reset that got there first is seen, and no Passkey outlives it.
func TestARegistrationQueuedBehindAResetStoresNoPasskey(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	party, err := passkeys.NewRelyingParty(env.AppURL, "passkeys-test-ceremony-secret")
	require.NoError(t, err)
	m := passkeys.New(env.DB, env.Bus, testhelper.Module[*users.Module](env), testhelper.Module[*users.Profile](env), party, time.Now)
	pat := user(t, env, fixtures.PasskeyPatID)
	begun, err := m.BeginRegistration(t.Context(), pat)
	require.NoError(t, err)
	response := env.NewAuthenticator(t).Attest(begun.Options)
	// A shared lock on Pat's row: whoever changes or locks the row waits for it, an insert that only
	// refers to it does not.
	hold, err := env.DB.Tx(t.Context())
	require.NoError(t, err)
	_, err = hold.User.Query().Where(entuser.ID(pat.ID)).ForShare().Only(t.Context())
	require.NoError(t, err)

	errs := env.QueueBehind(t, func() { require.NoError(t, hold.Rollback()) },
		testhelper.Writer{Name: "a reset", Run: func() error {
			// test writes: the reset is the write racing the registration
			return testhelper.Module[*secondfactors.Module](env).ResetByStaff(t.Context(), fixtures.PasskeyPatEmail)
		}},
		testhelper.Writer{Name: "a registration", Run: func() error {
			_, err := m.FinishRegistration(t.Context(), pat, passkeys.Registration{Proof: users.IdentityProof{Password: fixtures.PasskeyPatPassword}, Ceremony: begun.Ceremony, Response: response, Name: "Pat's phone"})
			return err
		}},
	)

	require.NoError(t, errs["a reset"])
	require.ErrorIs(t, errs["a registration"], passkeys.ErrCeremony)
	held := passkeysOf(t, env, pat.ID)
	assert.Empty(t, held)
}
