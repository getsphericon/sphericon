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
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// openReference is the signed reference of the open fixture pending sign-up.
func (r rig) openReference(t *testing.T) string {
	t.Helper()
	ref, err := r.links.PendingSignupReference(r.db.PendingSignup.GetX(t.Context(), fixtures.PendingSignupOpenID))
	require.NoError(t, err)
	return ref
}

// ADR 0062: the answers complete the pending sign-up: they are checked as the provider screen's,
// and the User they make is signed in, recorded as `user.login` by the provider in its first
// Workspace, as at the end of a provider sign-in.
func TestCompletingAPendingSignupChecksTheAnswersAndRecordsTheLogin(t *testing.T) {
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
	login := r.env.QueuedOne(t, events.NameAuditEntry, map[string]any{"action": events.ActionUserLogin, "targetId": testhelper.ID(done.User.ID)})
	assert.Equal(t, map[string]any{"method": fixtures.PendingSignupOpenProvider}, login.Data["diff"], "one login, in the User's first Workspace")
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
