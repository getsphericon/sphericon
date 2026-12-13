package staffmembers_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestAnActiveStaffInvitationReservesItsEmail(t *testing.T) {
	now := time.Now()
	env := testhelper.Setup(t, testhelper.WithoutSystemSender(), testhelper.WithClock(func() time.Time { return now }))
	// test writes: the Staff login is the session that issues the invitation under test; a session is no fixture row
	cookie := env.StaffSession(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret, func() time.Time { return now })
	module := testhelper.Module[*staffmembers.Module](env)
	session, err := module.Sessions().Verify(t.Context(), cookie.Value)
	require.NoError(t, err)

	_, err = module.IssueInvitation(t.Context(), session, staffmembers.InvitationInput{Email: "new-staff@example.test"})
	require.NoError(t, err)
	_, err = module.IssueInvitation(t.Context(), session, staffmembers.InvitationInput{Email: "New-Staff@example.test"})
	require.ErrorIs(t, err, staffmembers.ErrInvitationTaken)
}
