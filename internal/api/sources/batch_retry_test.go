package sources_test

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestRetryAnInterruptedBatchKeepsItsCommittedPrefixAndResumesInOrder(t *testing.T) {
	env := setup(t, testhelper.Committed())
	batch := delivery{path: rudderPath, key: rudderKey, body: `{"batch":[
		{"type":"identify","messageId":"prefix-identify","userId":"user-1","traits":{"firstName":"Original"}},
		{"type":"track","messageId":"prefix-track","userId":"user-1","event":"Batch Prefix"},
		{"type":"track","messageId":"interrupted-track","userId":"batch-new-contact","event":"Batch Interrupted"},
		{"type":"identify","messageId":"tail-identify","userId":"user-1","anonymousId":"retry-tail"},
		{"type":"track","messageId":"tail-track","anonymousId":"retry-tail","event":"Batch Tail"}
	]}`}

	failWrite := true
	env.DB.Use(hook.If(hook.FixedError(errors.New("event storage temporarily unavailable")), func(_ context.Context, m ent.Mutation) bool {
		action, _ := m.Field(event.FieldAction)
		return failWrite && m.Type() == ent.TypeEvent && action == "Batch Interrupted"
	}))
	failed := deliver(t, env, batch)
	require.Equal(t, http.StatusInternalServerError, failed.Code, failed.Body.String())
	original := starkContact(t, env, "user-1")
	assert.Equal(t, new("Original"), original.FirstName)
	scoped := env.DB.Scoped(fixtures.StarkID)
	prefix, err := scoped.Event().Query().Where(event.Action("Batch Prefix")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, &original.ID, prefix.ContactID)
	tail, err := scoped.Event().Query().Where(event.Action("Batch Tail")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, tail)
	premature, err := scoped.Contact().Query().Where(contact.SubjectID("batch-new-contact")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, premature, "the interrupted Track must roll back the Contact it would create")
	attempts := attemptOutcomes(t, env, "rudderstack")
	assert.Equal(t, []string{"rejected", "accepted", "accepted"}, attempts)

	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: `{
		"type":"identify","messageId":"batch-correction","userId":"user-1","traits":{"firstName":"Corrected"}
	}`})
	failWrite = false
	retryConcurrently(t, env, batch)

	corrected := starkContact(t, env, "user-1")
	assert.Equal(t, new("Corrected"), corrected.FirstName)
	created := starkContact(t, env, "batch-new-contact")
	recovered, err := scoped.Event().Query().Where(event.Action("Batch Interrupted")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, &created.ID, recovered.ContactID)
	collected := testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
	actions := lo.Map(collected, func(e *events.CollectedEvent, _ int) string { return e.Action })
	require.Equal(t, []string{"Batch Prefix", "Batch Interrupted", "Batch Tail"}, actions)
	assert.EqualValues(t, fixtures.ContactStarkFullID, collected[2].ContactID)
}

func TestBatchRetryAfterLostAcknowledgmentKeepsCommittedEffects(t *testing.T) {
	clock := testhelper.NewClock(intakeNow)
	env := setup(t, testhelper.Committed(), testhelper.WithClock(clock.Now))
	batch := delivery{path: rudderPath, key: rudderKey, body: `{"batch":[
		{"type":"identify","messageId":"lost-identify","userId":"user-1","traits":{"firstName":"Original"}},
		{"type":"track","messageId":"lost-track","anonymousId":"ack-device","event":"Batch Acknowledged Later"}
	]}`}

	// The sender loses the first response and has no knowledge of the committed batch.
	_ = deliver(t, env, batch)
	original := starkContact(t, env, "user-1")
	assert.Equal(t, new("Original"), original.FirstName)
	scoped := env.DB.Scoped(fixtures.StarkID)
	committed, err := scoped.Event().Query().Where(event.Action("Batch Acknowledged Later")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, new("ack-device"), committed.VisitorID)
	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: `{
		"type":"identify","messageId":"ack-correction","userId":"user-1","traits":{"firstName":"Corrected"}
	}`})

	clock.Advance(time.Minute)
	deliverOK(t, env, batch)

	corrected := starkContact(t, env, "user-1")
	assert.Equal(t, new("Corrected"), corrected.FirstName)
	replayed, err := scoped.Event().Query().Where(event.Action("Batch Acknowledged Later")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, committed.ID, replayed.ID)
	device, err := scoped.Visitor().Query().Where(
		visitor.EventSourceID(fixtures.EventSourceStarkRudderStackID), visitor.VisitorID("ack-device"),
	).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, intakeNow, device.LastSeenAt.UTC(), "replay must not mark the Visitor as newly seen")
}

func retryConcurrently(t *testing.T, env *testhelper.TestEnv, batch delivery) {
	t.Helper()
	var callers sync.WaitGroup
	start := make(chan struct{})
	statuses := make(chan int, 2)
	for range 2 {
		callers.Go(func() {
			<-start
			statuses <- deliver(t, env, batch).Code
		})
	}
	close(start)
	callers.Wait()

	assert.Equal(t, http.StatusOK, <-statuses)
	assert.Equal(t, http.StatusOK, <-statuses)
}
