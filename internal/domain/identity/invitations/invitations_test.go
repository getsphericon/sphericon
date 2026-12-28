package invitations_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

const perDay = 100

// markAccepted latches the Invitation id in a transaction of its own, as the acceptance does in its.
func markAccepted(t *testing.T, env *testhelper.TestEnv, invites *invitations.Module, id int64) error {
	t.Helper()
	return env.Bus.WithinScopedTx(t.Context(), env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped) error {
		// test writes: the latch is the operation under test: every caller asserts what it answered
		return invites.MarkAcceptedIn(t.Context(), ts, id)
	})
}

func TestAcceptanceCannotReplaceAnEarlierAcceptance(t *testing.T) {
	env := testhelper.Setup(t)
	at := time.Now()
	first := markAccepted(t, env, invitations.New(env.Unscoped, env.Bus, testhelper.Module[*memberships.Module](env), testhelper.Module[*organizations.Module](env), func() time.Time { return at }, perDay), fixtures.InvitationAcmePendingID)
	require.NoError(t, first)
	later := invitations.New(env.Unscoped, env.Bus, testhelper.Module[*memberships.Module](env), testhelper.Module[*organizations.Module](env), func() time.Time { return at.Add(time.Hour) }, perDay)

	err := markAccepted(t, env, later, fixtures.InvitationAcmePendingID)

	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
	stored, err := env.Unscoped.Invitation.Get(t.Context(), fixtures.InvitationAcmePendingID)
	require.NoError(t, err)
	require.NotNil(t, stored.AcceptedAt)
	assert.WithinDuration(t, at, *stored.AcceptedAt, time.Microsecond)
}

func TestReinvitingAnAcceptedAddressPreservesItsAcceptance(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	at := time.Now()
	invites := invitations.New(env.Unscoped, env.Bus, testhelper.Module[*memberships.Module](env), testhelper.Module[*organizations.Module](env), func() time.Time { return at }, perDay)
	accepting := markAccepted(t, env, invites, fixtures.InvitationAcmePendingID)
	require.NoError(t, accepting)

	reissued, err := invites.Invite(t.Context(), s, events.Actor{Kind: events.ActorUser}, invitations.InviteInput{
		Emails: []string{fixtures.InvitationAcmePendingEmail}, Role: memberrole.InvitedMember, InvitedBy: fixtures.OwnerJohnID,
	})

	require.NoError(t, err)
	require.NotEmpty(t, reissued.Issued)
	issued, token := reissued.Issued[0].Invitation, reissued.Issued[0].Token
	assert.NotEqual(t, int64(fixtures.InvitationAcmePendingID), issued.ID)
	assert.Nil(t, issued.AcceptedAt)
	accepted, err := env.Unscoped.Invitation.Get(t.Context(), fixtures.InvitationAcmePendingID)
	require.NoError(t, err)
	require.NotNil(t, accepted.AcceptedAt)
	assert.WithinDuration(t, at, *accepted.AcceptedAt, time.Microsecond)
	pending, err := invites.PendingInvitation(t.Context(), token)
	require.NoError(t, err)
	assert.Equal(t, issued.ID, pending.ID)
}

func TestAnAcceptedInvitationCannotBeRevoked(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	at := time.Now()
	invites := invitations.New(env.Unscoped, env.Bus, testhelper.Module[*memberships.Module](env), testhelper.Module[*organizations.Module](env), func() time.Time { return at }, perDay)
	accepting := markAccepted(t, env, invites, fixtures.InvitationAcmePendingID)
	require.NoError(t, accepting)

	err := invites.RevokeInvitation(t.Context(), s, events.Actor{Kind: events.ActorUser}, fixtures.InvitationAcmePendingID)

	require.ErrorIs(t, err, invitations.ErrInvitationNotFound)
	accepted, err := env.Unscoped.Invitation.Get(t.Context(), fixtures.InvitationAcmePendingID)
	require.NoError(t, err)
	require.NotNil(t, accepted.AcceptedAt)
	assert.WithinDuration(t, at, *accepted.AcceptedAt, time.Microsecond)
}

