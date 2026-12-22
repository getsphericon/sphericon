package jobs_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/workspace"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Every live Event and every explicitly subscribable change is handed to the webhooks consumer, which finds the
// endpoints that want it; loaded history is not, and neither is an event of the Instance or a
// change told only to a Workspace's people (an Invitation carries its link's token), which no
// endpoint may receive.
var registry = app.EventRegistry()

func TestOnlyLiveEventsAndOptInChangesAreHandedToTheWebhooksConsumer(t *testing.T) {
	live := events.PublishedOf(events.Envelope{}, &events.CollectedEvent{Action: "purchase"})
	consumers := lo.Filter(jobs.EventConsumers(), func(c events.Consumer, _ int) bool { return c.Wants(live) })
	webhooks, ok := lo.Find(consumers, func(c events.Consumer) bool {
		args, err := c.Job(live)
		require.NoError(t, err)
		return args.Kind() == jobs.WebhookEventArgs{}.Kind()
	})
	require.True(t, ok, "the webhooks consumer is registered")

	for _, name := range registry.Names() {
		action := webhookFixtureAction(name)
		// Grant and refusal event types derive their action from the Channel in the event data.
		data, err := json.Marshal(map[string]string{"action": action, "channel": string(systemevent.ChannelOf(action, nil))})
		require.NoError(t, err)
		env := events.Envelope{ID: "evt", Name: name, WorkspaceID: fixtures.AcmeID, Data: data}
		ev, err := registry.Decode(env)
		require.NoError(t, err, name)
		reachesEndpoints := !registry.IsUnprojected(name) || slices.Contains([]string{events.NameAuditEntry, orchestrationevents.NameAttentionOpened, orchestrationevents.NameAttentionResolved, contactevents.NameSuppressionAdded, contactevents.NameSuppressionLifted}, name)
		handed := webhooks.Wants(events.PublishedOf(env, ev))
		assert.Equal(t, reachesEndpoints, handed, "%s: only live Events and opt-in changes leave through an endpoint", name)
	}
	history := &events.CollectedEvent{WorkspaceID: fixtures.AcmeID, Action: "purchase"}
	historyWanted := webhooks.Wants(events.PublishedOf(events.Envelope{Name: events.NameCollected, Cause: events.Backfill()}, history))
	assert.False(t, historyWanted, "loaded history is never delivered")
}

// deliveryTo is the queued delivery to the endpoint, failing the test when there is none.
func deliveryTo(t *testing.T, env *testhelper.TestEnv, endpointID int64) testhelper.QueuedDelivery {
	t.Helper()
	d, ok := lo.Find(env.QueuedDeliveries(t), func(d testhelper.QueuedDelivery) bool { return d.EndpointID == endpointID })
	require.True(t, ok, "a delivery to endpoint %d", endpointID)
	return d
}

// bodyOf is a delivery's body, decoded.
func bodyOf(t *testing.T, d testhelper.QueuedDelivery) map[string]any {
	t.Helper()
	var body map[string]any
	require.NoError(t, json.Unmarshal(d.Body, &body))
	return body
}

// deliveryEndpoints are the endpoint of each delivery, in order.
func deliveryEndpoints(queued []testhelper.QueuedDelivery) []int64 {
	return lo.Map(queued, func(d testhelper.QueuedDelivery, _ int) int64 { return d.EndpointID })
}

// A customer-facing event inserts one webhooks job; working it queues a delivery to every enabled
// endpoint that selects it, under the semantic action, with the public body: id, type, occurredAt,
// workspaceId, subject, contactId and data, nothing else.
func TestAnEventIsDeliveredToTheEndpointsThatSelectIt(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: fixtures.ContactAliceEmail, Source: "manual"})
	published := env.EventJobs(t, jobs.WebhookEventArgs{}.Kind())
	publishedNames := lo.Map(published, func(e events.Envelope, _ int) string { return e.Name })
	require.Equal(t, []string{systemevent.ContactCreated}, publishedNames)

	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})

	queued := env.QueuedDeliveries(t)
	require.Equal(t, []int64{fixtures.WebhookCodebasicsID}, deliveryEndpoints(queued))
	d := queued[0]
	assert.Equal(t, systemevent.ContactCreated, d.EventName)
	body := bodyOf(t, d)
	assert.ElementsMatch(t, []string{"id", "type", "occurredAt", "workspaceId", "subject", "contactId", "data"}, lo.Keys(body))
	assert.Equal(t, published[0].ID, body["id"])
	assert.Equal(t, systemevent.ContactCreated, body["type"])
	assert.Equal(t, testhelper.ID(fixtures.AcmeID), body["workspaceId"])
	assert.Equal(t, fixtures.ContactAliceEmail, body["subject"])
	assert.Equal(t, testhelper.ID(fixtures.ContactAliceID), body["contactId"])
	assert.Equal(t, map[string]any{"contactId": testhelper.ID(fixtures.ContactAliceID), "email": fixtures.ContactAliceEmail, "source": "manual"}, body["data"])
}

