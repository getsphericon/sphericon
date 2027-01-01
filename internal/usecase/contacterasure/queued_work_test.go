package contacterasure_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// An Erasure leaves the queued work of its Contact to the workers (ADR 0021): each job that runs
// after it loads the Contact first and sends nothing about it.

// A Notify Notice queued before the Erasure is not sent after it.
func TestAQueuedNoticeAboutAnErasedContactIsNotSent(t *testing.T) {
	env := testhelper.Setup(t)
	to := "member-of-initech@example.com"
	// test writes: the job queued before the Erasure is what it leaves to its worker: no fixture holds a job in the queue
	env.EnqueueJob(t, jobs.SendNotifyNoticeArgs{
		WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID, EventID: "notify-1",
		To: to, Subject: "About a Contact", Text: "The Contact's values",
	})

	eraseErasable(t, env)
	env.PerformEnqueuedJobs(t, jobs.SendNotifyNoticeArgs{})

	sent := lo.Filter(env.SystemMail.Messages(), func(m messaging.EmailMessage, _ int) bool { return m.To == to })
	assert.Empty(t, sent)
}

// The Notices' consumer of a Notify published before the Erasure queues no Notice after it.
func TestTheNoticeConsumerOfAnErasedContactQueuesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the event published before the Erasure queues the consumer job it leaves to its worker
	require.NoError(t, env.Bus.Publish(t.Context(), &orchestrationevents.NotifyQueued{
		WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID,
		Source: orchestrationevents.NotifySourceRule, SourceName: "A Rule", ContactLabel: "A Contact",
		MembershipIDs: []int64{fixtures.InitechOwnerMembershipID},
	}))

	eraseErasable(t, env)
	env.PerformEnqueuedJobs(t, jobs.NoticeEventArgs{})

	notices := env.JobsOf(t, jobs.SendNotifyNoticeArgs{}.Kind())
	assert.Empty(t, notices)
}

// The webhooks consumer of an event that names the erased Contact queues no delivery, while an event
// that names only one of its Destinations, and contact.erased, are delivered.
func TestTheWebhookConsumerOfAnErasedContactQueuesNoDelivery(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// test writes: the events published before the Erasure queue the consumer jobs it leaves to its worker
	require.NoError(t, env.Bus.Publish(ctx, &contactevents.ContactCreated{WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID}))
	require.NoError(t, env.Bus.Publish(ctx, &sendingevents.MessageDelivery{
		Action: systemevent.EmailBounced, WorkspaceID: fixtures.InitechID, Email: fixtures.ContactErasableEmail,
		BounceKind: systemevent.BounceKindHard, DedupID: "destination-only",
	}))

	eraseErasable(t, env)
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})

	types := lo.Map(env.QueuedDeliveries(t), func(d testhelper.QueuedDelivery, _ int) string {
		var body struct {
			Type string `json:"type"`
		}
		require.NoError(t, json.Unmarshal(d.Body, &body))
		return body.Type
	})
	assert.NotContains(t, types, systemevent.ContactCreated, "the event of the erased Contact")
	assert.Contains(t, types, systemevent.EmailBounced, "the event that names only a Destination")
	assert.Contains(t, types, systemevent.ContactErased)
}

// The Webhook deliveries kept for the erased Contact, with the body of its event, go with the rest
// of its data, while one kept for an event about another Contact stays (ADR 0345, ADR 0021): the
// Redelivery of the first is not found, and that of the second is queued.
func TestAnErasureDeletesTheContactsWebhookDeliveries(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// test writes: the events published before the Erasure queue the consumer jobs whose deliveries it deletes
	require.NoError(t, env.Bus.Publish(ctx, &contactevents.ContactCreated{WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID}))
	require.NoError(t, env.Bus.Publish(ctx, &contactevents.ContactCreated{WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactInitechLeftID}))
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})
	deliveries := env.QueuedDeliveries(t)
	erased, ok := lo.Find(deliveries, func(d testhelper.QueuedDelivery) bool {
		return contactOf(t, d) == testhelper.ID(fixtures.ContactErasableID)
	})
	require.True(t, ok, "the Contact's event is delivered to an endpoint")
	kept, ok := lo.Find(deliveries, func(d testhelper.QueuedDelivery) bool {
		return contactOf(t, d) == testhelper.ID(fixtures.ContactInitechLeftID)
	})
	require.True(t, ok, "the other Contact's event is delivered to an endpoint")

	eraseErasable(t, env)

	owner := env.SiteActor(t, fixtures.InitechCoOwnerOwenEmail)
	redeliver := func(d testhelper.QueuedDelivery) error {
		// test writes: the redelivery is how a kept delivery is reached, and its refusal for the erased Contact is what the test checks
		_, err := owner.SiteWebhookRedeliveriesCreate(ctx, &siteapi.SiteRedeliverWebhookInput{DeliveryID: d.DeliveryID}, siteapi.SiteWebhookRedeliveriesCreateParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID), WebhookID: testhelper.EID[siteapi.EntityID](d.EndpointID),
		})
		return err
	}
	testhelper.SiteRefusal(t, redeliver(erased), http.StatusNotFound)
	require.NoError(t, redeliver(kept))
}

// contactOf is the Contact a delivery's body names.
func contactOf(t *testing.T, d testhelper.QueuedDelivery) string {
	t.Helper()
	var body struct {
		ContactID *string `json:"contactId"`
	}
	require.NoError(t, json.Unmarshal(d.Body, &body))
	return lo.FromPtr(body.ContactID)
}

// A Broadcast recipient's send queued before the Erasure closes the recipient unsent, and a
// Broadcast it was the last pending recipient of settles.
func TestAQueuedBroadcastSendOfAnErasedContactClosesItsRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	eraseErasable(t, env)
	// test writes: the send its job runs after the Erasure is the operation under test, called as the job calls it: it closes the recipient
	err := testhelper.Module[*broadcasts.Delivery](env).SendRecipient(ctx, scoped.New(env.DB, fixtures.InitechID), fixtures.BroadcastRecipientErasableSoloID)
	require.NoError(t, err)

	left := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.ID(fixtures.BroadcastRecipientErasableSoloID)).ExistX(ctx)
	assert.False(t, left, "the recipient is closed unsent")
	solo := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastInitechSendingSoloID)
	assert.Equal(t, sendstate.Sent, solo.SendState)
}
