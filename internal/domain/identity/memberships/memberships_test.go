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
)

func TestChangeMembershipRoleInvariants(t *testing.T) {
	env := testhelper.Setup(t)
	ms := testhelper.Module[*memberships.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.InitechID)
	actor := events.Actor{Kind: events.ActorUser}

	roleOf := func(id int64) membership.Role {
		return env.DB.Membership.GetX(ctx, id).Role
	}

	t.Run("an admin cannot grant the owner Role", func(t *testing.T) {
		_, err := ms.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Role: membership.RoleAdmin}, memberships.ChangeRoleInput{ID: fixtures.InitechMemberMembershipID, Role: membership.RoleOwner})
		require.ErrorIs(t, err, memberships.Require(membership.RoleAdmin, memberships.PermOwnersManage))
		assert.Equal(t, membership.RoleMember, roleOf(fixtures.InitechMemberMembershipID))
	})

	t.Run("an admin cannot alter an owner", func(t *testing.T) {
		_, err := ms.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Role: membership.RoleAdmin}, memberships.ChangeRoleInput{ID: fixtures.InitechCoOwnerMembershipID, Role: membership.RoleMember})
		require.ErrorIs(t, err, memberships.Require(membership.RoleAdmin, memberships.PermOwnersManage))
		assert.Equal(t, membership.RoleOwner, roleOf(fixtures.InitechCoOwnerMembershipID))
	})

	t.Run("an owner grants the owner Role", func(t *testing.T) {
		m, err := ms.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Role: membership.RoleOwner}, memberships.ChangeRoleInput{ID: fixtures.InitechAdminMembershipID, Role: membership.RoleOwner})
		require.NoError(t, err)
		assert.Equal(t, membership.RoleOwner, m.Role)
		require.NotNil(t, m.Edges.User, "the User edge comes loaded for the response")
		assert.Equal(t, fixtures.InitechAdminAdaName, m.Edges.User.Name)
	})

	t.Run("a co-owner can be demoted while another owner remains", func(t *testing.T) {
		m, err := ms.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Role: membership.RoleOwner}, memberships.ChangeRoleInput{ID: fixtures.InitechCoOwnerMembershipID, Role: membership.RoleAdmin})
		require.NoError(t, err)
		assert.Equal(t, membership.RoleAdmin, m.Role)
	})

	t.Run("the last owner cannot be demoted", func(t *testing.T) {
		// The admin promoted above and the owner Olga remain; demote the former, then Olga is last.
		_, err := ms.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Role: membership.RoleOwner}, memberships.ChangeRoleInput{ID: fixtures.InitechAdminMembershipID, Role: membership.RoleMember})
		require.NoError(t, err)
		_, err = ms.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Role: membership.RoleOwner}, memberships.ChangeRoleInput{ID: fixtures.InitechOwnerMembershipID, Role: membership.RoleAdmin})
		require.ErrorIs(t, err, memberships.ErrDemoteLastOwner)
		assert.Equal(t, membership.RoleOwner, roleOf(fixtures.InitechOwnerMembershipID))
	})

	t.Run("a Membership of another Workspace is not found", func(t *testing.T) {
		_, err := ms.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Role: membership.RoleOwner}, memberships.ChangeRoleInput{ID: fixtures.GlobexOwnerMembershipID, Role: membership.RoleMember})
		require.ErrorIs(t, err, memberships.ErrMemberNotFound)
	})
}

// initechMembershipUpdates works the Edition's jobs and selects Initech's stored
// `membership.update` entries, in the order they were stored. The fixtures hold none of them.
func initechMembershipUpdates(t *testing.T, env *testhelper.TestEnv) *ent.AuditEntryQuery {
	t.Helper()
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
	return env.DB.AuditEntry.Query().
		Where(auditentry.WorkspaceID(fixtures.InitechID), auditentry.Action(events.ActionMembershipUpdate)).
		Order(ent.Asc(auditentry.FieldID))
}

