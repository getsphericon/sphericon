package users_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// A followed confirmation link hands on no Invitation that admits nobody by now.
func TestClaimingASigninWhoseInvitationAdmitsNobodyIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	accounts := testhelper.Module[*users.Module](env)

	// test writes: the refused claim is the operation under test
	_, err := accounts.ClaimSigninConfirmation(t.Context(), fixtures.PendingSignupInvitedToFrozenID)

	refused, ok := errors.AsType[*users.SigninRefusedError](err)
	require.True(t, ok, "got %v", err)
	assert.Equal(t, signinreason.InvitationInvalid, refused.Reason)
}
