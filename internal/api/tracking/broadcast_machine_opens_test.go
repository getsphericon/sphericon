package tracking_test

import (
	"testing"
	"time"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// broadcastReport is the report of Scanned's Broadcast, once the projection ran.
func broadcastReport(t *testing.T, env *testhelper.TestEnv) broadcasts.Report {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	report, err := testhelper.Module[*broadcasts.Views](env).Report(t.Context(), scoped.New(env.DB, fixtures.ScannedID), fixtures.BroadcastScannedID)
	require.NoError(t, err)
	return report
}

// Every Event is kept (ADR 0215): an email Broadcast 500 days old still has its machine opens
// counted.
func TestAnEmailBroadcast500DaysOldKeepsItsMachineOpenCount(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow())
	pixel := openPath(t, env, fixtures.OutboundMessageScannedFirstID)

	hit(t, env, pixel, scannerUA, personAddr)

	clock.Advance(500 * 24 * time.Hour)
	report := broadcastReport(t, env)
	assert.Equal(t, new(2), report.MachineOpenedCount)
}
