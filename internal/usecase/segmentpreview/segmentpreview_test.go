package segmentpreview_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/segmentpreview"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

func TestTelegramPreviewCountsTheContactsBoundToTheRoutedBot(t *testing.T) {
	env := testhelper.Setup(t)
	preview := testhelper.Module[*segmentpreview.UseCase](env)
	for name, tc := range map[string]struct {
		workspace  int64
		id         *int64
		recipients int
	}{
		"without a default bot": {fixtures.GlobexID, nil, 0},
		"default bot":           {fixtures.DuffID, nil, 2},
		"named bot":             {fixtures.DuffID, new(int64(fixtures.IntegrationDuffTelegramID)), 2},
		"unavailable bot":       {fixtures.DuffID, new(int64(fixtures.IntegrationGlobexID)), 0},
	} {
		t.Run(name, func(t *testing.T) {
			counts, err := preview.Run(t.Context(), scoped.New(env.DB, tc.workspace), segmentpreview.Input{
				Channel: new(channels.Telegram), IntegrationID: tc.id,
			})
			require.NoError(t, err)
			require.Equal(t, new(tc.recipients), counts.Recipients)
		})
	}
}
