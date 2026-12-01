package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// eventsRetention is the Event retention window the skipped entries expire with.
const eventsRetention = 400 * 24 * time.Hour

// welcomeSkipped is the ids of the Welcome series' skipped entries, as the automations module lists
// them.
func welcomeSkipped(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	page, err := testhelper.Module[*automations.Module](env).SkippedEntries(t.Context(), env.DB.Scoped(fixtures.AcmeID),
		pagination.Params{Page: 1, PageSize: 100}, automations.SkippedEntriesFilter{AutomationID: fixtures.AutomationWelcomeSeriesID})
	require.NoError(t, err)
	return lo.Map(page.Items, func(e *ent.AutomationSkippedEntry, _ int) int64 { return e.ID })
}

// pruneSkippedEntries works the daily prune of skipped entries with the configured Event retention.
func pruneSkippedEntries(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	w := jobs.NewPruneWorker[jobs.PruneSkippedEntriesArgs](jobs.Deps{Automations: testhelper.Module[*automations.Module](env), Ent: env.DB})
	require.NoError(t, w.Work(t.Context(), job(jobs.PruneSkippedEntriesArgs{})))
}

// Skipped entries expire with the analytical Events (ADR 0019): the one past the window goes, the
// younger ones stay, and a zero retention keeps them all.
func TestPruneSkippedEntriesDeletesThosePastTheEventsWindow(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.EventsRetention = eventsRetention }))

	pruneSkippedEntries(t, env)

	left := welcomeSkipped(t, env)
	assert.ElementsMatch(t, []int64{fixtures.SkippedEntryWelcomeLiamID, fixtures.SkippedEntryWelcomeEmmaID}, left)
}

func TestPruneSkippedEntriesKeepsThemWhenRetentionIsZero(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.EventsRetention = 0 }))

	pruneSkippedEntries(t, env)

	left := welcomeSkipped(t, env)
	assert.Contains(t, left, int64(fixtures.SkippedEntryExpiredID))
}
