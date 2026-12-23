package memberships_test

import (
	"errors"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/teammembers"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// Two changes to Initech's two Owners at the same moment: each locks the Workspace's Owner rows
// first, so the second reads what the first committed and is refused, instead of both counting two
// Owners and leaving the Workspace ownerless. The writers queue behind a transaction that holds
// those locks, and meet in their order once it lets go.
func TestConcurrentOwnerChangesKeepOneOwner(t *testing.T) {
	owner := memberships.Caller{Actor: events.Actor{Kind: events.ActorSystem}, Membership: &ent.Membership{UserID: fixtures.InitechOwnerOlgaID, Role: memberrole.Owner}}
	demote := func(env *testhelper.TestEnv, _ *memberships.Module, s *ent.Scoped, id int64) func() error {
		return func() error {
			_, err := testhelper.Module[*teammembers.UseCase](env).ChangeRole(t.Context(), s, owner, memberships.ChangeRoleInput{ID: id, Role: memberrole.Member})
			return err
		}
	}
	remove := func(env *testhelper.TestEnv, ms *memberships.Module, s *ent.Scoped, id int64) func() error {
		return func() error { return deactivate(t, env, ms, s, owner, id) }
	}
	type change func(env *testhelper.TestEnv, ms *memberships.Module, s *ent.Scoped, id int64) func() error

	for name, changes := range map[string][2]change{
		"two demotions":                 {demote, demote},
		"two deactivations":             {remove, remove},
		"a demotion and a deactivation": {demote, remove},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.Committed())
			ms := testhelper.Module[*memberships.Module](env)
			s := env.DB.Scoped(fixtures.InitechID)
			release := env.HoldOpen(t, s, func(ts *ent.Scoped, _ events.Publisher) error {
				_, err := ms.LockSelfIn(t.Context(), ts, fixtures.InitechAdminAdaID)
				return err
			})

			errs := env.QueueBehind(t, release,
				testhelper.Writer{Name: "first", Run: changes[0](env, ms, s, fixtures.InitechOwnerMembershipID)},
				testhelper.Writer{Name: "second", Run: changes[1](env, ms, s, fixtures.InitechCoOwnerMembershipID)},
			)

			require.NoError(t, errs["first"])
			lastOwner := errors.Is(errs["second"], memberships.ErrDemoteLastOwner) || errors.Is(errs["second"], memberships.ErrRemoveLastOwner)
			assert.Truef(t, lastOwner, "the second change is refused as the last Owner's, got %v", errs["second"])
			owners, err := ms.Owners(t.Context(), s)
			require.NoError(t, err)
			ownerIDs := lo.Map(owners, func(m *ent.Membership, _ int) int64 { return m.ID })
			assert.Equal(t, []int64{fixtures.InitechCoOwnerMembershipID}, ownerIDs, "Initech keeps an Owner")
		})
	}
}

// deactivate deactivates the Membership id of Workspace s as DeactivateIn does inside the bus's
// transaction, the one a use case opens for it.
func deactivate(t *testing.T, env *testhelper.TestEnv, ms *memberships.Module, s *ent.Scoped, caller memberships.Caller, id int64) error {
	t.Helper()
	return env.Bus.WithinScopedTx(t.Context(), s, func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: the Deactivation is the operation under test; each caller asserts its outcome
		_, err := ms.DeactivateIn(t.Context(), ts, caller, id)
		return err
	})
}
