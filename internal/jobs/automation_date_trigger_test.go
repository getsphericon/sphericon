package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The date scheduler's tick (ADR 0126) queues the decision of each active date-triggered
// Automation, and the decision enrolls the Contacts whose occurrence came: a birthday at 10:00 is
// enrolled by the first tick after it, and ticks that come round again enroll no one twice.
func TestTheDateTickEnrollsTheContactsWhoseOccurrenceCame(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2027, time.March, 13, 12, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	// Liam's birthday is 14 March (1994) and the Birthday greeting Automation of Acme starts on it at 10:00 in
	// his zone, America/New_York: 14:00 UTC once daylight saving began that day.
	clock.Set(time.Date(2027, time.March, 14, 14, 1, 0, 0, time.UTC))
	env.EnqueueJobs(t, jobs.DateTickArgs{}, jobs.DateTickArgs{})
	env.PerformEnqueuedJobs(t, jobs.DateTickArgs{}, jobs.DecideOccurrencesArgs{})
	clock.Set(time.Date(2027, time.March, 14, 14, 2, 0, 0, time.UTC))
	env.EnqueueJob(t, jobs.DateTickArgs{})
	env.PerformEnqueuedJobs(t, jobs.DateTickArgs{}, jobs.DecideOccurrencesArgs{})

	run, err := env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationBirthdayGreetingID), automationrun.ContactID(fixtures.ContactLiamID)).
		Only(ctx)
	require.NoError(t, err, "Liam has one Enrollment")
	assert.Equal(t, time.Date(2027, time.March, 14, 14, 0, 0, 0, time.UTC), run.BeganAt.UTC())
}
