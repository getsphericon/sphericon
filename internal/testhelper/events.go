package testhelper

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A domain event reaches its consumers as River jobs inserted by the publish (ADR 0101). No River
// runtime works the queue under txdb, so a test reads the jobs a publish inserted (EventJobs) and
// works them with their real workers (PerformEnqueuedJobs).

// QueuedEnvelopes are the events this test's publishes handed to a consumer, one envelope per
// event, in the order they were published; with names, only those of these bus types. A publish
// writes the Event row and inserts the job of every consumer that wants the event, and the harness
// registers a consumer of its own that wants every live event (recorder), so this is what the test
// published: a repeat is not, and loaded history is unless a consumer wants it (StoredEvents shows
// those).
func (env *TestEnv) QueuedEnvelopes(t *testing.T, names ...string) []events.Envelope {
	t.Helper()
	return queuedEnvelopes(t, env.riverClient, names)
}

func queuedEnvelopes(t *testing.T, rc *river.Client[*sql.Tx], names []string) []events.Envelope {
	t.Helper()
	seen := map[string]bool{}
	var out []events.Envelope
	queued := argsOf[events.EventJob](t, listRows(t, rc, river.NewJobListParams().Queues(events.QueueEvents)))
	for i := range queued {
		e := queued[i].Envelope
		if e.ID == "" || seen[e.ID] || (len(names) > 0 && !slices.Contains(names, e.Name)) {
			continue
		}
		seen[e.ID] = true
		out = append(out, e)
	}
	return out
}

// QueuedEvents is QueuedEnvelopes decoded into their typed events.
func (env *TestEnv) QueuedEvents(t *testing.T, names ...string) []events.DomainEvent {
	t.Helper()
	envelopes := env.QueuedEnvelopes(t, names...)
	out := make([]events.DomainEvent, 0, len(envelopes))
	for i := range envelopes {
		ev, err := env.Bus.Registry().Decode(envelopes[i])
		require.NoError(t, err)
		out = append(out, ev)
	}
	return out
}

// Queued is QueuedEvents of one type: every queued event of names (each of them, without names)
// must be an E, or the test fails, so a test reads their fields without asserting the type itself.
func Queued[E events.DomainEvent](t *testing.T, env *TestEnv, names ...string) []E {
	t.Helper()
	queued := env.QueuedEvents(t, names...)
	out := make([]E, 0, len(queued))
	for _, ev := range queued {
		e, ok := ev.(E)
		require.Truef(t, ok, "a queued %T is not a %T", ev, *new(E))
		out = append(out, e)
	}
	return out
}

// AuditEntries are the Audit entries the test's operations published about the Workspace, oldest
// first; with actions, only those of these actions. The core publishes them and an Edition stores
// them (ADR 0022), so a test of an operation reads what it published.
func (env *TestEnv) AuditEntries(t *testing.T, workspaceID int64, actions ...auditaction.Action) []*events.AuditEntry {
	t.Helper()
	return lo.Filter(Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool {
		return e.WorkspaceID == workspaceID && (len(actions) == 0 || slices.Contains(actions, e.Action))
	})
}

// QueuedMessage is one queued event with its payload decoded generically (numbers as
// json.Number, so ids compare exactly).
type QueuedMessage struct {
	Envelope events.Envelope
	Data     map[string]any
}

// QueuedMessages is QueuedEnvelopes with each payload decoded generically.
func (env *TestEnv) QueuedMessages(t *testing.T, names ...string) []QueuedMessage {
	t.Helper()
	envelopes := env.QueuedEnvelopes(t, names...)
	out := make([]QueuedMessage, 0, len(envelopes))
	for i := range envelopes {
		dec := json.NewDecoder(bytes.NewReader(envelopes[i].Data))
		dec.UseNumber()
		var data map[string]any
		require.NoError(t, dec.Decode(&data))
		out = append(out, QueuedMessage{Envelope: envelopes[i], Data: data})
	}
	return out
}

// QueuedMatching are the queued events named name whose payload has every key/value of match
// (values compare by their printed form: 42 matches "42"), in the order they were published.
func (env *TestEnv) QueuedMatching(t *testing.T, name string, match map[string]any) []QueuedMessage {
	t.Helper()
	return lo.Filter(env.QueuedMessages(t, name), func(m QueuedMessage, _ int) bool {
		return lo.EveryBy(lo.Keys(match), func(k string) bool { return fmt.Sprint(m.Data[k]) == fmt.Sprint(match[k]) })
	})
}

