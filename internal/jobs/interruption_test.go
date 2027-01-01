package jobs_test

import (
	"context"
	"database/sql"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type doerFunc func(*http.Request) (*http.Response, error)

func (f doerFunc) Do(r *http.Request) (*http.Response, error) { return f(r) }

// requireInterrupted asserts a run ends with the cancellation alone: no yield, wait or cancel of
// its own.
func requireInterrupted(t *testing.T, out jobrun.Outcome) {
	t.Helper()
	require.ErrorIs(t, out.Err, context.Canceled)
	assert.False(t, out.Yield, "the queue puts the job back itself")
	assert.Zero(t, out.Wait)
	assert.NoError(t, out.Cancel)
}

func TestAnInterruptedRecountDoesNotYield(t *testing.T) {
	env := testhelper.Setup(t)
	ctx, shutDown := context.WithCancel(t.Context())
	env.Unscoped.ResultRecount.Intercept(testhelper.Interrupting(shutDown))

	// test writes: the interrupted try is the operation under test
	out := testhelper.Module[*workspaceresults.Module](env).Recount(ctx, scoped.New(env.DB, fixtures.AcmeID), workspaceresults.RecountInput{RecountID: 1})

	requireInterrupted(t, out)
}

func TestAnInterruptedStreamReadDoesNotYield(t *testing.T) {
	env := testhelper.Setup(t)
	ctx, shutDown := context.WithCancel(t.Context())
	env.Unscoped.Connection.Intercept(testhelper.Interrupting(shutDown))

	// test writes: the interrupted try is the operation under test
	out := testhelper.Module[*connections.Module](env).WorkStream(ctx, scoped.New(env.DB, fixtures.AcmeID), connections.ImportTarget{ConnectionID: 1, StreamID: "people"}, time.Now().Add(time.Minute))

	requireInterrupted(t, out)
}

// An interrupted delivery, on its last attempt too, says nothing of the endpoint's health.
func TestAnInterruptedWebhookDeliveryRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx, shutDown := context.WithCancel(t.Context())
	endpoints := webhookendpoints.New(env.Bus, env.Cipher, nil, doerFunc(func(*http.Request) (*http.Response, error) {
		shutDown()
		return nil, context.Canceled
	}), httpcall.NewReceivers(time.Now), time.Now)
	before := env.Unscoped.WebhookAttempt.Query().IDsX(t.Context())

	// test writes: the interrupted attempt is the operation under test
	out := endpoints.Deliver(ctx, scoped.New(env.DB, fixtures.AcmeID), fixtures.WebhookCodebasicsID,
		webhookendpoints.DeliverInput{DeliveryID: "msg_1", Attempt: jobrun.Attempt{Number: 1, Limit: 1}})

	requireInterrupted(t, out)
	after := env.Unscoped.WebhookAttempt.Query().IDsX(t.Context())
	assert.Equal(t, before, after)
}

// A restart spends no attempt: the send job a stopping client cancels waits to run again, its
// attempt given back, also when its transaction reports only that it is done.
func TestAStoppedClientPutsItsSendBackWithItsAttemptNotSpent(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	id := testhelper.EID[siteapi.EntityID](fixtures.BroadcastDraftID)
	// test writes: the Send of the Broadcast whose delivery is under test.
	_, err := owner.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastDraftID))},
		siteapi.SiteBroadcastsSendParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: id})
	require.NoError(t, err)
	var sending atomic.Bool
	env.Unscoped.OutboundMessage.Intercept(ent.InterceptFunc(func(ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, _ ent.Query) (ent.Value, error) {
			sending.Store(true)
			<-ctx.Done()
			return nil, sql.ErrTxDone
		})
	}))

	stop := env.StartBroadcastWorkers(t)
	require.Eventually(t, sending.Load, 30*time.Second, 20*time.Millisecond, "a send began")
	stop()

	sends := lo.Filter(env.JobRowsOf(t, broadcasts.SendRecipientArgs{}.Kind()), func(j *rivertype.JobRow, _ int) bool { return j.AttemptedAt != nil })
	require.NotEmpty(t, sends)
	for _, job := range sends {
		assert.Equal(t, rivertype.JobStateAvailable, job.State)
		assert.Zero(t, job.Attempt, "the interrupted run costs no attempt")
		assert.Empty(t, job.Errors)
	}
}
