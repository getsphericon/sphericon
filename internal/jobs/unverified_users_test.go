package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unverifieduserprune"
)

const unverifiedRetention = 7 * 24 * time.Hour

func pruneUnverified(t *testing.T, env *testhelper.TestEnv, retention time.Duration) {
	t.Helper()
	w := jobs.NewPeriodicWorker[jobs.PruneUnverifiedUsersArgs](jobs.Deps{
		UnverifiedPrune: testhelper.Module[*unverifieduserprune.UseCase](env),
		Retention:       jobs.Retention{UnverifiedUsers: retention},
	})
	require.NoError(t, w.Work(t.Context(), job(jobs.PruneUnverifiedUsersArgs{})))
}

func userExists(t *testing.T, env *testhelper.TestEnv, id int64) bool {
	t.Helper()
	return env.DB.User.Query().Where(user.ID(id)).ExistX(t.Context())
}

func TestPruneUnverifiedUsersDeletesStaleOnes(t *testing.T) {
	env := testhelper.Setup(t)

	pruneUnverified(t, env, unverifiedRetention)

	kept := userExists(t, env, fixtures.StaleUnverifiedUserID)
	assert.False(t, kept)
}

func TestPruneUnverifiedUsersKeepsYoungAndVerifiedUsers(t *testing.T) {
	env := testhelper.Setup(t)
	verified := env.DB.User.Query().Where(user.EmailVerifiedAtNotNil()).IDsX(t.Context())

	pruneUnverified(t, env, unverifiedRetention)

	fresh := userExists(t, env, fixtures.FreshUnverifiedUserID)
	assert.True(t, fresh, "younger than the window")
	verifiedAfter := env.DB.User.Query().Where(user.EmailVerifiedAtNotNil()).IDsX(t.Context())
	assert.ElementsMatch(t, verified, verifiedAfter, "a Verified User is never deleted, whatever its age")
}

func TestPruneUnverifiedUsersKeepsOneWithAMembership(t *testing.T) {
	env := testhelper.Setup(t)
	pruneUnverified(t, env, unverifiedRetention)

	kept := userExists(t, env, fixtures.StaleUnverifiedMemberID)
	assert.True(t, kept)
}

func TestPruneUnverifiedUsersDisabledByZeroRetention(t *testing.T) {
	env := testhelper.Setup(t)

	pruneUnverified(t, env, 0)

	kept := userExists(t, env, fixtures.StaleUnverifiedUserID)
	assert.True(t, kept)
}

func TestPrunedAddressKeepsItsInvitationAndTheInviteeCanAcceptIt(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.Module](env)

	pruneUnverified(t, env, unverifiedRetention)

	inv, err := env.DB.Scoped(fixtures.GlobexID).Invitation().Get(t.Context(), fixtures.InvitationStaleUnverifiedID)
	require.NoError(t, err, "an Invitation references an email, not a User")
	// test writes: accepting the Invitation is the operation under test: an Invitation outlives the pruning of the unverified User and its invitee can still accept it
	require.NoError(t, testhelper.Module[*users.InvitedAccounts](env).AcceptInvitation(t.Context(), inv, users.InvitationAcceptance{Name: "Real Owner", Password: "a-strong-password-1", SignupItems: testhelper.RequiredAnswers()}))
	owner, err := acc.UserByEmail(t.Context(), fixtures.StaleUnverifiedUserEmail)
	require.NoError(t, err)
	assert.NotNil(t, owner.EmailVerifiedAt)
	assert.True(t, env.DB.Scoped(fixtures.GlobexID).Membership().Query().Where(membership.UserID(owner.ID)).ExistX(t.Context()))
}

func TestAddressCanSignUpOnlyAfterItsStaleUserIsPruned(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.Module](env)
	taken, err := acc.EmailTaken(t.Context(), fixtures.StaleUnverifiedUserEmail)
	require.NoError(t, err)
	require.True(t, taken, "the address is held until pruned")

	pruneUnverified(t, env, unverifiedRetention)

	// test writes: the sign-up of the address is the operation under test: it succeeds only once the stale User holding the address is pruned.
	_, err = acc.CreateUnverified(t.Context(), users.NewUser{Name: "Real Owner", Email: fixtures.StaleUnverifiedUserEmail, PasswordHash: "signed-up-hash"})
	require.NoError(t, err)
}
