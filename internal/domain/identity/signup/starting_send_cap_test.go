package signup_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupswitch"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// firstWorkspace signs Grace up on an Instance that does not require verification and answers
// the first Workspace the Sign-up created for her.
func firstWorkspace(t *testing.T, env *testhelper.TestEnv) *ent.Workspace {
	t.Helper()
	usr, err := testhelper.Module[*signup.Module](env).SignUpVerified(t.Context(), users.NewUser{
		Name: "Grace Hopper", Email: "grace@example.com", PasswordHash: "signed-up-hash",
	})
	require.NoError(t, err)
	owned, err := env.Unscoped.Membership.Query().Where(membership.UserID(usr.ID)).WithWorkspace().Only(t.Context())
	require.NoError(t, err)
	return owned.Edges.Workspace
}

// A signed-up User's first Workspace starts with the Instance's default Send cap (ADR 0146), read
// in the transaction that creates it.
func TestASignedUpUsersFirstWorkspaceStartsWithTheDefaultSendCap(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the Instance default Send cap is the setting under test: the first Workspace starts with it
	_, err := testhelper.Module[*suspension.DefaultSendCap](env).SetIn(t.Context(), env.DB, new(750))
	require.NoError(t, err)

	first := firstWorkspace(t, env)

	assert.Equal(t, 750, lo.FromPtr(first.SendCap))
}

// An Instance without Send caps starts the first Workspace with none, whatever default is stored
// (say, from a restored dump).
func TestOnAnInstanceWithoutSendCapsTheFirstWorkspaceStartsWithNone(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	// test writes: the stored default is the state under test: an Instance without Send caps ignores it
	_, err := suspension.NewDefaultSendCap(env.DB, true).SetIn(t.Context(), env.DB, new(750))
	require.NoError(t, err)
	// A selfhosted Instance with Users has sign-up closed until a Staff member opens it (ADR 0237).
	// test writes: the sign-up switch is the state under test: the first Workspace must not be capped
	_, err = testhelper.Module[*signupswitch.Module](env).SetIn(t.Context(), env.DB, true)
	require.NoError(t, err)

	first := firstWorkspace(t, env)

	assert.Nil(t, first.SendCap)
}
