package invitations_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/joinlinks"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// The Admission decides a member's right to invite before the write's transaction, so Invite, Resend
// and the creation of a Join link read it again: a member who may not invite makes nothing.
func TestAMemberWhoMayNoLongerInviteHandsOutNothing(t *testing.T) {
	env := testhelper.Setup(t)
	invites := testhelper.Module[*invitations.Module](env)
	links := testhelper.Module[*joinlinks.Module](env)
	s := scoped.New(env.DB, fixtures.InitechID)
	actor := events.Actor{Kind: events.ActorUser}
	// test writes: the Invitation the refused resend must leave as it was, its raw token known
	issued, err := invites.Invite(t.Context(), s, actor, invitations.InviteInput{
		Emails: []string{"held@initech.test"}, Role: memberrole.InvitedMember, InvitedBy: fixtures.InitechOwnerOlgaID,
	})
	require.NoError(t, err)
	refused := memberships.Require(memberrole.Member, memberships.PermMembersManage)

	_, invited := invites.Invite(t.Context(), s, actor, invitations.InviteInput{
		Emails: []string{"new@initech.test"}, Role: memberrole.InvitedAdmin, InvitedBy: fixtures.InitechMemberMaxID,
	})
	_, resent := invites.Resend(t.Context(), s, actor, invitations.ResendInput{ID: issued.Issued[0].Invitation.ID, InvitedBy: fixtures.InitechMemberMaxID})
	// test writes: the refused Join link is the operation under test
	_, linked := links.Create(t.Context(), s, actor, joinlinks.CreateInput{CreatorID: fixtures.InitechMemberMaxID})

	require.ErrorIs(t, invited, refused)
	require.ErrorIs(t, resent, refused)
	require.ErrorIs(t, linked, refused)
	pending, err := invites.PendingInvitation(t.Context(), issued.Issued[0].Token)
	require.NoError(t, err, "the refused resend leaves the link as it was")
	assert.Equal(t, int64(fixtures.InitechOwnerOlgaID), lo.FromPtr(pending.InvitedBy))
}

// A suspended Workspace admits nobody: it invites no one, its pending links open nothing and an
// acceptance already under way is refused.
func TestASuspendedWorkspaceNeitherInvitesNorIsJoinedByInvitation(t *testing.T) {
	env := testhelper.Setup(t)
	invites := testhelper.Module[*invitations.Module](env)
	s := scoped.New(env.DB, fixtures.InitechID)
	actor := events.Actor{Kind: events.ActorUser}
	input := invitations.InviteInput{Emails: []string{"held@initech.test"}, Role: memberrole.InvitedMember, InvitedBy: fixtures.InitechOwnerOlgaID}
	issued, err := invites.Invite(t.Context(), s, actor, input)
	require.NoError(t, err)
	id := issued.Issued[0].Invitation.ID
	// test writes: the suspension between the Invitation and its use is the operation under test
	_, err = testhelper.Module[*suspension.Suspender](env).Suspend(t.Context(), fixtures.InitechID, suspension.SuspendInput{By: suspension.CLI, Reason: "a review"})
	require.NoError(t, err)

	_, invited := invites.Invite(t.Context(), s, actor, input)
	_, resent := invites.Resend(t.Context(), s, actor, invitations.ResendInput{ID: id, InvitedBy: fixtures.InitechOwnerOlgaID})
	_, opened := invites.PendingInvitation(t.Context(), issued.Issued[0].Token)
	accepted := env.Bus.WithinScopedTx(t.Context(), s, func(ts *scoped.Scoped) error {
		_, err := invites.LockPendingIn(t.Context(), ts, issued.Issued[0].Invitation)
		return err
	})

	require.ErrorIs(t, invited, invitations.ErrWorkspaceAdmitsNobody)
	require.ErrorIs(t, resent, invitations.ErrWorkspaceAdmitsNobody)
	require.ErrorIs(t, opened, invitations.ErrInvitationLinkNotFound)
	require.ErrorIs(t, accepted, invitations.ErrInvitationLinkNotFound)
	stored, err := env.Unscoped.Invitation.Get(t.Context(), id)
	require.NoError(t, err)
	assert.Nil(t, stored.AcceptedAt)
	recipients := lo.Map(env.SystemMail.Messages(), func(m messaging.EmailMessage, _ int) string { return m.To })
	assert.NotContains(t, recipients, "held@initech.test", "the queued Invitation is not mailed")
}
