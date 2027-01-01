package db_test

import (
	"testing"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
)

// The migration gives a Broadcast without a Variant an empty one, and leaves alone the one that has
// content and the ones that would go out empty.
func TestTheMigrationGivesABroadcastWithoutAVariantAnEmptyOne(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "broadcasts_without_a_variant", "testdata/broadcasts_without_a_variant")
	ctx := t.Context()

	_, err := db.Migrate(ctx, sqlDB)

	require.NoError(t, err)
	client := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB)))
	rows, err := scoped.New(client, 1).BroadcastVariant().Query().All(ctx)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1, 3, 4, 5, 6}, lo.Map(rows, func(v *ent.BroadcastVariant, _ int) int64 { return v.BroadcastID }))
	of := lo.KeyBy(rows, func(v *ent.BroadcastVariant) int64 { return v.BroadcastID })

	email := of[1]
	require.NotNil(t, email)
	assert.Equal(t, 0, email.Position)
	assert.Equal(t, new(""), email.Subject)
	assert.Equal(t, new(""), email.Body)
	assert.Nil(t, email.Text)
	assert.Equal(t, &emailblocks.Style{
		BackgroundColor: "#334455", TextColor: "#223344", AccentColor: "#112233", ButtonTextColor: "#445566",
		HeadingFont: "Georgia, serif", BodyFont: "Verdana, sans-serif", ButtonRadius: 8,
	}, email.Style)
	for _, id := range []int64{3, 4} {
		require.NotNil(t, of[id])
		assert.Equal(t, new(""), of[id].Text)
		assert.Nil(t, of[id].Subject)
		assert.Nil(t, of[id].Style)
	}
	require.NotNil(t, of[5])
	assert.Nil(t, of[5].Text)
	assert.Nil(t, of[5].WhatsappContent)
	require.NotNil(t, of[6])
	assert.Equal(t, new("Written after the upgrade"), of[6].Subject)

	unbranded, err := scoped.New(client, 2).BroadcastVariant().Query().Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, &emailblocks.Style{
		BackgroundColor: "#ffffff", TextColor: "#111827", AccentColor: "#2563eb", ButtonTextColor: "#ffffff",
		HeadingFont: "Arial, Helvetica, sans-serif", BodyFont: "Arial, Helvetica, sans-serif", ButtonRadius: 4,
	}, unbranded.Style)
}
