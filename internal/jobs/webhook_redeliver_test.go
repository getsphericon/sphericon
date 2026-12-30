package jobs_test

import (
	"cmp"
	"net/http"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivertest"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// workRedelivery queues the Redelivery of the kept delivery `msg_1` of the endpoint with river's own
// client and works it through river's executor, so the job row it leaves is what river stored.
// The receiver answers every request with status.
func workRedelivery(t *testing.T, endpointID int64, status int) (*rivertest.WorkResult, error) {
	t.Helper()
	env := newRiverEnv(t)
	receiverURL, allow := newRetryReceiver(t, status, "")
	endpoints := webhookendpoints.New(env.Bus, env.Cipher, nil, toReceiver(receiverURL, webhook.NewClientAllowing(2*time.Second, allow)), httpcall.NewReceivers(time.Now), time.Now)
	// river's rows live in a database of their own, as in the delivery job's retry tests.
	queueDB := testhelper.RealDB(t)
	worker := rivertest.NewWorker(t, riverdatabasesql.New(queueDB), &river.Config{}, river.Worker[webhookendpoints.RedeliverArgs](jobs.NewRedeliverWebhookWorker(env.Unscoped, endpoints)))
	tx, err := queueDB.BeginTx(t.Context(), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })
	inserted, err := env.queue.InsertTx(t.Context(), tx, webhookendpoints.RedeliverArgs{
		WorkspaceID: fixtures.AcmeID, EndpointID: endpointID, DeliveryID: "msg_1",
	}, nil)
	require.NoError(t, err)
	return worker.WorkJob(t.Context(), t, tx, inserted.Job)
}

// A Redelivery is one attempt at the receiver, whatever the receiver answers, but an error of ours
// that stops it before the attempt (here a secret that cannot sign) is retried (ADR 0345).
func TestRedeliverWebhookRetriesAnErrorOfOursButNotTheReceiversFailure(t *testing.T) {
	res, err := workRedelivery(t, fixtures.WebhookAcmeUnsignableID, http.StatusNoContent)
	require.ErrorContains(t, err, "unable to create webhook")
	assert.Contains(t, []rivertype.JobState{rivertype.JobStateRetryable, rivertype.JobStateAvailable}, res.Job.State, "an error of ours is retried")

	res, err = workRedelivery(t, fixtures.WebhookCodebasicsID, http.StatusServiceUnavailable)
	require.NoError(t, err)
	assert.Equal(t, rivertype.JobStateCompleted, res.Job.State, "the receiver's failure is the attempt, and is not retried")
}

// A person asked for a Redelivery, so the queue takes it before the deliveries that are due with it:
// river runs the lower priority number first, and 1 when a job names none.
func TestARedeliveryRunsBeforeTheDeliveries(t *testing.T) {
	redelivery := cmp.Or(webhookendpoints.RedeliverArgs{}.InsertOpts().Priority, river.PriorityDefault)

	assert.Less(t, redelivery, webhookendpoints.DeliverArgs{}.InsertOpts().Priority)
}
