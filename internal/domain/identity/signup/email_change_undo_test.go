package signup_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/passkey"
	"github.com/getsphericon/sphericon/ent/recoverycode"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/secondfactor"
	"github.com/getsphericon/sphericon/ent/useridentity"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// undoEmailChange follows the recovery link of the fixture change recoveryID of the User userID.
func undoEmailChange(t *testing.T, env *testhelper.TestEnv, userID, recoveryID int64) {
	t.Helper()
	// test writes: it mints the recovery link's token and writes no row
	token, err := testhelper.Module[*users.Links](env).EmailRecoveryLink(t.Context(),
		&identityevents.EmailChanged{UserID: userID, RecoveryID: recoveryID, Email: "former@example.com"})
	require.NoError(t, err)
	// test writes: undoing the change is the operation under test: every caller asserts the ways in it leaves
	require.NoError(t, testhelper.Module[*signup.Verification](env).UndoEmailChange(t.Context(), token))
}

// waysIn are the ids of what the User can get in by, besides a password.
type waysIn struct {
	Identities, Factors, Codes, Passkeys, ActiveTokens []int64
}

func waysInOf(t *testing.T, env *testhelper.TestEnv, userID, workspaceID, tokenID int64) waysIn {
	t.Helper()
	identities, err := env.DB.UserIdentity.Query().Where(useridentity.UserID(userID)).IDs(t.Context())
	require.NoError(t, err)
	factors, err := env.DB.SecondFactor.Query().Where(secondfactor.UserID(userID), secondfactor.ConfirmedAtNotNil()).IDs(t.Context())
	require.NoError(t, err)
	codes, err := env.DB.RecoveryCode.Query().Where(recoverycode.UserID(userID)).Order(ent.Asc(recoverycode.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	passkeys, err := env.DB.Passkey.Query().Where(passkey.UserID(userID)).IDs(t.Context())
	require.NoError(t, err)
	tokens, err := scoped.New(env.DB, workspaceID).APIToken().Query().Where(apitoken.ID(tokenID), apitoken.RevokedAtIsNil()).IDs(t.Context())
	require.NoError(t, err)
	return waysIn{Identities: identities, Factors: factors, Codes: codes, Passkeys: passkeys, ActiveTokens: tokens}
}

func TestUndoingAnEmailChangeDropsTheWaysInAddedSinceIt(t *testing.T) {
	cases := map[string]struct{ userID, recoveryID, workspaceID, tokenID int64 }{
		"identity, factor and codes": {fixtures.SecondFactorSamID, fixtures.SamEmailChangeBeforeWaysInID, fixtures.GlobexID, 0},
		"passkey":                    {fixtures.PasskeyPatID, fixtures.PatEmailChangeBeforeWaysInID, fixtures.GlobexID, 0},
		"personal token":             {fixtures.UmbrellaOwnerRitaID, fixtures.RitaEmailChangeBeforeWaysInID, fixtures.UmbrellaID, fixtures.UmbrellaRitaPersonalTokenID},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			undoEmailChange(t, env, c.userID, c.recoveryID)

			left := waysInOf(t, env, c.userID, c.workspaceID, c.tokenID)
			assert.Empty(t, lo.Flatten([][]int64{left.Identities, left.Factors, left.Codes, left.Passkeys, left.ActiveTokens}))
		})
	}
}

func TestUndoingAnEmailChangeKeepsTheWaysInAddedBeforeIt(t *testing.T) {
	cases := map[string]struct{ userID, recoveryID, workspaceID, tokenID int64 }{
		"identity, factor and codes": {fixtures.SecondFactorSamID, fixtures.SamEmailChangeAfterWaysInID, fixtures.GlobexID, 0},
		"passkey":                    {fixtures.PasskeyPatID, fixtures.PatEmailChangeAfterWaysInID, fixtures.GlobexID, 0},
		"personal token":             {fixtures.UmbrellaOwnerRitaID, fixtures.RitaEmailChangeAfterWaysInID, fixtures.UmbrellaID, fixtures.UmbrellaRitaPersonalTokenID},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			before := waysInOf(t, env, c.userID, c.workspaceID, c.tokenID)

			undoEmailChange(t, env, c.userID, c.recoveryID)

			left := waysInOf(t, env, c.userID, c.workspaceID, c.tokenID)
			assert.Equal(t, before, left)
		})
	}
}
