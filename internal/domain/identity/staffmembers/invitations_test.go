package staffmembers_test

import (
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestAnActiveStaffInvitationReservesItsEmail(t *testing.T) {
	now := time.Now()
	env := testhelper.Setup(t, testhelper.WithoutSystemSender(), testhelper.WithClock(func() time.Time { return now }))
	cookie := env.StaffSignIn(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, func() string {
		code, err := totp.GenerateCode(fixtures.StaffEnrolledTotpSecret, now)
		require.NoError(t, err)
		return code
	})
	module := testhelper.Module[*staffmembers.Module](env)
	session, err := module.Sessions().Verify(t.Context(), cookie.Value)
	require.NoError(t, err)

	_, err = module.IssueInvitation(t.Context(), session, staffmembers.InvitationInput{Email: "new-staff@example.test"})
	require.NoError(t, err)
	_, err = module.IssueInvitation(t.Context(), session, staffmembers.InvitationInput{Email: "New-Staff@example.test"})
	require.ErrorIs(t, err, staffmembers.ErrInvitationTaken)
}
