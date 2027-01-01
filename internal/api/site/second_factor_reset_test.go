package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/passkey"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

func passkeysOf(t *testing.T, env *testhelper.TestEnv, userID int64) []int64 {
	t.Helper()
	ids, err := env.Unscoped.Passkey.Query().Where(passkey.UserID(userID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// The reset ends the member's sessions, not the acting one, and is recorded in every Workspace of the member.
func TestSecondFactorResetRemovesAMembersFactorAndEndsTheirSessions(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.ResetOwnerOlgaEmail)
	params := siteapi.SiteMembershipsResetSecondFactorParams{
		WorkspaceID: eid(fixtures.OllivandersID), MembershipID: eid(fixtures.OllivandersReeseMembershipID),
	}

	err := olga.SiteMembershipsResetSecondFactor(t.Context(), params)

	require.NoError(t, err)
	factor := signinFactorOf(t, env, fixtures.SecondFactorReeseID)
	assert.Equal(t, secondfactors.Status{}, factor)
	codes := storedRecoveryCodeHashes(t, env, fixtures.SecondFactorReeseID)
	assert.Empty(t, codes)
	reese := env.User(t, fixtures.SecondFactorReeseID)
	assert.Equal(t, int64(1), reese.SessionEpoch, "the member's sessions end")
	acting := env.User(t, fixtures.ResetOwnerOlgaID)
	assert.Equal(t, int64(0), acting.SessionEpoch, "the acting session continues")
	recipients := testhelper.MailRecipients(env.SystemMail.Messages())
	assert.Equal(t, []string{fixtures.SecondFactorReeseEmail}, recipients)
	assertSigninAudited(t, env, signinAudit{fixtures.OllivandersID, auditaction.UserSecondFactorReset, fixtures.SecondFactorReeseID, "Olga"})
	assertSigninAudited(t, env, signinAudit{fixtures.GringottsID, auditaction.UserSecondFactorReset, fixtures.SecondFactorReeseID, "Olga"})
}

func TestSecondFactorResetByAnAdmin(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.ResetAdminAbeEmail)
	params := siteapi.SiteMembershipsResetSecondFactorParams{
		WorkspaceID: eid(fixtures.OllivandersID), MembershipID: eid(fixtures.OllivandersReeseMembershipID),
	}

	err := abe.SiteMembershipsResetSecondFactor(t.Context(), params)

	require.NoError(t, err)
	factor := signinFactorOf(t, env, fixtures.SecondFactorReeseID)
	assert.Equal(t, secondfactors.Status{}, factor)
}

// With the row gone the member's old Passkey is an unknown one, which signs nobody in
// (TestPasskeyLoginRefusals).
func TestSecondFactorResetRemovesAMembersPasskeys(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteMembershipsResetSecondFactorParams{
		WorkspaceID: eid(fixtures.GlobexID), MembershipID: eid(fixtures.GlobexPatMembershipID),
	}

	err := jane.SiteMembershipsResetSecondFactor(t.Context(), params)

	require.NoError(t, err)
	left := passkeysOf(t, env, fixtures.PasskeyPatID)
	assert.Empty(t, left)
	pat := env.User(t, fixtures.PasskeyPatID)
	assert.Equal(t, int64(1), pat.SessionEpoch, "the member's sessions end")
	assertSigninAudited(t, env, signinAudit{fixtures.GlobexID, auditaction.UserSecondFactorReset, fixtures.PasskeyPatID, "Jane"})
}

// A member who belongs to a Workspace where the caller may not reset their Second factor is
// refused on the member, in words that name no Workspace (ADR 0177).
func TestSecondFactorResetOfAMemberOfAnotherWorkspaceIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteMembershipsResetSecondFactorParams{
		WorkspaceID: eid(fixtures.GlobexID), MembershipID: eid(fixtures.GlobexSamMembershipID),
	}

	err := jane.SiteMembershipsResetSecondFactor(t.Context(), params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, siteapi.SiteErrorFields{
		"member": "this member also belongs to other workspaces where you may not reset their second factor: " +
			"ask an owner there or the administrator of this Sphericon instance",
	}, refused.Fields)
	factor := signinFactorOf(t, env, fixtures.SecondFactorSamID)
	assert.Equal(t, samActive, factor)
	assert.Empty(t, env.SystemMail.Messages())
}

// A refused reset leaves the target's Second factor, Passkeys and sessions as they were.
func TestSecondFactorResetRefusals(t *testing.T) {
	env := testhelper.Setup(t)
	for name, refusal := range map[string]struct {
		email                     string
		workspaceID, membershipID int64
		targetID                  int64
		status                    int
	}{
		"by a Member": {
			fixtures.MemberMaryEmail, fixtures.GlobexID, fixtures.GlobexSamMembershipID, fixtures.SecondFactorSamID, http.StatusForbidden,
		},
		"by a Member, of a member with a Passkey": {
			fixtures.MemberMaryEmail, fixtures.GlobexID, fixtures.GlobexPatMembershipID, fixtures.PasskeyPatID, http.StatusForbidden,
		},
		"of an Owner by an Admin": {
			fixtures.OwnedAbeEmail, fixtures.DomOwnedReeseElsewhereID, fixtures.OwnedReeseElsewhereMembershipID, fixtures.OwnedReeseID,
			http.StatusForbidden,
		},
		"of another Workspace's Membership": {
			fixtures.OwnerJohnEmail, fixtures.AcmeID, fixtures.GlobexSamMembershipID, fixtures.SecondFactorSamID, http.StatusNotFound,
		},
		"of oneself": {
			fixtures.EnrolledOwnerNoraEmail, fixtures.EnrolledID, fixtures.EnrolledNoraMembershipID, fixtures.EnrolledOwnerNoraID,
			http.StatusBadRequest,
		},
		"of a member without one": {
			fixtures.ResetOwnerOlgaEmail, fixtures.OllivandersID, fixtures.OllivandersAbeMembershipID, fixtures.ResetAdminAbeID,
			http.StatusConflict,
		},
	} {
		t.Run(name, func(t *testing.T) {
			factorBefore := signinFactorOf(t, env, refusal.targetID)
			passkeysBefore := passkeysOf(t, env, refusal.targetID)
			epochBefore := env.User(t, refusal.targetID).SessionEpoch
			params := siteapi.SiteMembershipsResetSecondFactorParams{
				WorkspaceID: eid(refusal.workspaceID), MembershipID: eid(refusal.membershipID),
			}

			err := env.SiteActor(t, refusal.email).SiteMembershipsResetSecondFactor(t.Context(), params)

			testhelper.SiteRefusal(t, err, refusal.status)
			factor := signinFactorOf(t, env, refusal.targetID)
			assert.Equal(t, factorBefore, factor)
			passkeys := passkeysOf(t, env, refusal.targetID)
			assert.Equal(t, passkeysBefore, passkeys)
			target := env.User(t, refusal.targetID)
			assert.Equal(t, epochBefore, target.SessionEpoch, "the target's sessions go on")
			assert.Empty(t, env.SystemMail.Messages())
		})
	}
}
