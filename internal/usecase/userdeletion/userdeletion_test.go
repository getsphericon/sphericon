package userdeletion_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/userdeletion"
)

// A proven User is deleted; the spent code of the proof goes with the User's rows.
func TestDeleteDeletesTheUser(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := testhelper.Module[*userdeletion.UseCase](env).Delete(ctx, fixtures.SecondFactorSamID, users.IdentityProof{ProofAt: time.Now()})

	require.NoError(t, err)
	_, err = env.DB.User.Get(ctx, fixtures.SecondFactorSamID)
	assert.True(t, ent.IsNotFound(err))
}

// The password with a Recovery code is a proof; the code is spent by the proof.
func TestProvePasswordSpendsTheCode(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before, err := testhelper.Module[*secondfactors.Module](env).Status(ctx, fixtures.SecondFactorSamID)
	require.NoError(t, err)

	err = testhelper.Module[*userdeletion.UseCase](env).ProvePassword(ctx, fixtures.SecondFactorSamID, userdeletion.ProvePasswordInput{Password: fixtures.SecondFactorSamPassword, Code: fixtures.SecondFactorSamRecoveryCode})

	require.NoError(t, err)
	after, err := testhelper.Module[*secondfactors.Module](env).Status(ctx, fixtures.SecondFactorSamID)
	require.NoError(t, err)
	assert.Equal(t, before.RecoveryCodesRemaining-1, after.RecoveryCodesRemaining, "the code is spent")
}

// A wrong code refuses the proof as a failed proof.
func TestProvePasswordRefusesAWrongCode(t *testing.T) {
	env := testhelper.Setup(t)

	err := testhelper.Module[*userdeletion.UseCase](env).ProvePassword(t.Context(), fixtures.SecondFactorSamID, userdeletion.ProvePasswordInput{Password: fixtures.SecondFactorSamPassword, Code: fixtures.SecondFactorSamSpentRecoveryCode})

	require.ErrorIs(t, err, secondfactors.ErrDeletionCodeInvalid)
}

// A blank code of a User with a Second factor is refused under its field and costs no attempt: the
// budget is whole, so the right code then proves.
func TestProvePasswordRefusesABlankCodeAndDoesNotCountIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	deletion := testhelper.Module[*userdeletion.UseCase](env)

	for range 3 {
		err := deletion.ProvePassword(ctx, fixtures.SecondFactorSamID, userdeletion.ProvePasswordInput{Password: fixtures.SecondFactorSamPassword})
		require.ErrorIs(t, err, secondfactors.ErrInvalidCode)
	}
	err := deletion.ProvePassword(ctx, fixtures.SecondFactorSamID, userdeletion.ProvePasswordInput{Password: fixtures.SecondFactorSamPassword, Code: fixtures.SecondFactorSamRecoveryCode})

	require.NoError(t, err, "blank codes leave the budget whole")
}

// Two co-Owners deleting themselves at the same moment serialize on the Workspace's Owner
// rows (ADR 0050): both wait behind a transaction that holds those rows, and once it lets go
// the first deletion goes through and the second, reading its outcome, is refused as the last Owner.
func TestTwoCoOwnersDeletingThemselvesAtOnceDeleteExactlyOne(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	initech := env.DB.Scoped(fixtures.InitechID)
	deletion := testhelper.Module[*userdeletion.UseCase](env)
	deleteSelf := func(userID int64) func() error {
		return func() error { return deletion.Delete(ctx, userID, users.IdentityProof{ProofAt: time.Now()}) }
	}

	// test writes: each is an Organization Owner beside the other, so the first deletion is not refused
	env.AddOrganizationOwner(t, fixtures.InitechID, fixtures.InitechCoOwnerOwenID)

	release := env.HoldOpen(t, initech, func(ts *ent.Scoped) error {
		_, err := ts.Membership().Query().Where(memberships.OwnerRole()).ForUpdate().IDs(ctx)
		return err
	})
	errs := env.QueueBehind(t, release,
		testhelper.Writer{Name: "olga", Run: deleteSelf(fixtures.InitechOwnerOlgaID)},
		testhelper.Writer{Name: "owen", Run: deleteSelf(fixtures.InitechCoOwnerOwenID)},
	)

	require.NoError(t, errs["olga"])
	// Owen is by then the last Organization Owner too.
	require.ErrorIs(t, errs["owen"], users.ErrSoleOwnerOfBoth)
	var sole *users.DeletionRefusedError
	require.ErrorAs(t, errs["owen"], &sole)
	assert.Equal(t, fixtures.InitechName, sole.Workspaces[0].Name)
	left, err := initech.Membership().Query().Where(memberships.OwnerRole()).Only(ctx)
	require.NoError(t, err, "one owner is left")
	assert.Equal(t, int64(fixtures.InitechCoOwnerOwenID), left.UserID, "the owner whose deletion was refused")
}
