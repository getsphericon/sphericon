package automationsunchecked_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations/automationsunchecked"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// cancelFor runs CancelPending for a Contact the way Erasure does, in its purging transaction.
func cancelFor(t *testing.T, env *testhelper.TestEnv, contactID int64) error {
	t.Helper()
	return env.CancelPendingFor(t, contactID, automationsunchecked.New(env.Bus).CancelPending)
}

func runIDsOf(t *testing.T, env *testhelper.TestEnv, kind string) []any {
	t.Helper()
	return lo.Map(env.JobsOf(t, kind), func(args map[string]any, _ int) any { return args["run_id"] })
}

func TestCancelPendingRemovesTheContactsQueuedCallsAndKeepsOthers(t *testing.T) {
	env := testhelper.Setup(t)
	for _, id := range []int64{
		fixtures.AutomationRunErasableID, fixtures.AutomationRunErasableHTTPFailedID,
		fixtures.AutomationRunBystanderHTTPFailedID,
	} {
		env.EnqueueJob(t, automations.RunStepArgs{WorkspaceID: fixtures.InitechID, RunID: id})
		env.EnqueueJob(t, automations.RunHTTPStepArgs{WorkspaceID: fixtures.InitechID, RunID: id})
	}
	env.EnqueueJob(t, jobs.EvaluateTriggerArgs{WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID, Action: "x", OccurredAt: time.Now(), SourceID: "evt-1"})
	env.EnqueueJob(t, jobs.EvaluateTriggerArgs{WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactBystanderID, Action: "x", OccurredAt: time.Now(), SourceID: "evt-2"})

	err := cancelFor(t, env, fixtures.ContactErasableID)
	require.NoError(t, err)

	bystander := []any{float64(fixtures.AutomationRunBystanderHTTPFailedID)}
	stepRuns := runIDsOf(t, env, jobkind.RunStep.Kind)
	assert.Equal(t, bystander, stepRuns)
	httpRuns := runIDsOf(t, env, jobkind.HTTPStep.Kind)
	assert.Equal(t, bystander, httpRuns)
	left := env.JobsOf(t, jobkind.EvaluateTrigger.Kind)
	leftContacts := lo.Map(left, func(args map[string]any, _ int) any { return args["contact_id"] })
	assert.Equal(t, []any{float64(fixtures.ContactBystanderID)}, leftContacts)
}
