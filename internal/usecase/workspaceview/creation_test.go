package workspaceview_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

// A created Workspace is read by its creator as its Owner.
func TestCreateAnswersTheWorkspaceItsOwnerReads(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the Workspace creation is the operation under test
	v, err := testhelper.Module[*workspaceview.UseCase](env).Create(t.Context(), workspaceview.CreateInput{UserID: fixtures.MemberMaryID, Name: " Fresh "})
	require.NoError(t, err)

	assert.Equal(t, "Fresh", v.Summary.Workspace.Name, "the name is trimmed")
	assert.Equal(t, membership.RoleOwner, v.Membership.Role)
	assert.Equal(t, int64(fixtures.MemberMaryID), v.Membership.UserID)
	assert.Nil(t, v.SecondFactorGraceEndsAt, "a new Workspace has no Two-factor requirement")
}

func TestCreateRefusesAnEmptyName(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the Workspace creation is the operation under test
	_, err := testhelper.Module[*workspaceview.UseCase](env).Create(t.Context(), workspaceview.CreateInput{UserID: fixtures.MemberMaryID, Name: "  "})

	require.ErrorIs(t, err, validation.ErrNameBlank)
}

func TestCreateRefusesAnUnverifiedUser(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the Workspace creation is the operation under test
	_, err := testhelper.Module[*workspaceview.UseCase](env).Create(t.Context(), workspaceview.CreateInput{UserID: fixtures.FreshUnverifiedUserID, Name: "Fresh"})

	require.ErrorIs(t, err, users.ErrEmailNotVerified)
}

// A created Workspace starts with the Instance's default Send cap (ADR 0146), read when it is
// created.
func TestCreateStartsTheWorkspaceWithTheDefaultSendCap(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the Instance's default Send cap is one setting every test reads, so a fixture value would change them all; this test needs it at 500
	_, err := testhelper.Module[*suspension.DefaultSendCap](env).SetIn(t.Context(), env.DB, new(500))
	require.NoError(t, err)

	// test writes: the Workspace creation is the operation under test
	v, err := testhelper.Module[*workspaceview.UseCase](env).Create(t.Context(), workspaceview.CreateInput{UserID: fixtures.MemberMaryID, Name: "Capped"})
	require.NoError(t, err)

	assert.Equal(t, 500, lo.FromPtr(v.Summary.Workspace.SendCap))
}

// An Instance without Send caps starts a created Workspace with none, whatever default is stored
// (say, from a restored dump).
func TestCreateOnAnInstanceWithoutSendCapsStartsTheWorkspaceWithNone(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	// test writes: the Instance's default Send cap is one setting every test reads, so a fixture value would change them all; this test needs a stored 500 on an Instance without Send caps
	_, err := suspension.NewDefaultSendCap(env.DB, true).SetIn(t.Context(), env.DB, new(500))
	require.NoError(t, err)

	// test writes: the Workspace creation is the operation under test
	v, err := testhelper.Module[*workspaceview.UseCase](env).Create(t.Context(), workspaceview.CreateInput{UserID: fixtures.MemberMaryID, Name: "Uncapped"})
	require.NoError(t, err)

	assert.Nil(t, v.Summary.Workspace.SendCap)
}
