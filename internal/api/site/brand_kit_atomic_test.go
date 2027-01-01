package site_test

import (
	"context"
	"errors"
	"testing"

	entgo "entgo.io/ent"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The first save is one transaction: a starter Template that cannot be written takes the Brand
// kit and the Templates already made with it.
func TestSiteBrandKitFirstSaveIsAtomicWithItsStarterTemplates(t *testing.T) {
	env := testhelper.Setup(t)
	made := 0
	env.DB.Use(func(next entgo.Mutator) entgo.Mutator {
		return entgo.MutateFunc(func(ctx context.Context, m entgo.Mutation) (entgo.Value, error) {
			if m.Type() == ent.TypeEmailTemplate {
				made++
				if made == 3 {
					return nil, errors.New("injected failure")
				}
			}
			return next.Mutate(ctx, m)
		})
	})
	art := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.VandelayID)}
	form := fakeBrandKitForm(gofakeit.New(1))

	_, err := art.SiteBrandKitSave(t.Context(), form, params)

	require.ErrorContains(t, err, "code 500")
	kits := scoped.New(env.DB, fixtures.VandelayID).BrandKit().Query().IDsX(t.Context())
	assert.Empty(t, kits, "no Brand kit without its starters")
	templates := scoped.New(env.DB, fixtures.VandelayID).EmailTemplate().Query().IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.TemplateVandelayID}, templates, "no starter Template without the Brand kit")
}
