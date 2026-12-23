package memberships_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/teammembers"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditactor"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

func TestChangeMembershipRoleInvariants(t *testing.T) {
	env := testhelper.Setup(t)
	team := testhelper.Module[*teammembers.UseCase](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.InitechID)
	actor := events.Actor{Kind: events.ActorUser}

	roleOf := func(id int64) memberrole.Role {
		return env.Unscoped.Membership.GetX(ctx, id).Role
	}

	t.Run("an admin cannot grant the owner Role", func(t *testing.T) {
		_, err := team.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Membership: &ent.Membership{Role: memberrole.Admin}}, memberships.ChangeRoleInput{ID: fixtures.InitechMemberMembershipID, Role: memberrole.Owner})
		require.ErrorIs(t, err, memberships.Require(memberrole.Admin, memberships.PermOwnersManage))
		assert.Equal(t, memberrole.Member, roleOf(fixtures.InitechMemberMembershipID))
	})

	t.Run("an admin cannot alter an owner", func(t *testing.T) {
		_, err := team.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Membership: &ent.Membership{Role: memberrole.Admin}}, memberships.ChangeRoleInput{ID: fixtures.InitechCoOwnerMembershipID, Role: memberrole.Member})
		require.ErrorIs(t, err, memberships.Require(memberrole.Admin, memberships.PermOwnersManage))
		assert.Equal(t, memberrole.Owner, roleOf(fixtures.InitechCoOwnerMembershipID))
	})

	t.Run("an owner grants the owner Role", func(t *testing.T) {
		m, err := team.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Membership: &ent.Membership{Role: memberrole.Owner}}, memberships.ChangeRoleInput{ID: fixtures.InitechAdminMembershipID, Role: memberrole.Owner})
		require.NoError(t, err)
		assert.Equal(t, memberrole.Owner, m.Membership.Role)
		require.NotNil(t, m.Membership.Edges.User, "the User edge comes loaded for the response")
		assert.Equal(t, fixtures.InitechAdminAdaName, m.Membership.Edges.User.Name)
	})

	t.Run("a co-owner can be demoted while another owner remains", func(t *testing.T) {
		m, err := team.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Membership: &ent.Membership{Role: memberrole.Owner}}, memberships.ChangeRoleInput{ID: fixtures.InitechCoOwnerMembershipID, Role: memberrole.Admin})
		require.NoError(t, err)
		assert.Equal(t, memberrole.Admin, m.Membership.Role)
	})

	t.Run("the last owner cannot be demoted", func(t *testing.T) {
		// The admin promoted above and the owner Olga remain; demote the former, then Olga is last.
		_, err := team.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Membership: &ent.Membership{Role: memberrole.Owner}}, memberships.ChangeRoleInput{ID: fixtures.InitechAdminMembershipID, Role: memberrole.Member})
		require.NoError(t, err)
		_, err = team.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Membership: &ent.Membership{Role: memberrole.Owner}}, memberships.ChangeRoleInput{ID: fixtures.InitechOwnerMembershipID, Role: memberrole.Admin})
		require.ErrorIs(t, err, memberships.ErrDemoteLastOwner)
		assert.Equal(t, memberrole.Owner, roleOf(fixtures.InitechOwnerMembershipID))
	})

	t.Run("a Membership of another Workspace is not found", func(t *testing.T) {
		_, err := team.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Membership: &ent.Membership{Role: memberrole.Owner}}, memberships.ChangeRoleInput{ID: fixtures.GlobexOwnerMembershipID, Role: memberrole.Member})
		require.ErrorIs(t, err, memberships.ErrMemberNotFound)
	})
}

// initechMembershipUpdates works the Edition's jobs and selects Initech's stored
// `membership.update` entries, in the order they were stored. The fixtures hold none of them.
func initechMembershipUpdates(t *testing.T, env *testhelper.TestEnv) *ent.AuditEntryQuery {
	t.Helper()
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
	return env.Unscoped.AuditEntry.Query().
		Where(auditentry.WorkspaceID(fixtures.InitechID), auditentry.Action(events.ActionMembershipUpdate)).
		Order(ent.Asc(auditentry.FieldID))
}

