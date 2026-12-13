package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// heldMod is an Outbound module whose send gate reads Staff holds on the test clock, as the
// running application's does.
func heldMod(env *testhelper.TestEnv, clock *testhelper.Clock, resolver outboundmessages.Senders) *outboundmessages.Module {
	return outboundmessages.New(env.Bus, holds.New(env.Unscoped, func() bool { return true }, 0, clock.Now), resolver, messagetoken.New("test-secret", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](env), outboundmessages.Deps{}, outboundmessages.Config{}, time.Now)
}

func setHold(t *testing.T, env *testhelper.TestEnv, expires time.Time) {
	t.Helper()
	env.ExtendHold(t.Context(), fixtures.AcmeID, fixtures.HoldAcmeLapsedID, expires)
}

// A hold mid-Broadcast pauses it with its remaining recipients still pending, nobody is
// failed or consumed, and it resumes by itself once the hold lapses.
func TestAnStaffHoldMidBroadcastPausesRecipientsAndResumesOnItsOwn(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	clock := testhelper.NewClock(time.Now())
	fs := &fakeSender{}
	mod := heldMod(env, clock, resolvingTo(fs))

	ids := []int64{
		env.PlaceRecipient(ctx, fixtures.BroadcastSendingID, fixtures.ContactAliceID),
		env.PlaceRecipient(ctx, fixtures.BroadcastSendingID, fixtures.ContactCarolID),
	}
	require.NoError(t, deliverRecipient(ctx, env, mod, ids[0]))

	setHold(t, env, clock.Now().Add(time.Hour))
	err := deliverRecipient(ctx, env, mod, ids[1])
	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.StaffHold, held.Reason)
	pending := stillPending(ctx, env.Unscoped, ids[1])
	assert.True(t, pending, "the recipient is neither failed nor consumed")
	sentBeforeTheHold := fs.recipients()
	assert.Equal(t, []string{fixtures.ContactAliceEmail}, sentBeforeTheHold)

	clock.Advance(2 * time.Hour)
	retryErr := deliverRecipient(ctx, env, mod, ids[1])
	require.NoError(t, retryErr, "the retry goes through with no one clearing anything")
	pending = stillPending(ctx, env.Unscoped, ids[1])
	assert.False(t, pending)
	sent := fs.recipients()
	assert.Equal(t, []string{fixtures.ContactAliceEmail, fixtures.ContactCarolEmail}, sent)
}

func TestAnStaffHoldMakesAnAutomationStepWaitAndContinue(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	clock := testhelper.NewClock(time.Now())
	fs := &fakeSender{}

	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, env.DB.Scoped(fixtures.AcmeID), automations.OnEventInput{ContactID: fixtures.ContactHoldDemoID, Event: automations.Event{Action: "hold_demo", OccurredAt: time.Now()}}))
	enrolled := env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationHoldDemoID), automationrun.ContactID(fixtures.ContactHoldDemoID)).
		OnlyX(ctx)
	setHold(t, env, clock.Now().Add(time.Hour))

	held := stepperAt(env, heldMod(env, clock, resolvingTo(fs)), clock.Now)
	ran := env.RunNextStep(t, held)
	require.True(t, ran)
	run := env.Unscoped.AutomationRun.GetX(ctx, enrolled.ID)
	assert.Equal(t, automationrun.ProgressStateActive, run.ProgressState)
	firstStep := env.StepIDAt(t, enrolled.ID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID))
	firstStepJob := stepJob(t, env, enrolled.ID, 0)
	queued := queuedSteps(t, env)
	assert.Equal(t, []map[string]any{firstStepJob}, queued, "the same step is queued again")
	assert.Empty(t, fs.sent)

	clock.Advance(2 * time.Hour)
	env.RunQueuedSteps(t, held)
	sent := fs.recipients()
	assert.Equal(t, []string{fixtures.ContactHoldDemoEmail}, sent, "the step sends once the hold has lapsed")
}
