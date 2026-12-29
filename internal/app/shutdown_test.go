package app_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A job still running when the app shuts down is cancelled after the soft stop and recorded as
// interrupted: available again, with its attempt given back. Close, within the budget the server
// binary gives it, returns only once that is written. The job is a webhook delivery to an endpoint
// that never answers, which outlasts the soft stop.
func TestCloseGivesARunningJobItsAttemptBack(t *testing.T) {
	require.Greater(t, webhook.DeliveryTimeout, jobs.SoftStopTimeout,
		"the delivery must still be running when the soft stop cancels it")
	// The delivery the endpoint holds, by the id the delivery's request carries.
	reached := make(chan string, 1)
	// The server does not always see the client give up, and its Close waits for the handler, so
	// the test lets the handler go before it closes the server (cleanups run last first).
	release := make(chan struct{})
	endpoint := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case reached <- r.Header.Get(standardwebhooks.HeaderWebhookID):
		default:
		}
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(endpoint.Close)
	t.Cleanup(func() { close(release) })
	t.Setenv("SPHERICON_OUTBOUND_ALLOW", endpoint.Listener.Addr().String())

	a, _ := lifecycleApp(t)
	require.NoError(t, a.Start(context.WithoutCancel(t.Context())))
	t.Cleanup(func() { cleanup.Report("close the app", a.Close(closeCtx(t))) })

	client := externalClient(t, a)
	// Acme's own endpoints get their delivery too; the test reads the one of the endpoint that never answers.
	// test writes: the endpoint URL is the test server's own address, so the Webhook is created by the call the shutdown test holds a delivery of
	created, err := client.WebhooksCreate(t.Context(), &externalapi.CreateWebhookInput{
		URL: endpoint.URL, EventTypes: []externalapi.WebhookEventSelectionInput{testhelper.ExternalSystemWebhook(systemevent.ContactCreated)},
	}, externalapi.WebhooksCreateParams{})
	require.NoError(t, err)
	// test writes: the Contact creation is the event whose in-flight delivery the shutdown test interrupts
	_, err = client.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
		Email: externalapi.NewOptNilEmailAddress("interrupted@example.com"),
	}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	held := testhelper.Receive(t, reached, "the delivery never reached the endpoint")

	ctx, cancel := context.WithTimeout(t.Context(), app.StopTimeout)
	defer cancel()
	require.NoError(t, a.Close(ctx))

	pool, err := db.OpenRiverDB(a.Config.DatabaseURL, a.Config.DBPool)
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Close(pool, "pool") })
	res, err := testhelper.RiverClientOn(t, pool).JobList(t.Context(), river.NewJobListParams().Kinds(webhookendpoints.DeliverArgs{}.Kind()))
	require.NoError(t, err)
	own, deliveryIDs := deliveriesTo(t, res.Jobs, testhelper.Key(created.Response.ID))
	require.Equal(t, []string{held}, deliveryIDs, "the endpoint's one job is the delivery it held")
	job := own[0]

	assert.Equal(t, rivertype.JobStateAvailable, job.State)
	assert.Equal(t, 0, job.Attempt, "the interrupted run costs no attempt")
}

// deliveriesTo is the webhook delivery jobs of the endpoint among listed, with their delivery ids. The
// Workspace's other endpoints, and the other fixture Workspaces the app's start evaluates, queue
// deliveries of their own.
func deliveriesTo(t *testing.T, listed []*rivertype.JobRow, endpointID int64) (own []*rivertype.JobRow, deliveryIDs []string) {
	t.Helper()
	for _, row := range listed {
		var args webhookendpoints.DeliverArgs
		require.NoError(t, json.Unmarshal(row.EncodedArgs, &args))
		if args.EndpointID == endpointID {
			own, deliveryIDs = append(own, row), append(deliveryIDs, args.DeliveryID)
		}
	}
	return own, deliveryIDs
}