func TestChangeMembershipRoleAuditsInTheSameTransaction(t *testing.T) {
	env := testhelper.Setup(t)
	team := testhelper.Module[*teammembers.UseCase](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.InitechID)
	actor := events.Actor{Kind: events.ActorUser}

	_, err := team.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Membership: &ent.Membership{Role: memberrole.Owner}}, memberships.ChangeRoleInput{ID: fixtures.InitechCoOwnerMembershipID, Role: memberrole.Admin})
	require.NoError(t, err)
	committed, err := initechMembershipUpdates(t, env).
		Where(auditentry.TargetID(testhelper.ID(fixtures.InitechCoOwnerMembershipID))).
		Only(ctx)
	require.NoError(t, err, "a committed change leaves its entry")
	assert.Equal(t, membership.Label, committed.TargetType)
	assert.Equal(t, fixtures.InitechCoOwnerOwenName, lo.FromPtr(committed.TargetName))
	assert.Equal(t, map[string]any{membership.FieldRole: events.Change(string(memberrole.Owner), string(memberrole.Admin))}, committed.Diff)

	// Olga is now the last owner: the refused change rolls back and records nothing.
	_, err = team.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Membership: &ent.Membership{Role: memberrole.Owner}}, memberships.ChangeRoleInput{ID: fixtures.InitechOwnerMembershipID, Role: memberrole.Admin})
	require.ErrorIs(t, err, memberships.ErrDemoteLastOwner)
	entryIDs, err := initechMembershipUpdates(t, env).IDs(ctx)
	require.NoError(t, err)
	assert.Equal(t, []int64{committed.ID}, entryIDs, "a refused change leaves no entry")
}

func TestDeactivateMembershipInvariants(t *testing.T) {
	env := testhelper.Setup(t)
	ms := testhelper.Module[*memberships.Module](env)
	team := testhelper.Module[*teammembers.UseCase](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.InitechID)
	actor := events.Actor{Kind: events.ActorUser}
	admin := memberships.Caller{Actor: actor, Membership: &ent.Membership{UserID: fixtures.InitechAdminAdaID, Role: memberrole.Admin}}
	owner := memberships.Caller{Actor: actor, Membership: &ent.Membership{UserID: fixtures.InitechOwnerOlgaID, Role: memberrole.Owner}}

	deactivated := func(id int64) bool {
		m, err := env.Unscoped.Membership.Get(ctx, id)
		require.NoError(t, err)
		return m.DeactivatedAt != nil
	}

	t.Run("an admin cannot deactivate an owner", func(t *testing.T) {
		err := deactivate(t, env, ms, s, admin, fixtures.InitechCoOwnerMembershipID)
		require.ErrorIs(t, err, memberships.Require(memberrole.Admin, memberships.PermOwnersManage))
		assert.False(t, deactivated(fixtures.InitechCoOwnerMembershipID))
	})

	t.Run("an admin deactivates a member, who keeps the Membership", func(t *testing.T) {
		err := deactivate(t, env, ms, s, admin, fixtures.InitechMemberMembershipID)
		require.NoError(t, err)
		assert.True(t, deactivated(fixtures.InitechMemberMembershipID))
	})

	t.Run("an owner deactivates a co-owner, then the last owner cannot be deactivated", func(t *testing.T) {
		err := deactivate(t, env, ms, s, owner, fixtures.InitechCoOwnerMembershipID)
		require.NoError(t, err)
		err = deactivate(t, env, ms, s, owner, fixtures.InitechOwnerMembershipID)
		require.ErrorIs(t, err, memberships.ErrRemoveLastOwner)
		assert.False(t, deactivated(fixtures.InitechOwnerMembershipID))
		owners, err := ms.Owners(ctx, s)
		require.NoError(t, err)
		assert.Equal(t, []int64{fixtures.InitechOwnerMembershipID}, lo.Map(owners, func(m *ent.Membership, _ int) int64 { return m.ID }), "a Deactivated owner counts as no Owner")
	})

	t.Run("a Deactivated member's Role cannot be changed, and they are deactivated once", func(t *testing.T) {
		_, err := team.ChangeRole(ctx, s, owner, memberships.ChangeRoleInput{ID: fixtures.InitechMemberMembershipID, Role: memberrole.Admin})
		require.ErrorIs(t, err, memberships.ErrMemberDeactivated)
		err = deactivate(t, env, ms, s, owner, fixtures.InitechMemberMembershipID)
		require.ErrorIs(t, err, memberships.ErrMemberDeactivated)
	})

	t.Run("a Membership of another Workspace is not found", func(t *testing.T) {
		err := deactivate(t, env, ms, s, owner, fixtures.GlobexOwnerMembershipID)
		require.ErrorIs(t, err, memberships.ErrMemberNotFound)
		assert.False(t, deactivated(fixtures.GlobexOwnerMembershipID))
	})
}

