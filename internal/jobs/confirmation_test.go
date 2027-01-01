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
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/messagefailure"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
)

// A refusal of a module, which the job runner ends on any attempt (ADR 0107), fails the
// confirmation email on its first attempt instead of leaving it pending with no job to send it.
func TestARefusedConfirmationEmailFailsOnTheAttemptThatEndsItsJob(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	sender := refusingMailbox(validation.Refuse("test: refused", i18n.ErrorsNameEmpty))
	requests := confirmationrequests.New(env.Bus, nil, newMod(env, resolvingTo(sender.sender)), nil, nil, time.Now)

	// test writes: delivering the Confirmation request to a refusing sender is the operation under test: the email must fail on the attempt that ends its job
	out := requests.Deliver(ctx, scoped.New(env.DB, fixtures.SqConfirmerID), confirmationrequests.SendArgs{
		WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerAliceID, AskedBy: outboundmessages.AskedByWorkspace, Request: "first",
		Destination: fixtures.ContactSqConfirmerAliceEmail,
	}, jobrun.Attempt{Number: 1, Limit: confirmationrequests.Attempts})

	require.True(t, validation.IsRefusal(out.Err), "the refusal ends the job")
	msg := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.Destination(fixtures.ContactSqConfirmerAliceEmail), outboundmessage.KindEQ(messagekind.Confirmation)).OnlyX(ctx)
	assert.Equal(t, deliverystate.Failed, msg.DeliveryState)
}

// A provider that refuses the account holds the confirmation email instead of failing it (ADR
// 0079): the job waits on the Integration's hold, spending no attempt, and the message is not failed.
func TestAConfirmationEmailWaitsWhileTheProviderRefusesTheAccount(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	sender := refusingMailbox(fmt.Errorf("ses: send: %w: AccessDeniedException", messaging.ErrRefused))
	requests := confirmationrequests.New(env.Bus, nil, newMod(env, resolvingTo(sender.sender)), nil, nil, time.Now)

	// test writes: delivering the Confirmation request to a provider refusing the account is the operation under test: the job waits on the hold and the message is not failed
	out := requests.Deliver(ctx, scoped.New(env.DB, fixtures.SqConfirmerID), confirmationrequests.SendArgs{
		WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerAliceID, AskedBy: outboundmessages.AskedByWorkspace, Request: "first",
		Destination: fixtures.ContactSqConfirmerAliceEmail,
	}, jobrun.Attempt{Number: 1, Limit: confirmationrequests.Attempts})

	assert.Positive(t, out.Wait, "the job waits on the hold")
	require.NoError(t, out.Err)
	failed := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.Destination(fixtures.ContactSqConfirmerAliceEmail),
		outboundmessage.KindEQ(messagekind.Confirmation), outboundmessage.DeliveryStateEQ(deliverystate.Failed)).ExistX(ctx)
	assert.False(t, failed)
}

// The last attempt of a confirmation email whose claim another attempt holds waits that attempt out:
// ending the job there would leave the message pending with no job to settle it. Once the lease is
// out the job settles it, sending nothing again.
func TestTheLastAttemptOfAConfirmationEmailWaitsOutALiveClaim(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	sender := takenOverMailbox(env, clock.Now)
	requests := confirmationrequests.New(env.Bus, nil, newMod(env, resolvingTo(sender.sender)), nil, nil, clock.Now)
	args := confirmationrequests.SendArgs{
		WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerAliceID, AskedBy: outboundmessages.AskedByWorkspace, Request: "first",
		Destination: fixtures.ContactSqConfirmerAliceEmail,
	}
	last := jobrun.Attempt{Number: confirmationrequests.Attempts, Limit: confirmationrequests.Attempts}

	// test writes: delivering the Confirmation request on its last attempt is the operation under test: it must wait while another attempt holds the message
	out := requests.Deliver(ctx, scoped.New(env.DB, fixtures.SqConfirmerID), args, last)

	assert.Positive(t, out.Wait, "the job waits out the lease")
	assertSettlesOnceTheLeaseIsOut(t, env, clock, sender, messagekind.Confirmation, func() jobrun.Outcome {
		// test writes: the attempt after the lease is out is the operation under test: it must settle the message
		return requests.Deliver(ctx, scoped.New(env.DB, fixtures.SqConfirmerID), args, last)
	})
}

