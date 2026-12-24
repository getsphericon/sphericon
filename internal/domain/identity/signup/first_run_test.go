package signup_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupswitch"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Two first Sign-ups of a closed Instance meet: the one that takes the first run's lock second
// finds the User of the first.
func TestOfTwoFirstSignUpsOfAClosedInstanceOneIsAdmitted(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithFirstRun(), testhelper.Committed())
	registration := testhelper.Module[*signup.Registration](env)
	signUp := func(email string) testhelper.Writer {
		return testhelper.Writer{Name: email, Run: func() error {
			_, err := registration.SignUpVerified(t.Context(), users.NewUser{Name: "First", Email: emailaddress.Address(email), PasswordHash: "hash"})
			return err
		}}
	}

	errs := env.QueueBehindKey(t, signupswitch.FirstRunLockKey, signUp("first@example.com"), signUp("second@example.com"))

	require.NoError(t, errs["first@example.com"])
	assert.ErrorIs(t, errs["second@example.com"], signup.ErrSignupClosed)
}
