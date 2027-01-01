package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
)

// lastConfirmationToAlice works the last attempt of a confirmation email to Alice of SqConfirmer through
// sender, and is the message it leaves with what the job runner is told.
func lastConfirmationToAlice(t *testing.T, env *testhelper.TestEnv, sender *DefaultFromSenderMock) (*ent.OutboundMessage, jobrun.Outcome) {
	t.Helper()
	requests := confirmationrequests.New(env.Bus, nil, newMod(env, resolvingTo(sender)), nil, nil, time.Now)
	// test writes: the attempt the provider refuses is the operation under test: every caller asserts the failure it leaves
	out := requests.Deliver(t.Context(), scoped.New(env.DB, fixtures.SqConfirmerID), confirmationrequests.SendArgs{
		WorkspaceID: fixtures.SqConfirmerID, ContactID: fixtures.ContactSqConfirmerAliceID, AskedBy: outboundmessages.AskedByWorkspace, Request: "quoted",
		Destination: fixtures.ContactSqConfirmerAliceEmail,
	}, jobrun.Attempt{Number: confirmationrequests.Attempts, Limit: confirmationrequests.Attempts})
	message := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.WorkspaceID(fixtures.SqConfirmerID),
		outboundmessage.KindEQ(messagekind.Confirmation), outboundmessage.IdempotencyKey("confirmation:quoted")).OnlyX(t.Context())
	return message, out
}

// The failure of a message given up and the error its job keeps stay past the Erasure, which clears the
// message's own address: neither names it (ADR 0021).
func TestAMessageGivenUpDoesNotNameItsAddressInItsFailure(t *testing.T) {
	env := testhelper.Setup(t)

	message, out := lastConfirmationToAlice(t, env, erroringSender())

	assert.Equal(t, fixtures.ContactSqConfirmerAliceEmail, message.Destination)
	assert.Equal(t, "outbound: send: smtp unavailable", lo.FromPtr(message.Failure))
	require.ErrorContains(t, out.Err, "smtp unavailable")
	assert.NotContains(t, out.Err.Error(), fixtures.ContactSqConfirmerAliceEmail)
}
