package jobs_test

import (
	"context"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
)

// A Contact can be erased while a message to it waits for a retry. The retry sends nothing, and gives
// up the message, now anonymous: no other job would, and it would stay pending for good (ADR 0021).

// missingContactID is the id of a Contact no row holds, as an erased one's.
const missingContactID = 999999

// assertGivenUpErased checks that the message ended Failed with cause and names nobody.
func assertGivenUpErased(t *testing.T, message *ent.OutboundMessage, cause string) {
	t.Helper()
	assert.Equal(t, deliverystate.Failed, message.DeliveryState)
	assert.Equal(t, cause, lo.FromPtr(message.Failure))
	assert.Nil(t, message.ContactID)
	assert.Empty(t, message.Destination)
}

// eraseDuring erases the Contact of the Workspace under ctx, the context of the attempt it overtakes.
func eraseDuring(ctx context.Context, t *testing.T, env *testhelper.TestEnv, workspaceID, contactID int64) {
	t.Helper()
	// test writes: the Erasure between two attempts, or during one, is the operation under test: every caller asserts the message it leaves is settled
	require.NoError(t, testhelper.Module[*contacterasure.UseCase](env).Erase(ctx, env.DB.Scoped(workspaceID),
		contacterasure.Identifier{ContactID: contactID}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken}))
}

func TestARetryOfAStepAfterAnErasureSettlesTheMessage(t *testing.T) {
	env := testhelper.Setup(t)
	mailbox := newMailbox()
	runID := int64(fixtures.AutomationRunJobsEmailsThenTagRetryingID)
	args := automations.RunStepArgs{WorkspaceID: fixtures.AcmeID, RunID: runID, StepID: env.CurrentStepID(t, runID)}
	eraseContact(t, env, fixtures.ContactNoahID)

	// test writes: the retry of the Step after the Erasure is the operation under test: it must settle the message
	err := jobs.NewRunStepWorker(env.Unscoped, stepperWith(env, newMod(env, resolvingTo(mailbox.sender)))).Work(t.Context(), &river.Job[automations.RunStepArgs]{
		JobRow: &rivertype.JobRow{Attempt: 2, MaxAttempts: river.MaxAttemptsDefault, CreatedAt: time.Now()}, Args: args,
	})

	require.NoError(t, err)
	assert.Empty(t, mailbox.sent())
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageWaitingForRetryID)
	assertGivenUpErased(t, message, "the enrollment ended before the message was sent")
}

// The Broadcast keeps the recipient, whose message it counts Failed.
func TestARetryOfABroadcastRecipientAfterAnErasureSettlesTheMessage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	mailbox := newMailbox()
	eraseDuring(ctx, t, env, fixtures.DispatchID, fixtures.ContactDispatchBobID)

	err := deliverRecipient(ctx, env, newMod(env, resolvingTo(mailbox.sender)), fixtures.BroadcastRecipientDispatchABBobID)

	require.NoError(t, err)
	assert.Empty(t, mailbox.sent())
	message := env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageDispatchABBobID)
	assertGivenUpErased(t, message, "the contact was erased before the message was sent")
	figures := figuresOf(t, env, fixtures.BroadcastDispatchABID)
	assert.Equal(t, 1, figures.Failed)
	assert.Equal(t, 2, figures.Recipients)
}

// The Erasure may also come after the job read its Contact: Outbound send then finds it gone.
func TestABroadcastSendAnErasureOvertakesSettlesTheMessage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	mailbox := newMailbox()
	erased := false
	// Outbound send reads the message after the delivery read the Contact, and before it asks for it again.
	env.Unscoped.OutboundMessage.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			if !erased {
				erased = true
				eraseDuring(ctx, t, env, fixtures.DispatchID, fixtures.ContactDispatchBobID)
			}
			return next.Query(ctx, q)
		})
	}))

	err := deliverRecipient(ctx, env, newMod(env, resolvingTo(mailbox.sender)), fixtures.BroadcastRecipientDispatchABBobID)

	require.NoError(t, err)
	require.True(t, erased)
	assert.Empty(t, mailbox.sent())
	message := env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageDispatchABBobID)
	assertGivenUpErased(t, message, "the contact was erased before the message was sent")
}

func TestAStepAnErasureOvertakesSettlesTheMessage(t *testing.T) {
	env := testhelper.Setup(t)
	mailbox := newMailbox()
	runID := int64(fixtures.AutomationRunJobsEmailsThenTagRetryingID)
	erasesFirst := func(ctx context.Context, _ *ent.Scoped, _ int64, effect func(context.Context) error) error {
		eraseDuring(ctx, t, env, fixtures.AcmeID, fixtures.ContactNoahID)
		return effect(ctx)
	}

	err := workStep(t, env, stepperFenced(env, newMod(env, resolvingTo(mailbox.sender)), erasesFirst, time.Now), runID, 2)

	require.NoError(t, err)
	assert.Empty(t, mailbox.sent())
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageWaitingForRetryID)
	assertGivenUpErased(t, message, "the enrollment ended before the message was sent")
}

