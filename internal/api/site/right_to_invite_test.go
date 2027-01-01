package site_test

import (
	"context"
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

// An Invitation and a Join link admit people only while their author may still invite, and a pending Invitation to
// a member ends when their Role is lowered or their Membership goes, so they cannot take back by its link what an
// Owner took away (ADR 0354). Alice, an admin of Acme, sent one Invitation, is invited by another and made the Join
// link; John sent the rest.

// aliceLosesTheRight is every way Alice loses the right to invite, each by its one request, and the Invitations that
// end with it. User deletion leaves the one sent to her address: it takes no Role away, and the address may sign up
// again.
var aliceLosesTheRight = map[string]struct {
	lose func(ctx context.Context, john, alice *siteapi.Client) error
	ends []int64
}{
	"deactivated": {func(ctx context.Context, john, _ *siteapi.Client) error {
		// test writes: the Deactivation is the operation under test
		_, err := john.SiteMembershipsDeactivate(ctx, siteapi.SiteMembershipsDeactivateParams{WorkspaceID: eid(fixtures.AcmeID), MembershipID: eid(fixtures.AcmeAdminMembershipID)})
		return err
	}, []int64{fixtures.InvitationSentByAliceID, fixtures.InvitationAcmeAliceMemberID}},
	"made a member": {func(ctx context.Context, john, _ *siteapi.Client) error {
		// test writes: the change of Role is the operation under test
		_, err := john.SiteMembershipsUpdate(ctx, &siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleMember},
			siteapi.SiteMembershipsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), MembershipID: eid(fixtures.AcmeAdminMembershipID)})
		return err
	}, []int64{fixtures.InvitationSentByAliceID, fixtures.InvitationAcmeAliceMemberID}},
	"left": {func(ctx context.Context, _, alice *siteapi.Client) error {
		// test writes: Leaving is the operation under test
		return alice.SiteWorkspacesDeleteMembership(ctx, siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: eid(fixtures.AcmeID)})
	}, []int64{fixtures.InvitationSentByAliceID, fixtures.InvitationAcmeAliceMemberID}},
	"deleted their account": {func(ctx context.Context, _, alice *siteapi.Client) error {
		// test writes: User deletion is the operation under test
		_, err := alice.SiteUserDeleteMe(ctx)
		return err
	}, []int64{fixtures.InvitationSentByAliceID}},
}

// The system ends what Alice handed out and what she was handed; what John sent to others stays.
func TestAMemberWhoMayNoLongerInviteEndsTheInvitationsAndTheJoinLinkTheyMade(t *testing.T) {
	for name, tc := range aliceLosesTheRight {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			alice := env.SiteActorProven(t, fixtures.AdminAliceEmail)
			before := pendingInvitationsOf(t, env, fixtures.AcmeOrganizationID)

			err := tc.lose(t.Context(), john, alice)

			require.NoError(t, err)
			after := pendingInvitationsOf(t, env, fixtures.AcmeOrganizationID)
			assert.Equal(t, lo.Without(before, tc.ends...), after)
			link := joinLinkOf(t, env, fixtures.AcmeID)
			assert.Nil(t, link)
			ended := lo.SliceToMap(tc.ends, func(id int64) (string, string) { return testhelper.ID(id), events.ActorSystem })
			revocations := env.AuditEntries(t, fixtures.AcmeID, auditaction.InvitationRevoke)
			revoked := lo.SliceToMap(revocations, func(e *events.AuditEntry) (string, string) { return e.TargetID, e.Actor.Kind })
			assert.Equal(t, ended, revoked)
			unlinked := env.AuditEntries(t, fixtures.AcmeID, auditaction.JoinLinkRevoke)
			kinds := actorKindsOf(unlinked)
			assert.Equal(t, []string{events.ActorSystem}, kinds)
		})
	}
}

// A Role change that keeps the right to invite ends nothing.
func TestARoleThatMayStillInviteKeepsTheInvitationsAndTheJoinLink(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteMembershipsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), MembershipID: eid(fixtures.AcmeAdminMembershipID)}
	form := &siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleOwner}
	before := pendingInvitationsOf(t, env, fixtures.AcmeOrganizationID)

	_, err := john.SiteMembershipsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	after := pendingInvitationsOf(t, env, fixtures.AcmeOrganizationID)
	assert.Equal(t, before, after)
	link := joinLinkOf(t, env, fixtures.AcmeID)
	assert.NotNil(t, link)
}

// Whoever resends an Invitation holds its new link, so it becomes theirs: it outlives the first
// sender's right to invite.
func TestSiteInvitationsResendMakesTheInvitationTheSenders(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteInvitationsResendParams{WorkspaceID: eid(fixtures.AcmeID), InvitationID: eid(fixtures.InvitationSentByAliceID)}

	resent, err := john.SiteInvitationsResend(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilString(fixtures.OwnerJohnEmail), resent.Resource.InvitedByEmail)
	stored := storedInvitation(t, env, fixtures.InvitationSentByAliceID)
	assert.Equal(t, new(int64(fixtures.OwnerJohnID)), stored.InvitedBy)
}
