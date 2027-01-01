package collect_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/event"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// collectedClientEventID is the client event id of the Event Acme's tracker sent earlier: the fixtures
// hold its receipt.
const collectedClientEventID = "fixture-collected"

// actionWorkspaces is the Workspace of each stored Event of action, in the order they were stored.
func actionWorkspaces(t *testing.T, env *testhelper.TestEnv, action string) []int {
	t.Helper()
	workspaces, err := env.Unscoped.Event.Query().Where(event.Action(action)).Order(event.ByID()).Select(event.FieldWorkspaceID).Ints(t.Context())
	require.NoError(t, err)
	return workspaces
}

// statuses is the answer to each Event of a batch.
func statuses(result *collectapi.CollectEventsResult) []collectapi.CollectEventStatus {
	return lo.Map(result.Results, func(r collectapi.CollectEventResult, _ int) collectapi.CollectEventStatus { return r.Status })
}

// The client never saw the answer and sends the Event again.
func TestARetriedEventIsCountedOnce(t *testing.T) {
	env := testhelper.Setup(t)
	tracked := fakeCollectEvent(gofakeit.New(1))
	tracked.ClientEventID = collectedClientEventID
	tracked.Action = "idem_retried"
	form := fakeCollectEventsForm(tracked)

	// test writes: collecting the repeat is the operation under test: it is asserted to store and publish nothing
	result, err := env.CollectAcme(t).CollectEventsCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, []collectapi.CollectEventStatus{collectapi.CollectEventStatusAccepted}, statuses(result), "a repeat is accepted")
	workspaces := actionWorkspaces(t, env, "idem_retried")
	assert.Empty(t, workspaces)
	published := env.QueuedEnvelopes(t)
	assert.Empty(t, published, "a repeat publishes nothing")
}

func TestAnEventRepeatedInItsBatchIsCountedOnce(t *testing.T) {
	env := testhelper.Setup(t)
	tracked := fakeCollectEvent(gofakeit.New(1))
	tracked.Action = "idem_in_batch"
	form := fakeCollectEventsForm(tracked, tracked)

	// test writes: collecting the Event twice in one batch is the operation under test: it is asserted to be stored once
	result, err := env.CollectAcme(t).CollectEventsCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, []collectapi.CollectEventStatus{collectapi.CollectEventStatusAccepted, collectapi.CollectEventStatusAccepted}, statuses(result))
	workspaces := actionWorkspaces(t, env, "idem_in_batch")
	assert.Equal(t, []int{fixtures.AcmeID}, workspaces)
	published := testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
	actions := lo.Map(published, func(e *events.CollectedEvent, _ int) string { return e.Action })
	assert.Equal(t, []string{"idem_in_batch"}, actions)
}

// Globex sends the client event id that Acme has used.
func TestClientEventIdsAreUniquePerWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	tracked := fakeCollectEvent(gofakeit.New(1))
	tracked.ClientEventID = collectedClientEventID
	tracked.Action = "idem_two_workspaces"
	form := fakeCollectEventsForm(tracked)

	// test writes: collecting an id another Workspace used is the operation under test
	_, err := env.CollectWithKey(t, fixtures.GlobexCollectKey).CollectEventsCreate(t.Context(), form)

	require.NoError(t, err)
	workspaces := actionWorkspaces(t, env, "idem_two_workspaces")
	assert.Equal(t, []int{fixtures.GlobexID}, workspaces)
}
