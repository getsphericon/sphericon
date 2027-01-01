package users_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/membershipsource"
)

// A Verified User is attached only with their own session, decided inside the
// transaction: whatever the caller believed about the address, no session is refused.
func TestAcceptInvitationOfAVerifiedUserNeedsTheirSession(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.InvitedAccounts](env)
	inv := env.Unscoped.Invitation.GetX(t.Context(), fixtures.InvitationInvitedOscarMemberID)

	require.ErrorIs(t, acc.AcceptInvitation(t.Context(), inv, users.InvitationAcceptance{}), users.ErrSignInRequired)
	require.ErrorIs(t, acc.AcceptInvitation(t.Context(), inv, users.InvitationAcceptance{SessionEmail: fixtures.OwnerJaneEmail}), users.ErrWrongAccount)
	require.NoError(t, acc.AcceptInvitation(t.Context(), inv, users.InvitationAcceptance{SessionEmail: fixtures.InvitedVeraEmail}))
}

// firstInsertMember is an ent hook that, just before an invitation's Membership is
// written, lets a concurrent accept win the race: it inserts the User's `member` Membership.
func firstInsertMember(next ent.Mutator) ent.Mutator {
	return ent.MutateFunc(func(ctx context.Context, mutation ent.Mutation) (ent.Value, error) {
		m, ok := mutation.(*ent.MembershipMutation)
		if !ok {
			return next.Mutate(ctx, mutation)
		}
		source, _ := m.Source()
		if source != membershipsource.Invitation {
			return next.Mutate(ctx, m)
		}
		userID, _ := m.UserID()
		workspaceID, _ := m.WorkspaceID()
		// test writes: a concurrent write simulated inside a hook is the race under test
		err := testhelper.UnscopedOf(m.Client()).Membership.Create().
			SetUserID(userID).
			SetWorkspaceID(workspaceID).
			SetRole(memberrole.Member).
			SetSource(membershipsource.Domain).
			Exec(ctx)
		if err != nil {
			return nil, err
		}
		return next.Mutate(ctx, m)
	})
}

// A concurrent double accept: the Membership another accept inserted first is not an error,
// and the explicit Invitation's admin Role still raises it.
func TestAcceptInvitationToleratesAMembershipInsertedFirst(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.InvitedAccounts](env)
	inv := env.Unscoped.Invitation.GetX(t.Context(), fixtures.InvitationAcmeOscarID)
	env.DB.Use(hook.On(firstInsertMember, ent.OpCreate))

	err := acc.AcceptInvitation(t.Context(), inv, users.InvitationAcceptance{SessionEmail: fixtures.OutsiderOscarEmail})

	require.NoError(t, err)
	oscar := env.DB.User.Query().Where(user.EmailEqualFold(fixtures.OutsiderOscarEmail)).OnlyX(t.Context())
	joined, err := scoped.New(env.DB, fixtures.AcmeID).Membership().Query().Where(membership.UserID(oscar.ID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, memberrole.Admin, joined.Role)
}

// An Invitation's link is accepted by its token: a token that names no pending Invitation is
// refused before anything sent is checked, and a password sent must pass its rule.
func TestAnInvitationLinkIsAcceptedByItsToken(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.InvitedAccounts](env)

	unknown := acc.AcceptInvitationLink(t.Context(), "inv_unknown", users.InvitationAcceptance{Password: "short"})
	short := acc.AcceptInvitationLink(t.Context(), fixtures.InvitationAcmeOscarToken, users.InvitationAcceptance{Password: "short", SessionEmail: fixtures.OutsiderOscarEmail})
	accepted := acc.AcceptInvitationLink(t.Context(), fixtures.InvitationAcmeOscarToken, users.InvitationAcceptance{SessionEmail: fixtures.OutsiderOscarEmail})

	require.ErrorIs(t, unknown, invitations.ErrInvitationLinkNotFound)
	fields, ok := errors.AsType[*validation.FieldsError](short)
	require.True(t, ok, "got %v", short)
	assert.Contains(t, fields.Messages(), "password")
	require.NoError(t, accepted)
	joined, err := env.Unscoped.Membership.Query().Where(membership.UserID(fixtures.OutsiderOscarID), membership.WorkspaceID(fixtures.AcmeID)).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, joined)
}

// An accepted Invitation keeps no address, and no Audit entry of the offer names one: what is kept
// of the invitee is the name they gave (ADR 0050).
func TestAnAcceptedInvitationKeepsNoAddress(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.InvitedAccounts](env)
	// test writes: the offer's own Audit entry is asserted to name no address, and its acceptance to keep none
	issued, err := testhelper.Module[*invitations.Module](env).Invite(t.Context(), scoped.New(env.DB, fixtures.AcmeID), events.Actor{Kind: events.ActorUser},
		invitations.InviteInput{Emails: []string{fixtures.OutsiderOscarEmail}, Role: memberrole.InvitedMember, InvitedBy: fixtures.OwnerJohnID})
	require.NoError(t, err)
	inv := issued.Issued[0].Invitation

	require.NoError(t, acc.AcceptInvitation(t.Context(), inv, users.InvitationAcceptance{SessionEmail: fixtures.OutsiderOscarEmail}))

	accepted := env.Unscoped.Invitation.GetX(t.Context(), inv.ID)
	assert.NotNil(t, accepted.AcceptedAt)
	assert.Nil(t, accepted.Email)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	require.NotEmpty(t, entries, "the offer and its acceptance are audited")
	for _, entry := range entries {
		assert.NotContains(t, entry.TargetName, "@", entry.Action)
	}
}

// An Invitation is accepted on the terms of the link that was read: one reissued since, which ends
// that link, is not accepted.
func TestAnInvitationReissuedSinceItWasReadIsNotAccepted(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.InvitedAccounts](env)
	read := env.Unscoped.Invitation.GetX(t.Context(), fixtures.InvitationAcmeOscarID)
	// test writes: the resend is what ends the link the acceptance below was read with
	_, err := testhelper.Module[*invitations.Module](env).Resend(t.Context(), scoped.New(env.DB, fixtures.AcmeID), events.Actor{Kind: events.ActorSystem},
		invitations.ResendInput{ID: read.ID, InvitedBy: fixtures.OwnerJohnID})
	require.NoError(t, err)

	err = acc.AcceptInvitation(t.Context(), read, users.InvitationAcceptance{SessionEmail: fixtures.OutsiderOscarEmail})

	require.ErrorIs(t, err, invitations.ErrInvitationLinkNotFound)
}