// QueuedOne is the one queued event named name whose payload has every key/value of match, as
// ent's Only is the one row of a query: the test fails when none or more than one matches.
func (env *TestEnv) QueuedOne(t *testing.T, name string, match map[string]any) QueuedMessage {
	t.Helper()
	matching := env.QueuedMatching(t, name, match)
	require.NotEmptyf(t, matching, "a queued %s matches %v", name, match)
	ids := lo.Map(matching, func(m QueuedMessage, _ int) string { return m.Envelope.ID })
	require.Equalf(t, []string{matching[0].Envelope.ID}, ids, "only one queued %s matches %v", name, match)
	return matching[0]
}

// FieldChanges is the key and value of each queued contact.field_changed, in the order they were
// published; a cleared field's value is nil.
func (env *TestEnv) FieldChanges(t *testing.T) []map[string]any {
	t.Helper()
	return lo.Map(env.QueuedMessages(t, systemevent.ContactFieldChanged), func(m QueuedMessage, _ int) map[string]any {
		return map[string]any{"key": m.Data["key"], "value": m.Data["value"]}
	})
}

// StoredEvents are the Event rows of the actions (all of them with none), oldest first: what a
// publish stored, loaded history included.
func (env *TestEnv) StoredEvents(t *testing.T, actions ...string) []*ent.Event {
	t.Helper()
	q := env.Unscoped.Event.Query().Order(event.ByID())
	if len(actions) > 0 {
		q = q.Where(event.ActionIn(actions...))
	}
	rows, err := q.All(t.Context())
	require.NoError(t, err)
	return rows
}

// EvaluatedEvents are the Event rows the queued jobs of kind name, in the jobs' order, oldest first:
// the evaluations against the Rules and against the Automations name an Event by its row.
func (env *TestEnv) EvaluatedEvents(t *testing.T, kind string) []*ent.Event {
	t.Helper()
	queued := argsOf[struct {
		EventRowID int64 `json:"event_row_id"`
	}](t, env.JobRowsOf(t, kind))
	out := make([]*ent.Event, 0, len(queued))
	for _, args := range queued {
		row, err := env.Unscoped.Event.Get(t.Context(), args.EventRowID)
		require.NoError(t, err)
		out = append(out, row)
	}
	return out
}

// recordedArgs is the job of the harness's own consumer of the domain events (recorder): every live
// event a test publishes is handed to it, whether or not a consumer of the application wants it,
// so QueuedEnvelopes sees an event no consumer reacts to yet. Working it does nothing.
type recordedArgs struct {
	events.EventJob
}

func (recordedArgs) Kind() string { return "test_event_recorded" }

// recordedWorker works the recorder's jobs, doing nothing.
type recordedWorker struct {
	river.WorkerDefaults[recordedArgs]
}

func (recordedWorker) Work(context.Context, *river.Job[recordedArgs]) error { return nil }

// recorder is the harness's consumer of every live event (recordedArgs).
var recorder = events.Consumer{
	Wants: func(p events.Published) bool { return !events.IsHistory(p.Envelope) },
	Job:   events.EnvelopeJob[recordedArgs],
}

// EventJobs are the envelopes of the queued jobs of an event consumer's kind, oldest first: the
// events a publish handed that consumer.
func (env *TestEnv) EventJobs(t *testing.T, kind string) []events.Envelope {
	t.Helper()
	queued := argsOf[events.EventJob](t, env.JobRowsOf(t, kind))
	out := make([]events.Envelope, 0, len(queued))
	for i := range queued {
		out = append(out, queued[i].Envelope)
	}
	return out
}

// PerformEventJobOf works the queued job of args' kind that the publish of published inserted, as
// PerformEnqueuedJobs does, and nothing when the consumer's filter left it out.
func (env *TestEnv) PerformEventJobOf(t *testing.T, args river.JobArgs, published events.Envelope) {
	t.Helper()
	env.performEnqueuedJobs(t, true, func(job *rivertype.JobRow) bool {
		var queued events.EventJob
		require.NoError(t, json.Unmarshal(job.EncodedArgs, &queued))
		return queued.ID == published.ID
	}, river.SortOrderAsc, args)
}

