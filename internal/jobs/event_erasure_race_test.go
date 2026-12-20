package jobs_test

import (
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/usecase/eventsending"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A consumer that sends an event's data outward from its envelope alone, without loading the Contact,
// is left running by an Erasure (river never deletes a running job). These tests pin what it does
// next: nothing, whichever of the Erasure and the consumer takes the Contact first
// (eventsending.UseCase).

// webhooksJobOf publishes the creation of Alice and returns the webhooks job the publish queued, as a
// worker holds it when it runs.
func webhooksJobOf(t *testing.T, env *testhelper.TestEnv) *river.Job[jobs.WebhookEventArgs] {
	t.Helper()
	// test writes: the publish queues the webhooks job whose envelope the test keeps, to hand it to the worker after the Erasure purged the queue
	publishEvent(t, env, &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: fixtures.ContactAliceEmail, Source: "manual"})
	queued := env.EventJobs(t, jobs.WebhookEventArgs{}.Kind())
	created, ok := lo.Find(queued, func(e events.Envelope) bool { return e.Name == systemevent.ContactCreated })
	require.True(t, ok, "the publish queued the webhooks job of contact.created")
	return &river.Job[jobs.WebhookEventArgs]{Args: jobs.WebhookEventArgs{EventJob: events.EventJob{Envelope: created}}}
}

// noticeJobOf publishes a Notify about Alice to Acme's Owner and returns the Notices job the publish
// queued.
func noticeJobOf(t *testing.T, env *testhelper.TestEnv) *river.Job[jobs.NoticeEventArgs] {
	t.Helper()
	// test writes: the publish queues the Notices job whose envelope the test keeps, to hand it to the worker after the Erasure purged the queue
	publishEvent(t, env, &orchestrationevents.NotifyQueued{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Source: orchestrationevents.NotifySourceRule, SourceName: "Rule",
		ContactLabel: fixtures.ContactAliceEmail, MembershipIDs: []int64{fixtures.AcmeOwnerMembershipID}, Text: "Call her",
	})
	queued := env.EventJobs(t, jobs.NoticeEventArgs{}.Kind())
	notify, ok := lo.Find(queued, func(e events.Envelope) bool { return e.Name == orchestrationevents.NameNotifyQueued })
	require.True(t, ok, "the publish queued the Notices job of the Notify")
	return &river.Job[jobs.NoticeEventArgs]{Args: jobs.NoticeEventArgs{EventJob: events.EventJob{Envelope: notify}}}
}

// consumer is a consumer's running job and what it leaves queued about Alice.
type consumer struct {
	name string
	// job publishes the event and returns the worker's run of its job.
	job func(t *testing.T, env *testhelper.TestEnv) func() error
	// left is the queued sends that carry Alice's data.
	left func(t *testing.T, env *testhelper.TestEnv) []string
}

func consumers() []consumer {
	return []consumer{
		{
			name: "webhooks",
			job: func(t *testing.T, env *testhelper.TestEnv) func() error {
				t.Helper()
				job := webhooksJobOf(t, env)
				worker := jobs.NewWebhookEventWorker(env.DB, env.Bus, jobs.NewWebhookDispatcher(testhelper.Module[*eventsending.UseCase](env)))
				return func() error { return worker.Work(t.Context(), job) }
			},
			left: func(t *testing.T, env *testhelper.TestEnv) []string {
				t.Helper()
				named := lo.Filter(env.QueuedDeliveries(t), func(d jobs.DeliverWebhookArgs, _ int) bool {
					return bodyOf(t, d)["contactId"] == testhelper.ID(fixtures.ContactAliceID)
				})
				return lo.Map(named, func(d jobs.DeliverWebhookArgs, _ int) string { return d.DeliveryID })
			},
		},
		{
			name: "notify notices",
			job: func(t *testing.T, env *testhelper.TestEnv) func() error {
				t.Helper()
				job := noticeJobOf(t, env)
				worker := jobs.NewNoticeEventWorker(env.Unscoped, env.Bus, testhelper.Module[*eventsending.UseCase](env), env.SystemMail)
				return func() error { return worker.Work(t.Context(), job) }
			},
			left: func(t *testing.T, env *testhelper.TestEnv) []string {
				t.Helper()
				return lo.Map(env.JobRowsOf(t, jobkind.SendNotifyNotice.Kind), func(j *rivertype.JobRow, _ int) string { return j.Kind })
			},
		},
	}
}

// A job still holds the envelope of an event of a Contact that Erasure has since removed (it was
// running, so the purge left it): it queues nothing, as a consumer that loads the Contact finds it
// gone.
func TestAConsumerQueuesNothingForAnErasedContact(t *testing.T) {
	for _, c := range consumers() {
		t.Run(c.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			work := c.job(t, env)
			erasing := testhelper.Module[*contacterasure.UseCase](env)
			// test writes: the Erasure that removes the Contact is the setup; the consumer's job, run after it, is the subject
			require.NoError(t, erasing.Erase(t.Context(), env.DB.Scoped(fixtures.AcmeID), contacterasure.Identifier{ContactID: fixtures.ContactAliceID}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken}))

			require.NoError(t, work())

			left := c.left(t, env)
			assert.Empty(t, left, "nothing that carries the erased Contact's data is queued")
		})
	}
}

// An Erasure and the running job of a consumer of an event of the same Contact, at once, leave no
// send that carries the Contact's data, whichever takes the Contact first: the job either waits for
// the Erasure and finds the Contact gone, or queues first and the Erasure, waiting for it, purges
// what it queued.
func TestAnErasureAndARunningConsumerJobOfOneContactLeaveNoSend(t *testing.T) {
	for _, c := range consumers() {
		for _, tc := range []struct {
			name  string
			queue func(erase, work testhelper.Writer) []testhelper.Writer
		}{
			{name: "the Erasure takes the Contact first", queue: func(erase, work testhelper.Writer) []testhelper.Writer { return []testhelper.Writer{erase, work} }},
			{name: "the job takes the Contact first", queue: func(erase, work testhelper.Writer) []testhelper.Writer { return []testhelper.Writer{work, erase} }},
		} {
			t.Run(c.name+", "+tc.name, func(t *testing.T) {
				e := newRealEnv(t)
				ctx := t.Context()
				run := c.job(t, e.env)
				erasing := testhelper.Module[*contacterasure.UseCase](e.env)
				erase := testhelper.Writer{Name: "erase", Run: func() error {
					// test writes: the Erasure and the running consumer job are the two writers raced; the test asserts no send of the Contact's data outlives the Erasure
					return erasing.Erase(ctx, e.scoped, contacterasure.Identifier{ContactID: fixtures.ContactAliceID}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken})
				}}
				work := testhelper.Writer{Name: "work", Run: run}

				errs := queuedOnTheContact(t, e, fixtures.ContactAliceID, tc.queue(erase, work)...)

				require.Equal(t, map[string]error{"erase": nil, "work": nil}, errs, "neither side is aborted")
				left := c.left(t, e.env)
				assert.Empty(t, left, "nothing that carries the erased Contact's data is queued")
			})
		}
	}
}
