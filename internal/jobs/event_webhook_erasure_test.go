package jobs_test

import (
	"testing"

	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// aliceCreatedJob publishes the creation of Alice and returns the webhooks job the publish queued,
// as a worker holds it: Erasure purges the queued job but leaves a running one (QueuePurger).
func aliceCreatedJob(t *testing.T, env *testhelper.TestEnv) *river.Job[jobs.WebhookEventArgs] {
	t.Helper()
	publishEvent(t, env, &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: fixtures.ContactAliceEmail, Source: "manual"})
	published := env.EventJobs(t, jobs.WebhookEventArgs{}.Kind())
	created, ok := lo.Find(published, func(e events.Envelope) bool { return e.Name == systemevent.ContactCreated })
	require.True(t, ok, "the publish queued the webhooks job of contact.created")
	return &river.Job[jobs.WebhookEventArgs]{Args: jobs.WebhookEventArgs{EventJob: events.EventJob{Envelope: created}}}
}

// namingAlice are the queued deliveries whose body names Alice.
func namingAlice(t *testing.T, env *testhelper.TestEnv) []jobs.DeliverWebhookArgs {
	t.Helper()
	return lo.Filter(env.QueuedDeliveries(t), func(d jobs.DeliverWebhookArgs, _ int) bool {
		return bodyOf(t, d)["contactId"] == testhelper.ID(fixtures.ContactAliceID)
	})
}

// A webhooks job still holds the envelope of an event of a Contact that Erasure has since removed
// (the job was running, so the purge left it): it delivers nothing, as a consumer that loads the
// Contact finds it gone.
func TestTheWebhooksConsumerDeliversNothingForAnErasedContact(t *testing.T) {
	env := testhelper.Setup(t)
	job := aliceCreatedJob(t, env)
	worker := jobs.NewWebhookEventWorker(env.DB, env.Bus, jobs.NewWebhookDispatcher(), registry)
	erasing := testhelper.Module[*contacterasure.UseCase](env)
	// test writes: the Erasure is the operation under test; the job it leaves running must then deliver nothing
	require.NoError(t, erasing.Erase(t.Context(), env.DB.Scoped(fixtures.AcmeID), contacterasure.Identifier{ContactID: fixtures.ContactAliceID}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken}))

	require.NoError(t, worker.Work(t.Context(), job))

	left := namingAlice(t, env)
	assert.Empty(t, left, "no delivery names the erased Contact")
}

// An Erasure and the webhooks job of an event of the same Contact, running at once, leave no
// delivery that names the Contact, whichever takes the Contact first: the job either waits for the
// Erasure and finds the Contact gone, or queues its deliveries first and the Erasure, waiting for
// it, purges them.
func TestAnErasureAndARunningWebhooksJobOfOneContactLeaveNoDelivery(t *testing.T) {
	for _, tc := range []struct {
		name  string
		queue func(erase, work testhelper.Writer) []testhelper.Writer
	}{
		{name: "the Erasure takes the Contact first", queue: func(erase, work testhelper.Writer) []testhelper.Writer { return []testhelper.Writer{erase, work} }},
		{name: "the job takes the Contact first", queue: func(erase, work testhelper.Writer) []testhelper.Writer { return []testhelper.Writer{work, erase} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newRealEnv(t)
			ctx := t.Context()
			job := aliceCreatedJob(t, e.env)
			worker := jobs.NewWebhookEventWorker(e.client, e.env.Bus, jobs.NewWebhookDispatcher(), registry)
			erasing := testhelper.Module[*contacterasure.UseCase](e.env)
			erase := testhelper.Writer{Name: "erase", Run: func() error {
				// test writes: the Erasure and the running webhooks job are the two writers raced; the test asserts no delivery of the Contact's data outlives the Erasure
				return erasing.Erase(ctx, e.scoped, contacterasure.Identifier{ContactID: fixtures.ContactAliceID}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken})
			}}
			work := testhelper.Writer{Name: "work", Run: func() error { return worker.Work(ctx, job) }}

			errs := queuedOnTheContact(t, e, fixtures.ContactAliceID, tc.queue(erase, work)...)

			require.Equal(t, map[string]error{"erase": nil, "work": nil}, errs, "neither side is aborted")
			left := namingAlice(t, e.env)
			assert.Empty(t, left, "no delivery names the erased Contact")
		})
	}
}
