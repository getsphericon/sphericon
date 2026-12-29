package webhookendpoints_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A backlog longer than a batch is queued whole, by when each delivery was kept, and the one that has
// waited for too long is left out wherever the batches part.
func TestABacklogOfSeveralBatchesGoesOutInTheOrderItWasKept(t *testing.T) {
	rcv := newReceiver(t, codebasicsSecret, http.StatusNoContent) // the order is checked, not the signatures
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(rcv.srv.URL))
	mod := testhelper.Module[*webhookendpoints.Module](env)
	noticing := env.DB.Scoped(fixtures.NoticingID)
	_, err := mod.Update(t.Context(), noticing, fixtures.WebhookNoticingDisabledID, webhookendpoints.UpdateInput{Enabled: patch.Set(true), Guard: noGuard})
	require.NoError(t, err)

	requeued := mod.Requeue(t.Context(), noticing, webhookendpoints.RequeueArgs{EndpointID: fixtures.WebhookNoticingDisabledID}, 1)
	env.PerformEnqueuedJobs(t, webhookendpoints.DeliverArgs{})

	require.Equal(t, jobrun.Outcome{}, requeued)
	sent := lo.Map(rcv.deliveries(), deliveryEvent)
	assert.Equal(t, []string{"first", "second"}, sent)
}

// raced runs the two writers of the names in order on the disabled endpoint, each inside its transaction
// before the first commits, and returns the deliveries the receiver got by their end, and those it has
// once what they queued is worked too.
func raced(t *testing.T, first, second string) (byThem, inAll []string) {
	t.Helper()
	rcv := newReceiver(t, codebasicsSecret, http.StatusNoContent)
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithWebhookReceiver(rcv.srv.URL))
	mod := testhelper.Module[*webhookendpoints.Module](env)
	acme := env.DB.Scoped(fixtures.AcmeID)
	writers := map[string]func() error{
		"enable": func() error {
			// test writes: the enable that races the delivery
			_, err := mod.Update(t.Context(), acme, fixtures.WebhookCodebasicsDisabledID, webhookendpoints.UpdateInput{Enabled: patch.Set(true), Guard: noGuard})
			return err
		},
		"deliver": func() error {
			// test writes: the delivery that finds the endpoint disabled
			return mod.Deliver(t.Context(), acme, fixtures.WebhookCodebasicsDisabledID, webhookendpoints.DeliverInput{
				DeliveryID: "msg_1", Attempt: jobrun.Attempt{Number: 1, Limit: 3},
			}).Err
		},
	}
	release := env.HoldOpen(t, acme, func(ts *ent.Scoped) error {
		_, err := ts.WebhookEndpoint().Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsDisabledID)).ForUpdate().Only(t.Context())
		return err
	})
	errs := env.QueueBehind(t, release, testhelper.Writer{Name: first, Run: writers[first]}, testhelper.Writer{Name: second, Run: writers[second]})
	require.NoError(t, errs[first], first)
	require.NoError(t, errs[second], second)
	byThem = lo.Map(rcv.deliveries(), deliveryID)
	env.PerformEnqueuedJobs(t, webhookendpoints.RequeueArgs{}, webhookendpoints.DeliverArgs{})
	return byThem, lo.Map(rcv.deliveries(), deliveryID)
}

func deliveryID(d delivery, _ int) string { return d.header.Get(standardwebhooks.HeaderWebhookID) }

// A delivery whose job found the endpoint disabled is sent, once, whichever of the job and the owner's
// enable commits first. After the enable the job sends it itself: the enable's Requeue may have run by
// then, and would not find it.
func TestADeliveryThatFindsItsEndpointDisabledWhileItIsEnabledIsSent(t *testing.T) {
	byTheJob, afterEnableFirst := raced(t, "enable", "deliver")
	beforeTheRequeue, afterDeliverFirst := raced(t, "deliver", "enable")

	assert.Equal(t, []string{"msg_1"}, byTheJob)
	assert.Equal(t, []string{"msg_1"}, afterEnableFirst)
	assert.Empty(t, beforeTheRequeue, "it is parked, and waits for the enable's Requeue")
	assert.Equal(t, []string{"msg_1"}, afterDeliverFirst)
}