func TestChangeMembershipRoleAuditsInTheSameTransaction(t *testing.T) {
	env := testhelper.Setup(t)
	ms := testhelper.Module[*memberships.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.InitechID)
	actor := events.Actor{Kind: events.ActorUser}

	_, err := ms.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Role: membership.RoleOwner}, memberships.ChangeRoleInput{ID: fixtures.InitechCoOwnerMembershipID, Role: membership.RoleAdmin})
	require.NoError(t, err)
	committed, err := initechMembershipUpdates(t, env).
		Where(auditentry.TargetID(testhelper.ID(fixtures.InitechCoOwnerMembershipID))).
		Only(ctx)
	require.NoError(t, err, "a committed change leaves its entry")
	assert.Equal(t, membership.Label, committed.TargetType)
	assert.Equal(t, fixtures.InitechCoOwnerOwenName, lo.FromPtr(committed.TargetName))
	assert.Equal(t, map[string]any{membership.FieldRole: events.Change(string(membership.RoleOwner), string(membership.RoleAdmin))}, committed.Diff)

	// Olga is now the last owner: the refused change rolls back and records nothing.
	_, err = ms.ChangeRole(ctx, s, memberships.Caller{Actor: actor, Role: membership.RoleOwner}, memberships.ChangeRoleInput{ID: fixtures.InitechOwnerMembershipID, Role: membership.RoleAdmin})
	require.ErrorIs(t, err, memberships.ErrDemoteLastOwner)
	entryIDs, err := initechMembershipUpdates(t, env).IDs(ctx)
	require.NoError(t, err)
	assert.Equal(t, []int64{committed.ID}, entryIDs, "a refused change leaves no entry")
}

func TestRemoveMembershipInvariants(t *testing.T) {
	env := testhelper.Setup(t)
	ms := testhelper.Module[*memberships.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.InitechID)
	actor := events.Actor{Kind: events.ActorUser}

	exists := func(id int64) bool {
		ok, err := env.DB.Membership.Query().Where(membership.ID(id)).Exist(ctx)
		require.NoError(t, err)
		return ok
	}

	t.Run("an admin cannot remove an owner", func(t *testing.T) {
		err := ms.Remove(ctx, s, memberships.Caller{Actor: actor, Role: membership.RoleAdmin}, fixtures.InitechCoOwnerMembershipID)
		require.ErrorIs(t, err, memberships.Require(membership.RoleAdmin, memberships.PermOwnersManage))
		assert.True(t, exists(fixtures.InitechCoOwnerMembershipID))
	})

	t.Run("an admin removes a member", func(t *testing.T) {
		require.NoError(t, ms.Remove(ctx, s, memberships.Caller{Actor: actor, Role: membership.RoleAdmin}, fixtures.InitechMemberMembershipID))
		assert.False(t, exists(fixtures.InitechMemberMembershipID))
	})

	t.Run("an owner removes a co-owner, then the last owner cannot be removed", func(t *testing.T) {
		require.NoError(t, ms.Remove(ctx, s, memberships.Caller{Actor: actor, Role: membership.RoleOwner}, fixtures.InitechCoOwnerMembershipID))
		err := ms.Remove(ctx, s, memberships.Caller{Actor: actor, Role: membership.RoleOwner}, fixtures.InitechOwnerMembershipID)
		require.ErrorIs(t, err, memberships.ErrRemoveLastOwner)
		assert.True(t, exists(fixtures.InitechOwnerMembershipID))
	})

	t.Run("a Membership of another Workspace is not found", func(t *testing.T) {
		err := ms.Remove(ctx, s, memberships.Caller{Actor: actor, Role: membership.RoleOwner}, fixtures.GlobexOwnerMembershipID)
		require.ErrorIs(t, err, memberships.ErrMemberNotFound)
		assert.True(t, exists(fixtures.GlobexOwnerMembershipID))
	})
}

func TestLeaveRemovesTheCallersOwnMembershipWhateverTheRole(t *testing.T) {
	env := testhelper.Setup(t)
	ms := testhelper.Module[*memberships.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.InitechID)

	exists := func(id int64) bool {
		ok, err := env.DB.Membership.Query().Where(membership.ID(id)).Exist(ctx)
		require.NoError(t, err)
		return ok
	}

	require.NoError(t, ms.Leave(ctx, s, fixtures.InitechMemberMaxID))
	assert.False(t, exists(fixtures.InitechMemberMembershipID))

	require.NoError(t, ms.Leave(ctx, s, fixtures.InitechAdminAdaID))
	assert.False(t, exists(fixtures.InitechAdminMembershipID))

	require.NoError(t, ms.Leave(ctx, s, fixtures.InitechCoOwnerOwenID))
	assert.False(t, exists(fixtures.InitechCoOwnerMembershipID))
}

func TestLeaveRefusesTheOnlyOwner(t *testing.T) {
	env := testhelper.Setup(t)
	ms := testhelper.Module[*memberships.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.InitechID)

	require.NoError(t, ms.Leave(ctx, s, fixtures.InitechCoOwnerOwenID))
	err := ms.Leave(ctx, s, fixtures.InitechOwnerOlgaID)
	require.ErrorIs(t, err, memberships.ErrOnlyOwnerLeaves)

	ok, err := env.DB.Membership.Query().Where(membership.ID(fixtures.InitechOwnerMembershipID)).Exist(ctx)
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestLeaveByAUserWithoutMembershipIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	ms := testhelper.Module[*memberships.Module](env)

	err := ms.Leave(t.Context(), env.DB.Scoped(fixtures.InitechID), fixtures.OwnerJohnID)
	assert.True(t, ent.IsNotFound(err))
}