// A provider notification keeps its semantic source identity across redelivery, so a receiver
// can distinguish different facts and drop repeats; a repeat is not even published.
func TestAProviderNotificationKeepsItsSemanticIdentityAcrossRedelivery(t *testing.T) {
	env := testhelper.Setup(t)
	bounce := notice(systemevent.EmailBounced, systemevent.BounceKindHard, fixtures.ContactAliceEmail)
	publishEvent(t, env, bounce)
	publishEvent(t, env, bounce)

	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})

	queued := env.QueuedDeliveries(t)
	deliveryIDs := lo.Map(queued, func(d testhelper.QueuedDelivery, _ int) string { return d.DeliveryID })
	require.Equal(t, []string{systemevent.EmailBounced + ":" + bounce.DedupID}, deliveryIDs)
	assert.EqualValues(t, fixtures.WebhookAcmeBouncesID, queued[0].EndpointID)
	body := bodyOf(t, queued[0])
	assert.Equal(t, systemevent.EmailBounced+":"+bounce.DedupID, body["id"])
}

// The contact.erased webhook payload carries the customer's subject_id; nothing else
// identifies the person.
func TestTheErasedContactsDeliveryCarriesItsSubject(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, &contactevents.ContactErased{
		WorkspaceID: fixtures.InitechID, SubjectID: "user-9", IdentifierKind: contactevents.IdentifiedByContactID, RequesterKind: contactevents.RequestedByUser, RequesterID: 4,
	})

	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})

	d := deliveryTo(t, env, fixtures.WebhookInitechID)
	assert.Equal(t, systemevent.ContactErased, d.EventName)
	data, ok := bodyOf(t, d)["data"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "user-9", data["subjectId"])
}

// A backfilled event is recorded but inserts no webhooks job; the same event without the flag
// reaches the endpoint.
func TestABackfilledEventReachesNoWebhook(t *testing.T) {
	env := testhelper.Setup(t)
	history := &events.CollectedEvent{WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID, SubjectID: "s-7", Action: "purchase"}
	publishIn(events.WithCause(t.Context(), events.Backfill()), t, env, history)
	historyJobs := env.EventJobs(t, jobs.WebhookEventArgs{}.Kind())
	assert.Empty(t, historyJobs)

	live := &events.CollectedEvent{WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID, SubjectID: "s-7", Action: "purchase"}
	publishEvent(t, env, live)
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})

	delivered := deliveryTo(t, env, fixtures.WebhookInitechID)
	assert.Equal(t, "purchase", delivered.EventName)
}

