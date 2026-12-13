package users_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupswitch"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The creation of a provider's User asks the sign-up switch itself, in the transaction that writes
// the User (ADR 0237): a sign-up closed since the decision was taken creates nobody.
func TestAProviderUserIsNotCreatedOnceSignUpIsClosed(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: closing the sign-up switch is the state under test: no provider User may be created under it
	_, err := testhelper.Module[*signupswitch.Module](env).SetIn(t.Context(), env.DB, false)
	require.NoError(t, err)

	// test writes: the refused CreateProviderUserIn is the operation under test
	_, err = testhelper.Module[*users.Module](env).CreateProviderUserIn(t.Context(), env.DB,
		users.ProviderLogin{Provider: "github", Subject: "gh-1", Email: "new@example.com"})

	refused, ok := errors.AsType[*users.SigninRefusedError](err)
	require.True(t, ok, "got %v", err)
	assert.Equal(t, signinprovider.ReasonSignupClosed, refused.Reason)
}

// An Invitation never reads the switch: its sign-in creates its User on a closed Instance.
func TestAProviderUserOfAnInvitationIsCreatedWhateverTheSwitch(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: closing the sign-up switch is the state under test: an invited provider User is created whatever it is
	_, err := testhelper.Module[*signupswitch.Module](env).SetIn(t.Context(), env.DB, false)
	require.NoError(t, err)
	invitation := env.Unscoped.Invitation.GetX(t.Context(), fixtures.InvitationAcmeColleagueID)

	var created *ent.User
	err = env.Bus.WithinTx(t.Context(), func(tx *ent.Client, _ events.Publisher) error {
		var err error
		// test writes: CreateProviderUserIn is the operation under test
		created, err = testhelper.Module[*users.Module](env).CreateProviderUserIn(t.Context(), tx,
			users.ProviderLogin{Provider: "github", Subject: "gh-2", Email: fixtures.InvitationAcmeColleagueEmail, Invitation: invitation})
		return err
	})

	require.NoError(t, err)
	assert.Equal(t, fixtures.InvitationAcmeColleagueEmail, created.Email.String())
}
