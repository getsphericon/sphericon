package passkeys_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/passkey"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func setup(t *testing.T) (*testhelper.TestEnv, *passkeys.Module) {
	t.Helper()
	env := testhelper.Setup(t)
	// The ceremony secret only seals the cookies this module opens again.
	party, err := passkeys.NewRelyingParty(env.AppURL, "passkeys-test-ceremony-secret")
	require.NoError(t, err)
	return env, passkeys.New(env.DB, env.Bus, testhelper.Module[*users.Module](env), testhelper.Module[*users.Profile](env), party, time.Now)
}

func user(t *testing.T, env *testhelper.TestEnv, id int64) *ent.User {
	t.Helper()
	u, err := env.DB.User.Get(t.Context(), id)
	require.NoError(t, err)
	return u
}

func passkeysOf(t *testing.T, env *testhelper.TestEnv, userID int64) []int64 {
	t.Helper()
	ids, err := env.DB.Passkey.Query().Where(passkey.UserID(userID)).Order(ent.Asc(passkey.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// A ceremony finished twice spends its challenge once: passkey_challenges_challenge_key refuses
// the second with ErrChallengeSpent, and only one Passkey is stored.
func TestARegistrationFinishedTwiceIsRefusedAsSpent(t *testing.T) {
	env, m := setup(t)
	pat := user(t, env, fixtures.PasskeyPatID)
	begun, err := m.BeginRegistration(t.Context(), pat)
	require.NoError(t, err)
	response := env.NewAuthenticator(t).Attest(begun.Options)
	_, err = m.FinishRegistration(t.Context(), pat, passkeys.Registration{Proof: users.IdentityProof{Password: fixtures.PasskeyPatPassword}, Ceremony: begun.Ceremony, Response: response, Name: "Pat's phone"})
	require.NoError(t, err)
	held := passkeysOf(t, env, pat.ID)

	_, err = m.FinishRegistration(t.Context(), pat, passkeys.Registration{Proof: users.IdentityProof{Password: fixtures.PasskeyPatPassword}, Ceremony: begun.Ceremony, Response: response, Name: "Pat's phone"})

	require.ErrorIs(t, err, passkeys.ErrChallengeSpent)
	require.ErrorIs(t, err, passkeys.ErrRegistrationFailed)
	after := passkeysOf(t, env, pat.ID)
	assert.Equal(t, held, after)
}

// A credential stored for one User is refused for another by passkeys_credential_id_key: the
// registration fails with ErrCredentialRegistered and stores nothing.
func TestACredentialRegisteredBeforeIsRefused(t *testing.T) {
	env, m := setup(t)
	john := user(t, env, fixtures.OwnerJohnID)
	begun, err := m.BeginRegistration(t.Context(), john)
	require.NoError(t, err)
	// Pat's laptop answers John's ceremony with the credential it registered for Pat.
	response := env.FixturePasskey(t).AttestHeld(begun.Options)
	held := passkeysOf(t, env, john.ID)

	_, err = m.FinishRegistration(t.Context(), john, passkeys.Registration{Proof: users.IdentityProof{Password: fixtures.OwnerJohnPassword}, Ceremony: begun.Ceremony, Response: response, Name: "Borrowed laptop"})

	require.ErrorIs(t, err, passkeys.ErrCredentialRegistered)
	require.ErrorIs(t, err, passkeys.ErrRegistrationFailed)
	after := passkeysOf(t, env, john.ID)
	assert.Equal(t, held, after)
}

// A Passkey is removed only once its User proves their identity, and the removal says whether the
// User holds a Passkey still, so the acting session drops its Passkey proof with the last one.
func TestRemovingAPasskeyTakesTheIdentityProofAndTellsWhetherNoneIsLeft(t *testing.T) {
	env, m := setup(t)
	pat := user(t, env, fixtures.PasskeyPatID)

	_, refused := m.Remove(t.Context(), pat, passkeys.RemoveInput{ID: fixtures.PasskeyPatLaptopID, Proof: users.IdentityProof{Password: "wrong"}})
	kept := passkeysOf(t, env, pat.ID)
	removal, err := m.Remove(t.Context(), pat, passkeys.RemoveInput{ID: fixtures.PasskeyPatLaptopID, Proof: users.IdentityProof{Password: fixtures.PasskeyPatPassword}})

	require.ErrorIs(t, refused, login.ErrPasswordIncorrect)
	assert.Equal(t, []int64{fixtures.PasskeyPatLaptopID}, kept)
	require.NoError(t, err)
	assert.True(t, removal.NoneLeft)
	assert.Equal(t, int64(fixtures.PasskeyPatLaptopID), removal.Passkey.ID)
	assert.Equal(t, pat.SessionEpoch+1, removal.User.SessionEpoch)
	held := passkeysOf(t, env, pat.ID)
	assert.Empty(t, held)
}

// A removal proven before a sign-out everywhere is refused after it: the session it was asked on has
// ended, so the removal must not renew it.
func TestARemovalProvenBeforeTheSessionsEndedRemovesNothing(t *testing.T) {
	env, m := setup(t)
	pat := user(t, env, fixtures.PasskeyPatID)
	// test writes: the sessions end between the read of the User and the removal
	env.Unscoped.User.UpdateOneID(pat.ID).AddSessionEpoch(1).ExecX(t.Context())

	_, err := m.Remove(t.Context(), pat, passkeys.RemoveInput{ID: fixtures.PasskeyPatLaptopID, Proof: users.IdentityProof{Password: fixtures.PasskeyPatPassword}})

	require.ErrorIs(t, err, users.ErrSessionEnded)
	held := passkeysOf(t, env, pat.ID)
	assert.Equal(t, []int64{fixtures.PasskeyPatLaptopID}, held)
}

// A Passkey is registered only once its User proves their identity: a wrong password refuses the
// finished ceremony, and no Passkey is stored.
func TestRegisteringAPasskeyTakesTheIdentityProof(t *testing.T) {
	env, m := setup(t)
	pat := user(t, env, fixtures.PasskeyPatID)
	begun, err := m.BeginRegistration(t.Context(), pat)
	require.NoError(t, err)
	response := env.NewAuthenticator(t).Attest(begun.Options)
	before := passkeysOf(t, env, pat.ID)

	_, err = m.FinishRegistration(t.Context(), pat, passkeys.Registration{Proof: users.IdentityProof{Password: "wrong"}, Ceremony: begun.Ceremony, Response: response, Name: "Pat's phone"})

	require.ErrorIs(t, err, login.ErrPasswordIncorrect)
	after := passkeysOf(t, env, pat.ID)
	assert.Equal(t, before, after)
}

// A ceremony finishes only on the sessions it was begun under, whoever proves their identity since.
func TestACeremonyBegunBeforeTheSessionsEndedRegistersNothing(t *testing.T) {
	env, m := setup(t)
	begun, err := m.BeginRegistration(t.Context(), user(t, env, fixtures.PasskeyPatID))
	require.NoError(t, err)
	response := env.NewAuthenticator(t).Attest(begun.Options)
	// test writes: the sessions end between the two steps of the ceremony
	require.NoError(t, testhelper.Module[*users.Module](env).EndSessions(t.Context(), fixtures.PasskeyPatID))
	pat := user(t, env, fixtures.PasskeyPatID)

	_, err = m.FinishRegistration(t.Context(), pat, passkeys.Registration{Proof: users.IdentityProof{Password: fixtures.PasskeyPatPassword}, Ceremony: begun.Ceremony, Response: response, Name: "Pat's phone"})

	require.ErrorIs(t, err, passkeys.ErrCeremony)
	held := passkeysOf(t, env, pat.ID)
	assert.Equal(t, []int64{fixtures.PasskeyPatLaptopID}, held)
}

func TestANameLeftBlankRefusesTheRegistrationBeforeAnyProof(t *testing.T) {
	env, m := setup(t)
	pat := user(t, env, fixtures.PasskeyPatID)

	_, err := m.FinishRegistration(t.Context(), pat, passkeys.Registration{Proof: users.IdentityProof{Password: "wrong"}, Name: "  "})

	require.ErrorIs(t, err, validation.ErrNameBlank)
}
