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
// request sequence: that the same ask again adds no second job is the rule.
func TestWarehouseFeedQueuesOneJobInPlaceOfAKilledOne(t *testing.T) {
	env := newFeedEnv(t)
	faye := env.SiteActor(t, fixtures.FeedlabOwnerFayeEmail)
	tables := []int64{fixtures.WarehouseFeedTableFeedlabExtraEventsID}
	// test writes: a job that runs in a process that is gone is a state no row can hold
	env.EnqueueJobs(t, lo.Map(tables, func(id int64, _ int) river.JobArgs {
		return warehousefeeds.LoadArgs{WorkspaceID: fixtures.FeedlabID, TableID: id}
	})...)
	env.StampJobsRunning(t, warehousefeeds.LoadArgs{}.Kind(), time.Minute)
	params := siteapi.SiteWarehouseFeedsLoadParams(feedParams(fixtures.ConnectionFeedlabExtraID))

	for range 2 {
		// test writes: that the same ask again adds no second job is the rule
		_, err := faye.SiteWarehouseFeedsLoad(t.Context(), params)
		require.NoError(t, err)
		// test writes: and so is the sweep's. Its own job, worked by the harness, queues with river's test client, which
		// holds no job back as a duplicate
		due, err := testhelper.Module[*warehousefeeds.Module](env.TestEnv).Due(t.Context())
		require.NoError(t, err)
		env.EnqueueJobs(t, lo.Map(due, func(args warehousefeeds.LoadArgs, _ int) river.JobArgs { return args })...)
	}

	queued := lo.Filter(env.feedLoadsQueued(t), func(id int64, _ int) bool { return lo.Contains(tables, id) })
	assert.Equal(t, tables, queued)
}