// An Audit entry is delivered under its bus type, so an endpoint selects it as "audit.entry", and
// only to an endpoint that selects it (ADR 0022). A Staff member appears in it only as "Sphericon
// staff", like on every read surface: the staff id never reaches a customer's SIEM.
func TestAnAuditEntryReachesOnlyTheEndpointThatSelectsItWithTheStaffMasked(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, &events.AuditEntry{
		WorkspaceID: fixtures.InitechID, Actor: events.Actor{Kind: events.ActorStaff, ID: "op-42", Name: "Jane Staff"},
		Action: events.ActionWorkspaceSuspend, TargetType: workspace.Label,
	})

	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})

	queued := env.QueuedDeliveries(t)
	require.Equal(t, []int64{fixtures.WebhookInitechAuditID}, deliveryEndpoints(queued), "only the endpoint that selects audit.entry receives it")
	d := queued[0]
	assert.Equal(t, events.NameAuditEntry, d.EventName)
	delivered := bodyOf(t, d)
	assert.Equal(t, events.NameAuditEntry, delivered["type"])
	var entry struct {
		Data struct {
			Actor events.Actor `json:"actor"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(d.Body, &entry))
	assert.Equal(t, events.Actor{Kind: events.ActorStaff, Name: events.StaffLabel}, entry.Data.Actor)
	body := string(d.Body)
	assert.NotContains(t, body, "op-42")
	assert.NotContains(t, body, "Jane Staff")
}

// A receiver deduplicates a repeated opening and can distinguish the resolution from it.
// Only the opted-in endpoint receives either change.
func TestAttentionChangesDeliverPublicDetailsAndStableIDs(t *testing.T) {
	env := testhelper.Setup(t)
	start := env.FixturesNow().UTC().Truncate(time.Second)
	resolved := start.Add(time.Minute)
	change := orchestrationevents.AttentionChange{
		WorkspaceID: fixtures.PacedID, Kind: "workspaceSuspended", ObjectType: "workspace",
		ObjectID: testhelper.ID(fixtures.PacedID), StartedAt: start,
	}
	publishEvent(t, env, &change)
	publishEvent(t, env, &change)
	change.ResolvedAt = &resolved
	publishEvent(t, env, &change)
	reopened := resolved.Add(time.Minute)
	change.StartedAt, change.ResolvedAt = reopened, nil
	publishEvent(t, env, &change)
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})

	queued := env.QueuedDeliveries(t)
	names := lo.Map(queued, func(d testhelper.QueuedDelivery, _ int) string { return d.EventName })
	require.ElementsMatch(t, []string{"needs_attention.opened", "needs_attention.resolved", "needs_attention.opened"}, names)
	deliveryIDs := lo.Map(queued, func(d testhelper.QueuedDelivery, _ int) string { return d.DeliveryID })
	assert.Equal(t, lo.Uniq(deliveryIDs), deliveryIDs, "each change has an id of its own")
	byName := make(map[string][]any)
	object := map[string]any{"type": "workspace", "id": testhelper.ID(fixtures.PacedID)}
	for _, d := range queued {
		assert.EqualValues(t, fixtures.WebhookPacedAttentionID, d.EndpointID)
		body := bodyOf(t, d)
		assert.Equal(t, d.DeliveryID, body["id"])
		assert.Equal(t, d.EventName, body["type"])
		assert.Equal(t, testhelper.ID(fixtures.PacedID), body["workspaceId"])
		byName[d.EventName] = append(byName[d.EventName], body["data"])
	}
	assert.Equal(t, []any{map[string]any{
		"kind": "workspaceSuspended", "object": object, "bounces": nil,
		"startedAt": start.Format(time.RFC3339), "resolvedAt": resolved.Format(time.RFC3339),
	}}, byName["needs_attention.resolved"])
	assert.ElementsMatch(t, []any{
		map[string]any{"kind": "workspaceSuspended", "object": object, "bounces": nil, "startedAt": start.Format(time.RFC3339), "resolvedAt": nil},
		map[string]any{"kind": "workspaceSuspended", "object": object, "bounces": nil, "startedAt": reopened.Format(time.RFC3339), "resolvedAt": nil},
	}, byName["needs_attention.opened"])
}

func TestWebhookWorkerDeliversOnlyTheSelectedChannel(t *testing.T) {
	payloads := make(chan []byte, 3)
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		payloads <- body
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(receiver.Close)
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(receiver.URL))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	selection := siteapi.SystemWebhookSelectionInput{
		Kind:     siteapi.SystemWebhookSelectionInputKindSystem,
		Action:   siteapi.SystemEventActionContactOptOutsCarried,
		Channels: []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelSMS},
	}
	// test writes: the endpoint whose Channel selection controls which delivery reaches the receiver.
	_, err := owner.SiteWebhooksCreate(t.Context(), &siteapi.CreateWebhookInput{
		URL: "https://example.com/sms-only",
		EventTypes: []siteapi.WebhookEventSelectionInput{
			{OneOf: siteapi.NewSystemWebhookSelectionInputWebhookEventSelectionInputSum(selection)},
		},
	}, siteapi.SiteWebhooksCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	for channel, destination := range map[channels.Channel]string{
		channels.Email: fixtures.ContactAliceEmail,
		channels.SMS:   "+15555550100",
	} {
		// test writes: these consent facts check the delivery policy at the job boundary.
		publishEvent(t, env, (&contactevents.OptOutsCarried{
			WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
			ObservedAt: env.FixturesNow(), Via: contactevents.CarriedByAddressChange,
			Sources: []contactevents.CarriedSource{{Kind: sendingsource.KindBroadcasts}},
		}).On(channel, destination))
	}
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{}, jobs.DeliverWebhookArgs{})

	require.NotEmpty(t, payloads)
	var payload struct {
		Type string `json:"type"`
		Data struct {
			Channel string `json:"channel"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(<-payloads, &payload))
	assert.Equal(t, systemevent.ContactOptOutsCarried, payload.Type)
	assert.Equal(t, "sms", payload.Data.Channel)
	assert.Empty(t, payloads)
}

