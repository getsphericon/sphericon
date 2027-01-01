package jobs_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivertest"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/suppressionfact"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// publishEvent publishes ev in a bus transaction of its own.
func publishEvent(t *testing.T, env *testhelper.TestEnv, ev events.DomainEvent) {
	t.Helper()
	require.NoError(t, env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		return env.Bus.PublishIn(t.Context(), tx, ev)
	}))
}

// notice is a provider's Delivery notice of email in Acme.
func notice(action string, bounceKind systemevent.BounceKind, email string) *sendingevents.MessageDelivery {
	return &sendingevents.MessageDelivery{
		Action: action, WorkspaceID: fixtures.AcmeID, Email: email, BounceKind: bounceKind, DedupID: action + "/" + email,
	}
}

// A rollback also rolls back its Suppression. A committed hard bounce keeps its reason
// when a complaint for the same address arrives later.
func TestEmailSuppressionCommitsWithTheNotice(t *testing.T) {
	env := testhelper.Setup(t)
	const address = "twice@example.com"
	boom := errors.New("boom")
	err := env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		if err := env.Bus.PublishIn(t.Context(), tx, notice(systemevent.EmailComplained, "", address)); err != nil {
			return err
		}
		return boom
	})
	require.ErrorIs(t, err, boom)

	publishEvent(t, env, notice(systemevent.EmailBounced, systemevent.BounceKindHard, address))
	publishEvent(t, env, notice(systemevent.EmailComplained, "", address))

	entry, err := scoped.New(env.DB, fixtures.AcmeID).Suppression().Query().Where(entsuppression.Destination(address)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, suppressionfact.Bounce, entry.Reason)
}

// jobEnvelopes are the envelopes the event jobs carry, in the order of the jobs.
func jobEnvelopes(t *testing.T, rows []*rivertype.JobRow) []events.Envelope {
	t.Helper()
	return lo.Map(rows, func(row *rivertype.JobRow, _ int) events.Envelope {
		var job events.EventJob
		require.NoError(t, json.Unmarshal(row.EncodedArgs, &job))
		return job.Envelope
	})
}

// createdEmails are the addresses of the queued contact.created events, in the order they were
// published.
func createdEmails(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	return lo.Map(env.QueuedMessages(t, systemevent.ContactCreated), func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["email"]) })
}

// chainArgs is an event consumer's job of a test: its worker publishes an event.
type chainArgs struct {
	events.EventJob
}

func (chainArgs) Kind() string { return "event_chain_test" }

// An event an event job publishes is caused by the event the job handles and shares its
// correlation id: Publish queues a consumer's job while handling the event it publishes, so the
// job's metadata carries that chain to the job's work.
func TestAnEventPublishedByAnEventJobIsCausedByTheHandledEvent(t *testing.T) {
	ctx := t.Context()
	env := testhelper.Setup(t, testhelper.Committed())
	sqlDB, bus := env.SQLDB, env.Bus
	bus.UseConsumers(events.Consumer{
		Wants: func(p events.Published) bool { return p.Envelope.Name == systemevent.ContactCreated },
		Job:   events.EnvelopeJob[chainArgs],
	})
	// The handled event is published while handling another, the chain's root.
	root := events.Handling(ctx, events.Envelope{ID: "01JROOT"})
	err := bus.WithinTx(root, func(tx *ent.Client) error {
		return bus.PublishIn(root, tx, &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: "handled@example.com"})
	})
	require.NoError(t, err)
	queued, err := testhelper.RiverClientOn(t, sqlDB).JobList(ctx, river.NewJobListParams().Kinds(chainArgs{}.Kind()))
	require.NoError(t, err)
	handledEmails := createdEmails(t, env)
	require.Equal(t, []string{"handled@example.com"}, handledEmails)
	handled := env.QueuedEnvelopes(t, systemevent.ContactCreated)
	chained := lo.Map(jobEnvelopes(t, queued.Jobs), func(e events.Envelope, _ int) string { return e.ID })
	require.Equal(t, []string{handled[0].ID}, chained)
	tx, err := sqlDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })
	w := rivertest.NewWorker(t, riverdatabasesql.New(sqlDB), jobs.BaseConfig(), river.WorkFunc(func(ctx context.Context, _ *river.Job[chainArgs]) error {
		return bus.WithinTx(ctx, func(tx *ent.Client) error {
			return bus.PublishIn(ctx, tx, &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: "caused@example.com"})
		})
	}))

	_, err = w.WorkJob(ctx, t, tx, queued.Jobs[0])

	require.NoError(t, err)
	publishedEmails := createdEmails(t, env)
	require.Equal(t, []string{"handled@example.com", "caused@example.com"}, publishedEmails)
	published := env.QueuedEnvelopes(t, systemevent.ContactCreated)
	caused := published[1]
	assert.Equal(t, "01JROOT", caused.CorrelationID)
	assert.Equal(t, handled[0].ID, caused.CausationID)
}

// orderEvent is a collected order Event of Alice in Acme.
func orderEvent(action string, props map[string]any) *events.CollectedEvent {
	return &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, SubjectID: "alice", Action: action,
		Properties: props,
	}
}

// An order Event inserts one orders job, loaded history included; any other event inserts none.
func TestAnOrderEventQueuesOneOrdersJob(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, orderEvent(orders.ActionCompleted, map[string]any{"order_id": "Q-1", "total": 20.0, "currency": "USD"}))
	publishIn(events.WithCause(t.Context(), events.Backfill()), t, env, orderEvent(orders.ActionRefunded, map[string]any{"order_id": "Q-0", "total": 5.0}))
	publishEvent(t, env, orderEvent("page_view", nil))
	publishEvent(t, env, notice(systemevent.EmailBounced, systemevent.BounceKindHard, "order-less@example.com"))

	orderJobs := queuedArgs[jobs.OrderEventArgs](t, env, jobs.OrderEventArgs{}.Kind())
	actions := lo.Map(orderJobs, func(args jobs.OrderEventArgs, _ int) string { return args.Action })

	assert.ElementsMatch(t, []string{orders.ActionCompleted, orders.ActionRefunded}, actions)
}

func TestPublicationRefusesAnInvalidFinancialJobInput(t *testing.T) {
	env := testhelper.Setup(t)
	for _, props := range []map[string]any{
		{"order_id": "bad-refund", "total": "five"},
		{"order_id": "bad-refund", "total": 5.0, "refund_id": 0.5},
	} {
		err := env.Bus.Publish(t.Context(), orderEvent(orders.ActionRefunded, props))
		require.ErrorIs(t, err, orders.ErrInvalidEvent)
	}
	queued := env.JobsOf(t, jobs.OrderEventArgs{}.Kind())
	assert.Empty(t, queued)
}
