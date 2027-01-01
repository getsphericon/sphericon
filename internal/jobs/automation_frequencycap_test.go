package jobs_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// An Automation's text over the Frequency cap waits at its step until a place frees, for one day at
// most (ADR 0137, ADR 0178). Every Workspace caps SMS at three a day (fixtures/frequency_caps.yml).
// One clock runs the Instance, so the count, the Enrollment's wait and the step's job agree.

// cappedTexter is a test of the cap on ContactJcCapTess's confirmed number: the Instance on the clock
// and its SMS account. Tess's Enrollment (AutomationRunJcCapHiThenTagTess) stands
// on a text, then a tag.
type cappedTexter struct {
	env     *testhelper.TestEnv
	clock   *testhelper.Clock
	account testhelper.SMSSender
	stepper *automations.StepExecution
	texted  int
}

func newCappedTexter(t *testing.T) *cappedTexter {
	t.Helper()
	c := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	account := env.SMSSender(fixtures.IntegrationJcCapNumberID, fixtures.IntegrationJcCapNumberIngestKey)
	return &cappedTexter{
		env: env, clock: c, account: account, stepper: stepperAt(env, testhelper.Module[*outboundmessages.Module](env), c.Now),
	}
}

// queueText queues the step Tess's Enrollment stands on, the text, and returns the
// Enrollment.
func (ct *cappedTexter) queueText(t *testing.T) int64 {
	t.Helper()
	runID := int64(fixtures.AutomationRunJcCapHiThenTagTessID)
	queueStep(t, ct.env, runID)
	return runID
}

// broadcastTexts sends n Broadcast texts to the number now, each under a key of its own, and
// requires each Sent: each takes a place. A test that calls it asserts what those newer places do.
func (ct *cappedTexter) broadcastTexts(t *testing.T, n int) {
	t.Helper()
	c := ct.env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactJcCapTessID)
	id := testhelper.Key(ct.account.ID)
	for range n {
		ct.texted++
		// test writes: each Broadcast text takes a place in the cap's window beside the three fixture places: a test sends them to assert what the places the cap counts do to the next Broadcast and Automation sends, which fixture places cannot show because the sends are what takes them
		res, err := testhelper.Module[*outboundmessages.Module](ct.env).Send(t.Context(), scoped.New(ct.env.DB, fixtures.JcCapID), outboundmessages.Request{
			Ref: outboundmessages.BroadcastRef{BroadcastID: fixtures.BroadcastJcCapNewsID}, Key: fmt.Sprintf("cap:broadcast:%d", ct.texted),
			Destination: *c.Phone, Contact: c, Content: outboundmessages.SMSContent{Text: "Sale"}, IntegrationID: &id,
		})
		require.NoError(t, err)
		require.Equal(t, outboundmessages.Sent, res.Outcome)
	}
}

// firstPlaceFrees is when the first of the three fixture places is a day old: the count of
// FrequencyCountJcCapTess1, the oldest (five hours ago, the others four and three), plus the cap's
// period. A release read from the newest place would come two hours later.
func (ct *cappedTexter) firstPlaceFrees(t *testing.T) time.Time {
	t.Helper()
	place := ct.env.Unscoped.FrequencyCount.GetX(t.Context(), fixtures.FrequencyCountJcCapTess1ID)
	return place.CountedAt.Add(24 * time.Hour)
}

// nextStepAt is when the text of Tess's Enrollment, which waits in the backlog with no job, may be
// queued.
func (ct *cappedTexter) nextStepAt(t *testing.T) time.Time {
	t.Helper()
	queued := queuedSteps(t, ct.env)
	require.Empty(t, queued, "a wait of the recipient's own takes no place of its account")
	run := ct.env.Unscoped.AutomationRun.GetX(t.Context(), fixtures.AutomationRunJcCapHiThenTagTessID)
	require.NotNil(t, run.QueueAt)
	return *run.QueueAt
}

