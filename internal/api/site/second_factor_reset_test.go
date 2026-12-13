package site_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/passkey"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func resetSecondFactor(t *testing.T, env *testhelper.TestEnv, email string, workspaceID siteapi.EntityId, membershipID int64) error {
	t.Helper()
	return env.SiteActor(t, email).SiteMembershipsResetSecondFactor(t.Context(),
		siteapi.SiteMembershipsResetSecondFactorParams{WorkspaceId: workspaceID, ID: idStr(membershipID)})
}

func TestOwnerResetsAMembersSecondFactorAndEndsTheirSessions(t *testing.T) {
	env := testhelper.Setup(t)
	reese := env.SiteToken(t, fixtures.SecondFactorReeseEmail, nil)
	olga := env.SiteToken(t, fixtures.ResetOwnerOlgaEmail, nil)

	res := sendWithSession(t, env, http.MethodPost, fmt.Sprintf("/site/workspaces/%d/memberships/%s/reset-second-factor", fixtures.OllivandersID, testhelper.ID(fixtures.OllivandersReeseMembershipID)), olga, "")
	require.Equal(t, http.StatusNoContent, res.Code)

	reissuedToken := reissued(t, res)
	assert.Empty(t, reissuedToken, "the acting session belongs to someone else: nothing to reissue")
	olgaStatus := workspacesStatus(t, env, olga)
	assert.Equal(t, http.StatusOK, olgaStatus, "the acting session continues")
	reeseStatus := workspacesStatus(t, env, reese)
	assert.Equal(t, http.StatusUnauthorized, reeseStatus, "the member's sessions end")
	st, err := testhelper.Module[*secondfactors.Module](env).Status(t.Context(), fixtures.SecondFactorReeseID)
	require.NoError(t, err)
	assert.False(t, st.Enabled)
	assert.Zero(t, st.RecoveryCodesRemaining)

	for _, ws := range []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.OllivandersID), testhelper.EID[siteapi.EntityId](fixtures.GringottsID)} {
		got := entriesNamed(t, env, fixtures.ResetOwnerOlgaEmail, ws, events.ActionUserSecondFactorReset)
		targets := auditTargetIDs(got)
		require.Equal(t, []string{testhelper.ID(fixtures.SecondFactorReeseID)}, targets, "recorded in every Workspace of the member")
		assert.Equal(t, "Olga", got[0].Actor.Name.Value)
		assert.Equal(t, "user", got[0].Target.Type)
	}
	sent := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(sent)
	assert.Equal(t, []string{fixtures.SecondFactorReeseEmail}, recipients)
}

func TestAdminResetsAMembersSecondFactor(t *testing.T) {
	env := testhelper.Setup(t)

	err := resetSecondFactor(t, env, fixtures.ResetAdminAbeEmail, testhelper.EID[siteapi.EntityId](fixtures.OllivandersID), fixtures.OllivandersReeseMembershipID)

	require.NoError(t, err)
}

// A member who belongs to a Workspace where the caller may not reset their Second factor is
// refused on the member, in words that name no Workspace (ADR 0177).
func TestSecondFactorResetOfAMemberOfAnotherWorkspaceIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	err := resetSecondFactor(t, env, fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.GlobexSamMembershipID)

	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	detail := testhelper.FieldDetails(problem.Errors)["/member"]
	require.Equal(t, []string{"this member also belongs to other workspaces where you may not reset their second factor: " +
		"ask an owner there or the administrator of this Sphericon instance"}, detail)
	assert.NotContains(t, detail[0], fixtures.UmbrellaName)
	st, err := testhelper.Module[*secondfactors.Module](env).Status(t.Context(), fixtures.SecondFactorSamID)
	require.NoError(t, err)
	assert.True(t, st.Enabled)
	assert.Empty(t, env.SystemMail.Messages())
}

func TestMemberCannotResetASecondFactor(t *testing.T) {
	env := testhelper.Setup(t)

	err := resetSecondFactor(t, env, fixtures.MemberMaryEmail, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.GlobexSamMembershipID)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	st, err := testhelper.Module[*secondfactors.Module](env).Status(t.Context(), fixtures.SecondFactorSamID)
	require.NoError(t, err)
	assert.True(t, st.Enabled)
}

func TestSecondFactorResetNeedsAMembershipInTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)

	err := resetSecondFactor(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), fixtures.GlobexSamMembershipID)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestAdminCannotResetAnOwnersSecondFactor(t *testing.T) {
	env := testhelper.Setup(t)
	env.Feed(t, func(tx *ent.Client) error {
		return testhelper.UnscopedOf(tx).Membership.UpdateOneID(fixtures.GlobexMaryMembershipID).SetRole(membership.RoleAdmin).Exec(t.Context())
	})

	err := resetSecondFactor(t, env, fixtures.MemberMaryEmail, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.GlobexOwnerMembershipID)

	problem := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, siteapi.ProblemCodePermissionRequired, problem.Code)
}

func TestSecondFactorResetRefusesOneselfAndAMemberWithoutAFactor(t *testing.T) {
	env := testhelper.Setup(t)

	self := resetSecondFactor(t, env, fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.GlobexOwnerMembershipID)
	none := resetSecondFactor(t, env, fixtures.ResetOwnerOlgaEmail, testhelper.EID[siteapi.EntityId](fixtures.OllivandersID), fixtures.OllivandersAbeMembershipID)

	testhelper.SiteRefusal(t, self, http.StatusBadRequest)
	testhelper.SiteRefusal(t, none, http.StatusConflict)
}

func passkeysOf(t *testing.T, env *testhelper.TestEnv, userID int64) []int64 {
	t.Helper()
	ids, err := env.DB.Passkey.Query().Where(passkey.UserID(userID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

func TestResetRemovesAMembersPasskeysAndKeepsItsAuditEntry(t *testing.T) {
	env := testhelper.Setup(t)
	pat := patSession(t, env)
	held := passkeysOf(t, env, fixtures.PasskeyPatID)
	require.Equal(t, []int64{fixtures.PasskeyPatLaptopID}, held)

	err := resetSecondFactor(t, env, fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.GlobexPatMembershipID)

	require.NoError(t, err)
	left := passkeysOf(t, env, fixtures.PasskeyPatID)
	assert.Empty(t, left)
	patStatus := workspacesStatus(t, env, pat)
	assert.Equal(t, http.StatusUnauthorized, patStatus, "the member's sessions end")
	got := entriesNamed(t, env, fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), events.ActionUserSecondFactorReset)
	targets := auditTargetIDs(got)
	require.Equal(t, []string{testhelper.ID(fixtures.PasskeyPatID)}, targets)
	assert.Equal(t, "user", got[0].Target.Type)
}

func TestAMemberWhoseSecondFactorWasResetCannotLogInWithTheirOldPasskey(t *testing.T) {
	env := testhelper.Setup(t)
	options, ceremony := beginLogin(t, env)
	assertion := env.FixturePasskey(t).Assert(options)

	resetErr := resetSecondFactor(t, env, fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.GlobexPatMembershipID)
	require.NoError(t, resetErr)

	rec := finishLogin(t, env, ceremony, assertion)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Nil(t, sessionCookie(rec.Result()))
}
