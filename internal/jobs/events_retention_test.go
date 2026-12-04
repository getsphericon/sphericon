package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/eventretention"
)

// The daily tick runs Event retention (ADR 0019): an analytical Event past the window goes and a
// younger one stays. What the use case deletes is tested in internal/usecase/eventretention.
func TestPruneEventsJobRunsEventRetention(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.EventsRetention = eventsRetention }))
	retention := testhelper.Module[*eventretention.UseCase](env)
	w := jobs.NewPruneWorker[jobs.PruneEventsArgs](jobs.Deps{EventRetention: retention})

	require.NoError(t, w.Work(t.Context(), job(jobs.PruneEventsArgs{})))

	left := env.DB.Event.Query().
		Where(event.IDIn(fixtures.EventOldAnalyticalID, fixtures.EventRecentAnalyticalID)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.EventRecentAnalyticalID}, left)
}
