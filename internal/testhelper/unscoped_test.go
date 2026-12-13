package testhelper_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The harness hands out the access across Workspaces beside its client: through it a test reaches
// the rows of two Workspaces, outside a transaction and inside one the bus opens. The rows are the
// fixtures' Contacts of Acme and of Globex.
func TestUnscopedReachesTheRowsOfTwoWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)
	workspaces := []int64{fixtures.AcmeID, fixtures.GlobexID}

	workspaceIDs := func(t *testing.T, u *ent.Unscoped) []int64 {
		t.Helper()
		rows, err := u.Contact.Query().Where(contact.IDIn(fixtures.ContactAliceID, fixtures.ContactGlobexID)).All(t.Context())
		require.NoError(t, err)
		got := make([]int64, 0, len(rows))
		for _, row := range rows {
			got = append(got, row.WorkspaceID)
		}
		return got
	}

	t.Run("outside a transaction", func(t *testing.T) {
		got := workspaceIDs(t, env.Unscoped)
		assert.ElementsMatch(t, workspaces, got)
		_, inTx := env.Unscoped.Underlying()
		assert.False(t, inTx)
	})

	t.Run("in a transaction", func(t *testing.T) {
		require.NoError(t, env.Bus.WithinTx(t.Context(), func(tx *ent.Client, _ events.Publisher) error {
			u := testhelper.UnscopedOf(tx)
			_, inTx := u.Underlying()
			assert.True(t, inTx)
			got := workspaceIDs(t, u)
			assert.ElementsMatch(t, workspaces, got)
			return nil
		}))
	})
}