// RetryJobs makes the completed jobs of the kinds of only, and those waiting for their next
// attempt after a failure, available again with river's own retry (JobRetry), so the next
// PerformEnqueuedJobs works them again, as river redelivers a job.
func (env *TestEnv) RetryJobs(t *testing.T, only ...river.JobArgs) {
	t.Helper()
	env.forEachJob(t, only, []rivertype.JobState{rivertype.JobStateCompleted, rivertype.JobStateRetryable}, func(id int64) error {
		_, err := env.riverClient.JobRetry(t.Context(), id)
		return err
	})
}

// RetryFailedJobs is RetryJobs for the jobs that wait for their next attempt alone, as river does when
// the time of it comes: a job that ended stays ended.
func (env *TestEnv) RetryFailedJobs(t *testing.T, only ...river.JobArgs) {
	t.Helper()
	env.forEachJob(t, only, []rivertype.JobState{rivertype.JobStateRetryable}, func(id int64) error {
		_, err := env.riverClient.JobRetry(t.Context(), id)
		return err
	})
}

// RunScheduledJobs makes the jobs of the kinds of only that were put off to a later time available
// at once, so the next PerformEnqueuedJobs works them, as river does when their time comes.
func (env *TestEnv) RunScheduledJobs(t *testing.T, only ...river.JobArgs) {
	t.Helper()
	env.forEachJob(t, only, []rivertype.JobState{rivertype.JobStateScheduled}, func(id int64) error {
		_, err := env.riverClient.JobRetry(t.Context(), id)
		return err
	})
}

// QueuedDelivery is a queued webhook delivery as its job and the kept Webhook delivery it names
// show it (ADR 0345): the event type and the body are the delivery's, not the job's.
type QueuedDelivery struct {
	WorkspaceID, EndpointID int64
	DeliveryID, EventName   string
	Body                    json.RawMessage
}

// ChangeSource is what the delivery says made the change (ADR 0421), as its JSON decodes.
func (d QueuedDelivery) ChangeSource(t *testing.T) any {
	t.Helper()
	return ChangeSourceOf(t, d.Body)
}

// ChangeSourceOf is ChangeSource of the body a receiver got.
func ChangeSourceOf(t *testing.T, body []byte) any {
	t.Helper()
	var delivered map[string]any
	require.NoError(t, json.Unmarshal(body, &delivered))
	return delivered["changeSource"]
}

// QueuedDeliveries are the queued webhook deliveries, oldest first.
func (env *TestEnv) QueuedDeliveries(t *testing.T) []QueuedDelivery {
	t.Helper()
	queued := argsOf[webhookendpoints.DeliverArgs](t, env.JobRowsOf(t, webhookendpoints.DeliverArgs{}.Kind()))
	return lo.Map(queued, func(args webhookendpoints.DeliverArgs, _ int) QueuedDelivery {
		kept, err := env.DB.Scoped(args.WorkspaceID).WebhookDelivery().Query().
			Where(webhookdelivery.WebhookEndpointID(args.EndpointID), webhookdelivery.DeliveryID(args.DeliveryID)).Only(t.Context())
		require.NoError(t, err, "the delivery %s of endpoint %d is kept", args.DeliveryID, args.EndpointID)
		return QueuedDelivery{
			WorkspaceID: args.WorkspaceID, EndpointID: args.EndpointID,
			DeliveryID: kept.DeliveryID, EventName: kept.EventType, Body: kept.Body,
		}
	})
}

// StampEventWritten gives the stored Event the write stamp xid, as an Event that came with a dump of another
// cluster has one this server never counted to.
func (env *TestEnv) StampEventWritten(t *testing.T, eventID int64, xid uint64) {
	t.Helper()
	// raw sql: ent's hook stamps every write itself and overrides a value that is set
	_, err := env.SQLDB.ExecContext(t.Context(), "UPDATE events SET written_xid = $1::text::xid8 WHERE id = $2", strconv.FormatUint(xid, 10), eventID)
	require.NoError(t, err)
}
