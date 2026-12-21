package signup_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// firstWorkspace signs Grace up through module on an Instance that does not require verification
// and answers the first Workspace the Sign-up created for her.
func firstWorkspace(t *testing.T, env *testhelper.TestEnv, module *signup.Registration) *ent.Workspace {
	t.Helper()
	// test writes: SignUpVerified is the operation under test: every caller asserts the starting Send cap of the first Workspace it creates
	usr, err := module.SignUpVerified(t.Context(), users.NewUser{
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
	env := testhelper.Setup(t, testhelper.WithDefaultSendCap(750))

	first := firstWorkspace(t, env, testhelper.Module[*signup.Registration](env))

	assert.Equal(t, 750, lo.FromPtr(first.SendCap))
}

// An Instance without Send caps starts the first Workspace with none, whatever default is stored
// (say, from a restored dump). A self-hosted Instance with Users has sign-up closed until a Staff
// member opens it (ADR 0237); the rig's switch reads open, so the Sign-up is not refused.
func TestOnAnInstanceWithoutSendCapsTheFirstWorkspaceStartsWithNone(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithDefaultSendCap(750))
	r := build(t, env, 1, signUpOpen(env))

	first := firstWorkspace(t, env, r.module)

	assert.Nil(t, first.SendCap)
}
