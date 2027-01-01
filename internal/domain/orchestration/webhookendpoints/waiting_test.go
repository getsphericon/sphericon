package webhookendpoints_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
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
	noticing := scoped.New(env.DB, fixtures.NoticingID)
	_, err := mod.Update(t.Context(), noticing, fixtures.WebhookNoticingDisabledID, webhookendpoints.UpdateInput{Enabled: patch.Set(true), Guard: noGuard})
	require.NoError(t, err)

	requeued := mod.Requeue(t.Context(), noticing, webhookendpoints.RequeueArgs{EndpointID: fixtures.WebhookNoticingDisabledID}, 1)
	env.PerformEnqueuedJobs(t, webhookendpoints.DeliverArgs{})

	require.Equal(t, jobrun.Outcome{}, requeued)
	sent := lo.Map(rcv.deliveries(), deliveryEvent)
	assert.Equal(t, []string{"first", "second"}, sent)
}
