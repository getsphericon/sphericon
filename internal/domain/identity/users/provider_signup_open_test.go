package users_test

import (
	"errors"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/joindomains"
	"github.com/getsphericon/sphericon/internal/domain/identity/joinlinks"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupswitch"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// usersOnClosedSignUp is the Users module over an Instance whose sign-up is closed: a switch of the
// self-hosted Mode, which no Staff member has set, closes it while the Instance has Users, so the
// tests read a closed switch and write none.
func usersOnClosedSignUp(env *testhelper.TestEnv) *users.Module {
	joins := users.NewJoining(env.Bus, testhelper.Module[*memberships.Module](env), testhelper.Module[*joindomains.Module](env), testhelper.Module[*joinlinks.Module](env), testhelper.Module[*invitations.Module](env), signupswitch.New(env.DB, false))
	return users.New(env.DB, env.Bus, testhelper.Passwords(), testhelper.ConsentRecords(env.DB, env.Bus), joins, time.Now)
}

// The creation of a provider's User asks the sign-up switch itself, in the transaction that writes
// the User (ADR 0237): a sign-up closed since the decision was taken creates nobody.
func TestAProviderUserIsNotCreatedOnceSignUpIsClosed(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the refused CreateProviderUserIn is the operation under test
	_, err := usersOnClosedSignUp(env).CreateProviderUserIn(t.Context(), env.DB,
		users.ProviderLogin{Provider: "github", Subject: "gh-1", Email: "new@example.com"})

	refused, ok := errors.AsType[*users.SigninRefusedError](err)
	require.True(t, ok, "got %v", err)
	assert.Equal(t, signinreason.SignupClosed, refused.Reason)
}

// An Invitation never reads the switch: its sign-in creates its User on a closed Instance.
func TestAProviderUserOfAnInvitationIsCreatedWhateverTheSwitch(t *testing.T) {
	env := testhelper.Setup(t)
	invitation := env.Unscoped.Invitation.GetX(t.Context(), fixtures.InvitationAcmeColleagueID)

	var created *ent.User
	err := env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		var err error
		// test writes: CreateProviderUserIn of an invited sign-in is the operation under test: it creates the User on a closed sign-up
		created, err = usersOnClosedSignUp(env).CreateProviderUserIn(t.Context(), tx,
			users.ProviderLogin{Provider: "github", Subject: "gh-2", Email: fixtures.InvitationAcmeColleagueEmail, Invitation: invitation})
		return err
	})

	require.NoError(t, err)
	assert.Equal(t, fixtures.InvitationAcmeColleagueEmail, created.Email.String())
}
