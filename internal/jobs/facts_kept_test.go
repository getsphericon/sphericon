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
// bounces as much as consent proof, complaints, unsubscribes and the texts and messages in.
var oldEvents = []int64{
	fixtures.EventOldPageViewID, fixtures.EventOldSentID, fixtures.EventOldSoftBounceID,
	fixtures.EventOldDeliveredID, fixtures.EventOldDelayedID, fixtures.EventOldDroppedID,
	fixtures.EventOldConfirmedID, fixtures.EventOldSmsConfirmedID, fixtures.EventOldComplainedID,
	fixtures.EventOldUnsubscribedID, fixtures.EventOldHardBounceID, fixtures.EventOldSmsUnsubscribedID,
	fixtures.EventOldTelegramUnsubscribedID, fixtures.EventOldTelegramBoundID, fixtures.EventOldTelegramResubscribedID,
	fixtures.EventOldClickID, fixtures.EventOldSmsReceivedID, fixtures.EventOldTelegramReceivedID,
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

	kept := env.Unscoped.Event.Query().Where(event.IDIn(oldEvents...)).IDsX(ctx)
	assert.ElementsMatch(t, oldEvents, kept, "Events of every action")
	firings := env.Unscoped.RuleFiring.Query().Where(rulefiring.IDIn(fixtures.RuleFiringOldID, fixtures.RuleFiringDoneID)).IDsX(ctx)
	assert.ElementsMatch(t, []int64{fixtures.RuleFiringOldID, fixtures.RuleFiringDoneID}, firings)
	skipped := env.Unscoped.AutomationSkippedEntry.Query().Where(automationskippedentry.ID(fixtures.SkippedEntryOldID)).IDsX(ctx)
	assert.Equal(t, []int64{fixtures.SkippedEntryOldID}, skipped)
	erasures := env.Unscoped.Erasure.Query().Where(erasure.IDIn(fixtures.AcmeOldErasureID, fixtures.AcmeRecentErasureID)).IDsX(ctx)
	assert.ElementsMatch(t, []int64{fixtures.AcmeOldErasureID, fixtures.AcmeRecentErasureID}, erasures)
}
