package jobs_test

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivertest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookattempt"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A delivery worked with the configuration of the worker client is put off, with no attempt spent, while
// its receiver has half of the queue's workers (ADR 0416): the gate learns the queue from the job.
func TestADeliveryIsPutOffWhileItsReceiverHasHalfOfTheWorkers(t *testing.T) {
	env := newRiverEnv(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	receivers := httpcall.NewReceivers(time.Now)
	receiverURL, allow := newRetryReceiver(t, http.StatusNoContent, "")
	endpoints := webhookendpoints.New(env.Bus, env.Cipher, nil, toReceiver(receiverURL, webhook.NewClientAllowing(2*time.Second, allow)), receivers, time.Now)
	attempts := func() int {
		return acme.WebhookAttempt().Query().Where(webhookattempt.WebhookEndpointID(fixtures.WebhookCodebasicsID), webhookattempt.DeliveryID("msg_1")).CountX(t.Context())
	}
	before := attempts()

	workers := jobs.Queues()[jobkind.QueueWebhooks].MaxWorkers
	endpoint, err := acme.WebhookEndpoint().Get(t.Context(), fixtures.WebhookCodebasicsID)
	require.NoError(t, err)
	to := httpcall.Receiver{WorkspaceID: fixtures.AcmeID, URL: endpoint.URL}
	release := make(chan struct{})
	var started, ended sync.WaitGroup
	for range workers / 2 {
		started.Add(1)
		ended.Go(func() {
			assert.NoError(t, receivers.Call(httpcall.InWorkers(t.Context(), jobkind.QueueWebhooks, workers), to, func(context.Context) error {
				started.Done()
				<-release
				return nil
			}))
		})
	}
	started.Wait()
	t.Cleanup(func() {
		close(release)
		ended.Wait()
	})

	// river's rows live in a database of their own, as in the delivery job's retry tests.
	queueDB := testhelper.RealDB(t)
	cfg := jobs.WorkerConfig(testhelper.Module[*workspaces.Module](env.TestEnv))
	worker := rivertest.NewWorker(t, riverdatabasesql.New(queueDB), cfg, river.Worker[webhookendpoints.DeliverArgs](jobs.NewDeliverWebhookWorker(env.Unscoped, endpoints, lowestDraw)))
	tx, err := queueDB.BeginTx(t.Context(), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })
	inserted, err := env.queue.InsertTx(t.Context(), tx, webhookendpoints.DeliverArgs{WorkspaceID: fixtures.AcmeID, EndpointID: fixtures.WebhookCodebasicsID, DeliveryID: "msg_1"}, nil)
	require.NoError(t, err)

	res, err := worker.WorkJob(t.Context(), t, tx, inserted.Job)

	require.NoError(t, err)
	assert.Equal(t, river.EventKindJobSnoozed, res.EventKind)
	assert.Zero(t, res.Job.Attempt, "a snooze gives the attempt back")
	assert.Equal(t, before, attempts(), "nothing was sent")
}
