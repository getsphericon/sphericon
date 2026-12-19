package events_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

const instanceAction = string(systemevent.InstanceActivityWorkspaceCreated)

func collectedPublished(workspaceID int64, source string) events.Published {
	ev := &events.CollectedEvent{WorkspaceID: workspaceID, Action: instanceAction, DedupID: events.DedupKey(source, workspaceID, "k1")}
	return events.Published{
		Envelope:   events.Envelope{WorkspaceID: workspaceID},
		Event:      ev,
		Projected:  true,
		Projection: events.Projection{Action: instanceAction, ContactID: 7},
	}
}

// Only an Event the Instance recorded is the Instance's: a customer's Event named like an Instance
// activity reaches no Webhook endpoint.
func TestACustomersEventNamedLikeAnInstanceActivityReachesNoWebhook(t *testing.T) {
	assert.True(t, events.ReachesWebhooks(collectedPublished(fixtures.AcmeID, events.SourceInstance)))
	for _, source := range []string{events.SourceAPI, events.SourceCollect} {
		assert.False(t, events.ReachesWebhooks(collectedPublished(fixtures.AcmeID, source)), source)
	}
	other := collectedPublished(fixtures.AcmeID, events.SourceInstance)
	other.Envelope.WorkspaceID = fixtures.InitechID
	assert.False(t, events.ReachesWebhooks(other), "the Instance's namespace of another Workspace")
}

// The stored source id of an Instance Event starts with InstanceSourceIDPrefix, and a customer's
// Event of the same action does not.
func TestInstanceSourceIDPrefixSelectsOnlyTheInstancesEvents(t *testing.T) {
	env := testhelper.Setup(t)
	for _, source := range []string{events.SourceInstance, events.SourceAPI} {
		require.NoError(t, env.Bus.Publish(t.Context(), &events.CollectedEvent{
			WorkspaceID: fixtures.AcmeID, SubjectID: "s-" + source, Action: instanceAction,
			DedupID: events.DedupKey(source, fixtures.AcmeID, "k1"),
		}))
	}
	rows := env.Unscoped.Event.Query().Where(
		event.WorkspaceID(fixtures.AcmeID), event.Action(instanceAction),
		event.SourceIDHasPrefix(events.InstanceSourceIDPrefix(fixtures.AcmeID)),
	).AllX(t.Context())
	subjects := lo.Map(rows, func(row *ent.Event, _ int) string { return row.SubjectID })
	assert.Equal(t, []string{"s-" + events.SourceInstance}, subjects)
}
