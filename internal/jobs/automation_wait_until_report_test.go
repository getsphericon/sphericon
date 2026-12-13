package jobs_test

import (
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// The report counts, for the Wait until's Step, the Enrollments that went on at once in the
// period, by reason (past, no_date) and those beyond_bound apart. Ola's and Uma's trials have
// ended, Pam holds no trial_ends_at and Rex's ends two years ahead.
func TestTheReportCountsTheEnrollmentsAWaitUntilLetGoOnByReason(t *testing.T) {
	newYork := zoneOf(t, "America/New_York")
	env, clock := waitUntilEnv(t, time.Date(2027, time.January, 15, 12, 0, 0, 0, newYork))
	// test writes: the entries are the operation under test: each Wait until computes its due moment, or the reason it has none, as its Enrollment reaches it.
	for _, contactID := range []int64{
		fixtures.ContactJeNewYorkTrialPastID, fixtures.ContactJeNewYorkTrialPastAgainID,
		fixtures.ContactJeNewYorkNoFieldID, fixtures.ContactJeNewYorkTrialBeyondID,
	} {
		enrollOnItsTrigger(t, env, clock, fixtures.AutomationJeNewYorkWaitUntilDateID, contactID)
	}
	stepper := stepperAt(env, newMod(env, resolvingTo(&fakeSender{})), clock.Now)
	env.RunQueuedSteps(t, stepper)

	report := automationReport(t, env, fixtures.AutomationJeNewYorkWaitUntilDateID)

	assert.Equal(t, []externalapi.AutomationWaitUntilFigures{
		{StepId: externalapi.StepId(uuid.MustParse("9a3c1e52-5592-4b6e-8a1d-6f2c3b4a5d02")), Past: 2, NoDate: 1, BeyondBound: 1},
	}, report.WaitUntilSteps)
}
