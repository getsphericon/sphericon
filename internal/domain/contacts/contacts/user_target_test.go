package contacts_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// writeSigner writes the Contact of the User whose address a subscriber of the Activity Workspace holds.
func writeSigner(t *testing.T, env *testhelper.TestEnv) (contacts.Result, error) {
	t.Helper()
	var written contacts.Result
	err := env.Bus.WithinScopedTx(t.Context(), scoped.New(env.DB, fixtures.ActivityDestinationID), func(s *scoped.Scoped) (err error) {
		// test writes: the write of a User's Contact is the operation under test
		written, err = testhelper.Module[*contacts.Module](env).UpsertUserIn(t.Context(), s, contacts.UserContact{
			UserID: fixtures.ActivitySignerID, Name: fixtures.ActivitySignerName, ProvenEmail: new(fixtures.ActivitySignerEmail),
		})
		return err
	})
	return written, err
}

// The write chooses the subscriber who holds the address, and waits for a change of it under way.
func TestAUsersWriteIsRefusedWhenTheContactItChoseIsNoLongerTheirs(t *testing.T) {
	for name, change := range map[string]func(*scoped.ContactScopedUpdateOne){
		"it refers to another User":      func(q *scoped.ContactScopedUpdateOne) { q.SetUserID(fixtures.ActivityQuinnID) },
		"it has an identity of its own":  func(q *scoped.ContactScopedUpdateOne) { q.SetSubjectID("crm-signer") },
		"it no longer holds the address": func(q *scoped.ContactScopedUpdateOne) { q.SetEmail("moved@activitydestination.test") },
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.Committed())
			release := env.HoldOpen(t, scoped.New(env.DB, fixtures.ActivityDestinationID), func(s *scoped.Scoped) error {
				// test writes: the change that commits between the choice and the lock is what the write must see
				q := s.Contact().UpdateOneID(fixtures.ContactActivitySignerID)
				change(q)
				return q.Exec(t.Context())
			})
			refused := make(chan error, 1)
			go func() {
				_, err := writeSigner(t, env)
				refused <- err
			}()
			require.Eventually(t, func() bool {
				waiting, err := testhelper.LockWaiters(t.Context(), env.SQLDB)
				return err == nil && waiting > 0
			}, 10*time.Second, 10*time.Millisecond, "the write did not reach the lock")

			release()

			err := testhelper.Receive(t, refused, "the write ends")
			require.ErrorIs(t, err, contacts.ErrUserTargetChanged)
			again, err := writeSigner(t, env)
			require.NoError(t, err, "the retry chooses anew")
			assert.NotEqual(t, int64(fixtures.ContactActivitySignerID), again.Contact.ID)
		})
	}
}
