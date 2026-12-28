package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A trigger evaluation names its Event: when it occurred and the id its row is stored under. One
// without either fails, as a job whose args do not decode does, and enrolls nobody.
func TestATriggerJobWithoutItsEventFails(t *testing.T) {
	env := testhelper.Setup(t)
	contactID := int64(fixtures.ContactPaidBeforeEnrolledID)
	withoutTime := jobs.EvaluateTriggerArgs{ContactID: contactID, Action: "payment_failed", SourceID: "evt-without-time"}
	withoutSource := jobs.EvaluateTriggerArgs{ContactID: contactID, Action: "payment_failed", OccurredAt: time.Now()}

	for _, args := range []jobs.EvaluateTriggerArgs{withoutTime, withoutSource} {
		args.WorkspaceID = fixtures.AcmeID
		env.EnqueueJob(t, args)
	}

	env.TryPerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})

	rows := env.JobRowsOf(t, jobs.EvaluateTriggerArgs{}.Kind())
	require.NotEmpty(t, rows)
	for _, row := range rows {
		require.NotEmpty(t, row.Errors)
		assert.Contains(t, row.Errors[0].Error, "occurred_at and source_id are required")
	}
	enrollments := enrollmentsOf(t, env, fixtures.AutomationPaymentRecoveryID, contactID)
	assert.Empty(t, enrollments)
}
