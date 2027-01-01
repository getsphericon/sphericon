package external_test

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/ent/idempotencykey"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// endsAtContact is a context that ends as the Contact with subjectID is being created: a request
// whose time runs out in the middle of its batch, at a place the test chooses.
func endsAtContact(t *testing.T, env *testhelper.TestEnv, subjectID string) context.Context {
	t.Helper()
	ctx, end := context.WithCancel(t.Context())
	t.Cleanup(end)
	env.Unscoped.Contact.Use(func(next ent.Mutator) ent.Mutator {
		return hook.ContactFunc(func(ctx context.Context, m *ent.ContactMutation) (ent.Value, error) {
			if id, _ := m.SubjectID(); id == subjectID {
				end()
			}
			return next.Mutate(ctx, m)
		})
	})
	return ctx
}

// answered keeps the headers of the last answer a client got.
func answered(headers *http.Header) externalapi.ClientOption {
	return externalapi.WithResponseEditor(func(_ context.Context, res *http.Response) error {
		*headers = res.Header
		return nil
	})
}

func subjectContacts(subjects ...string) *externalapi.UpsertContactsInput {
	return &externalapi.UpsertContactsInput{Contacts: lo.Map(subjects, func(s string, _ int) externalapi.UpsertContactInput {
		return externalapi.UpsertContactInput{SubjectID: externalapi.NewOptNilString(s)}
	})}
}

func contactStatuses(res *externalapi.UpsertContactsResult) []externalapi.ContactBatchStatus {
	return lo.Map(res.Results, func(r externalapi.ContactBatchItemResult, _ int) externalapi.ContactBatchStatus { return r.Status })
}

// A batch with unprocessed items is not kept under its Idempotency-Key, so the same request sent
// again runs.
func TestAContactsBatchThatRunsOutOfTimeNamesWhatToSendAgain(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	var headers http.Header
	c := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeContactsWrite), answered(&headers))
	in := subjectContacts("late-1", "late-2", "late-3", "late-4")
	params := externalapi.ContactsBatchUpsertParams{IdempotencyKey: externalapi.NewOptString("late-contacts")}

	res, err := c.ContactsBatchUpsert(endsAtContact(t, env, "late-3"), in, params)

	require.NoError(t, err)
	created, failed := externalapi.ContactBatchStatusCreated, externalapi.ContactBatchStatusFailed
	statuses := contactStatuses(res)
	require.Equal(t, []externalapi.ContactBatchStatus{created, created, failed, failed}, statuses)
	codes := lo.Map(res.Results[2:], func(r externalapi.ContactBatchItemResult, _ int) externalapi.ProblemCode { return r.Error.Value.Code })
	assert.Equal(t, []externalapi.ProblemCode{externalapi.ProblemCodeNotProcessed, externalapi.ProblemCodeNotProcessed}, codes)
	status, detail := res.Results[3].Error.Value.Status, res.Results[3].Error.Value.Detail.Or("")
	assert.Equal(t, int32(http.StatusServiceUnavailable), status.Or(0))
	assert.Contains(t, detail, "again")
	wait := headers.Get("Retry-After")
	assert.NotEmpty(t, wait)
	kept := keysNamed(t, env, "late-contacts")
	assert.Empty(t, kept)
	written := env.Unscoped.Contact.Query().Where(contact.SubjectIDIn("late-1", "late-2", "late-3", "late-4")).
		Order(contact.BySubjectID()).Select(contact.FieldSubjectID).StringsX(t.Context())
	assert.Equal(t, []string{"late-1", "late-2"}, written)

	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	diffs := lo.FilterMap(entries, func(e *events.AuditEntry, _ int) (map[string]any, bool) {
		return e.Diff, e.Action == auditaction.ContactImport
	})
	counts := lo.Map(diffs, func(d map[string]any, _ int) []any { return []any{d["created"], d["updated"], d["failed"]} })
	assert.Equal(t, [][]any{{float64(2), float64(0), float64(2)}}, counts, "one entry, of the rows created, updated and failed")
}

func subjectEvents(subjects ...string) *externalapi.RecordEventsInput {
	return &externalapi.RecordEventsInput{Events: lo.Map(subjects, func(s string, _ int) externalapi.EventInput {
		return externalapi.EventInput{SubjectID: externalapi.NewOptNilString(s), Action: "signed_up", ClientEventID: externalapi.NewOptNilClientEventID(externalapi.ClientEventID("id-" + s))}
	})}
}

func eventStatuses(res *externalapi.RecordEventsResult) []externalapi.EventResultStatus {
	return lo.Map(res.Results, func(r externalapi.EventResult, _ int) externalapi.EventResultStatus { return r.Status })
}

