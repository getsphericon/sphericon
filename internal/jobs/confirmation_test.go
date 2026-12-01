package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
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
	env.SetUpAcmeConfirmationEmail(t)
	sender := &refusingSender{err: validation.Refuse("test: refused", i18n.ErrorsNameEmpty)}
	requests := confirmationrequests.New(env.Bus, nil, newMod(env, resolvingTo(sender), time.Now), time.Now)

	out := requests.Deliver(ctx, env.DB.Scoped(fixtures.AcmeID), confirmationrequests.SendArgs{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, AskedBy: outboundmessages.AskedByWorkspace, Request: "first",
	}, jobrun.Attempt{Number: 1, Limit: confirmationrequests.Attempts})

	require.True(t, validation.IsRefusal(out.Err), "the refusal ends the job")
	msg := env.DB.OutboundMessage.Query().
		Where(outboundmessage.Destination(fixtures.ContactAliceEmail), outboundmessage.KindEQ(outboundmessage.KindConfirmation)).OnlyX(ctx)
	assert.Equal(t, outboundmessage.StatusFailed, msg.Status)
}