// Every final send outcome reaches only endpoints that select its Channel, using the
// same signed payload subscribers receive for a real occurrence.
func TestFinalSendOutcomesUseTheSelectedChannelInSignedDelivery(t *testing.T) {
	type call struct {
		body   []byte
		header http.Header
	}
	received := make(chan call, 24)
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		received <- call{body, req.Header.Clone()}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(receiver.Close)
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(receiver.URL))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	actions := []struct{ action, reason string }{
		{"message.sent", ""}, {"message.skipped", "suppressed"},
		{"message.failed", "invalid_content"}, {"message.unconfirmed", "lease_expired"},
	}
	selections := make([]siteapi.WebhookEventSelectionInput, 0, len(actions))
	for _, outcome := range actions {
		selection := siteapi.SystemWebhookSelectionInput{
			Kind:     siteapi.SystemWebhookSelectionInputKindSystem,
			Action:   siteapi.SystemEventAction(outcome.action),
			Channels: []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelSMS},
		}
		selections = append(selections, siteapi.WebhookEventSelectionInput{
			OneOf: siteapi.NewSystemWebhookSelectionInputWebhookEventSelectionInputSum(selection),
		})
	}
	// test writes: the endpoint selects final outcomes for SMS only.
	endpoint, err := owner.SiteWebhooksCreate(t.Context(), &siteapi.CreateWebhookInput{
		URL: "https://example.com/outcomes", EventTypes: selections,
	}, siteapi.SiteWebhooksCreateParams{WorkspaceID: ws})
	require.NoError(t, err)
	signer, err := standardwebhooks.NewWebhook(endpoint.Secret)
	require.NoError(t, err)

	for i, outcome := range actions {
		for j, channel := range []channels.Channel{channels.Email, channels.SMS, channels.Telegram} {
			// test writes: drive each action and Channel through the real bus and signed delivery.
			publishEvent(t, env, &sendingevents.MessageOutcome{
				Action: outcome.action, Reason: outcome.reason, Channel: channel, WorkspaceID: fixtures.AcmeID,
				OutboundMessageID: int64(100 + i*3 + j), Surface: "broadcast",
			})
		}
	}
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{}, jobs.DeliverWebhookArgs{})

	var delivered []string
	for len(received) > 0 {
		call := <-received
		require.NoError(t, signer.Verify(call.body, call.header))
		var payload struct {
			Type string `json:"type"`
			Data struct {
				Channel string `json:"channel"`
				Surface string `json:"surface"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(call.body, &payload))
		assert.Equal(t, "sms", payload.Data.Channel)
		assert.Equal(t, "broadcast", payload.Data.Surface)
		delivered = append(delivered, payload.Type)
	}
	assert.ElementsMatch(t, []string{"message.sent", "message.skipped", "message.failed", "message.unconfirmed"}, delivered)
}

func webhookFixtureAction(name string) string {
	if name == events.NameCollected {
		return "purchase"
	}
	return name
}

// A Webhook delivery is kept for 30 days with its body, by the Instance clock: the prune takes the
// one older than that and leaves the younger (ADR 0345).
func TestWebhookDeliveriesOlderThanThirtyDaysArePruned(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	publishEvent(t, env, &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: fixtures.ContactAliceEmail, Source: "manual"})
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})
	older := env.KeptWebhookDeliveries(t, fixtures.AcmeID)
	require.NotEmpty(t, older)

	clock.Advance(20 * 24 * time.Hour)
	publishEvent(t, env, &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactBobID, Email: fixtures.ContactBobEmail, Source: "manual"})
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})
	newer := lo.Reject(env.KeptWebhookDeliveries(t, fixtures.AcmeID), func(d testhelper.QueuedDelivery, _ int) bool { return d.DeliveryID == older[0].DeliveryID })
	require.NotEmpty(t, newer)
	clock.Advance(11 * 24 * time.Hour)

	env.EnqueueJob(t, jobs.PruneWebhookDeliveriesArgs{})
	env.PerformEnqueuedJobs(t, jobs.PruneWebhookDeliveriesArgs{})

	kept := env.KeptWebhookDeliveries(t, fixtures.AcmeID)
	keptIDs := lo.Map(kept, func(d testhelper.QueuedDelivery, _ int) string { return d.DeliveryID })
	assert.NotContains(t, keptIDs, older[0].DeliveryID, "the delivery of 31 days is pruned")
	assert.Equal(t, []string{newer[0].DeliveryID}, keptIDs, "the delivery of 11 days stays")
}
