package jobs_test

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// A send and a change of the Automation's Topic (ADR 0276) race in two orders, and a person who left
// the Topic is mailed in neither. Leo's Enrollment of the Welcome series copy stands at its email.
// The change lands first, after the send read the Automation and before its claim (the first test),
// or the claim commits first and the change must see it (the second).

// changeTopicOfLeosAutomation is the Update under test, in a transaction of its own.
func changeTopicOfLeosAutomation(ctx context.Context, t *testing.T, env *testhelper.TestEnv, topic patch.Field[int64]) error {
	t.Helper()
	s := env.DB.Scoped(fixtures.AcmeID)
	// test writes: the Update under test: it is the change that races the send
	_, err := testhelper.Module[*automations.Module](env).Update(ctx, s, fixtures.AutomationJobsWelcomeLeoID, automations.UpdateInput{
		Revision: new(testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationJobsWelcomeLeoID)), Topic: topic,
	})
	return err
}

func TestATopicChangeThatLandsBeforeTheClaimIsCheckedAgainstTheNewTopic(t *testing.T) {
	e := newRealEnv(t)
	ctx := t.Context()
	// test writes: Leo's fixture opt-out of the Automation is cleared
	e.env.Unscoped.Unsubscribe.Delete().Where(unsubscribe.ID(fixtures.UnsubscribeAutomationJobsWelcomeLeoID)).ExecX(ctx)
	// test writes: Leo has left the Topic the change gives the Automation
	e.env.Unscoped.Unsubscribe.Create().SetWorkspaceID(fixtures.AcmeID).SetDestination(fixtures.ContactOptedOutOfWelcomeEmail).
		SetContactID(fixtures.ContactOptedOutOfWelcomeID).SetSendingSource(sendingsource.KindTopic).SetTopicID(fixtures.TopicPromotionsID).
		SetChannel("email").ExecX(ctx)
	var once sync.Once
	fence := e.fence
	e.fence = func(ctx context.Context, s *ent.Scoped, runID int64, effect func(context.Context) error) error {
		// The send has read the Automation, with no Topic; the change commits before it claims.
		once.Do(func() {
			changed := changeTopicOfLeosAutomation(ctx, t, e.env, patch.Set[int64](fixtures.TopicPromotionsID))
			require.NoError(t, changed)
		})
		return fence(ctx, s, runID, effect)
	}
	sender := newMailbox()
	stepper := e.stepper(t, sender.sender)
	runID := int64(fixtures.AutomationRunJobsWelcomeLeoID)

	// test writes: the step execution is the send under test; it runs again as its requeue would
	first := stepper.Step(ctx, e.scoped, runID, e.env.CurrentStepID(t, runID))
	require.NoError(t, first)
	// test writes: the requeued step execution of the same send
	again := stepper.Step(ctx, e.scoped, runID, e.env.CurrentStepID(t, runID))
	require.NoError(t, again)

	assert.Empty(t, sender.sent(), "Leo left the Topic the Automation is in: nothing is mailed to him")
	for _, msg := range e.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).AllX(ctx) {
		assert.Equal(t, deliverystate.Skipped, msg.DeliveryState)
		assert.Equal(t, skipreason.UnsubscribedSource, *msg.SkippedReason)
		assert.Equal(t, sendingsource.KindTopic, *msg.SendingSource, "it is decided under the Topic the Automation has now")
	}
}

func TestATopicChangeThatMeetsAClaimInFlightWaitsForItAndIsRefused(t *testing.T) {
	e := newRealEnv(t)
	ctx := t.Context()
	// test writes: Leo's fixture opt-out of the Automation is cleared so the email goes out
	e.env.Unscoped.Unsubscribe.Delete().Where(unsubscribe.ID(fixtures.UnsubscribeAutomationJobsWelcomeLeoID)).ExecX(ctx)
	// test writes: the Topic is given to the Automation before the send
	given := changeTopicOfLeosAutomation(ctx, t, e.env, patch.Set[int64](fixtures.TopicPromotionsID))
	require.NoError(t, given)
	reached, gate := make(chan struct{}), make(chan struct{})
	let := sync.OnceFunc(func() { close(gate) })
	t.Cleanup(let) // a failed assertion must not leave the claim held
	var once sync.Once
	e.env.Unscoped.OutboundMessage.Use(func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if m.Op().Is(ent.OpCreate) {
				// The claim's transaction is open and its insert is about to be written.
				once.Do(func() {
					close(reached)
					<-gate
				})
			}
			return next.Mutate(ctx, m)
		})
	})
	sender := newMailbox()
	stepper := e.stepper(t, sender.sender)
	runID := int64(fixtures.AutomationRunJobsWelcomeLeoID)
	stepDone := make(chan error, 1)
	stepID := e.env.CurrentStepID(t, runID)
	go func() {
		// test writes: the step execution is the send under test: its claim is held in flight while the change arrives
		stepDone <- stepper.Step(context.WithoutCancel(ctx), e.scoped, runID, stepID)
	}()
	testhelper.Receive(t, reached, "the claim is in flight")

	errs := e.env.QueueBehind(t, let, testhelper.Writer{Name: "change", Run: func() error {
		return changeTopicOfLeosAutomation(ctx, t, e.env, patch.Set[int64](fixtures.TopicProductUpdatesID))
	}})

	stepped := testhelper.Receive(t, stepDone, "the step finishes")
	require.NoError(t, stepped)
	require.ErrorIs(t, errs["change"], automations.ErrTopicFixed, "the change waited for the claim and saw it")
	assert.Equal(t, int64(fixtures.TopicPromotionsID), *e.env.Unscoped.Automation.GetX(ctx, fixtures.AutomationJobsWelcomeLeoID).TopicID)
	require.NotEmpty(t, sender.sent())
	for _, msg := range e.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).AllX(ctx) {
		assert.Equal(t, int64(fixtures.TopicPromotionsID), *msg.TopicID, "the message went out under the Topic the Automation keeps")
	}
}