// outcomes is the outcome Live Events shows of the attempts with the client event ids, in their order.
func outcomes(t *testing.T, env *testhelper.TestEnv, ids ...string) []string {
	t.Helper()
	rows, err := env.Unscoped.TrackingAttempt.Query().Where(trackingattempt.ClientEventIDIn(ids...)).
		Order(trackingattempt.ByClientEventID(), trackingattempt.ByID()).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.TrackingAttempt, _ int) string { return r.Outcome })
}

// The key is not kept, so the same request sent again under it runs.
func TestAnEventsBatchThatRunsOutOfTimeNamesWhatToSendAgain(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	var headers http.Header
	c := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeEventsWrite), answered(&headers))
	in := subjectEvents("slow-1", "slow-2", "slow-3", "slow-4")
	params := externalapi.EventsCreateParams{IdempotencyKey: externalapi.NewOptString("late-events")}

	res, err := c.EventsCreate(endsAtContact(t, env, "slow-3"), in, params)
	require.NoError(t, err)

	accepted, failed := externalapi.EventResultStatusAccepted, externalapi.EventResultStatusFailed
	first := eventStatuses(res)
	require.Equal(t, []externalapi.EventResultStatus{accepted, accepted, failed, failed}, first)
	codes := lo.Map(res.Results[2:], func(r externalapi.EventResult, _ int) externalapi.ProblemCode { return r.Error.Value.Code })
	assert.Equal(t, []externalapi.ProblemCode{externalapi.ProblemCodeNotProcessed, externalapi.ProblemCodeNotProcessed}, codes)
	wait := headers.Get("Retry-After")
	assert.NotEmpty(t, wait)
	settled := outcomes(t, env, "id-slow-1", "id-slow-2", "id-slow-3", "id-slow-4")
	assert.Equal(t, []string{"accepted", "accepted", "rejected", "rejected"}, settled)
	kept := keysNamed(t, env, "late-events")
	assert.Empty(t, kept)
	sent := queuedCollected(t, env)
	collected := lo.Map(sent, func(r collectedRow, _ int) string { return r.event.SubjectID })
	assert.ElementsMatch(t, []string{"slow-1", "slow-2"}, collected, "the two Events not processed are not collected")
}

// A batch stops before the request's time is up, so that there is time left to answer: with no more
// than that time, no item is started.
func TestABatchStartsNoItemInTheTimeKeptForItsAnswer(t *testing.T) {
	for name, tc := range map[string]struct {
		scope   apitokens.Scope
		subject string
		send    func(*testing.T, context.Context, *externalapi.Client, string) (externalapi.ProblemCode, error)
	}{
		"contacts": {apitokens.ScopeContactsWrite, "short-1", func(t *testing.T, ctx context.Context, c *externalapi.Client, subject string) (externalapi.ProblemCode, error) {
			t.Helper()
			res, err := c.ContactsBatchUpsert(ctx, subjectContacts(subject), externalapi.ContactsBatchUpsertParams{})
			require.NoError(t, err)
			return res.Results[0].Error.Value.Code, nil
		}},
		"events": {apitokens.ScopeEventsWrite, "short-2", func(t *testing.T, ctx context.Context, c *externalapi.Client, subject string) (externalapi.ProblemCode, error) {
			t.Helper()
			res, err := c.EventsCreate(ctx, subjectEvents(subject), externalapi.EventsCreateParams{})
			require.NoError(t, err)
			return res.Results[0].Error.Value.Code, nil
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			// Less than batch.Reserve, so the items have no time at all.
			short, cancel := context.WithTimeout(t.Context(), 4*time.Second)
			defer cancel()

			c := env.ExternalScoped(t, tc.scope)

			code, err := tc.send(t, short, c, tc.subject)

			require.NoError(t, err)
			assert.Equal(t, externalapi.ProblemCodeNotProcessed, code)
			written := env.Unscoped.Contact.Query().Where(contact.SubjectID(tc.subject)).ExistX(t.Context())
			assert.False(t, written)
			sent := queuedCollected(t, env)
			assert.Empty(t, sent)
		})
	}
}

// A batch whose only failures are refusals is answered the same for good: its key keeps the answer.
func TestABatchWhoseOnlyFailuresAreRefusalsIsReplayed(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	in := subjectEvents("refused-1")
	in.Events[0].Action = "message.sent"
	params := externalapi.EventsCreateParams{IdempotencyKey: externalapi.NewOptString("refused-events")}

	res, err := c.EventsCreate(t.Context(), in, params)

	require.NoError(t, err)
	statuses := eventStatuses(res)
	assert.Equal(t, []externalapi.EventResultStatus{externalapi.EventResultStatusFailed}, statuses)
	row := env.Unscoped.IdempotencyKey.Query().Where(idempotencykey.Key("refused-events")).OnlyX(t.Context())
	assert.NotNil(t, row.CompletedAt)
	assert.Equal(t, http.StatusOK, lo.FromPtr(row.ResponseStatus))
	answered := testhelper.JSONOf(t, res)
	assert.JSONEq(t, answered, string(row.ResponseBody))
}

