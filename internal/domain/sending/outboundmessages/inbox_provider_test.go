package outboundmessages_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// keepingSender is a provider that delivers nowhere outside and says whether it
// confirmed delivery when it accepted a message: what a built-in test provider
// reports about itself, observed at the Outbound send seam.
type keepingSender struct {
	confirms bool
	sent     []messaging.EmailMessage
}

func (k *keepingSender) Send(_ context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	k.sent = append(k.sent, msg)
	return messaging.Receipt{MessageID: "kept-1", DeliveryConfirmed: k.confirms}, nil
}

func (*keepingSender) DeliversOutside() bool { return false }

func moduleThrough(env *testhelper.TestEnv, sender messaging.EmailSender) *outboundmessages.Module {
	return outboundmessages.New(
		env.Bus,
		testhelper.Module[*holds.Holds](env),
		senders{sender: sender},
		messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](env),
		outboundmessages.Deps{},
		outboundmessages.Config{},
		time.Now,
	)
}

func TestSenderThatDeliversNowhereIsSentThroughWithoutAVerifiedSendingDomain(t *testing.T) {
	env := testhelper.Setup(t)
	kept := &keepingSender{}

	req := transactional("tx:kept", "a@example.com")
	req = sentFrom(req, "noreply@news.acme.com") // fixture domain id 2: unverified
	res, err := moduleThrough(env, kept).Send(t.Context(), env.DB.Scoped(fixtures.AcmeID), req)
	require.NoError(t, err)

	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	require.Equal(t, []string{"a@example.com"}, testhelper.MailRecipients(kept.sent))
	assert.Equal(t, "noreply@news.acme.com", kept.sent[0].From.String(), "the From is carried through as given")
}

func TestSenderThatConfirmsOnAcceptanceIsStampedDeliveredOnce(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := moduleThrough(env, &keepingSender{confirms: true})

	res, err := m.Send(ctx, env.DB.Scoped(fixtures.AcmeID), transactional("tx:confirmed", "a@example.com"))
	require.NoError(t, err)
	again, err := m.Send(ctx, env.DB.Scoped(fixtures.AcmeID), transactional("tx:confirmed", "a@example.com"))
	require.NoError(t, err)
	assert.True(t, again.Replayed)

	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	row := env.Unscoped.OutboundMessage.GetX(ctx, res.MessageID)
	assert.NotNil(t, row.DeliveredAt)
	assert.Nil(t, row.BouncedAt)
	assert.Nil(t, row.ComplainedAt)
	env.QueuedOne(t, systemevent.MessageDelivered, map[string]any{"outboundMessageId": res.MessageID})
}

func TestSenderThatDoesNotConfirmIsNotStampedDelivered(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	res, err := moduleThrough(env, &keepingSender{}).Send(ctx, env.DB.Scoped(fixtures.AcmeID), transactional("tx:plain", "a@example.com"))
	require.NoError(t, err)

	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	assert.Nil(t, env.Unscoped.OutboundMessage.GetX(ctx, res.MessageID).DeliveredAt)
	delivered := env.QueuedMatching(t, systemevent.MessageDelivered, map[string]any{"outboundMessageId": res.MessageID})
	assert.Empty(t, delivered)
}
