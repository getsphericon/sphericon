package staffmembers_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffinvitationdelivery"
)

// issued invites the address as StaffEnrolled does, on an Instance that mails invitations.
func issued(t *testing.T, env *testhelper.TestEnv, address string) int64 {
	t.Helper()
	cookie := env.StaffSessionFor(t, fixtures.StaffEnrolledEmail)
	module := testhelper.Module[*staffmembers.Module](env)
	session, err := module.Sessions().Verify(t.Context(), cookie.Value)
	require.NoError(t, err)
	// test writes: the invitation the module issues queues the delivery its callers check
	invitation, err := module.IssueInvitation(t.Context(), session, staffmembers.InvitationInput{Email: address})
	require.NoError(t, err)
	return invitation.Invitation.ID
}

func TestAFailedInvitationDeliveryIsRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	env.SystemMail.SetErr(errors.New("the provider is down"))
	id := issued(t, env, "invite-retry@example.com")

	sent := env.SystemMail.To("invite-retry@example.com")

	assert.Empty(t, sent)
	invitation, err := env.DB.StaffInvitation.Get(t.Context(), id)
	require.NoError(t, err)
	assert.Equal(t, staffinvitationdelivery.Failed, invitation.DeliveryState)
}

func TestAnExpiredInvitationIsNotMailed(t *testing.T) {
	now := time.Now()
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	id := issued(t, env, "invite-mail-expired@example.com")
	now = now.Add(24 * time.Hour)

	sent := env.SystemMail.To("invite-mail-expired@example.com")

	assert.Empty(t, sent)
	invitation, err := env.DB.StaffInvitation.Get(t.Context(), id)
	require.NoError(t, err)
	assert.Equal(t, staffinvitationdelivery.Failed, invitation.DeliveryState)
}
