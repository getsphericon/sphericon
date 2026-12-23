package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/frequencycount"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// acmeEmailCountRows selects the ids of Acme's Frequency count rows of the email address, however
// old.
func acmeEmailCountRows(t *testing.T, env *testhelper.TestEnv, address string) []int64 {
	t.Helper()
	ids, err := env.Unscoped.FrequencyCount.Query().
		Where(frequencycount.WorkspaceID(fixtures.AcmeID), frequencycount.ChannelEQ(channels.Email), frequencycount.Destination(address)).
		IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// The count is kept seven days, the longest period a cap may have (ADR 0178). Fixtures:
// FrequencyCountExpired was counted eight days ago, FrequencyCountRecent an hour ago.
func TestPruneFrequencyCountsDeletesTheRowsOlderThanSevenDays(t *testing.T) {
	env := testhelper.Setup(t)
	w := jobs.NewPeriodicWorker[jobs.PruneFrequencyCountsArgs](jobs.Deps{FrequencyCaps: testhelper.Module[*frequencycap.Module](env), Unscoped: env.Unscoped})

	require.NoError(t, w.Work(t.Context(), job(jobs.PruneFrequencyCountsArgs{})))

	expired := acmeEmailCountRows(t, env, fixtures.FrequencyCountExpiredDestination)
	assert.Empty(t, expired, "the row counted eight days ago goes")
	recent := acmeEmailCountRows(t, env, fixtures.FrequencyCountRecentDestination)
	assert.Equal(t, []int64{fixtures.FrequencyCountRecentID}, recent, "the row counted an hour ago stays")
}
