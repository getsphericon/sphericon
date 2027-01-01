package jobs_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// A step job of an Enrollment Deactivate ended, which comes due afterwards, sends nothing and leaves
// the Enrollment exited on its Step (ADR 0046, ADR 0212).
func TestAStepJobOfAnEnrollmentDeactivateEndedSendsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	runID := int64(fixtures.AutomationRunPublishGreetingCarolID)
	queueStep(t, env, runID)
	// test writes: the Deactivate is the operation under test: the queued step job must find the Enrollment ended
	_, err := testhelper.Module[*automations.Module](env).Deactivate(ctx, scoped.New(env.DB, fixtures.AcmeID), fixtures.AutomationJeGreetingDraftedID)
	require.NoError(t, err)
	fs := newMailbox()

	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs.sender)))

	assert.Empty(t, fs.sent(), "nothing is sent after Deactivate")
	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, runstate.ProgressStateExited, run.ProgressState)
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID))
	queued := queuedSteps(t, env)
	assert.Empty(t, queued, "no later step is queued")
}
