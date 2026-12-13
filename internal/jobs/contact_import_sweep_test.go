package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contactimport"
	"github.com/getsphericon/sphericon/ent/contactimportreportrow"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// sweepContactImports works the periodic sweep of the CSV imports, as river runs it, and the
// checks of the running imports' jobs it queues.
func sweepContactImports(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	env.EnqueueJob(t, jobs.SweepContactImportsArgs{})
	env.PerformEnqueuedJobs(t, jobs.SweepContactImportsArgs{}, jobs.RecoverContactImportArgs{})
}

// What a CSV import keeps of personal data expires (ADR 0138): an upload that never ran after a
// day, a report seven days after its run ended; a younger upload and an unexpired report stay,
// and an import whose report expired keeps its row.
func TestTheSweepDeletesAbandonedUploadsAndOldReports(t *testing.T) {
	at := time.Now()
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	ctx := t.Context()
	exists := func(id int64) bool {
		ok, err := env.Unscoped.ContactImport.Query().Where(contactimport.ID(id)).Exist(ctx)
		require.NoError(t, err)
		return ok
	}
	reportRows := func(id int64) int {
		n, err := env.Unscoped.ContactImportReportRow.Query().Where(contactimportreportrow.ContactImportID(id)).Count(ctx)
		require.NoError(t, err)
		return n
	}

	at = env.FixturesNow().Add(time.Hour)
	sweepContactImports(t, env)

	assert.False(t, exists(fixtures.ContactImportGlobexUploadedID), "an upload a day old that never ran")
	assert.True(t, exists(fixtures.ContactImportJcImportTenUploadedID), "an upload of the hour")
	assert.Equal(t, 1, reportRows(fixtures.ContactImportAcmeDoneID), "a report that expires in four days")

	at = env.FixturesNow().Add(5 * 24 * time.Hour)
	sweepContactImports(t, env)

	assert.Zero(t, reportRows(fixtures.ContactImportAcmeDoneID), "a report seven days old")
	assert.True(t, exists(fixtures.ContactImportAcmeDoneID), "the import that ended stays")
}

// importOf is the import id of the Workspace ws as it stands.
func importOf(t *testing.T, env *testhelper.TestEnv, ws, id int64) contactimports.View {
	t.Helper()
	v, err := testhelper.Module[*contactimports.Module](env).Get(t.Context(), env.DB.Scoped(ws), id)
	require.NoError(t, err)
	return v
}

// A run whose job is gone (its process killed on the job's last try, river gave up on it unseen)
// is queued again by the sweep and resumes from its checkpoint to the end.
func TestTheSweepResumesARunWhoseJobIsGone(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.ContactImportJcImportBigRunningID)
	// A first try wrote a batch, then its process died and its job went with it.
	// test writes: the first batch of the run is the operation under test: the sweep must resume a run whose first try wrote it from its checkpoint, not from the start
	first := testhelper.Module[*contactimports.Module](env).Work(ctx, env.DB.Scoped(fixtures.JcImportBigID), contactimports.WorkInput{
		ImportID: id, Attempt: jobrun.Attempt{Number: 1, Limit: contactimports.RunAttempts}, Until: env.FixturesNow().Add(-time.Hour),
	})
	require.NoError(t, first.Err)

	sweepContactImports(t, env)
	env.PerformEnqueuedJobs(t, contactimports.RunArgs{})
	done := importOf(t, env, fixtures.JcImportBigID, id)

	assert.Equal(t, contactimport.ProgressStateDone, done.Import.ProgressState)
	assert.Equal(t, 1500, done.Import.Processed)
	assert.Equal(t, 1500, done.Import.Created)
}

// A run the sweep queued again is cancelled as any running import is.
func TestARunTheSweepResumedIsCancelled(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.ContactImportJcImportTenRunningID)

	sweepContactImports(t, env)
	// test writes: cancelling after the sweep queued the run again is the operation under test: the resumed run must be cancelled like any running import
	_, err := testhelper.Module[*contactimports.Module](env).Cancel(t.Context(), env.DB.Scoped(fixtures.JcImportTenID), id)
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, contactimports.RunArgs{})

	cancelled := importOf(t, env, fixtures.JcImportTenID, id)
	assert.Equal(t, contactimport.ProgressStateCancelled, cancelled.Import.ProgressState)
}

// A run whose job is still waiting or working is left to it: the sweep queues no second one.
func TestTheSweepLeavesARunWhoseJobIsLive(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.ContactImportJcImportTenRunningID)
	env.EnqueueJob(t, contactimports.RunArgs{Workspace: jobkind.Workspace{WorkspaceID: fixtures.JcImportTenID}, ImportID: id})

	sweepContactImports(t, env)

	runs := queuedArgs[contactimports.RunArgs](t, env, contactimports.RunArgs{}.Kind())
	runImports := lo.Map(runs, func(args contactimports.RunArgs, _ int) int64 { return args.ImportID })
	// The other running import of the fixtures has no job, so the sweep queues its one: only this import's runs are counted.
	assert.Equal(t, []int64{id}, lo.Filter(runImports, func(imp int64, _ int) bool { return imp == id }))
	running := importOf(t, env, fixtures.JcImportTenID, id)
	assert.Zero(t, running.Import.Recoveries)
}

// A run whose job keeps vanishing is queued again a bounded number of times, then fails, keeping
// what it wrote, so it no longer holds the Workspace's one run.
func TestARunWhoseJobKeepsVanishingEndsFailed(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.ContactImportJcImportTenRunningID)

	for range contactimports.RunRecoveries + 1 {
		env.DeleteJobs(t, contactimports.RunArgs{})
		sweepContactImports(t, env)
	}

	failed := importOf(t, env, fixtures.JcImportTenID, id)
	assert.Equal(t, contactimport.ProgressStateFailed, failed.Import.ProgressState)
	assert.Equal(t, contactimports.RunRecoveries, failed.Import.Recoveries)
}
