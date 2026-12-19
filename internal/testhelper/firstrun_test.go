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
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
)

// Emptying the fixtures for a first run is rolled back with its test, and a sequence is not: moved
// there, it would give every later test of the database, in this package and the next, ids below the
// fixture rows', so the newest row would no longer be the one with the highest id.
func TestAFirstRunLeavesTheNextTestsIDsAboveTheFixtures(t *testing.T) {
	t.Run("a first run", func(t *testing.T) {
		testhelper.Setup(t, testhelper.WithFirstRun())
	})
	env := testhelper.Setup(t)
	newestFixture, err := env.Unscoped.Contact.Query().Order(ent.Desc(contact.FieldID)).FirstID(t.Context())
	require.NoError(t, err)

	var made *ent.Contact
	err = env.Bus.WithinScopedTx(t.Context(), env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped, _ events.Publisher) error {
		var err error
		// test writes: the id the sequence gives a new row is what the test asserts
		made, err = ts.Contact().Create().SetSource(contactsource.Manual).SetEmail("after-first-run@example.com").Save(t.Context())
		return err
	})
	require.NoError(t, err)

	assert.Greater(t, made.ID, newestFixture)
}
