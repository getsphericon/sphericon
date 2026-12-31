package db_test

import (
	"testing"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The migration turns the verified address rule on where confirmed opt-in was on and leaves it off
// elsewhere. It verifies nobody, and drops the Confirmations the old switch asserted.
func TestTheMigrationCarriesConfirmedOptInOverToTheVerifiedAddressRule(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "verified_address_rule", "testdata/verified_address_rule")
	ctx := t.Context()

	_, err := db.Migrate(ctx, sqlDB)

	require.NoError(t, err)
	client := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB)))
	assert.True(t, client.Workspace.GetX(ctx, 1).RequireVerifiedAddress)
	assert.False(t, client.Workspace.GetX(ctx, 2).RequireVerifiedAddress)
	kept, err := client.Scoped(1).Confirmation().Query().IDs(ctx)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1, 2}, kept)
	contacts, err := client.Scoped(1).Contact().Query().All(ctx)
	require.NoError(t, err)
	verified := lo.SliceToMap(contacts, func(c *ent.Contact) (int64, bool) { return c.ID, c.EmailVerifiedAt != nil })
	assert.Equal(t, map[int64]bool{1: false, 2: false, 3: false}, verified)
}
