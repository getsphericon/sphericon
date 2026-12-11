package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// diffOf is the entry's diff as JSON text.
func diffOf(t *testing.T, e siteapi.AuditEntryResource) string {
	t.Helper()
	diff, err := json.Marshal(e.Diff.Value)
	require.NoError(t, err)
	return string(diff)
}

// entriesInMarysWorkspaces are the entries of one action in the logs of Acme and Globex,
// the two Workspaces Mary belongs to, read by each one's Owner.
func entriesInMarysWorkspaces(t *testing.T, env *testhelper.TestEnv, action string) (acme, globex []siteapi.AuditEntryResource) {
	t.Helper()
	return entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), action),
		entriesNamed(t, env, fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), action)
}

func TestAuditProviderLoginNamesTheProviderInEachOfTheUsersWorkspaces(t *testing.T) {
	env, fake := signinEnv(t)
	signedIn(t, env, fake, mary)

	acme, globex := entriesInMarysWorkspaces(t, env, events.ActionUserLogin)

	acmeTargets := auditTargetIDs(acme)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, acmeTargets)
	globexTargets := auditTargetIDs(globex)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, globexTargets)
	for _, e := range []siteapi.AuditEntryResource{acme[0], globex[0]} {
		assert.Equal(t, siteapi.AuditActorKindUser, e.Actor.Kind)
		assert.Equal(t, "Mary", e.Actor.Name.Value)
		diff := diffOf(t, e)
		assert.JSONEq(t, `{"method":"google"}`, diff)
		assert.NotContains(t, diff, fixtures.MaryGoogleIdentitySubject, "the raw subject is never recorded")
	}
}

func TestAuditPasswordLoginNamesThePasswordAsTheMethod(t *testing.T) {
	env := testhelper.Setup(t)
	status := loginStatus(t, env, fixtures.MemberMaryEmail, fixtures.MemberMaryPassword)
	require.Equal(t, http.StatusOK, status)

	acme, _ := entriesInMarysWorkspaces(t, env, events.ActionUserLogin)

	acmeTargets := auditTargetIDs(acme)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, acmeTargets)
	diff := diffOf(t, acme[0])
	assert.JSONEq(t, `{"method":"password"}`, diff)
}

func TestAuditProviderLoginBehindASecondFactorIsRecordedWithTheProvider(t *testing.T) {
	env, fake, clock := signinEnvOnClock(t)
	resp := signInWith(t, fake, env.NewRedirectBrowser(t), samIdentity, "")
	challenge := challengeOf(t, resp)
	before := entriesNamed(t, env, fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), events.ActionUserLogin)
	require.Empty(t, before, "the challenge alone is not a login")

	response := secondStepStatus(t, env, challenge, samTOTP(t, clock))
	require.Equal(t, http.StatusOK, response.Code)

	got := entriesNamed(t, env, fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), events.ActionUserLogin)
	gotTargets := auditTargetIDs(got)
	require.Equal(t, []string{testhelper.ID(fixtures.SecondFactorSamID)}, gotTargets)
	diff := diffOf(t, got[0])
	assert.JSONEq(t, `{"method":"google"}`, diff)
}

func TestAuditLinkAndUnlinkNameTheProviderInEachOfTheUsersWorkspaces(t *testing.T) {
	env, fake := signinEnv(t)
	b := signedIn(t, env, fake, mary)

	link(t, fake, b, maryAtWork, fixtures.MemberMaryPassword)

	acme, globex := entriesInMarysWorkspaces(t, env, events.ActionUserIdentityLink)
	acmeTargets := auditTargetIDs(acme)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, acmeTargets)
	globexTargets := auditTargetIDs(globex)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, globexTargets)
	for _, e := range []siteapi.AuditEntryResource{acme[0], globex[0]} {
		assert.Equal(t, "Mary", e.Actor.Name.Value)
		diff := diffOf(t, e)
		assert.JSONEq(t, `{"provider":"google"}`, diff)
		assert.NotContains(t, diff, maryAtWork.Subject, "the raw subject is never recorded")
		assert.NotContains(t, diff, maryAtWork.Email)
	}

	list := listIdentities(t, b)
	linkedID := providerIdentityID(t, env, maryAtWork.Subject)
	ids := list.ids()
	require.ElementsMatch(t, []string{testhelper.ID(fixtures.MaryGoogleIdentityID), linkedID}, ids)
	removed := b.Delete(t, identitiesPath+"/"+linkedID)
	require.Equal(t, http.StatusNoContent, removed.StatusCode)

	acme, globex = entriesInMarysWorkspaces(t, env, events.ActionUserIdentityUnlink)
	acmeTargets = auditTargetIDs(acme)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, acmeTargets)
	globexTargets = auditTargetIDs(globex)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, globexTargets)
	diff := diffOf(t, acme[0])
	assert.JSONEq(t, `{"provider":"google"}`, diff)
}

func TestAuditARefusedLinkOrUnlinkRecordsNothing(t *testing.T) {
	env, fake := signinEnv(t)
	b := signedIn(t, env, fake, newcomer)
	list := listIdentities(t, b)
	id := providerIdentityID(t, env, newcomer.Subject)
	ids := list.ids()
	require.Equal(t, []string{id}, ids)

	result := b.Delete(t, identitiesPath+"/"+id)
	require.Equal(t, http.StatusConflict, result.StatusCode, "the last way to sign in")

	for _, action := range []string{events.ActionUserIdentityLink, events.ActionUserIdentityUnlink} {
		for _, ev := range testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry) {
			assert.NotEqual(t, action, ev.Action)
		}
	}
}
