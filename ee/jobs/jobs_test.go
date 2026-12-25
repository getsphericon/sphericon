package jobs_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/domain/insights/usages"
	"github.com/getsphericon/sphericon/ee/eetest"
	"github.com/getsphericon/sphericon/ee/jobs"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	entusage "github.com/getsphericon/sphericon/ent/usage"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestTheRunnerRegistersTheAbuseDetectorNextToTheOtherJobs(t *testing.T) {
	ext := jobs.Extension(jobs.Deps{})

	kinds := lo.Map(ext.Every, func(p jobextension.Every, _ int) string { return p.Args.Kind() })
	assert.Equal(t, []string{"ee_retention_prune", "ee_usage_refresh", "ee_abuse_detector"}, kinds,
		"retention, usage and the abuse detector; no Erasure is deleted by age (ADR 0215)")
	assert.NotPanics(t, func() { ext.Workers(river.NewWorkers()) })
}

// The Audit log's consumer takes the Audit entries alone, so no other event queues a job of its own.
func TestTheAuditLogsConsumerWantsOnlyAuditEntries(t *testing.T) {
	consumers := jobs.EventConsumers()
	wanted := func(name string) bool {
		return lo.SomeBy(consumers, func(c events.Consumer) bool {
			return c.Wants(events.Published{Envelope: events.Envelope{Name: name}})
		})
	}

	entry, collected := wanted(events.NameAuditEntry), wanted(events.NameCollected)

	assert.True(t, entry)
	assert.False(t, collected)
}

var errBoom = errors.New("boom")

// tick queues the periodic job args and works it: the jobs it fans out into wait in the queue.
func tick(t *testing.T, env *testhelper.TestEnv, args river.JobArgs) {
	t.Helper()
	env.EnqueueJob(t, args)
	env.PerformEnqueuedJobs(t, args)
}

// stateOf is the state of the job of kind queued for the Workspace ws, failing when there is none.
func stateOf(t *testing.T, env *testhelper.TestEnv, kind string, ws int64) rivertype.JobState {
	t.Helper()
	row, ok := lo.Find(env.JobRowsOf(t, kind), func(r *rivertype.JobRow) bool {
		var args jobkind.Workspace
		return json.Unmarshal(r.EncodedArgs, &args) == nil && args.WorkspaceID == ws
	})
	require.Truef(t, ok, "no %s job for workspace %d", kind, ws)
	return row.State
}

// failingRows is an ent hook that fails an update or delete of the type's rows that include id.
func failingRows(typ string, id int64) ent.Hook {
	return func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if rows, ok := m.(interface {
				IDs(ctx context.Context) ([]int64, error)
			}); ok && m.Type() == typ && m.Op().Is(ent.OpUpdate|ent.OpUpdateOne|ent.OpDelete|ent.OpDeleteOne) {
				ids, err := rows.IDs(ctx)
				if err == nil && slices.Contains(ids, id) {
					return nil, errBoom
				}
			}
			return next.Mutate(ctx, m)
		})
	}
}

// failingWorkspace is an ent hook that fails every change that names the Workspace ws.
func failingWorkspace(ws int64) ent.Hook {
	return func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if named, ok := m.(interface{ WorkspaceID() (int64, bool) }); ok {
				if id, set := named.WorkspaceID(); set && id == ws {
					return nil, errBoom
				}
			}
			return next.Mutate(ctx, m)
		})
	}
}

// The usage tick queues a refresh per Workspace; Acme's fails and stays to retry, Globex's
// refreshes its own figures.
func TestTheUsageTickRefreshesEachWorkspaceInAJobOfItsOwn(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	env := eetest.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	env.Unscoped.Usage.Use(failingWorkspace(fixtures.AcmeID))
	kind := jobs.WorkspaceUsageRefreshArgs{}.Kind()

	tick(t, env, jobs.UsageRefreshArgs{})
	env.TryPerformEnqueuedJobs(t, jobs.WorkspaceUsageRefreshArgs{})

	// refreshed is the metrics of the Workspace's current period the refresh computed now.
	refreshed := func(ws int64) []string {
		return env.DB.Scoped(ws).Usage().Query().
			Where(entusage.ComputedAt(now), entusage.PeriodStart(usages.PeriodOf(now))).
			Select(entusage.FieldMetric).StringsX(t.Context())
	}
	acme, acmeMetrics := stateOf(t, env, kind, fixtures.AcmeID), refreshed(fixtures.AcmeID)
	globex, globexMetrics := stateOf(t, env, kind, fixtures.GlobexID), refreshed(fixtures.GlobexID)
	assert.Equal(t, rivertype.JobStateRetryable, acme)
	assert.Empty(t, acmeMetrics)
	assert.Equal(t, rivertype.JobStateCompleted, globex)
	assert.ElementsMatch(t, []string{string(usages.Contacts), string(usages.EmailsSent), string(usages.InFlightSends)}, globexMetrics)
}

