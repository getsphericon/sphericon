package events_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// deliveryBody publishes ev through the real bus and works the webhooks job it inserted, so the
// body is exactly what dispatch hands to a queued delivery.
func deliveryBody(t *testing.T, env *testhelper.TestEnv, ev events.DomainEvent) []byte {
	t.Helper()
	ctx := t.Context()
	require.NoError(t, env.Bus.WithinTx(ctx, func(_ *ent.Client, pub events.Publisher) error {
		return pub.Publish(ctx, ev)
	}))
	envelopes := env.QueuedEnvelopes(t, ev.EventName())
	var matches []events.Envelope
	for i := range envelopes {
		queued, err := registry.Decode(envelopes[i])
		require.NoError(t, err)
		if reflect.DeepEqual(queued, ev) {
			matches = append(matches, envelopes[i])
		}
	}
	names := lo.Map(matches, func(e events.Envelope, _ int) string { return e.Name })
	require.Equal(t, []string{ev.EventName()}, names)
	envelope := matches[0]
	env.PerformEventJobOf(t, jobs.WebhookEventArgs{}, envelope)
	deliveries := lo.Filter(env.QueuedDeliveries(t), func(d jobs.DeliverWebhookArgs, _ int) bool { return d.DeliveryID == envelope.SourceID() })
	endpoints := lo.Map(deliveries, func(d jobs.DeliverWebhookArgs, _ int) int64 { return d.WorkspaceID })
	require.Equal(t, []int64{envelope.WorkspaceID}, endpoints)
	return deliveries[0].Body
}

// withoutPath returns body with the JSON object member at path removed, so a delivery
// built by the real serialization can be reduced to carry one Contact path only.
func withoutPath(t *testing.T, body []byte, path ...string) []byte {
	t.Helper()
	var doc map[string]any
	require.NoError(t, json.Unmarshal(body, &doc))
	parent := doc
	for _, key := range path[:len(path)-1] {
		child, ok := parent[key].(map[string]any)
		require.True(t, ok, "path %v is not in the body", path)
		parent = child
	}
	_, present := parent[path[len(path)-1]]
	require.True(t, present, "path %v is not in the body", path)
	delete(parent, path[len(path)-1])
	out, err := json.Marshal(doc)
	require.NoError(t, err)
	return out
}

