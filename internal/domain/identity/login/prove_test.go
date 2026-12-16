package login_test

import (
	"errors"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// proveErr is the refusal of a proof that does not hold.
func (r rig) proveErr(t *testing.T, address, hash, password string) error {
	t.Helper()
	err := r.module.ProvePassword(t.Context(), login.ProvePasswordInput{Address: address, PasswordHash: hash, Password: password})
	require.Error(t, err)
	return err
}

func TestProvingTheRightPasswordHolds(t *testing.T) {
	r := newRig(t)
	hash := hashOf(t, fixtures.OwnerJohnPassword)
	require.NoError(t, r.module.ProvePassword(t.Context(), login.ProvePasswordInput{Address: fixtures.OwnerJohnEmail, PasswordHash: hash, Password: fixtures.OwnerJohnPassword}))
}

func TestProofFailuresShareTheLoginBudget(t *testing.T) {
	r := newRig(t)
	hash := hashOf(t, fixtures.OwnerJohnPassword)
	err := r.proveErr(t, fixtures.OwnerJohnEmail, hash, "wrong")
	require.ErrorIs(t, err, login.ErrPasswordIncorrect)
	err = r.passwordErr(t, fixtures.OwnerJohnEmail, "wrong")
	require.ErrorIs(t, err, login.ErrInvalidCredentials)

	wait := waitOf(t, r.proveErr(t, fixtures.OwnerJohnEmail, hash, fixtures.OwnerJohnPassword))
	assert.Positive(t, wait.Wait, "a right password is refused while the delay runs")
	waitOf(t, r.passwordErr(t, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword))
}

func TestProvingAnAccountWithoutAPasswordIsWrongAndCounted(t *testing.T) {
	r := newRig(t)
	const address = "passwordless@login.test"
	err := r.proveErr(t, address, "", "anything")
	require.ErrorIs(t, err, login.ErrPasswordIncorrect)
	err = r.proveErr(t, address, "", "anything")
	require.ErrorIs(t, err, login.ErrPasswordIncorrect)
	waitOf(t, r.proveErr(t, address, "", "anything"))
}

func TestProvingABlankPasswordIsRefusedAndNotCounted(t *testing.T) {
	r := newRig(t)
	hash := hashOf(t, fixtures.OwnerJohnPassword)
	for range 3 {
		fields, ok := errors.AsType[*validation.FieldsError](r.proveErr(t, fixtures.OwnerJohnEmail, hash, ""))
		require.True(t, ok)
		names := lo.Map(fields.Fields, func(f validation.FieldRefusal, _ int) string { return f.Name })
		assert.Equal(t, []string{"currentPassword"}, names)
	}
	err := r.module.ProvePassword(t.Context(), login.ProvePasswordInput{Address: fixtures.OwnerJohnEmail, PasswordHash: hash, Password: fixtures.OwnerJohnPassword})
	require.NoError(t, err, "blank passwords leave the budget whole")
}

func hashOf(t *testing.T, password string) string {
	t.Helper()
	hash, err := testhelper.Passwords().Hash(password)
	require.NoError(t, err)
	return hash
}

func TestProvingAPasswordAnswersARunningDelayAsTheLoginAccountsRateLimit(t *testing.T) {
	r := newRig(t)
	hash := hashOf(t, fixtures.OwnerJohnPassword)
	require.NoError(t, r.module.ProvePassword(t.Context(), login.ProvePasswordInput{Address: fixtures.OwnerJohnEmail, PasswordHash: hash, Password: fixtures.OwnerJohnPassword}))
	require.ErrorIs(t, r.module.ProvePassword(t.Context(), login.ProvePasswordInput{Address: fixtures.OwnerJohnEmail, PasswordHash: hash, Password: "wrong"}), login.ErrPasswordIncorrect)
	require.ErrorIs(t, r.module.ProvePassword(t.Context(), login.ProvePasswordInput{Address: fixtures.OwnerJohnEmail, PasswordHash: hash, Password: "wrong"}), login.ErrPasswordIncorrect)

	err := r.module.ProvePassword(t.Context(), login.ProvePasswordInput{Address: fixtures.OwnerJohnEmail, PasswordHash: hash, Password: fixtures.OwnerJohnPassword})

	wait, ok := errors.AsType[*ratelimit.WaitError](err)
	require.True(t, ok, "a right password is refused while the delay runs, got %v", err)
	assert.Equal(t, ratelimit.PolicyLoginAccount, wait.Policy)
	assert.Positive(t, wait.Wait)
	assert.Equal(t, 2, wait.Limit)
	assert.Equal(t, r.clock.Now(), wait.At)
}
