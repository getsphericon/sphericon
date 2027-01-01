package contacts_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

// An upsert that gives a Custom field the value it holds writes nothing and records nothing, and
// one that changes it writes once and records exactly that change: the enrichment skip and the
// published changes read one change set.
func TestEnrichmentWritesAndRecordsExactlyTheCustomFieldChangesItFound(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	upsert := func(plan string) int64 {
		t.Helper()
		// test writes: Upsert is the operation under test
		res, err := m.Upsert(t.Context(), acme, createdvia.Manual, contacts.UpsertInput{
			Email: new("Alice@example.com"), CustomFields: map[string]any{"plan": plan},
		})
		require.NoError(t, err)
		return res.Contact.Revision
	}

	first := upsert("team")
	afterFirst := env.FieldChanges(t)
	assert.Equal(t, []map[string]any{{"key": "plan", "value": "team"}}, afterFirst)

	again := upsert("team")
	afterAgain := env.FieldChanges(t)
	assert.Equal(t, first, again, "the same value writes nothing")
	assert.Equal(t, afterFirst, afterAgain, "and records nothing")

	changed := upsert("pro")
	afterChange := env.FieldChanges(t)
	assert.Equal(t, first+1, changed, "another value writes once")
	assert.Equal(t, []map[string]any{{"key": "plan", "value": "team"}, {"key": "plan", "value": "pro"}}, afterChange)
}
