package broadcasts_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// scheduleIn schedules the draft of a Workspace the fixtures leave with a postal address and no Consent
// statement: Unstated, or UnstatedConfirming with the verified address rule on.
func scheduleIn(t *testing.T, env *testhelper.TestEnv, workspaceID, draftID int64) error {
	t.Helper()
	s := scoped.New(env.DB, workspaceID)
	revision := testhelper.BroadcastRevisionIn(t.Context(), t, s, draftID)
	// test writes: arming marketing email is the operation under test: each caller asserts whether the Consent statement refuses it
	_, err := testhelper.Module[*broadcasts.Module](env).Schedule(t.Context(), s, draftID,
		broadcasts.ScheduleInput{Revision: revision, Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})
	return err
}

// On a saas Instance a Workspace that has no Consent statement cannot arm marketing email (ADR
// 0268): Schedule is refused and the Broadcast stays a draft.
func TestScheduleOfAnEmailBroadcastIsRefusedWithoutAConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)

	err := scheduleIn(t, env, fixtures.UnstatedID, fixtures.BroadcastUnstatedDraftID)

	require.ErrorIs(t, err, outboundmessages.ErrConsentStatementRequired)
	ws, err := testhelper.Module[*workspaces.Module](env).Get(t.Context(), scoped.New(env.DB, fixtures.UnstatedID))
	require.NoError(t, err)
	assert.Nil(t, ws.MarketingEmailArmedAt)
	got := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastUnstatedDraftID)
	assert.Equal(t, sendstate.Draft, got.SendState)
	queued := env.JobsOf(t, sendKind)
	assert.Empty(t, queued, "no send job is queued")
}

// Send arms the Broadcast at once, so it is refused the same way.
func TestSendOfAnEmailBroadcastIsRefusedWithoutAConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.UnstatedID)
	revision := testhelper.BroadcastRevisionIn(t.Context(), t, s, fixtures.BroadcastUnstatedDraftID)

	// test writes: arming marketing email is the operation under test: each caller asserts whether the Consent statement refuses it
	_, err := testhelper.Module[*broadcasts.Module](env).Send(t.Context(), s, fixtures.BroadcastUnstatedDraftID, revision)

	require.ErrorIs(t, err, outboundmessages.ErrConsentStatementRequired)
	assert.Equal(t, sendstate.Draft, env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastUnstatedDraftID).SendState)
}

// After the statement the Broadcast is scheduled.
func TestScheduleOfAnEmailBroadcastGoesThroughAfterTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.UnstatedID)
	// test writes: the statement is the transition under test: the same arming that was refused goes through after it
	_, err := testhelper.Module[*workspaces.Module](env).StateConsent(t.Context(), s, fixtures.UnstatedOwnerID)
	require.NoError(t, err)

	ws, err := testhelper.Module[*workspaces.Module](env).Get(t.Context(), s)
	require.NoError(t, err)
	assert.Nil(t, ws.MarketingEmailArmedAt, "stating consent alone does not lock the requirement")

	err = scheduleIn(t, env, fixtures.UnstatedID, fixtures.BroadcastUnstatedDraftID)

	require.NoError(t, err)
	assert.Equal(t, sendstate.Scheduled, env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastUnstatedDraftID).SendState)
}

// A self-hosted Instance is never asked.
func TestAnEmailBroadcastNeedsNoConsentStatementOnASelfHostedInstance(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))

	err := scheduleIn(t, env, fixtures.UnstatedID, fixtures.BroadcastUnstatedDraftID)

	require.NoError(t, err)
	ws, err := testhelper.Module[*workspaces.Module](env).Get(t.Context(), scoped.New(env.DB, fixtures.UnstatedID))
	require.NoError(t, err)
	assert.Nil(t, ws.MarketingEmailArmedAt)
	assert.Nil(t, ws.SecondFactorRequiredAt)
}

// A Verified address says nothing of consent (ADR 0428): with the rule on the statement is asked for all
// the same. UnstatedConfirming has none.
func TestAnEmailBroadcastNeedsTheConsentStatementWithTheVerifiedAddressRuleOn(t *testing.T) {
	env := testhelper.Setup(t)

	err := scheduleIn(t, env, fixtures.UnstatedConfirmingID, fixtures.BroadcastUnstatedConfirmingDraftID)

	require.ErrorIs(t, err, outboundmessages.ErrConsentStatementRequired)
}