func TestLeaveAuditsTheUserAsActor(t *testing.T) {
	env := testhelper.Setup(t)
	ms := testhelper.Module[*memberships.Module](env)
	ctx := t.Context()

	require.NoError(t, ms.Leave(ctx, env.DB.Scoped(fixtures.InitechID), fixtures.InitechMemberMaxID))
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	entry, err := env.DB.AuditEntry.Query().Where(auditentry.Action(events.ActionMembershipDelete)).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, auditentry.ActorKindUser, entry.ActorKind)
	assert.Equal(t, fixtures.InitechMemberMaxName, lo.FromPtr(entry.ActorName))
	assert.Equal(t, fixtures.InitechMemberMaxName, lo.FromPtr(entry.TargetName))
}

// Two co-Owners leaving at the same moment serialize on the Workspace's Owner rows: the
// second reads the first's committed outcome. The other tests ride one go-txdb transaction,
// which serializes statements, so this one runs on a committed env.
func TestTwoCoOwnersLeavingAtOnceLeaveOneOwner(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ms := testhelper.Module[*memberships.Module](env)
	s := env.DB.Scoped(fixtures.InitechID)

	leaving := []int64{fixtures.InitechOwnerOlgaID, fixtures.InitechCoOwnerOwenID}
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i, userID := range leaving {
		wg.Go(func() { errs[i] = ms.Leave(t.Context(), s, userID) })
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
	owners, err := s.Membership().Query().Where(membership.RoleEQ(membership.RoleOwner)).All(t.Context())
	require.NoError(t, err)
	ownerIDs := lo.Map(owners, func(m *ent.Membership, _ int) int64 { return m.UserID })
	assert.Equal(t, []int64{stayed}, ownerIDs)
}

// deletionNow is the moment the deleted Workspaces are listed and deleted at.
var deletionNow = time.Date(2026, time.October, 19, 12, 0, 0, 0, time.UTC)

// atDeletionNow is the Memberships of env on a clock stopped at deletionNow.
func atDeletionNow(env *testhelper.TestEnv) *memberships.Module {
	clock := func() time.Time { return deletionNow }
	return memberships.New(env.DB, env.Bus, workspaces.New(env.DB, env.Bus, clock), clock)
}

// The deleted Workspaces of an Owner say which have no other Owner to restore them: Bluth is Dan's
// alone, Initech has two Owners.
func TestDeletedSaysWhichWorkspacesHaveOneOwner(t *testing.T) {
	env := testhelper.Setup(t)
	ms := atDeletionNow(env)
	env.DeleteWorkspace(t, fixtures.InitechID, deletionNow.Add(-time.Hour))

	dans, err := ms.Deleted(t.Context(), fixtures.DeletedWorkspaceOwnerDanID)
	require.NoError(t, err)
	olgas, err := ms.Deleted(t.Context(), fixtures.InitechOwnerOlgaID)
	require.NoError(t, err)

	dansWorkspaces := lo.Map(dans, func(d memberships.DeletedWorkspace, _ int) int64 { return d.Workspace.ID })
	require.Equal(t, []int64{fixtures.BluthID}, dansWorkspaces)
	assert.Equal(t, fixtures.BluthName, dans[0].Workspace.Name)
	assert.True(t, dans[0].OnlyOwner)
	olgasWorkspaces := lo.Map(olgas, func(d memberships.DeletedWorkspace, _ int) int64 { return d.Workspace.ID })
	require.Equal(t, []int64{fixtures.InitechID}, olgasWorkspaces)
	assert.False(t, olgas[0].OnlyOwner)
}

// A deletion answers the deleted Workspace with whether its Owner is its only one.
func TestDeleteWorkspaceAnswersWhetherTheOwnerIsTheOnlyOne(t *testing.T) {
	env := testhelper.Setup(t)
	ms := atDeletionNow(env)
	actor := events.Actor{Kind: events.ActorUser}

	aviato, err := ms.DeleteWorkspace(t.Context(), env.DB.Scoped(fixtures.AviatoID), actor, fixtures.AviatoName)
	require.NoError(t, err)
	initechName := env.DB.Workspace.GetX(t.Context(), fixtures.InitechID).Name
	initechDeleted, err := ms.DeleteWorkspace(t.Context(), env.DB.Scoped(fixtures.InitechID), actor, initechName)
	require.NoError(t, err)

	assert.NotNil(t, aviato.Workspace.DiscardedAt)
	assert.True(t, aviato.OnlyOwner, "Aviato is Dora's alone")
	assert.False(t, initechDeleted.OnlyOwner, "Initech has two Owners")
}
