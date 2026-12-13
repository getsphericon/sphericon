package jobs_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A refusal of a module, which the job runner ends on any attempt (ADR 0107), fails the
// confirmation email on its first attempt instead of leaving it pending with no job to send it.
func TestARefusedConfirmationEmailFailsOnTheAttemptThatEndsItsJob(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	sender := &refusingSender{err: validation.Refuse("test: refused", i18n.ErrorsNameEmpty)}
	requests := confirmationrequests.New(env.Bus, nil, newMod(env, resolvingTo(sender)), time.Now)

	// test writes: delivering the Confirmation request to a refusing sender is the operation under test: the email must fail on the attempt that ends its job
	out := requests.Deliver(ctx, env.DB.Scoped(fixtures.SqConfirmerID), confirmationrequests.SendArgs{
		WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerAliceID, AskedBy: outboundmessages.AskedByWorkspace, Request: "first",
	}, jobrun.Attempt{Number: 1, Limit: confirmationrequests.Attempts})

	require.True(t, validation.IsRefusal(out.Err), "the refusal ends the job")
	msg := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.Destination(fixtures.ContactSqConfirmerAliceEmail), outboundmessage.KindEQ(outboundmessage.KindConfirmation)).OnlyX(ctx)
	assert.Equal(t, outboundmessage.DeliveryStateFailed, msg.DeliveryState)
}

// A provider that refuses the account holds the confirmation email instead of failing it (ADR
// 0079): the job waits on the Integration's hold, spending no attempt, and the message is not failed.
func TestAConfirmationEmailWaitsWhileTheProviderRefusesTheAccount(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	sender := &refusingSender{err: fmt.Errorf("ses: send: %w: AccessDeniedException", messaging.ErrRefused)}
	requests := confirmationrequests.New(env.Bus, nil, newMod(env, resolvingTo(sender)), time.Now)

	// test writes: delivering the Confirmation request to a provider refusing the account is the operation under test: the job waits on the hold and the message is not failed
	out := requests.Deliver(ctx, env.DB.Scoped(fixtures.SqConfirmerID), confirmationrequests.SendArgs{
		WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerAliceID, AskedBy: outboundmessages.AskedByWorkspace, Request: "first",
	}, jobrun.Attempt{Number: 1, Limit: confirmationrequests.Attempts})

	assert.Positive(t, out.Wait, "the job waits on the hold")
	require.NoError(t, out.Err)
	failed := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.Destination(fixtures.ContactSqConfirmerAliceEmail),
		outboundmessage.KindEQ(outboundmessage.KindConfirmation), outboundmessage.DeliveryStateEQ(outboundmessage.DeliveryStateFailed)).ExistX(ctx)
	assert.False(t, failed)
}