func TestInviteOwnsTokenHashAndExpiry(t *testing.T) {
	env := testhelper.Setup(t)
	invites := invitations.New(env.Unscoped, env.Bus, testhelper.Module[*memberships.Module](env), testhelper.Module[*organizations.Module](env), time.Now, perDay)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	actor := events.Actor{Kind: events.ActorUser}
	in := invitations.InviteInput{Emails: []string{"newbie@acme.test"}, Role: memberrole.InvitedAdmin, InvitedBy: fixtures.OwnerJohnID}

	t.Run("issues a random token stored only as its hash with a 7-day expiry", func(t *testing.T) {
		before := time.Now()
		invited, err := invites.Invite(ctx, s, actor, in)
		require.NoError(t, err)
		require.NotEmpty(t, invited.Issued)
		inv, token := invited.Issued[0].Invitation, invited.Issued[0].Token

		assert.Regexp(t, `^[A-Za-z0-9_-]+$`, token, "it travels in a link as it is")
		assert.Equal(t, credentials.HashSecret(token), inv.TokenHash)
		assert.Regexp(t, `^[0-9a-f]{64}$`, inv.TokenHash, "sha-256 hex")
		assert.NotContains(t, inv.TokenHash, token)
		assert.WithinDuration(t, before.Add(invitations.InviteTokenTTL), inv.ExpiresAt, 5*time.Second)
		assert.Equal(t, 7*24*time.Hour, invitations.InviteTokenTTL)

		pending, err := invites.PendingInvitation(ctx, token)
		require.NoError(t, err)
		assert.Equal(t, inv.ID, pending.ID)
	})

	t.Run("reissuing rotates the token and invalidates the old link", func(t *testing.T) {
		firstBatch, err := invites.Invite(ctx, s, actor, in)
		require.NoError(t, err)
		secondBatch, err := invites.Invite(ctx, s, actor, in)
		require.NoError(t, err)
		first, second := firstBatch.Issued[0], secondBatch.Issued[0]

		assert.Equal(t, first.Invitation.ID, second.Invitation.ID)
		assert.NotEqual(t, first.Token, second.Token)
		_, err = invites.PendingInvitation(ctx, first.Token)
		assert.ErrorIs(t, err, invitations.ErrInvitationLinkNotFound)
	})

	t.Run("reissues a fixture invitation without touching its neighbours", func(t *testing.T) {
		invited, err := invites.Invite(ctx, s, actor, invitations.InviteInput{Emails: []string{"invited@acme.test"}, Role: memberrole.InvitedMember, InvitedBy: fixtures.OwnerJohnID})
		require.NoError(t, err)
		_, err = invites.PendingInvitation(ctx, "inv_fixture_token_acme")
		require.ErrorIs(t, err, invitations.ErrInvitationLinkNotFound, "the fixture token was rotated away")
		_, err = invites.PendingInvitation(ctx, invited.Issued[0].Token)
		assert.NoError(t, err)
	})

	t.Run("an existing member is skipped and named", func(t *testing.T) {
		invited, err := invites.Invite(ctx, s, actor, invitations.InviteInput{Emails: []string{"  " + fixtures.OwnerJohnEmail + " "}, Role: memberrole.InvitedMember, InvitedBy: fixtures.OwnerJohnID})
		require.NoError(t, err)
		assert.Empty(t, invited.Issued)
		assert.Equal(t, []invitations.Skipped{{Email: fixtures.OwnerJohnEmail, Reason: invitations.SkipAlreadyMember}}, invited.Skipped)
	})

	t.Run("a blank email is refused on its index", func(t *testing.T) {
		_, err := invites.Invite(ctx, s, actor, invitations.InviteInput{Emails: []string{"a@acme.test", "   "}, Role: memberrole.InvitedMember, InvitedBy: fixtures.OwnerJohnID})
		require.ErrorIs(t, err, validation.ErrEmailRequired)
		field := fieldOf(t, err)
		assert.Equal(t, "emails[1]", field)
	})
}

func fieldOf(t *testing.T, err error) string {
	t.Helper()
	var refusal *validation.RefusalError
	require.ErrorAs(t, err, &refusal)
	return refusal.Field()
}

