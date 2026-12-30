package signup_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/consentanswers"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// openReference is the signed reference of the open fixture pending sign-up.
func (r rig) openReference(t *testing.T) string {
	t.Helper()
	return r.referenceOf(t, fixtures.PendingSignupOpenID)
}

// referenceOf is the signed reference of the pending sign-up id.
func (r rig) referenceOf(t *testing.T, id int64) string {
	t.Helper()
	held := r.db.PendingSignup.GetX(t.Context(), id)
	ref, err := r.links.PendingSignupReference(held)
	require.NoError(t, err)
	return ref
}

// ADR 0062: the answers complete the pending sign-up: they are checked as the provider screen's,
// and they make the User the Sign-up is signed in as.
func TestCompletingAPendingSignupChecksTheAnswersAndMakesTheUser(t *testing.T) {
	r := newRig(t, 5)

	done, err := r.pending.CompletePendingSignup(t.Context(), r.openReference(t), []consentanswers.Answer{termsAccepted, newsUnticked})

	require.NoError(t, err)
	assert.Equal(t, fixtures.PendingSignupOpenEmail, done.User.Email.String())
	assert.Equal(t, fixtures.PendingSignupOpenProvider, done.PendingSignup.Provider)
	decided := r.decided(t, fixtures.PendingSignupOpenEmail)
	assert.Equal(t, []string{
		fixtures.ServiceTermsKey + "@" + strconv.Itoa(fixtures.ServiceTermsCurrentNumber) + ": accepted from provider_screen",
		fixtures.OperatorNewsKey + "@" + strconv.Itoa(fixtures.OperatorNewsCurrentNumber) + ": declined from provider_screen",
		fixtures.DataNoticeKey + "@" + strconv.Itoa(fixtures.DataNoticeCurrentNumber) + ": shown from provider_screen",
	}, decided)
}

// A submit without the required acceptance is refused before anything is written: no User, no
// login, and the pending sign-up stays open for the corrected answers.
func TestAPendingSignupWithoutTheRequiredAcceptanceIsRefusedAndStaysOpen(t *testing.T) {
	r := newRig(t, 5)

	_, err := r.pending.CompletePendingSignup(t.Context(), r.openReference(t), []consentanswers.Answer{newsUnticked})

	fields := refusedFields(t, err)
	assert.Equal(t, []string{"signupItems"}, fields)
	assert.False(t, r.db.User.Query().Where(user.Email(fixtures.PendingSignupOpenEmail)).ExistX(t.Context()))
	_, err = r.pending.CompletePendingSignup(t.Context(), r.openReference(t), []consentanswers.Answer{termsAccepted})
	require.NoError(t, err, "the corrected answers complete it")
}

// A reference that names nothing open completes nothing, before the answers are checked.
func TestAReferenceThatNamesNothingOpenCompletesNothing(t *testing.T) {
	r := newRig(t, 5)

	_, err := r.pending.CompletePendingSignup(t.Context(), "forged", nil)

	require.ErrorIs(t, err, users.ErrPendingSignupGone)
}

// An Invitation that admits nobody by the time of the answers, its only Workspace suspended since,
// leaves nothing to complete.
func TestAPendingSignupWhoseInvitationAdmitsNobodyIsGone(t *testing.T) {
	r := newRig(t, 5)
	ref := r.referenceOf(t, fixtures.PendingSignupInvitedToFrozenID)

	_, err := r.pending.CompletePendingSignup(t.Context(), ref, []consentanswers.Answer{termsAccepted})

	require.ErrorIs(t, err, users.ErrPendingSignupGone)
	exists := r.db.User.Query().Where(user.Email(fixtures.PendingSignupInvitedToFrozenEmail)).ExistX(t.Context())
	assert.False(t, exists)
}
