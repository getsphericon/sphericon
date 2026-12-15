package users_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// requests are the account's requests over the test's database, with a mail budget of one slot per
// address for the password reset and the email change.
func requests(env *testhelper.TestEnv) *users.Requests {
	attempts := throttle.NewAttempts(env.DB, time.Now,
		throttle.WithRule(throttle.KindPasswordReset, throttle.ResetRule(1)),
		throttle.WithRule(throttle.KindEmailChange, throttle.ResetRule(1)))
	return users.NewRequests(testhelper.Module[*users.Module](env), attempts, true, true, nil)
}

// published are the account's events the test's requests published, oldest first.
func published(t *testing.T, env *testhelper.TestEnv) []events.DomainEvent {
	t.Helper()
	return env.QueuedEvents(t,
		identityevents.NameUserPasswordResetRequested, identityevents.NameUserVerificationRequested,
		identityevents.NameUserEmailChangeRequested, identityevents.NameUserDeletionRequested, identityevents.NameUserAddressClaimed)
}

// ADR 0031: a known and an unknown address do the same work and each publish one request; only the
// known one, within its budget, is delivered, to the address as the User holds it.
func TestAPasswordResetIsPublishedForEveryAddressAndDeliveredOnlyToAUser(t *testing.T) {
	env := testhelper.Setup(t)
	r := requests(env)

	require.NoError(t, r.PasswordReset(t.Context(), "  "+fixtures.OwnerJohnEmail+" ", ""))
	require.NoError(t, r.PasswordReset(t.Context(), "nobody@example.com", ""))
	require.NoError(t, r.PasswordReset(t.Context(), fixtures.OwnerJohnEmail, ""))
	require.NoError(t, r.PasswordReset(t.Context(), "   ", ""))

	queued := published(t, env)
	assert.Equal(t, []events.DomainEvent{
		&identityevents.LinkRequested{Action: identityevents.NameUserPasswordResetRequested, UserID: fixtures.OwnerJohnID, Email: fixtures.OwnerJohnEmail, Deliver: true},
		&identityevents.LinkRequested{Action: identityevents.NameUserPasswordResetRequested, Email: "nobody@example.com"},
		&identityevents.LinkRequested{Action: identityevents.NameUserPasswordResetRequested, UserID: fixtures.OwnerJohnID, Email: fixtures.OwnerJohnEmail},
	}, queued, "the second request of the address is past its budget; a blank address asks for nothing")
}

// The verification link is sent again only to an Unverified User, trusting the Sign-up browser of
// the request.
func TestAVerificationIsDeliveredOnlyToAnUnverifiedUser(t *testing.T) {
	env := testhelper.Setup(t)
	r := requests(env)

	_, err := r.Verification(t.Context(), users.ResendInput{Email: fixtures.FreshUnverifiedUserEmail, Browser: "browser-1"})
	require.NoError(t, err)
	_, err = r.Verification(t.Context(), users.ResendInput{Email: fixtures.OwnerJohnEmail})
	require.NoError(t, err)

	queued := published(t, env)
	assert.Equal(t, []events.DomainEvent{
		&identityevents.LinkRequested{
			Action: identityevents.NameUserVerificationRequested, UserID: fixtures.FreshUnverifiedUserID, Email: fixtures.FreshUnverifiedUserEmail,
			BrowserHash: users.BrowserHash("browser-1"), Deliver: true,
		},
		&identityevents.LinkRequested{
			Action: identityevents.NameUserVerificationRequested, UserID: fixtures.OwnerJohnID, Email: fixtures.OwnerJohnEmail,
			BrowserHash: users.BrowserHash(""),
		},
	}, queued, "a Verified User's request is not delivered")
}

// ADR 0031: a free new address gets the confirm link, a Taken one the claim its owner is told of;
// the requester cannot tell them apart.
func TestAnEmailChangeAsksForTheLinkOrClaimsATakenAddress(t *testing.T) {
	env := testhelper.Setup(t)
	r := requests(env)
	john := env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID)

	require.NoError(t, r.EmailChange(t.Context(), john, users.EmailChangeInput{NewEmail: " john.new@example.com ", CurrentPassword: fixtures.OwnerJohnPassword}))
	require.NoError(t, r.EmailChange(t.Context(), john, users.EmailChangeInput{NewEmail: fixtures.OwnerJaneEmail, CurrentPassword: fixtures.OwnerJohnPassword}))

	queued := published(t, env)
	assert.Equal(t, []events.DomainEvent{
		&identityevents.LinkRequested{Action: identityevents.NameUserEmailChangeRequested, UserID: fixtures.OwnerJohnID, Email: "john.new@example.com", Deliver: true},
		&identityevents.AddressClaimed{Email: fixtures.OwnerJaneEmail, Deliver: true},
	}, queued)
}

// An email change is asked with the current password; a refused address costs no proof, and a
// refused one asks for nothing.
func TestAnEmailChangeIsAskedOnlyWithTheCurrentPassword(t *testing.T) {
	env := testhelper.Setup(t)
	r := requests(env)
	john := env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID)

	wrong := r.EmailChange(t.Context(), john, users.EmailChangeInput{NewEmail: "john.new@example.com", CurrentPassword: "wrong"})
	same := r.EmailChange(t.Context(), john, users.EmailChangeInput{NewEmail: fixtures.OwnerJohnEmail, CurrentPassword: "wrong"})

	require.ErrorIs(t, wrong, login.ErrPasswordIncorrect)
	require.ErrorIs(t, same, users.ErrNewEmailSame, "the address is checked before the password")
	queued := published(t, env)
	assert.Empty(t, queued)
}

// ADR 0050: only a User with no password asks for a deletion link, with their own address; a User
// with a password confirms with it and asks for nothing.
func TestADeletionLinkIsAskedOnlyByAUserWithNoPassword(t *testing.T) {
	env := testhelper.Setup(t)
	r := requests(env)

	require.NoError(t, r.DeletionLink(t.Context(), fixtures.ProviderOnlyPiaID, fixtures.ProviderOnlyPiaEmail))
	err := r.DeletionLink(t.Context(), fixtures.OwnerJohnID, fixtures.OwnerJohnEmail)

	require.ErrorIs(t, err, users.ErrDeletionUsePassword)
	queued := published(t, env)
	assert.Equal(t, []events.DomainEvent{
		&identityevents.LinkRequested{Action: identityevents.NameUserDeletionRequested, UserID: fixtures.ProviderOnlyPiaID, Email: fixtures.ProviderOnlyPiaEmail, Deliver: true},
	}, queued)
}