func TestAMixedBatchInvitesRenewsSkipsAndCountsOnce(t *testing.T) {
	env := testhelper.Setup(t)
	invites := invitations.New(env.Unscoped, env.Bus, testhelper.Module[*memberships.Module](env), testhelper.Module[*organizations.Module](env), time.Now, perDay)
	s := env.DB.Scoped(fixtures.AcmeID)
	actor := events.Actor{Kind: events.ActorUser}

	invited, err := invites.Invite(t.Context(), s, actor, invitations.InviteInput{
		Emails: []string{
			"Fresh@Acme.test", fixtures.InvitationAcmePendingEmail, fixtures.OwnerJohnEmail, " fresh@acme.test", "other@acme.test",
		},
		Role: memberrole.InvitedAdmin, InvitedBy: fixtures.OwnerJohnID,
	})

	require.NoError(t, err)
	addresses := make([]string, 0, len(invited.Issued))
	for _, issued := range invited.Issued {
		addresses = append(addresses, issued.Invitation.Email.String())
		assert.Equal(t, memberrole.InvitedAdmin, issued.Role)
		_, err := invites.PendingInvitation(t.Context(), issued.Token)
		require.NoError(t, err)
	}
	assert.Equal(t, []string{"fresh@acme.test", fixtures.InvitationAcmePendingEmail, "other@acme.test"}, addresses)
	assert.Equal(t, []invitations.Skipped{{Email: fixtures.OwnerJohnEmail, Reason: invitations.SkipAlreadyMember}}, invited.Skipped)
}

func TestAnInvalidAddressRefusesTheWholeBatch(t *testing.T) {
	env := testhelper.Setup(t)
	invites := invitations.New(env.Unscoped, env.Bus, testhelper.Module[*memberships.Module](env), testhelper.Module[*organizations.Module](env), time.Now, perDay)
	s := env.DB.Scoped(fixtures.AcmeID)

	_, err := invites.Invite(t.Context(), s, events.Actor{Kind: events.ActorUser}, invitations.InviteInput{
		Emails: []string{"ok@acme.test", "fine@acme.test", "not an address"}, Role: memberrole.InvitedMember, InvitedBy: fixtures.OwnerJohnID,
	})

	require.ErrorIs(t, err, validation.ErrEmailInvalid)
	field := fieldOf(t, err)
	assert.Equal(t, "emails[2]", field)
	pending, err := invites.PendingInvitations(t.Context(), s)
	require.NoError(t, err)
	addresses := lo.Map(pending, func(w invitations.WorkspaceInvitation, _ int) string { return w.Invitation.Email.String() })
	assert.NotContains(t, addresses, "ok@acme.test", "nothing was invited")
}

func TestTheDailyLimitRefusesAWholeBatchAtItsEdge(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	actor := events.Actor{Kind: events.ActorUser}
	now := time.Now()
	// Acme has issued nothing today (its fixture InvitedAddress is two days old): three are allowed, none more.
	invites := invitations.New(env.Unscoped, env.Bus, testhelper.Module[*memberships.Module](env), testhelper.Module[*organizations.Module](env), func() time.Time { return now }, 3)
	invite := func(emails ...string) (invitations.Invited, error) {
		return invites.Invite(t.Context(), s, actor, invitations.InviteInput{Emails: emails, Role: memberrole.InvitedMember, InvitedBy: fixtures.OwnerJohnID})
	}

	_, err := invite("a1@acme.test", "a2@acme.test", "a3@acme.test", "a4@acme.test")
	require.ErrorIs(t, err, invitations.ErrInvitationLimit)
	assert.Contains(t, validation.Message(err), "3 more", "it says how many remain")
	_, err = invite("a1@acme.test", "a2@acme.test")
	require.NoError(t, err, "a refused batch invited nobody")
	_, err = invite("b1@acme.test", "b2@acme.test")
	require.ErrorIs(t, err, invitations.ErrInvitationLimit)
	assert.Contains(t, validation.Message(err), "1 more")
	_, err = invite("b1@acme.test")
	require.NoError(t, err, "the last one fits")

	t.Run("a day later the Invitations no longer count", func(t *testing.T) {
		later := invitations.New(env.Unscoped, env.Bus, testhelper.Module[*memberships.Module](env), testhelper.Module[*organizations.Module](env), func() time.Time { return now.Add(25 * time.Hour) }, 1)
		_, err := later.Invite(t.Context(), s, actor, invitations.InviteInput{Emails: []string{"c1@acme.test"}, Role: memberrole.InvitedMember, InvitedBy: fixtures.OwnerJohnID})
		require.NoError(t, err)
	})
}