// Queued deliveries are matched by the Contact paths of the body dispatch really builds, so
// a change to the event envelope cannot make an Erasure miss one.
func TestPurgeWebhookJobsMatchesTheBodyDispatchBuilds(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	byID := deliveryBody(t, env, &contactevents.ContactCreated{WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID})
	enrollmentExit := deliveryBody(t, env, &orchestrationevents.EnrollmentChange{
		Action: systemevent.AutomationExited, WorkspaceID: fixtures.InitechID,
		ContactID: fixtures.ContactErasableID, EnrollmentID: "43", AutomationID: fixtures.AutomationInitechID,
		AutomationVersion: 2, Reason: "deactivated",
	})
	byAddress := deliveryBody(t, env, &events.CollectedEvent{WorkspaceID: fixtures.InitechID, Action: "page_view", Email: "Erin@Initech.test"})
	// Consent the Contact's number gave before any Contact had it names the number alone.
	byNumber := deliveryBody(t, env, &contactevents.SmsConfirmed{WorkspaceID: fixtures.InitechID, Phone: erasablePhone, Provenance: "keyword"})
	// Tracking consent the number gave before any Contact had it names the number as its Destination.
	byDestination := deliveryBody(t, env, &contactevents.EngagementTrackingGranted{
		WorkspaceID: fixtures.InitechID, Channel: channels.SMS, Destination: erasablePhone, Provenance: "manual",
	})
	otherNumber := deliveryBody(t, env, &contactevents.SmsConfirmed{WorkspaceID: fixtures.InitechID, Phone: "+14155550198", Provenance: "keyword"})
	bystander := deliveryBody(t, env, &contactevents.ContactCreated{WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactBystanderID, Email: fixtures.ContactBystanderEmail})
	nobody := deliveryBody(t, env, &events.CollectedEvent{WorkspaceID: fixtures.InitechID, Action: "page_view", VisitorID: "anon-visitor"})
	otherTenant := deliveryBody(t, env, &contactevents.ContactCreated{WorkspaceID: fixtures.GlobexID, ContactID: fixtures.ContactGlobexID, Email: fixtures.ContactErasableEmail})

	// Each Contact id path alone must be enough to match, so removing either clause of the
	// purge fails here.
	onlyTopLevelID := withoutPath(t, byID, "data", "contactId")
	onlyDataID := withoutPath(t, byID, "contactId")

	// The paths the purge reads are in the body: the Contact id at its top level and under
	// the data, the address under the data.
	var payload struct {
		ContactID string `json:"contactId"`
		Data      struct {
			ContactID string `json:"contactId"`
			Email     string `json:"email"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(bystander, &payload))
	assert.Equal(t, testhelper.ID(fixtures.ContactBystanderID), payload.ContactID)
	assert.Equal(t, testhelper.ID(fixtures.ContactBystanderID), payload.Data.ContactID)
	assert.Equal(t, fixtures.ContactBystanderEmail, payload.Data.Email)
	var numbered struct {
		Data struct {
			Phone string `json:"phone"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(byNumber, &numbered))
	assert.Equal(t, erasablePhone, numbered.Data.Phone)

	names := make([]string, 0, 11)
	for _, d := range []struct {
		workspace int64
		endpoint  int64
		id        string
		body      []byte
	}{
		{fixtures.InitechID, fixtures.WebhookInitechID, "by-id", byID},
		{fixtures.InitechID, fixtures.WebhookInitechID, "enrollment-exit", enrollmentExit},
		{fixtures.InitechID, fixtures.WebhookInitechID, "by-address", byAddress},
		{fixtures.InitechID, fixtures.WebhookInitechID, "by-number", byNumber},
		{fixtures.InitechID, fixtures.WebhookInitechID, "by-destination", byDestination},
		{fixtures.InitechID, fixtures.WebhookInitechID, "other-number", otherNumber},
		{fixtures.InitechID, fixtures.WebhookInitechID, "by-top-level-id-only", onlyTopLevelID},
		{fixtures.InitechID, fixtures.WebhookInitechID, "by-data-id-only", onlyDataID},
		{fixtures.InitechID, fixtures.WebhookInitechID, "bystander", bystander},
		{fixtures.InitechID, fixtures.WebhookInitechID, "nobody", nobody},
		{fixtures.GlobexID, fixtures.WebhookGlobexID, "other-tenant", otherTenant},
	} {
		names = append(names, d.id)
		env.EnqueueJob(t, jobs.DeliverWebhookArgs{
			WorkspaceID: d.workspace, EndpointID: d.endpoint, EventName: "x", DeliveryID: d.id, Body: d.body,
		})
	}

	scope := env.DB.Scoped(fixtures.InitechID)
	require.NoError(t, env.Bus.WithinScopedPurgeTx(ctx, scope, func(_ *ent.Scoped, pub events.PurgingPublisher) error {
		return pub.PurgeWebhookJobs(ctx, fixtures.InitechID, fixtures.ContactErasableID, []string{fixtures.ContactErasableEmail, erasablePhone})
	}))

	// The deliveries queued while building the bodies above stay in the queue too; only the
	// ones enqueued here under a name are the purge's subject.
	queuedIDs := lo.Map(env.JobsOf(t, jobkind.DeliverWebhook.Kind), func(args map[string]any, _ int) string {
		return fmt.Sprint(args["delivery_id"])
	})
	left := lo.Intersect(queuedIDs, names)
	assert.ElementsMatch(t, []string{"bystander", "nobody", "other-tenant", "other-number"}, left)
}

// erasablePhone is the phone number the purge is handed with the erased Contact's address.
const erasablePhone = "+14155550301"
