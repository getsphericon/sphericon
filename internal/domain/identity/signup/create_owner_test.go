package signup_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestCreateOwnerRefusesAMalformedEmail(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.Module](env)

	// test writes: the refused CreateOwner is the operation under test
	_, err := testhelper.Module[*signup.OwnerCreation](env).CreateOwner(t.Context(), "not-an-email", "Ada")

	require.ErrorIs(t, err, validation.ErrEmailInvalid)
	taken, err := acc.EmailTaken(t.Context(), "not-an-email")
	require.NoError(t, err)
	assert.False(t, taken, "a refusal creates no User")
}

func TestCreateOwnerMakesTheUserAndReturnsItsOneTimePassword(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.Module](env)

	// test writes: CreateOwner is the operation under test: it makes the User and returns its one-time password
	password, err := testhelper.Module[*signup.OwnerCreation](env).CreateOwner(t.Context(), "ada@example.com", "Ada Lovelace")

	require.NoError(t, err)
	assert.NotEmpty(t, password)
	taken, err := acc.EmailTaken(t.Context(), "ada@example.com")
	require.NoError(t, err)
	assert.True(t, taken)
}

func TestCreateOwnerOfATakenEmailIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the refused CreateOwner is the operation under test
	password, err := testhelper.Module[*signup.OwnerCreation](env).CreateOwner(t.Context(), fixtures.OwnerJohnEmail, "John")

	require.ErrorIs(t, err, users.ErrEmailTaken)
	assert.Empty(t, password)
}

func TestCreateOwnerRefusesANameEmptyToTheEye(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.Module](env)

	// test writes: the refused CreateOwner is the operation under test
	password, err := testhelper.Module[*signup.OwnerCreation](env).CreateOwner(t.Context(), "ada@example.com", "   ")

	require.ErrorIs(t, err, validation.ErrUserNameRequired)
	assert.Empty(t, password)
	taken, err := acc.EmailTaken(t.Context(), "ada@example.com")
	require.NoError(t, err)
	assert.False(t, taken, "a refusal creates no User")
}
