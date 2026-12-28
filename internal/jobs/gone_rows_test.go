package jobs_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/joindomains"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// workOnce queues the job of args, works it once and returns it as river holds it.
func workOnce(t *testing.T, env *testhelper.TestEnv, args river.JobArgs) *rivertype.JobRow {
	t.Helper()
	env.EnqueueJob(t, args)
	env.TryPerformEnqueuedJobs(t, args)
	rows := env.JobRowsOf(t, args.Kind())
	require.NotEmpty(t, rows)
	return rows[len(rows)-1]
}

func TestTheCheckOfARemovedJoinDomainEndsOnItsFirstAttempt(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the removal whose waiting check is asserted to end
	err := testhelper.Module[*joindomains.Module](env).Remove(t.Context(), env.DB.Scoped(fixtures.JtJoinID), fixtures.JoinDomainJtJoinVerifiedID)
	require.NoError(t, err)

	check := workOnce(t, env, jobs.VerifyJoinDomainArgs{WorkspaceID: fixtures.JtJoinID, JoinDomainID: fixtures.JoinDomainJtJoinVerifiedID})

	assert.Equal(t, rivertype.JobStateCancelled, check.State)
	assert.Equal(t, 1, check.Attempt)
}

func TestTheCheckOfAGoneSendingDomainEndsOnItsFirstAttempt(t *testing.T) {
	env := testhelper.Setup(t)

	check := workOnce(t, env, jobs.VerifySendingDomainArgs{WorkspaceID: fixtures.AcmeID, SendingDomainID: 999999})

	assert.Equal(t, rivertype.JobStateCancelled, check.State)
	assert.Equal(t, 1, check.Attempt)
}

func TestThePlanOfAGoneBroadcastEndsOnItsFirstAttempt(t *testing.T) {
	env := testhelper.Setup(t)

	plan := workOnce(t, env, broadcasts.SendArgs{WorkspaceID: fixtures.AcmeID, BroadcastID: 999999})

	assert.Equal(t, rivertype.JobStateCancelled, plan.State)
	assert.Equal(t, 1, plan.Attempt)
}

// The scope of a job is the Workspace of its args, so a row of another Workspace is not found.
func TestAJobThatNamesAJoinDomainOfAnotherWorkspaceDoesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	before := env.Unscoped.JoinDomain.GetX(t.Context(), fixtures.JoinDomainJtJoinVerifiedID)

	workOnce(t, env, jobs.VerifyJoinDomainArgs{WorkspaceID: fixtures.GlobexID, JoinDomainID: fixtures.JoinDomainJtJoinVerifiedID})

	row := env.Unscoped.JoinDomain.GetX(t.Context(), fixtures.JoinDomainJtJoinVerifiedID)
	assert.NotNil(t, row.VerifiedAt)
	assert.Equal(t, before.LastCheckedAt, row.LastCheckedAt)
}

func TestAJobThatNamesASendingDomainOfAnotherWorkspaceDoesNothing(t *testing.T) {
	env := testhelper.Setup(t)

	workOnce(t, env, jobs.VerifySendingDomainArgs{WorkspaceID: fixtures.GlobexID, SendingDomainID: fixtures.SendingDomainGoneAID})

	row := env.Unscoped.SendingDomain.GetX(t.Context(), fixtures.SendingDomainGoneAID)
	assert.NotNil(t, row.VerifiedAt)
	sent := env.SystemMail.Messages()
	assert.Empty(t, sent)
}

func TestAJobThatNamesABroadcastOfAnotherWorkspaceDoesNothing(t *testing.T) {
	env := testhelper.Setup(t)

	workOnce(t, env, broadcasts.SendArgs{WorkspaceID: fixtures.GlobexID, BroadcastID: fixtures.BroadcastSendingID})

	sends := env.JobRowsOf(t, broadcasts.SendRecipientArgs{}.Kind())
	assert.Empty(t, sends)
}

// A row that is gone is an ordinary ending, so it is no warning; input a module will not take is.
func TestANotFoundRefusalIsLoggedAsInformationAndAnyOtherAsAWarning(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	logged := func(err error) string {
		logs.Reset()
		cancelled := (&jobs.RefusalsEnd{}).Work(t.Context(), &rivertype.JobRow{Kind: "refused"}, func(context.Context) error { return err })
		var cancel *river.JobCancelError
		require.ErrorAs(t, cancelled, &cancel)
		return logs.String()
	}

	gone := logged(fmt.Errorf("wrapped: %w", validation.NotFound("test: gone", i18n.ErrorsNameEmpty)))
	refused := logged(errRefused)

	assert.Contains(t, gone, "level=INFO")
	assert.Contains(t, refused, "level=WARN")
}
