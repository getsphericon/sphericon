package schema_test

import (
	"testing"

	sqlschema "entgo.io/ent/dialect/sql/schema"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/migrate"
	"github.com/getsphericon/sphericon/ent/schema"
)

// Every index whose NULLs count as one value is a unique index of the schema, so one renamed or
// dropped does not leave its name behind, where the migration's diff would find nothing to change.
func TestNullsNotDistinctIndexesAreUnique(t *testing.T) {
	unique := lo.FlatMap(migrate.Tables, func(table *sqlschema.Table, _ int) []string {
		return lo.FilterMap(table.Indexes, func(idx *sqlschema.Index, _ int) (string, bool) { return idx.Name, idx.Unique })
	})

	assert.Subset(t, unique, schema.NullsNotDistinctIndexes())
}
