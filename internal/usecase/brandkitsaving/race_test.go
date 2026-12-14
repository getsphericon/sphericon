package brandkitsaving_test

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/brandkitsaving"
)

var kit = brandkits.Input{
	Revision:    new(int64(1)),
	AccentColor: "#ff5500", TextColor: "#102030", BackgroundColor: "#f0f4f8",
	HeadingFont: "Georgia, serif", BodyFont: "Verdana, sans-serif", LogoURL: "https://cdn.example.com/logo.png",
	ButtonTextColor: "#fefefe", ButtonRadius: 12, Footer: json.RawMessage(`[{"type":"paragraph","content":[{"type":"text","text":"Umbrella, 1 Main St","styles":{}}]}]`),
}

// A first save that a concurrent first save beat to the row finds the Brand kit there when its
// insert goes ahead (ON CONFLICT DO NOTHING), saved since the revision it was made on (ADR 0119): it
// is refused rather than replacing the first save's values, and its starter Templates go with it.
func TestAFirstSaveThatLosesTheRaceIsRefusedAndMakesNoStarters(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	scope := env.DB.Scoped(fixtures.UmbrellaID)
	ctx := t.Context()
	first := kit
	first.AccentColor = "#000000"
	winner, err := brandkits.PrepareSave(first)
	require.NoError(t, err)

	// The concurrent first save's Brand kit, held uncommitted while the other runs.
	release := env.HoldOpen(t, events.Ingest(scope), func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: the winner's first save is the write the losing save under test races against
		_, err := brandkits.New().SaveIn(ctx, ts, winner)
		return err
	})

	saving := testhelper.Module[*brandkitsaving.UseCase](env)
	errs := env.QueueBehind(t, release,
		testhelper.Writer{Name: "second first save", Run: func() error {
			_, err := saving.Save(ctx, events.Ingest(scope), kit)
			return err
		}})

	require.ErrorIs(t, errs["second first save"], brandkits.ErrRevisionChanged)
	stored, err := scope.BrandKit().Query().Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, "#000000", stored.AccentColor, "the first save's values stay")
	names := lo.Map(brandkits.Starters(winner.Kit()), func(s brandkits.Starter, _ int) string { return s.Name })
	starters := scope.EmailTemplate().Query().Where(emailtemplate.NameIn(names...)).IDsX(ctx)
	assert.Empty(t, starters, "the losing save makes no starter Templates")
}
