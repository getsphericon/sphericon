package contacts_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An Erasure may take a User's Contact after it was listed to be written.
func TestTheUpdateOfAUsersContactThatIsGoneCreatesNone(t *testing.T) {
	env := testhelper.Setup(t)
	module := testhelper.Module[*contacts.Module](env)
	const gone = 999_999_999

	err := env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		// test writes: the update of a Contact that is gone is the operation under test
		_, err := module.UpdateUserIn(t.Context(), scoped.New(tx, fixtures.AcmeID), gone, contacts.UserContact{UserID: fixtures.OwnerJohnID, Name: "John"})
		return err
	})

	assert.True(t, ent.IsNotFound(err))
	theirs, err := module.OfUserIn(t.Context(), env.Unscoped, fixtures.OwnerJohnID)
	require.NoError(t, err)
	assert.Empty(t, theirs)
}
