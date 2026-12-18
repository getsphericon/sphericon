package events_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// hardBounce is a hard bounce of email in the Workspace, as a provider's notice publishes it.
func hardBounce(workspaceID, contactID int64, email, dedupID string) *sendingevents.MessageDelivery {
	return &sendingevents.MessageDelivery{
		Action: systemevent.EmailBounced, WorkspaceID: workspaceID, ContactID: contactID, Email: email,
		BounceKind: systemevent.BounceKindHard, DedupID: dedupID,
	}
}

// webhookJob is the webhooks consumer's job for a hard bounce of email, as Publish inserts it.
func webhookJob(t *testing.T, workspaceID, contactID int64, email, id string) jobs.WebhookEventArgs {
	t.Helper()
	return jobs.WebhookEventArgs{
		ID: id, Name: systemevent.EmailBounced, Version: 1, WorkspaceID: workspaceID,
		Data: dataFor(t, hardBounce(workspaceID, contactID, email, id)),
	}
}

// A Suppression addition has its own id and contains no address or Contact reference.
func eventJobSource(e events.Envelope, _ int) string {
	if e.Name == systemevent.SuppressionAdded {
		return e.Name
	}
	return e.SourceID()
}

// Erasure removes the event jobs that name the Contact, by id or by address, queued and discarded
// alike; a running one is left to finish, and a job of another Contact or another Workspace stays.
func TestPurgeEventJobsRemovesTheJobsThatNameTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	kind := jobs.WebhookEventArgs{}.Kind()
	publishAlone(t, env, hardBounce(fixtures.InitechID, fixtures.ContactErasableID, "queued@example.com", "queued"))
	env.EnqueueDiscardedJob(t, webhookJob(t, fixtures.InitechID, 0, "ERASABLE@example.com", "discarded"))
	env.EnqueueRunningJob(t, webhookJob(t, fixtures.InitechID, fixtures.ContactErasableID, "running@example.com", "running"))
	publishAlone(t, env, hardBounce(fixtures.InitechID, 0, "someone-else@example.com", "other-contact"))
	publishAlone(t, env, hardBounce(fixtures.AcmeID, 0, "erasable@example.com", "other-workspace"))
	before := env.EventJobs(t, kind)
	sources := lo.Map(before, eventJobSource)
	require.ElementsMatch(t, []string{"email.bounced:queued", "discarded", "running", "email.bounced:other-contact", "email.bounced:other-workspace", systemevent.SuppressionAdded, systemevent.SuppressionAdded, systemevent.SuppressionAdded}, sources)

	scope := env.DB.Scoped(fixtures.InitechID)
	require.NoError(t, env.Bus.WithinScopedPurgeTx(ctx, scope, func(_ *ent.Scoped, pub events.PurgingPublisher) error {
		return pub.PurgeEventJobs(ctx, fixtures.InitechID, fixtures.ContactErasableID, []string{"erasable@example.com"})
	}))

	left := lo.Map(env.EventJobs(t, kind), eventJobSource)
	assert.ElementsMatch(t, []string{"running", "email.bounced:other-contact", "email.bounced:other-workspace", systemevent.SuppressionAdded, systemevent.SuppressionAdded, systemevent.SuppressionAdded}, left)
}

// Only an event that names a Contact is purged: an Invitation names a person the Workspace invites
// to sign in, not a Contact, so its notice stays queued even when the invitee's address is also the
// erased Contact's.
func TestPurgeEventJobsLeavesAnInvitationToTheContactsAddress(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	const address = "erasable@example.com"
	publishAlone(t, env, &identityevents.InvitationCreated{WorkspaceID: fixtures.InitechID, InvitationID: 1, Email: address, Token: "invite"})
	publishAlone(t, env, &sendingevents.SmsStopObserved{WorkspaceID: fixtures.InitechID, Phone: "+14155550123", Via: events.UnsubscribedByKeyword, DedupID: "stop"})
	publishAlone(t, env, hardBounce(fixtures.InitechID, fixtures.ContactErasableID, address, "bounce"))

	scope := env.DB.Scoped(fixtures.InitechID)
	require.NoError(t, env.Bus.WithinScopedPurgeTx(ctx, scope, func(_ *ent.Scoped, pub events.PurgingPublisher) error {
		return pub.PurgeEventJobs(ctx, fixtures.InitechID, fixtures.ContactErasableID, []string{address, "+14155550123"})
	}))

	left := lo.Uniq(lo.Map(env.QueuedEnvelopes(t), func(e events.Envelope, _ int) string { return e.Name }))
	assert.ElementsMatch(t, []string{identityevents.NameInvitationCreated, systemevent.SuppressionAdded}, left, "the invitation and the anonymous Suppression notice stay")
}
