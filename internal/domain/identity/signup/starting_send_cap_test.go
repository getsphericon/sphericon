package signup_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// firstWorkspace signs Grace up through module on an Instance that does not require verification,
// names her Organization and answers the first Workspace made with it.
func firstWorkspace(t *testing.T, env *testhelper.TestEnv, module *signup.Registration) *ent.Workspace {
	t.Helper()
	// test writes: SignUpVerified is the operation under test: every caller asserts the starting Send cap of the first Workspace it creates
	usr, err := module.SignUpVerified(t.Context(), users.NewUser{
		Name: "Grace Hopper", Email: "grace@example.com", PasswordHash: "signed-up-hash",
	})
	require.NoError(t, err)
	// test writes: the naming is the operation under test: it makes the first Workspace
	first, err := testhelper.Module[*signup.Naming](env).Name(t.Context(), usr.ID, "Engines")
	require.NoError(t, err)
	return first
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
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithDefaultSendCap(750))

	// test writes: CreateOwner is the operation under test: it makes a first Workspace as the naming does
	_, err := testhelper.Module[*signup.OwnerCreation](env).CreateOwner(t.Context(), ownerInput("grace@example.com", "Grace"))
	require.NoError(t, err)

	first, err := env.Unscoped.Membership.Query().Where(membership.HasUserWith(user.Email("grace@example.com"))).
		QueryWorkspace().Only(t.Context())
	require.NoError(t, err)
	assert.Nil(t, first.SendCap)
}