func TestResendRenewsAPendingInvitationAndCountsAgainstTheLimit(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	actor := events.Actor{Kind: events.ActorUser}
	invites := invitations.New(env.Unscoped, env.Bus, testhelper.Module[*memberships.Module](env), testhelper.Module[*organizations.Module](env), time.Now, perDay)
	first, err := invites.Invite(t.Context(), s, actor, invitations.InviteInput{Emails: []string{"resend@acme.test"}, Role: memberrole.InvitedAdmin, InvitedBy: fixtures.OwnerJohnID})
	require.NoError(t, err)
	old := first.Issued[0]

	renewed, err := invites.Resend(t.Context(), s, actor, invitations.ResendInput{ID: old.Invitation.ID, InvitedBy: fixtures.OwnerJohnID})

	require.NoError(t, err)
	assert.Equal(t, old.Invitation.ID, renewed.Invitation.ID)
	assert.Equal(t, memberrole.InvitedAdmin, renewed.Role, "the Role it was invited with")
	assert.NotEqual(t, old.Token, renewed.Token)
	_, err = invites.PendingInvitation(t.Context(), old.Token)
	require.ErrorIs(t, err, invitations.ErrInvitationLinkNotFound, "the old link ended")
	_, err = invites.PendingInvitation(t.Context(), renewed.Token)
	require.NoError(t, err)

	t.Run("an Invitation that is not pending is not found", func(t *testing.T) {
		_, err := invites.Resend(t.Context(), s, actor, invitations.ResendInput{ID: 999999, InvitedBy: fixtures.OwnerJohnID})
		require.ErrorIs(t, err, invitations.ErrInvitationNotFound)
	})

	t.Run("past the limit it is refused", func(t *testing.T) {
		// The create and the renewal above are two issues of the day.
		full := invitations.New(env.Unscoped, env.Bus, testhelper.Module[*memberships.Module](env), testhelper.Module[*organizations.Module](env), time.Now, 2)
		_, err = full.Resend(t.Context(), s, actor, invitations.ResendInput{ID: old.Invitation.ID, InvitedBy: fixtures.OwnerJohnID})
		require.ErrorIs(t, err, invitations.ErrInvitationLimit)
	})
}

func TestADeactivatedMembersAddressIsSkippedAndNamed(t *testing.T) {
	env := testhelper.Setup(t)
	invites := invitations.New(env.Unscoped, env.Bus, testhelper.Module[*memberships.Module](env), testhelper.Module[*organizations.Module](env), time.Now, perDay)
	s := env.DB.Scoped(fixtures.InitechID)

	invited, err := invites.Invite(t.Context(), s, events.Actor{Kind: events.ActorUser}, invitations.InviteInput{
		Emails: []string{fixtures.InitechLapsedLouEmail, fixtures.InitechOwnerOlgaEmail, "fresh@initech.test"}, Role: memberrole.InvitedMember, InvitedBy: fixtures.InitechOwnerOlgaID,
	})

	require.NoError(t, err, "a Deactivated member's address does not refuse the batch")
	assert.Equal(t, []invitations.Skipped{
		{Email: fixtures.InitechLapsedLouEmail, Reason: invitations.SkipDeactivatedMember},
		{Email: fixtures.InitechOwnerOlgaEmail, Reason: invitations.SkipAlreadyMember},
	}, invited.Skipped)
	addresses := lo.Map(invited.Issued, func(issued invitations.Issued, _ int) string { return issued.Invitation.Email.String() })
	assert.Equal(t, []string{"fresh@initech.test"}, addresses)
}