func TestReactivateAndDeleteForGoodTakeADeactivatedMember(t *testing.T) {
	env := testhelper.Setup(t)
	ms := testhelper.Module[*memberships.Module](env)
	team := testhelper.Module[*teammembers.UseCase](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.InitechID)
	actor := events.Actor{Kind: events.ActorUser}
	admin := memberships.Caller{Actor: actor, Membership: &ent.Membership{UserID: fixtures.InitechAdminAdaID, Role: memberrole.Admin}}
	owner := memberships.Caller{Actor: actor, Membership: &ent.Membership{UserID: fixtures.InitechOwnerOlgaID, Role: memberrole.Owner}}

	// An active member is neither reactivated nor deleted for good.
	_, err := ms.Reactivate(ctx, s, admin, fixtures.InitechMemberMembershipID)
	require.ErrorIs(t, err, memberships.ErrMemberNotDeactivated)
	require.ErrorIs(t, team.DeleteForGood(ctx, s, admin, fixtures.InitechMemberMembershipID), memberships.ErrMemberNotDeactivated)

	err = deactivate(t, env, ms, s, owner, fixtures.InitechCoOwnerMembershipID)
	require.NoError(t, err)
	err = deactivate(t, env, ms, s, admin, fixtures.InitechMemberMembershipID)
	require.NoError(t, err)

	// A Deactivated owner's Reactivation and deletion need owners:manage, like their Deactivation.
	_, err = ms.Reactivate(ctx, s, admin, fixtures.InitechCoOwnerMembershipID)
	require.ErrorIs(t, err, memberships.Require(memberrole.Admin, memberships.PermOwnersManage))
	require.ErrorIs(t, team.DeleteForGood(ctx, s, admin, fixtures.InitechCoOwnerMembershipID), memberships.Require(memberrole.Admin, memberships.PermOwnersManage))

	back, err := ms.Reactivate(ctx, s, owner, fixtures.InitechCoOwnerMembershipID)
	require.NoError(t, err)
	assert.Equal(t, memberrole.Owner, back.Role, "the Membership returns with the Role it had")
	assert.Nil(t, back.DeactivatedAt)
	owners, err := ms.Owners(ctx, s)
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.InitechOwnerMembershipID, fixtures.InitechCoOwnerMembershipID}, lo.Map(owners, func(m *ent.Membership, _ int) int64 { return m.ID }), "a reactivated owner counts as an Owner again")

	require.NoError(t, team.DeleteForGood(ctx, s, admin, fixtures.InitechMemberMembershipID))
	gone, err := env.Unscoped.Membership.Query().Where(membership.ID(fixtures.InitechMemberMembershipID)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, gone)
}

func TestLeaveRemovesTheCallersOwnMembershipWhateverTheRole(t *testing.T) {
	env := testhelper.Setup(t)
	team := testhelper.Module[*teammembers.UseCase](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.InitechID)

	exists := func(id int64) bool {
		ok, err := env.Unscoped.Membership.Query().Where(membership.ID(id)).Exist(ctx)
		require.NoError(t, err)
		return ok
	}

	require.NoError(t, team.Leave(ctx, s, fixtures.InitechMemberMaxID))
	assert.False(t, exists(fixtures.InitechMemberMembershipID))

	require.NoError(t, team.Leave(ctx, s, fixtures.InitechAdminAdaID))
	assert.False(t, exists(fixtures.InitechAdminMembershipID))

	require.NoError(t, team.Leave(ctx, s, fixtures.InitechCoOwnerOwenID))
	assert.False(t, exists(fixtures.InitechCoOwnerMembershipID))
}

func TestLeaveRefusesTheOnlyOwner(t *testing.T) {
	env := testhelper.Setup(t)
	team := testhelper.Module[*teammembers.UseCase](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.InitechID)

	require.NoError(t, team.Leave(ctx, s, fixtures.InitechCoOwnerOwenID))
	err := team.Leave(ctx, s, fixtures.InitechOwnerOlgaID)
	require.ErrorIs(t, err, memberships.ErrOnlyOwnerLeaves)

	ok, err := env.Unscoped.Membership.Query().Where(membership.ID(fixtures.InitechOwnerMembershipID)).Exist(ctx)
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestLeaveByAUserWithoutMembershipIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	team := testhelper.Module[*teammembers.UseCase](env)

	err := team.Leave(t.Context(), env.DB.Scoped(fixtures.InitechID), fixtures.OwnerJohnID)
	assert.True(t, ent.IsNotFound(err))
}

