package tracking_test

import (
	"testing"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// scannedHours are the opens by hour of Scanned's last 30 days.
func scannedHours(t *testing.T, env *testhelper.TestEnv) *analyticsreport.OpensByHour {
	t.Helper()
	report, err := testhelper.Module[*analyticsreport.UseCase](env).OpensByHour(t.Context(), scoped.New(env.DB, fixtures.ScannedID), reportday.Last(30))
	require.NoError(t, err)
	return report
}

// scannedEmail is Scanned's email report of the last 30 days, once the projection ran.
func scannedEmail(t *testing.T, env *testhelper.TestEnv) *analyticsreport.EmailReport {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	report, err := testhelper.Module[*analyticsreport.UseCase](env).Email(t.Context(), scoped.New(env.DB, fixtures.ScannedID), reportday.Last(30))
	require.NoError(t, err)
	return report
}

// Scanned's rows are machine opens of two messages of a Broadcast, of a transactional message and
// of one sent outside both periods: only the two of the send cohort are counted, and they are no
// opens, on the analytics report and on the Broadcast's.
func TestMachineOpensOfTheSendCohortAreCountedBesideNoOpens(t *testing.T) {
	env := testhelper.Setup(t)

	email := scannedEmail(t, env)

	hours := scannedHours(t, env)
	report := broadcastReport(t, env)
	opened := lo.SumBy(email.Series, func(p analyticsreport.EmailPoint) int { return p.Opened })
	assert.Equal(t, 2, email.Current.MachineOpened)
	assert.Zero(t, email.Current.Opened)
	assert.Zero(t, email.Previous.MachineOpened)
	assert.Zero(t, opened)
	assert.Zero(t, hours.Total)
	assert.Equal(t, new(2), report.MachineOpenedCount)
	assert.Equal(t, new(0), report.Opened)
	assert.Equal(t, new(float32(0)), report.OpenRate)
}

// A person's open of a message a machine already opened counts once as an open, and the message
// stays one machine-opened message.
func TestAPersonsOpenCountsBesideTheMachinesOfTheSameMessage(t *testing.T) {
	env := testhelper.Setup(t)
	pixel := openPath(t, env, fixtures.OutboundMessageScannedFirstID)

	hit(t, env, pixel, personUA, personAddr)

	email := scannedEmail(t, env)
	report := broadcastReport(t, env)
	assert.Equal(t, 2, email.Current.MachineOpened)
	assert.Equal(t, 1, email.Current.Opened)
	assert.Equal(t, new(2), report.MachineOpenedCount)
	assert.Equal(t, new(1), report.Opened)
	assert.Equal(t, new(float32(0.5)), report.OpenRate)
}
