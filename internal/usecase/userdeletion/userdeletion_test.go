package userdeletion_test

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/userdeletion"
)

// samRequest is Sam's own deletion, proven with the password and a Recovery code.
func samRequest() userdeletion.Request {
	return userdeletion.Request{
		UserID:   fixtures.SecondFactorSamID,
		Email:    fixtures.SecondFactorSamEmail,
		Password: fixtures.SecondFactorSamPassword,
		Code:     fixtures.SecondFactorSamRecoveryCode,
	}
}

// A deletion whose proof was read for a User with a password is refused inside the transaction
// once the User's password was removed in between (ADR 0050): the User stays, and the
// Second factor code is not spent.
func TestDeleteRefusesAProofThatNoLongerFitsTheUser(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before, err := testhelper.Module[*secondfactors.Module](env).Status(ctx, fixtures.SecondFactorSamID)
	require.NoError(t, err)
	// The password goes right after the deletion read the User it proves the password of.
	var removed atomic.Bool
	env.DB.User.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			v, err := next.Query(ctx, q)
			if err == nil && removed.CompareAndSwap(false, true) {
				// The write a hook records goes through the bus, as Feed makes it.
				err = env.Bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
					// test writes: a concurrent removal of the password, landing after the deletion read the User, is the race under test
					return tx.User.UpdateOneID(fixtures.SecondFactorSamID).SetPasswordHash("").Exec(ctx)
				})
			}
			return v, err
		})
	}))

	err = testhelper.Module[*userdeletion.UseCase](env).Delete(ctx, samRequest())

	require.ErrorIs(t, err, users.ErrProofStale)
	_, err = env.DB.User.Get(ctx, fixtures.SecondFactorSamID)
	require.NoError(t, err, "the User is not deleted")
	after, err := testhelper.Module[*secondfactors.Module](env).Status(ctx, fixtures.SecondFactorSamID)
	require.NoError(t, err)
	assert.Equal(t, before.RecoveryCodesRemaining, after.RecoveryCodesRemaining, "the code is not spent")
}

// A proof that still fits the User deletes the User. Its spent code goes with the User, so it is
// not asserted.
func TestDeleteWithAProofThatStillFitsDeletesTheUser(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := testhelper.Module[*userdeletion.UseCase](env).Delete(ctx, samRequest())

	require.NoError(t, err)
	_, err = env.DB.User.Get(ctx, fixtures.SecondFactorSamID)
	assert.True(t, ent.IsNotFound(err))
}

// A wrong code refuses the deletion as a failed proof and deletes nothing.
func TestDeleteRefusesAWrongCode(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	req := samRequest()
	req.Code = fixtures.SecondFactorSamSpentRecoveryCode

	err := testhelper.Module[*userdeletion.UseCase](env).Delete(ctx, req)

	require.ErrorIs(t, err, secondfactors.ErrDeletionCodeInvalid)
	_, err = env.DB.User.Get(ctx, fixtures.SecondFactorSamID)
	require.NoError(t, err, "the User is not deleted")
}

// A blank code of a User with a Second factor is refused under its field and costs no attempt: the
// budget is whole, so the right code then deletes the User.
func TestDeleteRefusesABlankCodeAndDoesNotCountIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	deletion := testhelper.Module[*userdeletion.UseCase](env)
	blank := samRequest()
	blank.Code = ""

	for range 3 {
		err := deletion.Delete(ctx, blank)
		require.ErrorIs(t, err, secondfactors.ErrInvalidCode)
	}
	err := deletion.Delete(ctx, samRequest())

	require.NoError(t, err, "blank codes leave the budget whole")
	_, err = env.DB.User.Get(ctx, fixtures.SecondFactorSamID)
	assert.True(t, ent.IsNotFound(err))
}

// Two co-Owners deleting themselves at the same moment serialize on the Workspace's Owner
// rows (ADR 0050): both wait behind a transaction that holds those rows, and once it lets go
// the first deletion goes through and the second, reading its outcome, is refused as the last Owner.
func TestTwoCoOwnersDeletingThemselvesAtOnceDeleteExactlyOne(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	initech := env.DB.Scoped(fixtures.InitechID)
	// Both prove a password, so no deletion link is checked.
	deletion := testhelper.Module[*userdeletion.UseCase](env)
	deleteSelf := func(req userdeletion.Request) func() error {
		return func() error { return deletion.Delete(ctx, req) }
	}

	release := env.HoldOpen(t, initech, func(ts *ent.Scoped, _ events.Publisher) error {
		_, err := ts.Membership().Query().Where(memberships.OwnerRole()).ForUpdate().IDs(ctx)
		return err
	})
	errs := env.QueueBehind(t, release,
		testhelper.Writer{Name: "olga", Run: deleteSelf(userdeletion.Request{
			UserID: fixtures.InitechOwnerOlgaID, Email: fixtures.InitechOwnerOlgaEmail, Password: fixtures.InitechOwnerOlgaPassword,
		})},
		testhelper.Writer{Name: "owen", Run: deleteSelf(userdeletion.Request{
			UserID: fixtures.InitechCoOwnerOwenID, Email: fixtures.InitechCoOwnerOwenEmail, Password: fixtures.InitechCoOwnerOwenPassword,
		})},
	)

	require.NoError(t, errs["olga"])
	require.ErrorIs(t, errs["owen"], users.ErrSoleOwner)
	var sole *users.DeletionRefusedError
	require.ErrorAs(t, errs["owen"], &sole)
	assert.Equal(t, fixtures.InitechName, sole.Workspaces[0].Name)
	left, err := initech.Membership().Query().Where(memberships.OwnerRole()).Only(ctx)
	require.NoError(t, err, "one owner is left")
	assert.Equal(t, int64(fixtures.InitechCoOwnerOwenID), left.UserID, "the owner whose deletion was refused")
}
