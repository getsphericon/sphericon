package site_test

import (
	"context"
	"errors"
	"testing"

	entgo "entgo.io/ent"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The first save is one transaction: a starter Template that cannot be written takes the Brand
// kit and the Templates already made with it.
func TestSiteBrandKitFirstSaveIsAtomicWithItsStarterTemplates(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.VandelayID)
	before := s.EmailTemplate().Query().IDsX(ctx)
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
	c := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)

	_, err := c.SiteBrandKitSave(ctx, brandKitInput(), siteapi.SiteBrandKitSaveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VandelayID)})
	require.ErrorContains(t, err, "code 500")

	kit := getBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.VandelayID))
	assert.False(t, kit.Saved, "no Brand kit without its starters")
	after := s.EmailTemplate().Query().IDsX(ctx)
	assert.ElementsMatch(t, before, after, "no starter Template without the Brand kit")
}
