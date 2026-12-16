package broadcasts_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func scheduleIn(t *testing.T, env *testhelper.TestEnv) error {
	t.Helper()
	s := env.DB.Scoped(fixtures.PostlessID)
	revision := testhelper.BroadcastRevisionIn(t.Context(), t, s, fixtures.BroadcastPostlessDraftID)
	// test writes: arming marketing email is the operation under test: each caller asserts whether the Consent statement refuses it
	_, err := testhelper.Module[*broadcasts.Module](env).Schedule(t.Context(), s, fixtures.BroadcastPostlessDraftID,
		broadcasts.ScheduleInput{Revision: revision, Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})
	return err
}

// On a saas Instance a Workspace that has no Consent statement cannot arm marketing email (ADR
// 0268): Schedule is refused and the Broadcast stays a draft.
func TestScheduleOfAnEmailBroadcastIsRefusedWithoutAConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the Workspace's postal address is the precondition of the Consent statement gate under test
	env.PostlessWithAnAddress(t)

	err := scheduleIn(t, env)

	require.ErrorIs(t, err, outboundmessages.ErrConsentStatementRequired)
	got := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastPostlessDraftID)
	assert.Equal(t, broadcast.SendStateDraft, got.SendState)
	queued := env.JobsOf(t, sendKind)
	assert.Empty(t, queued, "no send job is queued")
}

// Send arms the Broadcast at once, so it is refused the same way.
func TestSendOfAnEmailBroadcastIsRefusedWithoutAConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the Workspace's postal address is the precondition of the Consent statement gate under test
	env.PostlessWithAnAddress(t)
	s := env.DB.Scoped(fixtures.PostlessID)
	revision := testhelper.BroadcastRevisionIn(t.Context(), t, s, fixtures.BroadcastPostlessDraftID)

	// test writes: arming marketing email is the operation under test: each caller asserts whether the Consent statement refuses it
	_, err := testhelper.Module[*broadcasts.Module](env).Send(t.Context(), s, fixtures.BroadcastPostlessDraftID, revision)

	require.ErrorIs(t, err, outboundmessages.ErrConsentStatementRequired)
	assert.Equal(t, broadcast.SendStateDraft, env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastPostlessDraftID).SendState)
}

// After the statement the Broadcast is scheduled.
func TestScheduleOfAnEmailBroadcastGoesThroughAfterTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the Workspace's postal address is the precondition of the Consent statement gate under test
	env.PostlessWithAnAddress(t)
	s := env.DB.Scoped(fixtures.PostlessID)
	// test writes: the statement is the transition under test: the same arming that was refused goes through after it
	_, err := testhelper.Module[*workspaces.Module](env).StateConsent(t.Context(), s, fixtures.PostlessOwnerID)
	require.NoError(t, err)

	err = scheduleIn(t, env)

	require.NoError(t, err)
	assert.Equal(t, broadcast.SendStateScheduled, env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastPostlessDraftID).SendState)
}

// A self-hosted Instance is never asked.
func TestAnEmailBroadcastNeedsNoConsentStatementOnASelfHostedInstance(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	// test writes: the Workspace's postal address is the precondition of the Consent statement gate under test
	env.PostlessWithAnAddress(t)

	err := scheduleIn(t, env)

	require.NoError(t, err)
}

// A Workspace that requires confirmed opt-in is not asked: every recipient holds a Confirmation.
func TestAnEmailBroadcastNeedsNoConsentStatementUnderConfirmedOptIn(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the Workspace's postal address is the precondition of the Consent statement gate under test
	env.PostlessWithAnAddress(t)
	// test writes: the policy is the precondition of the gate under test: a Workspace that requires confirmed opt-in is not asked for a statement
	env.DB.Workspace.UpdateOneID(fixtures.PostlessID).SetRequireConfirmedOptIn(true).ExecX(t.Context())

	err := scheduleIn(t, env)

	require.NoError(t, err)
}
