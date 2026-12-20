package jobs_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// The harness's step execution is the container's, with production's run fence: an Enrollment that
// exits after its step read it, before the send, gets no message.
func TestHarnessStepsRefuseASendOfARunThatExitedAfterItWasRead(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	runID := int64(fixtures.AutomationRunJobsEmailsThenTagAliceID)
	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	queueStep(t, env, runID)

	// The send step reads the Contact after it read the Enrollment and before the fence: the first
	// such read exits the Enrollment, as an exit arriving in that window does.
	exited := false
	env.DB.Contact.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			if !exited {
				exited = true
				// test writes: the exit that lands between the step's read of the run and its fence is the operation under test
				_, err := env.ExitEnrollment(ctx, env.DB.Scoped(run.WorkspaceID), run.AutomationID, run.ContactID)
				require.NoError(t, err)
			}
			return next.Query(ctx, q)
		})
	}))

	env.RunQueuedSteps(t, env.Steps())

	require.True(t, exited, "the exit ran inside the step")
	assert.Equal(t, runstate.ProgressStateExited, env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
	assert.Empty(t, mailSubjects(env), "the fence refused the send")
}

// A step of an Enrollment that exited before the step started sends nothing through the harness's
// step execution either.
func TestHarnessStepsSendNothingForAnExitedRun(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunJobsExitedOnEmailID)
	queueStep(t, env, runID)

	env.RunQueuedSteps(t, env.Steps())

	assert.Empty(t, mailSubjects(env))
	assert.Equal(t, runstate.ProgressStateExited, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
}
