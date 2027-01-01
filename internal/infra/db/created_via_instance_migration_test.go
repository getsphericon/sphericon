package db_test

import (
	"testing"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

// `instance` left Created via (ADR 0231): the Contacts that held it are a Data source's, each written
// once, and every other Contact is left as it was.
func TestTheMigrationGivesDataSourceToTheContactsCreatedViaTheInstance(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "created_via_instance", "testdata/created_via_instance")
	ctx := t.Context()

	_, err := db.Migrate(ctx, sqlDB)

	require.NoError(t, err)
	s := scoped.New(ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB))), 1)
	found, err := s.Contact().Query().Where(contact.CreatedViaEQ(createdvia.DataSource)).Order(contact.ByID()).IDs(ctx)
	require.NoError(t, err)
	assert.Equal(t, []int64{1, 2}, found)
	rows, err := s.Contact().Query().Order(contact.ByID()).All(ctx)
	require.NoError(t, err)
	assert.Equal(t, []createdvia.Via{createdvia.DataSource, createdvia.DataSource, createdvia.Manual},
		lo.Map(rows, func(c *ent.Contact, _ int) createdvia.Via { return c.CreatedVia }))
	assert.Equal(t, []int64{2, 4, 1}, lo.Map(rows, func(c *ent.Contact, _ int) int64 { return c.Revision }))
}
