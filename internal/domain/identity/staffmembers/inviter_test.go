package staffmembers_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffpermission"
)

// A pending Staff invitation lasts only while its author may issue it: it ends when they are
// disabled or lose a permission it takes, and it is the one's who reissued it last.
func TestAStaffInvitationEndsWhenItsAuthorMayNoLongerIssueIt(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutSystemSender())
	module := testhelper.Module[*staffmembers.Module](env)
	sessionOf := func(email string) *staffmembers.AuthenticatedSession {
		session, err := module.Sessions().Verify(t.Context(), env.StaffSessionFor(t, email).Value)
		require.NoError(t, err)
		return session
	}
	admin := sessionOf(fixtures.StaffEnrolledEmail)
	author := int64(fixtures.StaffInvitationManagerID)
	for _, permission := range []staffpermission.Permission{staffpermission.StaffGrantsGrant, staffpermission.JobsRead} {
		require.NoError(t, module.Grant(t.Context(), admin, staffmembers.GrantChange{MemberID: author, Permission: permission}))
	}
	invite := func(email string, permissions ...staffpermission.Permission) int64 {
		issued, err := module.IssueInvitation(t.Context(), sessionOf(fixtures.StaffInvitationManagerEmail), staffmembers.InvitationInput{Email: email, Permissions: permissions})
		require.NoError(t, err)
		return issued.Invitation.ID
	}
	plain := invite("plain@example.test")
	granting := invite("granting@example.test", staffpermission.JobsRead)
	reissued := invite("reissued@example.test")
	pending := func() []int64 {
		rows, err := module.ListInvitations(t.Context())
		require.NoError(t, err)
		ids := lo.Map(rows, func(row *ent.StaffInvitation, _ int) int64 { return row.ID })
		return lo.Intersect(ids, []int64{plain, granting, reissued})
	}
	_, err := module.ReissueInvitation(t.Context(), admin, reissued)
	require.NoError(t, err)

	require.NoError(t, module.Revoke(t.Context(), admin, staffmembers.GrantChange{MemberID: author, Permission: staffpermission.JobsRead}))
	afterRevoke := pending()
	require.NoError(t, module.Disable(t.Context(), admin, author))
	afterDisable := pending()

	assert.ElementsMatch(t, []int64{plain, reissued}, afterRevoke)
	assert.Equal(t, []int64{reissued}, afterDisable)
}
