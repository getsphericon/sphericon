package site_test

import (
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A process that was killed leaves its jobs running, with nobody to end them. Every ask after it, of a Member and of the
// sweep, queues one job for a table in place of the killed one.
//
// request sequence: that the same ask again adds no second job is the rule of the last case.
func TestWarehouseFeedQueuesOneJobInPlaceOfAKilledOne(t *testing.T) {
	type ask func(t *testing.T, env *feedEnv)
	member := func(t *testing.T, env *feedEnv) {
		t.Helper()
		faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
		params := siteapi.SiteWarehouseFeedsLoadParams(feedParams(fixtures.ConnectionFeedlabExtraID))
		// test writes: the Member's ask is the operation under test
		_, err := faye.SiteWarehouseFeedsLoad(t.Context(), params)
		require.NoError(t, err)
	}
	sweep := func(t *testing.T, env *feedEnv) {
		t.Helper()
		// test writes: the sweep is the operation under test. Its own job, worked by the harness, queues with river's test
		// client, which holds no job back as a duplicate
		due, err := testhelper.Module[*warehousefeeds.Module](env.TestEnv).Due(t.Context())
		require.NoError(t, err)
		env.EnqueueJobs(t, lo.Map(due, func(args warehousefeeds.LoadArgs, _ int) river.JobArgs { return args })...)
	}
	for name, asks := range map[string][]ask{
		"a Member asks":        {member},
		"the sweep comes":      {sweep},
		"both, and both again": {member, sweep, member, sweep},
	} {
		t.Run(name, func(t *testing.T) {
			env := newFeedEnv(t)
			table := int64(fixtures.WarehouseFeedTableFeedlabExtraEventsID)
			// test writes: a job that runs in a process that is gone is a state no row can hold
			env.EnqueueJob(t, warehousefeeds.LoadArgs{WorkspaceID: fixtures.FeedlabID, TableID: table})
			env.StampJobsRunning(t, warehousefeeds.LoadArgs{}.Kind(), time.Minute)

			for _, ask := range asks {
				ask(t, env)
			}

			queued := lo.Filter(env.feedLoadsQueued(t), func(id int64, _ int) bool { return id == table })
			assert.Equal(t, []int64{table}, queued)
		})
	}
}
