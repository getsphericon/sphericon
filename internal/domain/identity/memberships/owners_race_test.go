package memberships_test

import (
	"testing"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/teammembers"
)

// deactivate deactivates the Membership id of Workspace s as DeactivateIn does inside the bus's
// transaction, the one a use case opens for it.
func deactivate(t *testing.T, env *testhelper.TestEnv, ms *memberships.Module, s *scoped.Scoped, caller memberships.Caller, id int64) error {
	t.Helper()
	return env.Bus.WithinScopedTx(t.Context(), s, func(ts *scoped.Scoped) error {
		// test writes: the Deactivation is the operation under test; each caller asserts its outcome
		_, err := ms.DeactivateIn(t.Context(), ts, caller, id)
		return err
	})
}

// changeRole changes a Role through the use case, which opens the transaction of ChangeRoleIn.
func changeRole(t *testing.T, env *testhelper.TestEnv, s *scoped.Scoped, caller memberships.Caller, in memberships.ChangeRoleInput) (teammembers.Member, error) {
	t.Helper()
	// test writes: the Role change is the operation under test; each caller asserts its outcome
	return testhelper.Module[*teammembers.UseCase](env).ChangeRole(t.Context(), s, caller, in)
}

// leave ends the User's own Membership of Workspace s.
func leave(t *testing.T, env *testhelper.TestEnv, s *scoped.Scoped, userID int64) error {
	t.Helper()
	// test writes: Leaving is the operation under test; each caller asserts its outcome
	return testhelper.Module[*teammembers.UseCase](env).Leave(t.Context(), s, userID)
}

// reactivate gives the Deactivated Membership id of Workspace s its access back.
func reactivate(t *testing.T, env *testhelper.TestEnv, s *scoped.Scoped, caller memberships.Caller, id int64) (*ent.Membership, error) {
	t.Helper()
	// test writes: the Reactivation is the operation under test; each caller asserts its outcome
	m, err := testhelper.Module[*teammembers.UseCase](env).Reactivate(t.Context(), s, caller, id)
	return m.Membership, err
}

// deleteForGood deletes the Membership id of a Deactivated member of Workspace s.
func deleteForGood(t *testing.T, env *testhelper.TestEnv, s *scoped.Scoped, caller memberships.Caller, id int64) error {
	t.Helper()
	// test writes: the deletion is the operation under test; each caller asserts its outcome
	return testhelper.Module[*teammembers.UseCase](env).DeleteForGood(t.Context(), s, caller, id)
}