// The abuse detector's tick queues a judgement per Workspace: Smuggler's freeze fails and stays
// to retry, Vandelay is frozen all the same.
func TestTheAbuseTickJudgesEachWorkspaceInAJobOfItsOwn(t *testing.T) {
	overDay := time.Now().Add(-100 * 24 * time.Hour) // Vandelay and Smuggler at 15% complaints
	env := eetest.Setup(t, testhelper.WithStaffVolumeFloor(20), testhelper.WithComplaintRateFloor(20), testhelper.WithClock(func() time.Time { return overDay }))
	// The suspension is written in a transaction of env.DB, which inherits its hooks.
	env.DB.Use(failingRows(ent.TypeWorkspace, fixtures.SmugglerID))
	kind := jobs.WorkspaceAbuseDetectionArgs{}.Kind()

	tick(t, env, jobs.AbuseDetectionArgs{})
	env.TryPerformEnqueuedJobs(t, jobs.WorkspaceAbuseDetectionArgs{})

	suspended := func(ws int64) bool { return env.DB.Workspace.GetX(t.Context(), ws).SuspendedAt != nil }
	smuggler, smugglerSuspended := stateOf(t, env, kind, fixtures.SmugglerID), suspended(fixtures.SmugglerID)
	vandelay, vandelaySuspended := stateOf(t, env, kind, fixtures.VandelayID), suspended(fixtures.VandelayID)
	assert.Equal(t, rivertype.JobStateRetryable, smuggler)
	assert.False(t, smugglerSuspended)
	assert.Equal(t, rivertype.JobStateCompleted, vandelay)
	assert.True(t, vandelaySuspended)
}

// juneFirst is past the retention windows below and ClientWindow for every fixture Audit entry
// but Globex's youngest.
var juneFirst = time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

// entries is the ids of the Workspace's Audit entries.
func entries(t *testing.T, env *testhelper.TestEnv, ws int64) []int64 {
	t.Helper()
	return env.DB.Scoped(ws).AuditEntry().Query().IDsX(t.Context())
}

// The retention tick queues a sweep per Workspace: Stuck's prune fails and stays to retry, Sweeper
// prunes its own log.
func TestTheRetentionTickPrunesEachWorkspaceInAJobOfItsOwn(t *testing.T) {
	env := eetest.Setup(t, testhelper.WithClock(func() time.Time { return juneFirst }))
	env.Unscoped.AuditEntry.Use(failingRows(ent.TypeAuditEntry, fixtures.StuckAuditEntryID))
	kind := jobs.WorkspaceRetentionPruneArgs{}.Kind()

	tick(t, env, jobs.RetentionPruneArgs{})
	env.TryPerformEnqueuedJobs(t, jobs.WorkspaceRetentionPruneArgs{})

	stuck, stuckEntries := stateOf(t, env, kind, fixtures.StuckID), entries(t, env, fixtures.StuckID)
	sweeper, sweeperEntries := stateOf(t, env, kind, fixtures.SweeperID), entries(t, env, fixtures.SweeperID)
	assert.Equal(t, rivertype.JobStateRetryable, stuck)
	assert.Equal(t, []int64{fixtures.StuckAuditEntryID}, stuckEntries)
	assert.Equal(t, rivertype.JobStateCompleted, sweeper)
	assert.Empty(t, sweeperEntries)
}

// The retention tick clears the client details of each Workspace in a job of its own: Stuck's
// fails and stays to retry, Forgetter's entries lose theirs.
func TestTheRetentionTickForgetsTheClientsOfEachWorkspaceInAJobOfItsOwn(t *testing.T) {
	env := eetest.Setup(t, testhelper.WithClock(func() time.Time { return juneFirst }))
	env.Unscoped.AuditEntry.Use(failingRows(ent.TypeAuditEntry, fixtures.StuckAuditEntryID))
	kind := jobs.WorkspaceRetentionPruneArgs{}.Kind()

	tick(t, env, jobs.RetentionPruneArgs{})
	env.TryPerformEnqueuedJobs(t, jobs.WorkspaceRetentionPruneArgs{})

	ip := func(id int64) *string {
		return env.Unscoped.AuditEntry.Query().Where(auditentry.ID(id)).OnlyX(t.Context()).IP
	}
	stuck, stuckIP := stateOf(t, env, kind, fixtures.StuckID), ip(fixtures.StuckAuditEntryID)
	forgetter, forgetterIP := stateOf(t, env, kind, fixtures.ForgetterID), ip(fixtures.ForgetterAuditEntryID)
	assert.Equal(t, rivertype.JobStateRetryable, stuck)
	assert.NotNil(t, stuckIP)
	assert.Equal(t, rivertype.JobStateCompleted, forgetter)
	assert.Nil(t, forgetterIP)
}
