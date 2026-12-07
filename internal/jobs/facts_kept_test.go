package jobs_test

import (
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/stretchr/testify/assert"

	eejobs "github.com/getsphericon/sphericon/ee/jobs"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/ent/erasure"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// oldEvents are the fixture Events 500 days old, of every kind of action: deliveries, opens and
// bounces as much as consent proof, complaints and unsubscribes.
var oldEvents = []int64{
	fixtures.EventOldAnalyticalID, fixtures.EventOldAnalyticalSentID, fixtures.EventOldAnalyticalSoftBounceID,
	fixtures.EventOldDeliveredID, fixtures.EventOldDelayedID, fixtures.EventOldDroppedID,
	fixtures.EventOldConfirmedID, fixtures.EventOldSmsConfirmedID, fixtures.EventOldComplainedID,
	fixtures.EventOldUnsubscribedID, fixtures.EventOldHardBounceID, fixtures.EventOldSmsUnsubscribedID,
	fixtures.EventOldTelegramUnsubscribedID, fixtures.EventOldTelegramBoundID, fixtures.EventOldTelegramResubscribedID,
}

// No fact is deleted for being old (ADR 0215): with the clock a thousand days ahead and the daily
// prunes run, the Events of every action, the Rule Firings, the Skipped entries and the Erasures
// stream rows are all still there.
func TestTheDailyJobsKeepEveryFactWhateverItsAge(t *testing.T) {
	later := time.Now().Add(1000 * 24 * time.Hour)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return later }))
	ctx := t.Context()
	daily := []river.JobArgs{
		jobs.PruneReceiptsArgs{}, jobs.PruneTrackingAttemptsArgs{}, jobs.PruneFrequencyCountsArgs{},
		eejobs.RetentionPruneArgs{},
	}
	for _, args := range daily {
		env.EnqueueJob(t, args)
	}
	env.PerformEnqueuedJobs(t, daily...)
	// The Edition's tick fans out into a prune per Workspace.
	env.PerformEnqueuedJobs(t, eejobs.WorkspaceRetentionPruneArgs{})

	kept := env.DB.Event.Query().Where(event.IDIn(oldEvents...)).IDsX(ctx)
	assert.ElementsMatch(t, oldEvents, kept, "Events of every action")
	firings := env.DB.RuleFiring.Query().Where(rulefiring.IDIn(fixtures.RuleFiringExpiredID, fixtures.RuleFiringDoneID)).IDsX(ctx)
	assert.ElementsMatch(t, []int64{fixtures.RuleFiringExpiredID, fixtures.RuleFiringDoneID}, firings)
	skipped := env.DB.AutomationSkippedEntry.Query().Where(automationskippedentry.ID(fixtures.SkippedEntryExpiredID)).IDsX(ctx)
	assert.Equal(t, []int64{fixtures.SkippedEntryExpiredID}, skipped)
	erasures := env.DB.Erasure.Query().Where(erasure.IDIn(fixtures.AcmeOldErasureID, fixtures.AcmeRecentErasureID)).IDsX(ctx)
	assert.ElementsMatch(t, []int64{fixtures.AcmeOldErasureID, fixtures.AcmeRecentErasureID}, erasures)
}
