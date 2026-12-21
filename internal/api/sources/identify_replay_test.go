package sources_test

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/eventsourceinput"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/visitorbounds"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestIdentifyReplayPreservesLaterAttributesAndVisitorBinding(t *testing.T) {
	env := setup(t)
	first := delivery{path: rudderPath, key: rudderKey, body: `{
		"type":"identify","messageId":"initial","userId":"user-1","anonymousId":"replay-device",
		"timestamp":"2026-12-11T12:00:00Z","traits":{"firstName":"Original"}
	}`}
	deliverOK(t, env, first)
	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: `{
		"type":"identify","messageId":"correction","userId":"user-1",
		"timestamp":"2026-12-10T12:00:00Z","traits":{"firstName":"Corrected"}
	}`})
	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: `{
		"type":"identify","messageId":"rebind","userId":"replay-other","anonymousId":"replay-device"
	}`})
	deliverOK(t, env, first)

	corrected := starkContact(t, env, "user-1")
	assert.Equal(t, new("Corrected"), corrected.FirstName)
	bound, err := env.DB.Scoped(fixtures.StarkID).Visitor().Query().
		Where(visitor.EventSourceID(fixtures.EventSourceStarkRudderStackID), visitor.VisitorID("replay-device")).Only(t.Context())
	require.NoError(t, err)
	other := starkContact(t, env, "replay-other")
	assert.Equal(t, &other.ID, bound.ContactID)
}

func TestIdentifyReplayExpiresThirtyDaysAfterSuccess(t *testing.T) {
	clock := testhelper.NewClock(intakeNow)
	env := setup(t, testhelper.WithClock(clock.Now))
	first := delivery{path: rudderPath, key: rudderKey, body: `{
		"type":"identify","messageId":"expiring","userId":"user-1","traits":{"firstName":"Original"}
	}`}
	deliverOK(t, env, first)
	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: `{
		"type":"identify","messageId":"expiry-correction","userId":"user-1","traits":{"firstName":"Corrected"}
	}`})

	clock.Advance(20 * 24 * time.Hour)
	deliverOK(t, env, first)
	corrected := starkContact(t, env, "user-1")
	assert.Equal(t, new("Corrected"), corrected.FirstName)

	clock.Advance(10*24*time.Hour - time.Second)
	deliverOK(t, env, first)
	corrected = starkContact(t, env, "user-1")
	assert.Equal(t, new("Corrected"), corrected.FirstName)

	clock.Advance(time.Second)
	deliverOK(t, env, first)
	reapplied := starkContact(t, env, "user-1")
	assert.Equal(t, new("Original"), reapplied.FirstName)
}

func TestIdentifyMessageIDsAreIndependentAcrossEventSources(t *testing.T) {
	env := setup(t)
	deliverOK(t, env, delivery{path: segmentPath, key: segmentKey, body: `{
		"type":"identify","messageId":"shared","userId":"source-segment"
	}`})
	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: `{
		"type":"identify","messageId":"shared","userId":"source-rudder"
	}`})

	segment := starkContact(t, env, "source-segment")
	assert.Equal(t, new("source-segment"), segment.SubjectID)
	rudder := starkContact(t, env, "source-rudder")
	assert.Equal(t, new("source-rudder"), rudder.SubjectID)
}

func TestFailedIdentifyRollsBackItsChangesAndLeavesTheMessageIDRetryable(t *testing.T) {
	env := setup(t)
	body := `{"type":"identify","messageId":"retryable","userId":"user-1",
		"anonymousId":"%s","traits":{"firstName":"Changed"}}`
	invalid := strings.Repeat("x", visitorbounds.IDMaxLength+1)
	rec := deliver(t, env, delivery{path: rudderPath, key: rudderKey, body: strings.Replace(body, "%s", invalid, 1)})
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	unchanged := starkContact(t, env, "user-1")
	assert.Equal(t, new("Clear"), unchanged.FirstName)

	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: strings.Replace(body, "%s", "retry-device", 1)})
	retried := starkContact(t, env, "user-1")
	assert.Equal(t, new("Changed"), retried.FirstName)
}

func TestConcurrentIdentifyRetriesSucceedWithOneAcceptedEffect(t *testing.T) {
	env := setup(t, testhelper.Committed())
	replay := delivery{path: rudderPath, key: rudderKey, body: `{
		"type":"identify","messageId":"concurrent","userId":"user-1","traits":{"firstName":"Delivered"}
	}`}
	var callers sync.WaitGroup
	start := make(chan struct{})
	statuses := make(chan int, 2)
	for range 2 {
		callers.Go(func() {
			<-start
			statuses <- deliver(t, env, replay).Code
		})
	}
	close(start)
	callers.Wait()

	assert.Equal(t, http.StatusOK, <-statuses)
	assert.Equal(t, http.StatusOK, <-statuses)
	outcomes := attemptOutcomes(t, env, "rudderstack")
	assert.ElementsMatch(t, []string{"accepted", "duplicate"}, outcomes)
	stored := starkContact(t, env, "user-1")
	assert.Equal(t, new("Delivered"), stored.FirstName)
}

func TestIdentifyReplayCleanupRemovesExpiredReceipts(t *testing.T) {
	clock := testhelper.NewClock(intakeNow)
	env := setup(t, testhelper.WithClock(clock.Now))
	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: `{
		"type":"identify","messageId":"expired","userId":"user-1"
	}`})
	clock.Advance(time.Hour)
	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: `{
		"type":"identify","messageId":"still-current","userId":"user-1"
	}`})

	clock.Advance(30*24*time.Hour - time.Hour)
	args := jobs.PruneEventSourceIdentifiesArgs{}
	env.EnqueueJob(t, args)
	env.PerformEnqueuedJobs(t, args)

	receipts, err := env.DB.Scoped(fixtures.StarkID).EventSourceIdentify().Query().Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, intakeNow.Add(time.Hour), receipts.CreatedAt.UTC())
}

func TestAnInputsLastDeliveryIsWrittenAtMostOnceAMinute(t *testing.T) {
	clock := testhelper.NewClock(intakeNow)
	env := setup(t, testhelper.WithClock(clock.Now))
	lastDelivered := func() time.Time {
		t.Helper()
		inputs, err := env.DB.Scoped(fixtures.StarkID).EventSourceInput().Query().
			Where(eventsourceinput.LastDeliveredAtNotNil()).All(t.Context())
		require.NoError(t, err)
		require.NotEmpty(t, inputs)
		latest := time.Time{}
		for _, in := range inputs {
			if in.LastDeliveredAt.After(latest) {
				latest = *in.LastDeliveredAt
			}
		}
		return latest.UTC()
	}
	send := func(id string) {
		deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: `{
			"type":"identify","messageId":"` + id + `","userId":"user-1"
		}`})
	}
	send("first")
	assert.Equal(t, intakeNow, lastDelivered())

	for i := range 5 {
		clock.Advance(10 * time.Second)
		send(fmt.Sprintf("within-%d", i))
	}
	assert.Equal(t, intakeNow, lastDelivered(), "deliveries within a minute leave the moment as it was")

	clock.Advance(11 * time.Second)
	send("after")
	assert.Equal(t, intakeNow.Add(61*time.Second), lastDelivered())
}
