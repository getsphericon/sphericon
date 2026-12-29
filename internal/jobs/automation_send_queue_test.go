package jobs_test

import (
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// stepQueues are the queues of the step jobs that wait, oldest first.
func stepQueues(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	rows := env.JobRowsOf(t, automations.RunStepArgs{}.Kind())
	return lo.Map(rows, func(j *rivertype.JobRow, _ int) string { return j.Queue })
}

// A send waits for its slot in its worker, so its Steps have workers of their own and every other Step
// runs on the default queue. One job of the Enrollment waits at a time, whichever queue it is in, so its
// Steps run in order.
func TestEachStepOfAnEnrollmentWaitsInTheQueueOfItsKind(t *testing.T) {
	env := testhelper.Setup(t)
	enrollVia(t, env, fixtures.AutomationJobsEmailsThenTagID, fixtures.ContactBobID)
	steps := stepperOf(env, resolvingTo(newMailbox().sender))
	walked := make([][]string, 0, 4)

	for range 4 {
		walked = append(walked, stepQueues(t, env))
		ran := env.RunNextStep(t, steps)
		require.True(t, ran)
	}

	assert.Equal(t, [][]string{{automations.QueueSends}, {river.QueueDefault}, {automations.QueueSends}, {river.QueueDefault}}, walked,
		"an email, a wait, an email and a tag")
	left := stepQueues(t, env)
	assert.Empty(t, left)
	worked := jobs.Queues()
	assert.Positive(t, worked[automations.QueueSends].MaxWorkers)
}