// assertSettlesOnceTheLeaseIsOut checks that the message of kind to Alice of SqConfirmer is pending
// while its claim is live, and that deliver, run once the claim's lease is out, ends it Unconfirmed
// (it was handed to the provider) without asking the provider again.
func assertSettlesOnceTheLeaseIsOut(t *testing.T, env *testhelper.TestEnv, clock *testhelper.Clock, sender *mailbox, kind messagekind.Kind, deliver func() jobrun.Outcome) {
	t.Helper()
	message := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.Destination(fixtures.ContactSqConfirmerAliceEmail), outboundmessage.KindEQ(kind))
	live := message.Clone().OnlyX(t.Context())
	assert.Equal(t, deliverystate.Pending, live.DeliveryState, "nothing is failed while the claim is live")

	clock.Advance(2 * time.Hour)
	out := deliver()

	assert.Equal(t, jobrun.Outcome{}, out)
	settled := message.Clone().OnlyX(t.Context())
	assert.Equal(t, deliverystate.Unconfirmed, settled.DeliveryState)
	assert.Equal(t, []string{fixtures.ContactSqConfirmerAliceEmail}, sender.recipients(), "one call to the provider")
}

// A confirmation email the provider defers comes back by the one retry policy: the wait it asks for
// plus a random part, so the emails a spent quota holds back do not all wake in the same instant.
func TestADeferredConfirmationEmailWaitsByTheRetryPolicy(t *testing.T) {
	env := testhelper.Setup(t)
	sender := refusingMailbox(messaging.ErrQuotaExceeded)
	requests := confirmationrequests.New(env.Bus, nil, newMod(env, resolvingTo(sender.sender)), nil, nil, time.Now)

	// test writes: delivering the Confirmation request over the provider's spent quota is the operation under test: the job must wait by the retry policy
	out := requests.Deliver(t.Context(), scoped.New(env.DB, fixtures.SqConfirmerID), confirmationrequests.SendArgs{
		WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerAliceID, AskedBy: outboundmessages.AskedByWorkspace, Request: "first",
		Destination: fixtures.ContactSqConfirmerAliceEmail,
	}, jobrun.Attempt{Number: 1, Limit: confirmationrequests.Attempts})

	require.NoError(t, out.Err)
	assertDeferredWithJitter(t, out.Wait, outboundmessages.QuotaBackoff)
}

// assertDeferredWithJitter checks that wait is base plus the random part the retry policy adds, up to
// a fifth of it.
func assertDeferredWithJitter(t *testing.T, wait, base time.Duration) {
	t.Helper()
	assert.Greater(t, wait, base, "the random part is added")
	assert.LessOrEqual(t, wait, base+base/5)
}

// A retry that no longer sends its email gives up the message the earlier attempt left: no other job
// would settle it.
func TestARetryOfAConfirmationEmailNoLongerSentSettlesTheMessage(t *testing.T) {
	cases := map[string]struct {
		args    confirmationrequests.SendArgs
		message int64
		failure string
	}{
		"the address changed": {
			args: confirmationrequests.SendArgs{
				WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerAliceID, AskedBy: outboundmessages.AskedByPerson,
				Request: "old-address", Destination: "alice.before@sqconfirmer.example.com",
			},
			message: fixtures.OutboundMessageSqConfirmerOldAddressID,
			failure: messagefailure.AddressChanged,
		},
		"the address changed since the Workspace asked": {
			args: confirmationrequests.SendArgs{
				WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerAliceID, AskedBy: outboundmessages.AskedByWorkspace,
				Request: "old-address", Destination: "alice.before@sqconfirmer.example.com",
			},
			message: fixtures.OutboundMessageSqConfirmerOldAddressID,
			failure: messagefailure.AddressChanged,
		},
		"the email is no longer set up": {
			args: confirmationrequests.SendArgs{
				WorkspaceID: fixtures.DispatchID, ContactID: fixtures.ContactDispatchDanID, AskedBy: outboundmessages.AskedByWorkspace, Request: "not-set-up",
				Destination: fixtures.ContactDispatchDanEmail,
			},
			message: fixtures.OutboundMessageDispatchConfirmationID,
			failure: messagefailure.NotSetUp,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			mailbox := newMailbox()
			requests := confirmationrequests.New(env.Bus, nil, newMod(env, resolvingTo(mailbox.sender)), nil, nil, time.Now)

			// test writes: the retry that no longer sends is the operation under test: it must settle the message
			out := requests.Deliver(t.Context(), scoped.New(env.DB, c.args.WorkspaceID), c.args, jobrun.Attempt{Number: 2, Limit: confirmationrequests.Attempts})

			assert.Equal(t, jobrun.Outcome{}, out)
			assert.Empty(t, mailbox.sent())
			message := env.Unscoped.OutboundMessage.GetX(t.Context(), c.message)
			assert.Equal(t, deliverystate.Failed, message.DeliveryState)
			assert.Equal(t, c.failure, lo.FromPtr(message.Failure))
		})
	}
}
