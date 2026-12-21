package collect_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/event"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func clientEvent(id, action string) collectapi.CollectEventInput {
	return collectapi.CollectEventInput{
		VisitorID:     "v-idem",
		Action:        action,
		ClientEventID: collectapi.NewOptNilClientEventID(collectapi.ClientEventID(id)),
	}
}

// actionWorkspaces is the Workspace of each stored Event of action, in the order they were stored.
func actionWorkspaces(t *testing.T, env *testhelper.TestEnv, action string) []int {
	t.Helper()
	workspaces, err := env.Unscoped.Event.Query().Where(event.Action(action)).Order(event.ByID()).Select(event.FieldWorkspaceID).Ints(t.Context())
	require.NoError(t, err)
	return workspaces
}

func TestARetriedEventIsCountedOnce(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.CollectAcme(t)
	ctx := t.Context()
	batch := &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{clientEvent("evt-1", "idem_after_delivery")}}

	err := c.CollectEventsCreate(ctx, batch)
	require.NoError(t, err)

	// The client never saw the answer and sends the batch again.
	err = c.CollectEventsCreate(ctx, batch)
	require.NoError(t, err, "a repeat is accepted")

	workspaces := actionWorkspaces(t, env, "idem_after_delivery")
	assert.Equal(t, []int{fixtures.AcmeID}, workspaces)
	queued := testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
	queuedActions := lo.Map(queued, func(e *events.CollectedEvent, _ int) string { return e.Action })
	assert.Equal(t, []string{"idem_after_delivery"}, queuedActions, "a repeat publishes nothing")
}

func TestARepeatSentBeforeDeliveryIsStillCountedOnce(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.CollectAcme(t)
	batch := &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{clientEvent("evt-2", "idem_before_delivery")}}

	for range 2 {
		err := c.CollectEventsCreate(t.Context(), batch)
		require.NoError(t, err)
	}

	workspaces := actionWorkspaces(t, env, "idem_before_delivery")
	assert.Equal(t, []int{fixtures.AcmeID}, workspaces)
}

func TestClientEventIdsAreUniquePerWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	batch := &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{clientEvent("shared-id", "idem_two_workspaces")}}

	for _, key := range []string{fixtures.AcmeCollectKey, fixtures.GlobexCollectKey} {
		err := env.CollectWithKey(t, key).CollectEventsCreate(t.Context(), batch)
		require.NoError(t, err)
	}

	workspaces := actionWorkspaces(t, env, "idem_two_workspaces")
	assert.Equal(t, []int{fixtures.AcmeID, fixtures.GlobexID}, workspaces)
}

func TestEventsWithoutAClientEventIdAreNotDeduplicated(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.CollectAcme(t)
	batch := &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{{VisitorID: "v-idem", Action: "idem_no_id"}}}

	for range 2 {
		err := c.CollectEventsCreate(t.Context(), batch)
		require.NoError(t, err)
	}

	workspaces := actionWorkspaces(t, env, "idem_no_id")
	assert.Equal(t, []int{fixtures.AcmeID, fixtures.AcmeID}, workspaces)
}