func TestLeaveAuditsTheUserAsActor(t *testing.T) {
	env := testhelper.Setup(t)
	team := testhelper.Module[*teammembers.UseCase](env)
	ctx := t.Context()

	require.NoError(t, team.Leave(ctx, env.DB.Scoped(fixtures.InitechID), fixtures.InitechMemberMaxID))
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	entry, err := env.Unscoped.AuditEntry.Query().Where(auditentry.Action(events.ActionMembershipDelete)).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, auditactor.User, entry.ActorKind)
	assert.Equal(t, fixtures.InitechMemberMaxName, lo.FromPtr(entry.ActorName))
	assert.Equal(t, fixtures.InitechMemberMaxName, lo.FromPtr(entry.TargetName))
}

// Two co-Owners leaving at the same moment serialize on the Workspace's Owner rows: the
// second reads the first's committed outcome. The other tests ride one go-txdb transaction,
// which serializes statements, so this one runs on a committed env.
func TestTwoCoOwnersLeavingAtOnceLeaveOneOwner(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	team := testhelper.Module[*teammembers.UseCase](env)
	s := env.DB.Scoped(fixtures.InitechID)

	leaving := []int64{fixtures.InitechOwnerOlgaID, fixtures.InitechCoOwnerOwenID}
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i, userID := range leaving {
		wg.Go(func() { errs[i] = team.Leave(t.Context(), s, userID) })
	}
	wg.Wait()

	outcomes := lo.Map(errs, func(err error, _ int) string {
		switch {
		case err == nil:
			return "left"
		case errors.Is(err, memberships.ErrOnlyOwnerLeaves):
			return "refused as the only Owner"
		default:
			return err.Error()
		}
	})
	require.ElementsMatch(t, []string{"left", "refused as the only Owner"}, outcomes)
	stayed := leaving[lo.IndexOf(outcomes, "refused as the only Owner")]
	owners, err := s.Membership().Query().Where(membership.RoleEQ(memberrole.Owner)).All(t.Context())
	require.NoError(t, err)
	ownerIDs := lo.Map(owners, func(m *ent.Membership, _ int) int64 { return m.UserID })
	assert.Equal(t, []int64{stayed}, ownerIDs)
}

// deletionNow is the moment the deleted Workspaces are listed at.
var deletionNow = time.Date(2026, time.October, 19, 12, 0, 0, 0, time.UTC)

// atDeletionNow is the Memberships of env on a clock stopped at deletionNow.
func atDeletionNow(env *testhelper.TestEnv) *memberships.Module {
	clock := func() time.Time { return deletionNow }
	return memberships.New(env.Unscoped, env.Bus, workspaces.New(env.DB, env.Bus, clock), clock)
}

// The deleted Workspaces of an Owner say which have no other Owner to restore them: Bluth is Dan's
// alone, Doomed has two Owners.
func TestDeletedSaysWhichWorkspacesHaveOneOwner(t *testing.T) {
	env := testhelper.Setup(t)
	ms := atDeletionNow(env)

	dans, err := ms.Deleted(t.Context(), fixtures.DeletedWorkspaceOwnerDanID)
	require.NoError(t, err)
	doomedOwners, err := ms.Deleted(t.Context(), fixtures.DoomedOwnerID)
	require.NoError(t, err)

	dansWorkspaces := lo.Map(dans, func(d memberships.DeletedWorkspace, _ int) int64 { return d.Workspace.ID })
	require.Equal(t, []int64{fixtures.BluthID}, dansWorkspaces)
	assert.Equal(t, fixtures.BluthName, dans[0].Workspace.Name)
	assert.True(t, dans[0].OnlyOwner)
	doomedWorkspaces := lo.Map(doomedOwners, func(d memberships.DeletedWorkspace, _ int) int64 { return d.Workspace.ID })
	require.Equal(t, []int64{fixtures.DoomedID}, doomedWorkspaces)
	assert.False(t, doomedOwners[0].OnlyOwner)
}
