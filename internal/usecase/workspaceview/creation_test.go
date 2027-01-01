package workspaceview_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// A created Workspace is read by its creator as its Owner.
func TestCreateAnswersTheWorkspaceItsOwnerReads(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the Workspace creation is the operation under test
	v, err := testhelper.Module[*workspaceview.UseCase](env).Create(t.Context(), workspaceview.CreateInput{UserID: fixtures.OwnerJohnID, Name: " Fresh "})
	require.NoError(t, err)

	assert.Equal(t, "Fresh", v.Summary.Workspace.Name, "the name is trimmed")
	assert.Equal(t, memberrole.Owner, v.Membership.Role)
	assert.Equal(t, int64(fixtures.OwnerJohnID), v.Membership.UserID)
	assert.Nil(t, v.SecondFactorGraceEndsAt, "a new Workspace has no Two-factor requirement")
}

func TestCreateRefusesAnEmptyName(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the Workspace creation is the operation under test
	_, err := testhelper.Module[*workspaceview.UseCase](env).Create(t.Context(), workspaceview.CreateInput{UserID: fixtures.OwnerJohnID, Name: "  "})

	require.ErrorIs(t, err, validation.ErrNameBlank)
}

func TestCreateRefusesAnUnverifiedUser(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the Workspace creation is the operation under test
	_, err := testhelper.Module[*workspaceview.UseCase](env).Create(t.Context(), workspaceview.CreateInput{UserID: fixtures.FreshUnverifiedUserID, Name: "Fresh"})

	require.ErrorIs(t, err, users.ErrEmailNotVerified)
}

// Marketing email of a created Workspace needs a Verified address (ADR 0428), and it has no upgrade to be
// told of.
func TestCreateStartsTheWorkspaceWithTheVerifiedAddressRuleOn(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the Workspace creation is the operation under test
	v, err := testhelper.Module[*workspaceview.UseCase](env).Create(t.Context(), workspaceview.CreateInput{UserID: fixtures.OwnerJohnID, Name: "Fresh"})
	require.NoError(t, err)

	ws := env.DB.Workspace.GetX(t.Context(), v.Summary.Workspace.ID)
	assert.True(t, ws.RequireVerifiedAddress)
	assert.Nil(t, ws.VerifiedAddressRuleHeldBackAt)
}

// A created Workspace starts with the Instance's default Send cap (ADR 0146), read when it is
// created.
func TestCreateStartsTheWorkspaceWithTheDefaultSendCap(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithDefaultSendCap(500))

	// test writes: the Workspace creation is the operation under test
	v, err := testhelper.Module[*workspaceview.UseCase](env).Create(t.Context(), workspaceview.CreateInput{UserID: fixtures.OwnerJohnID, Name: "Capped"})
	require.NoError(t, err)

	assert.Equal(t, 500, lo.FromPtr(v.Summary.Workspace.SendCap))
}

// An Instance without Send caps starts a created Workspace with none, whatever default is stored
// (say, from a restored dump).
func TestCreateOnAnInstanceWithoutSendCapsStartsTheWorkspaceWithNone(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithDefaultSendCap(500))

	// test writes: the Workspace creation is the operation under test
	v, err := testhelper.Module[*workspaceview.UseCase](env).Create(t.Context(), workspaceview.CreateInput{UserID: fixtures.OwnerJohnID, Name: "Uncapped"})
	require.NoError(t, err)

	assert.Nil(t, v.Summary.Workspace.SendCap)
}