// A load of history is repeated safely by its client event ids, so an Event of one without an id is
// refused (ADR 0044).
func TestABackfilledEventWithoutAClientEventIDIsRefusedAlone(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	past := externalapi.NewOptNilTimestamp(externalapi.Timestamp(eventsNow.Add(-time.Hour)))
	in := subjectEvents("history-1", "history-2")
	in.Backfill = externalapi.NewOptBool(true)
	in.Events[0].OccurredAt, in.Events[1].OccurredAt = past, past
	in.Events[1].ClientEventID = externalapi.OptNilClientEventID{}

	res, err := c.EventsCreate(t.Context(), in, externalapi.EventsCreateParams{})

	require.NoError(t, err)
	history := eventStatuses(res)
	require.Equal(t, []externalapi.EventResultStatus{externalapi.EventResultStatusAccepted, externalapi.EventResultStatusFailed}, history)
	fields := lo.Map(res.Results[1].Error.Value.Errors, func(f externalapi.FieldProblem, _ int) string { return f.Pointer + " " + string(f.Code) })
	assert.Equal(t, []string{"/events/1/clientEventId required"}, fields)
}

func TestALiveEventNeedsNoClientEventID(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	live := subjectEvents("live-1")
	live.Events[0].ClientEventID = externalapi.OptNilClientEventID{}

	recorded, err := c.EventsCreate(t.Context(), live, externalapi.EventsCreateParams{})

	require.NoError(t, err)
	statuses := eventStatuses(recorded)
	assert.Equal(t, []externalapi.EventResultStatus{externalapi.EventResultStatusAccepted}, statuses)
}

// Settling a batch's attempts costs the same writes whatever the number of Events, and each attempt
// still gets its own outcome and Contact.
func TestTheAttemptsOfABatchAreSettledTogether(t *testing.T) {
	// The writes that settle the attempts of a batch, one Event or several.
	const settlingWrites = int64(1)
	for name, tc := range map[string]struct {
		subjects, outcomes []string
		refused            []int
		accepted           []string
	}{
		"one Event": {subjects: []string{"one-1"}, outcomes: []string{"accepted"}, accepted: []string{"one-1"}},
		"several": {
			subjects: []string{"many-1", "many-2", "many-3", "many-4"}, refused: []int{2},
			outcomes: []string{"accepted", "accepted", "rejected", "accepted"}, accepted: []string{"many-1", "many-2", "many-4"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
			var writes atomic.Int64
			env.Unscoped.TrackingAttempt.Use(func(next ent.Mutator) ent.Mutator {
				return hook.TrackingAttemptFunc(func(ctx context.Context, m *ent.TrackingAttemptMutation) (ent.Value, error) {
					if m.Op().Is(ent.OpUpdate) {
						writes.Add(1)
					}
					return next.Mutate(ctx, m)
				})
			})
			in := subjectEvents(tc.subjects...)
			lo.ForEach(tc.refused, func(i, _ int) { in.Events[i].Action = "message.sent" })

			_, err := c.EventsCreate(t.Context(), in, externalapi.EventsCreateParams{})

			require.NoError(t, err)
			counted := writes.Load()
			assert.Equal(t, settlingWrites, counted)
			ids := lo.Map(tc.subjects, func(s string, _ int) string { return "id-" + s })
			settled := outcomes(t, env, ids...)
			assert.Equal(t, tc.outcomes, settled)
			acceptedIDs := lo.Map(tc.accepted, func(s string, _ int) string { return "id-" + s })
			attributed, held := attemptContacts(t, env, acceptedIDs...), subjectContactIDs(t, env, tc.accepted...)
			assert.Equal(t, held, attributed)
		})
	}
}

// attemptContacts is the Contact of the attempt of each client event id, in their order.
func attemptContacts(t *testing.T, env *testhelper.TestEnv, ids ...string) []int64 {
	t.Helper()
	rows, err := env.Unscoped.TrackingAttempt.Query().Where(trackingattempt.ClientEventIDIn(ids...)).
		Order(trackingattempt.ByClientEventID()).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.TrackingAttempt, _ int) int64 { return lo.FromPtr(r.ContactID) })
}

// subjectContactIDs is the Contact that holds each subject id, in their order.
func subjectContactIDs(t *testing.T, env *testhelper.TestEnv, subjects ...string) []int64 {
	t.Helper()
	ids, err := env.Unscoped.Contact.Query().Where(contact.SubjectIDIn(subjects...)).Order(contact.BySubjectID()).IDs(t.Context())
	require.NoError(t, err)
	return ids
}