// The number got three Broadcast texts five, four and three hours ago (fixtures:
// FrequencyCountJcCapTess1 to 3): the Automation's text waits in the backlog until the oldest is
// a day old (with less than a minute of jitter) and the wait shown on the Enrollment; then it is sent
// and the Enrollment goes on.
func TestAnAutomationTextOverTheCapWaitsAtItsStepUntilAPlaceFrees(t *testing.T) {
	ct := newCappedTexter(t)
	ctx := t.Context()
	runID := ct.queueText(t)
	waitedFrom := ct.clock.Now()

	stepped := ct.env.RunNextStep(t, ct.stepper)
	require.True(t, stepped)

	due := ct.nextStepAt(t)
	release := ct.firstPlaceFrees(t)
	assert.False(t, due.Before(release), "queued at the release moment")
	assert.Less(t, due.Sub(release), time.Minute, "with no more than a minute of jitter")
	waiting := ct.env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, runstate.ProgressStateActive, waiting.ProgressState)
	textStep := ct.env.StepIDAt(t, runID, 0)
	assert.Equal(t, textStep, lo.FromPtr(waiting.CurrentStepID), "the Enrollment waits at its step")
	require.NotNil(t, waiting.DeferredSince)
	assert.WithinDuration(t, waitedFrom, *waiting.DeferredSince, time.Microsecond)
	assert.Equal(t, deferralcause.FrequencyCap, lo.FromPtr(waiting.DeferralCause))
	require.NotNil(t, waiting.ResumeAt)
	assert.WithinDuration(t, due, *waiting.ResumeAt, time.Microsecond, "until when it waits")
	early := textBodies(ct.env.SMS.Texts())
	assert.Empty(t, early, "the Automation's text is not sent yet")

	ct.clock.Set(due)
	topUpSteps(t, ct.env, ct.stepper)
	ct.env.RunQueuedSteps(t, ct.stepper)

	texts := textBodies(ct.env.SMS.Texts())
	require.Equal(t, []string{"Hi"}, texts)
	done := ct.env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, runstate.ProgressStateCompleted, done.ProgressState)
	msg := ct.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
	assert.Equal(t, deliverystate.Sent, msg.DeliveryState)
	assert.Equal(t, deferralcause.FrequencyCap, lo.FromPtr(msg.DeferralCause), "the message keeps why it waited")
}

// Each place that frees is taken by a newer Broadcast text before the Automation's asks again: a
// day after its wait began, the Automation's text is Skipped with frequency_cap and the Enrollment
// moves to its next step.
func TestAnAutomationTextWhosePlaceNeverFreesIsSkippedAtTheBoundAndMovesOn(t *testing.T) {
	ct := newCappedTexter(t)
	ctx := t.Context()
	runID := ct.queueText(t)
	waitedFrom := ct.clock.Now()
	stepped := ct.env.RunNextStep(t, ct.stepper)
	require.True(t, stepped)
	// The three places free one after another, an hour apart; each is taken by a newer Broadcast text as it frees, before the Automation
	// asks again.
	for range 3 {
		ct.clock.Set(ct.nextStepAt(t))
		// test writes: the newer Broadcast text that takes the place that just freed, after the Automation's wait began, is the change
		// under test: the Automation must find no place free again and skip at the bound.
		ct.broadcastTexts(t, 1)
		topUpSteps(t, ct.env, ct.stepper)
		stepped = ct.env.RunNextStep(t, ct.stepper)
		require.True(t, stepped)
	}

	bound := waitedFrom.Add(24 * time.Hour)
	due := ct.nextStepAt(t)
	assert.False(t, due.Before(bound), "the second wait ends at the bound, before the newer texts free a place")
	assert.Less(t, due.Sub(bound), time.Minute)

	ct.clock.Set(due)
	topUpSteps(t, ct.env, ct.stepper)
	stepped = ct.env.RunNextStep(t, ct.stepper)
	require.True(t, stepped)

	moved := ct.env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, runstate.ProgressStateActive, moved.ProgressState)
	tagStep := ct.env.StepIDAt(t, runID, 1)
	assert.Equal(t, tagStep, lo.FromPtr(moved.CurrentStepID), "the Enrollment moves to its next step")
	assert.Nil(t, moved.DeferredSince, "and no longer waits")
	skipped := ct.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
	assert.Equal(t, deliverystate.Skipped, skipped.DeliveryState)
	assert.Equal(t, skipreason.FrequencyCap, lo.FromPtr(skipped.SkippedReason))
	require.NotNil(t, skipped.DeferredSince)
	assert.WithinDuration(t, waitedFrom, *skipped.DeferredSince, time.Microsecond)
	texts := textBodies(ct.env.SMS.Texts())
	assert.Equal(t, []string{"Sale", "Sale", "Sale"}, texts, "only the newer Broadcast texts went")
}