func TestARetryOfAConfirmationEmailAfterAnErasureSettlesTheMessage(t *testing.T) {
	env := testhelper.Setup(t)
	mailbox := newMailbox()
	requests := confirmationrequests.New(env.Bus, nil, newMod(env, resolvingTo(mailbox.sender)), nil, nil, time.Now)

	// test writes: the retry of the email whose Contact is gone is the operation under test: it must settle the message
	out := requests.Deliver(t.Context(), env.DB.Scoped(fixtures.SqConfirmerID), confirmationrequests.SendArgs{
		WorkspaceID: fixtures.SqConfirmerID, ContactID: missingContactID, AskedBy: outboundmessages.AskedByWorkspace, Request: "erased",
	}, jobrun.Attempt{Number: 2, Limit: confirmationrequests.Attempts})

	assert.Equal(t, jobrun.Outcome{}, out)
	assert.Empty(t, mailbox.sent())
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageSqConfirmerErasedConfirmationID)
	assertGivenUpErased(t, message, "the contact was erased before the message was sent")
}

func TestARetryOfAPreferenceLinkAfterAnErasureSettlesTheMessage(t *testing.T) {
	env := testhelper.Setup(t)
	mailbox := newMailbox()
	requests := preferencerequests.New(env.Bus, nil, newMod(env, resolvingTo(mailbox.sender)))

	// test writes: the retry of the link whose Contact is gone is the operation under test: it must settle the message
	out := requests.Deliver(t.Context(), env.DB.Scoped(fixtures.SqConfirmerID), preferencerequests.SendArgs{
		WorkspaceID: fixtures.SqConfirmerID, ContactID: missingContactID, Request: "erased",
		Channel: channels.Email, Destination: "erased@example.com",
	}, jobrun.Attempt{Number: 2, Limit: 10})

	assert.Equal(t, jobrun.Outcome{}, out)
	assert.Empty(t, mailbox.sent())
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageSqConfirmerErasedPreferenceID)
	assertGivenUpErased(t, message, "the recipient is no longer available")
}

func TestAConfirmationEmailAnErasureOvertakesSettlesTheMessage(t *testing.T) {
	env := testhelper.Setup(t)
	mailbox := newMailbox()
	read := &ent.Contact{ID: missingContactID, WorkspaceID: fixtures.SqConfirmerID}

	// test writes: the retry whose Contact went after it was read is the operation under test: it must settle the message
	out := newMod(env, resolvingTo(mailbox.sender)).SendQueued(t.Context(), env.DB.Scoped(fixtures.SqConfirmerID),
		outboundmessages.Confirmation(outboundmessages.ConfirmationMessage{Request: "erased", Contact: read, AskedBy: outboundmessages.AskedByWorkspace}),
		jobrun.Attempt{Number: 2, Limit: confirmationrequests.Attempts})

	assert.Equal(t, jobrun.Outcome{}, out)
	assert.Empty(t, mailbox.sent())
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageSqConfirmerErasedConfirmationID)
	assertGivenUpErased(t, message, "the contact was erased before the message was sent")
}

// A shutdown that interrupts the settling is no failure, on the last attempt too: the next run repeats it.
func TestAShutdownWhileSettlingAnErasedConfirmationEmailYields(t *testing.T) {
	env := testhelper.Setup(t)
	requests := confirmationrequests.New(env.Bus, nil, newMod(env, resolvingTo(acceptingSender())), nil, nil, time.Now)
	ctx, shutdown := context.WithCancel(t.Context())
	env.Unscoped.OutboundMessage.Intercept(ent.InterceptFunc(func(ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(context.Context, ent.Query) (ent.Value, error) {
			shutdown()
			return nil, context.Canceled
		})
	}))

	// test writes: the last attempt a shutdown interrupts is the operation under test: it must yield, not end the job
	out := requests.Deliver(ctx, env.DB.Scoped(fixtures.SqConfirmerID), confirmationrequests.SendArgs{
		WorkspaceID: fixtures.SqConfirmerID, ContactID: missingContactID, AskedBy: outboundmessages.AskedByWorkspace, Request: "erased",
	}, jobrun.Attempt{Number: confirmationrequests.Attempts, Limit: confirmationrequests.Attempts})

	assert.True(t, out.Yield)
}
