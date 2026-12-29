package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

func setRoleOf(t *testing.T, c *siteapi.Client, membership int64, role siteapi.SiteMembershipRole) {
	t.Helper()
	// test writes: the Role change is the operation under test of every caller
	_, err := c.SiteMembershipsUpdate(t.Context(), &siteapi.SiteUpdateMembershipInput{Role: role},
		siteapi.SiteMembershipsUpdateParams{WorkspaceID: acmeID, MembershipID: idStr(membership)})
	require.NoError(t, err)
}

func lookUpInvitation(t *testing.T, env *testhelper.TestEnv, token string) error {
	t.Helper()
	_, err := env.SiteAnonymous(t).SitePublicInvitationsLookup(t.Context(), siteapi.SitePublicInvitationsLookupParams{Token: token})
	return err
}

func lookUpJoinLink(t *testing.T, env *testhelper.TestEnv, token string) error {
	t.Helper()
	_, err := env.SiteAnonymous(t).SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: token})
	return err
}

// An Invitation and a Join link admit people only while their author may still invite (ADR 0354):
// however Alice, an admin of Acme, loses the right, what she handed out stops working at once, by
// the system, and what John sent stays.
func TestAMemberWhoMayNoLongerInviteEndsTheInvitationsAndTheJoinLinkTheyMade(t *testing.T) {
	for name, lose := range map[string]func(t *testing.T, env *testhelper.TestEnv, owner *siteapi.Client){
		"deactivated": func(t *testing.T, _ *testhelper.TestEnv, owner *siteapi.Client) {
			t.Helper()
			deactivate(t, owner, membershipOf(t, owner, fixtures.AdminAliceEmail))
		},
		"made a member": func(t *testing.T, _ *testhelper.TestEnv, owner *siteapi.Client) {
			t.Helper()
			setRoleOf(t, owner, fixtures.AcmeAdminMembershipID, siteapi.SiteMembershipRoleMember)
		},
		"left": func(t *testing.T, env *testhelper.TestEnv, _ *siteapi.Client) {
			t.Helper()
			alice := env.SiteActor(t, fixtures.AdminAliceEmail)
			// test writes: Leaving is the operation under test
			err := alice.SiteWorkspacesDeleteMembership(t.Context(), siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: acmeID})
			require.NoError(t, err)
		},
		"deleted their account": func(t *testing.T, env *testhelper.TestEnv, _ *siteapi.Client) {
			t.Helper()
			err := deleteUser(t, env, env.SiteActor(t, fixtures.AdminAliceEmail), &deleteUserInput{
				Email: fixtures.AdminAliceEmail, CurrentPassword: siteapi.NewOptString(fixtures.AdminAlicePassword),
			})
			require.NoError(t, err)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := ownerClient(t, env)
			err := lookUpInvitation(t, env, fixtures.InvitationSentByAliceToken)
			require.NoError(t, err, "Alice's Invitation works while she may invite")

			lose(t, env, owner)

			err = lookUpInvitation(t, env, fixtures.InvitationSentByAliceToken)
			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			err = lookUpJoinLink(t, env, fixtures.JoinLinkAcmeToken)
			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			err = lookUpInvitation(t, env, fixtures.InvitationAcmeNewcomerToken)
			require.NoError(t, err, "John's Invitation stays")
			revoked := env.AuditEntries(t, testhelper.Key(acmeID), auditaction.InvitationRevoke)
			assert.Contains(t, auditTargetIDs(revoked), testhelper.ID(fixtures.InvitationSentByAliceID))
			assert.Equal(t, []string{events.ActorSystem}, lo.Uniq(actorKindsOf(revoked)), "the system ends the Invitation")
			unlinked := env.AuditEntries(t, testhelper.Key(acmeID), auditaction.JoinLinkRevoke)
			assert.Equal(t, []string{events.ActorSystem}, actorKindsOf(unlinked), "the system ends the link")
		})
	}
}

// A pending Invitation to a member ends when their Role is lowered or their Membership goes (ADR
// 0354): Alice, an admin of Acme, cannot take back by its link what an Owner took away.
func TestAnInvitationToAMemberEndsWithTheRoleOrTheMembership(t *testing.T) {
	for name, lose := range map[string]func(t *testing.T, env *testhelper.TestEnv, owner *siteapi.Client){
		"made a member": func(t *testing.T, _ *testhelper.TestEnv, owner *siteapi.Client) {
			t.Helper()
			setRoleOf(t, owner, fixtures.AcmeAdminMembershipID, siteapi.SiteMembershipRoleMember)
		},
		"deactivated": func(t *testing.T, _ *testhelper.TestEnv, owner *siteapi.Client) {
			t.Helper()
			deactivate(t, owner, membershipOf(t, owner, fixtures.AdminAliceEmail))
		},
		"left": func(t *testing.T, env *testhelper.TestEnv, _ *siteapi.Client) {
			t.Helper()
			// test writes: Leaving is the operation under test
			err := env.SiteActor(t, fixtures.AdminAliceEmail).SiteWorkspacesDeleteMembership(t.Context(), siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: acmeID})
			require.NoError(t, err)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := ownerClient(t, env)
			err := lookUpInvitation(t, env, fixtures.InvitationAcmeAliceMemberToken)
			require.NoError(t, err, "the Invitation to Alice works before the change")

			lose(t, env, owner)

			err = lookUpInvitation(t, env, fixtures.InvitationAcmeAliceMemberToken)
			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			err = lookUpInvitation(t, env, fixtures.InvitationAcmeMaryAdminToken)
			require.NoError(t, err, "the Invitation to another member stays")
			revoked := env.AuditEntries(t, testhelper.Key(acmeID), auditaction.InvitationRevoke)
			assert.Contains(t, auditTargetIDs(revoked), testhelper.ID(fixtures.InvitationAcmeAliceMemberID))
		})
	}
}

// A Role change that keeps the right to invite ends nothing.
func TestARoleThatMayStillInviteKeepsTheInvitationsAndTheJoinLink(t *testing.T) {
	env := testhelper.Setup(t)

	setRoleOf(t, ownerClient(t, env), fixtures.AcmeAdminMembershipID, siteapi.SiteMembershipRoleOwner)

	err := lookUpInvitation(t, env, fixtures.InvitationSentByAliceToken)
	require.NoError(t, err)
	err = lookUpJoinLink(t, env, fixtures.JoinLinkAcmeToken)
	require.NoError(t, err)
}

// Whoever resends an Invitation holds its new link, so it becomes theirs: it outlives the first
// sender's right to invite.
func TestAResentInvitationIsTheOneWhoResentIts(t *testing.T) {
	env := testhelper.Setup(t)
	owner := ownerClient(t, env)
	// test writes: the resend by another manager is the operation under test
	resent, err := owner.SiteInvitationsResend(t.Context(), siteapi.SiteInvitationsResendParams{WorkspaceID: acmeID, InvitationID: idStr(fixtures.InvitationSentByAliceID)})
	require.NoError(t, err)

	deactivate(t, owner, membershipOf(t, owner, fixtures.AdminAliceEmail))

	left, err := owner.SiteInvitationsList(t.Context(), siteapi.SiteInvitationsListParams{WorkspaceID: acmeID})
	require.NoError(t, err)
	inviters := map[siteapi.EntityID]string{}
	for _, inv := range left {
		inviters[inv.ID] = inv.InvitedByEmail.Value
	}
	assert.Equal(t, fixtures.OwnerJohnEmail, inviters[resent.Resource.ID])
}
