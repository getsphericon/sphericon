package eventrecording_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// unserializable cannot be marshalled into an event, so publishing it fails.
func unserializable() map[string]any { return map[string]any{"bad": make(chan int)} }

func TestRecordCarriesTheEmailAndPhoneSnapshot(t *testing.T) {
	env := testhelper.Setup(t)
	require.NoError(t, newModule(env).Record(t.Context(), scoped.New(env.DB, fixtures.AcmeID), []eventrecording.Input{
		{SubjectID: "s-1", Action: "page_view", Email: new("nobody@example.com"), Phone: new("+15550100")},
	}))

	got := queuedCollected(t, env)
	subjects := collectedSubjects(got)
	require.Equal(t, []string{"s-1"}, subjects)
	assert.Equal(t, "nobody@example.com", got[0].Email)
	assert.Equal(t, "+15550100", got[0].Phone)
}

// Record is all-or-nothing: a later Event that cannot be published rolls back the earlier ones.
func TestRecordIsAtomicAcrossTheBatch(t *testing.T) {
	env := testhelper.Setup(t)

	err := newModule(env).Record(t.Context(), scoped.New(env.DB, fixtures.AcmeID), []eventrecording.Input{
		{SubjectID: "ok", Action: "page_view"},
		{SubjectID: "bad", Action: "page_view", Properties: unserializable()},
	})
	require.ErrorContains(t, err, "unsupported type: chan int")
	accepted := queuedCollected(t, env)
	assert.Empty(t, accepted, "none of the batch is accepted")
	recorded := storedActions(t, env, "ok")
	assert.Empty(t, recorded, "none of the batch is recorded")
}

func TestRecordEachIsolatesItems(t *testing.T) {
	env := testhelper.Setup(t)

	errs, err := newModule(env).RecordEach(t.Context(), scoped.New(env.DB, fixtures.AcmeID), []eventrecording.Input{
		{SubjectID: "s-1", Action: "page_view"},
		{SubjectID: "  ", Action: "page_view"},
		{SubjectID: "s-3", Action: ""},
		{SubjectID: "s-4", Action: "page_view", Properties: unserializable()},
		{SubjectID: "s-5", Action: "purchase"},
	})
	require.NoError(t, err)

	failed := lo.Map(errs.Items, func(it batch.Item[eventrecording.Outcome], _ int) bool { return it.Err != nil })
	require.Equal(t, []bool{false, true, true, true, false}, failed, "one result per item, in order")
	require.NoError(t, errs.Items[0].Err)
	require.ErrorIs(t, errs.Items[1].Err, events.ErrRejected, "blank subject id")
	require.ErrorIs(t, errs.Items[2].Err, events.ErrRejected, "blank action")
	require.ErrorContains(t, errs.Items[3].Err, "unsupported type: chan int")
	require.NotErrorIs(t, errs.Items[3].Err, events.ErrRejected)
	require.NoError(t, errs.Items[4].Err, "an earlier failure does not affect later items")

	got := queuedCollected(t, env)
	subjects := collectedSubjects(got)
	assert.Equal(t, []string{"s-1", "s-5"}, subjects)
}

// A batch holds at least one Event and at most the contract's EventBatch, and one outside them is
// refused whole: none of it is recorded.
func TestRecordEachRefusesABatchOutsideTheContractsBounds(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	tooMany := make([]eventrecording.Input, 1001)
	for i := range tooMany {
		tooMany[i] = eventrecording.Input{SubjectID: "s-1", Action: "page_view"}
	}

	_, empty := m.RecordEach(t.Context(), acme, nil)
	_, overfull := m.RecordEach(t.Context(), acme, tooMany)

	require.ErrorIs(t, empty, validation.ErrTooFew)
	require.ErrorIs(t, overfull, validation.ErrTooMany)
	accepted := queuedCollected(t, env)
	assert.Empty(t, accepted, "none of the batch is accepted")
}

// A client event id longer than the contract's is refused, whichever driver records the Event.
func TestRecordRefusesAClientEventIDTooLong(t *testing.T) {
	env := testhelper.Setup(t)

	err := newModule(env).Record(t.Context(), scoped.New(env.DB, fixtures.AcmeID), []eventrecording.Input{
		{SubjectID: "s-1", Action: "page_view", ClientEventID: strings.Repeat("a", 256)},
	})

	require.ErrorIs(t, err, validation.ErrTooLong)
	accepted := queuedCollected(t, env)
	assert.Empty(t, accepted, "the Event is not accepted")
}

func TestRecordMarksBackfilledEvents(t *testing.T) {
	env := testhelper.Setup(t)
	require.NoError(t, newModule(env).Record(t.Context(), scoped.New(env.DB, fixtures.AcmeID), []eventrecording.Input{
		{SubjectID: "s-1", Action: "purchase", Backfill: true, OccurredAt: testNow.AddDate(-1, 0, 0)},
		{SubjectID: "s-2", Action: "purchase"},
	}))

	// History is stored marked and handed to no consumer; the live Event is both.
	backfill := lo.SliceToMap(env.StoredEvents(t, "purchase"), func(e *ent.Event) (string, bool) { return e.SubjectID, events.WasHistory(e) })
	assert.True(t, backfill["s-1"])
	assert.False(t, backfill["s-2"])
	got := queuedCollected(t, env)
	subjects := collectedSubjects(got)
	assert.Equal(t, []string{"s-2"}, subjects)
}

// A resent Event with the same client id changes nothing once the first one is stored, and
// the id is scoped to the Workspace.
func TestRecordSkipsAnEventItAlreadyStored(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	in := eventrecording.Input{SubjectID: "s-1", Action: "purchase", ClientEventID: "order-1"}

	require.NoError(t, m.Record(ctx, acme, []eventrecording.Input{in}))
	require.NoError(t, m.Record(ctx, acme, []eventrecording.Input{in}))

	got := queuedCollected(t, env)
	dedupIDs := lo.Map(got, func(e *events.CollectedEvent, _ int) string { return e.DedupID })
	require.Equal(t, []string{events.DedupKey(events.SourceAPI, fixtures.AcmeID, "order-1")}, dedupIDs, "the resend is not published again")
	recorded := storedActions(t, env, "s-1")
	assert.Equal(t, []string{"purchase"}, recorded, "the resend is not recorded again")
}

// storedActions are the actions of the stored Events of a subject, one per Event.
func storedActions(t *testing.T, env *testhelper.TestEnv, subject string) []string {
	t.Helper()
	actions, err := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.AcmeID), event.SubjectID(subject)).
		Select(event.FieldAction).Strings(t.Context())
	require.NoError(t, err)
	return actions
}

func rejected(t *testing.T, err error) string {
	t.Helper()
	require.ErrorIs(t, err, events.ErrRejected)
	return err.Error()
}

// The system's own actions are never a customer's Event, in any case or spelling.
func TestRecordRefusesReservedActions(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	for _, action := range []string{systemevent.EmailOpened, " Email.Clicked", systemevent.EmailConfirmed, systemevent.ContactCreated, systemevent.TelegramBound, " Telegram.Unbound"} {
		err := m.Record(t.Context(), scoped.New(env.DB, fixtures.AcmeID), []eventrecording.Input{{SubjectID: "s-1", Action: action}})
		reason := rejected(t, err)
		assert.Contains(t, reason, "reserved", action)
	}
	accepted := queuedCollected(t, env)
	assert.Empty(t, accepted)
}

func TestRecordRefusesALiveEventThatIsHistory(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	acme := scoped.New(env.DB, fixtures.AcmeID)

	stale := eventrecording.Input{SubjectID: "s-1", Action: "purchase", OccurredAt: testNow.Add(-liveWindow - time.Hour)}
	err := m.Record(t.Context(), acme, []eventrecording.Input{stale})
	reason := rejected(t, err)
	assert.Contains(t, reason, "backfill")

	require.NoError(t, m.Record(t.Context(), acme, []eventrecording.Input{
		{SubjectID: "s-1", Action: "purchase", OccurredAt: testNow.Add(-liveWindow + time.Hour)},
		{SubjectID: "s-2", Action: "purchase"},
	}), "an event inside the window, or without a time, is live")
	got := queuedCollected(t, env)
	subjects := collectedSubjects(got)
	assert.Equal(t, []string{"s-1", "s-2"}, subjects)
}

func TestBackfillNeedsATimeThatHasPassed(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	ctx := t.Context()

	errs, err := m.RecordEach(ctx, acme, []eventrecording.Input{
		{SubjectID: "s-1", Action: "purchase", Backfill: true},
		{SubjectID: "s-2", Action: "purchase", Backfill: true, OccurredAt: testNow.Add(time.Hour)},
		{SubjectID: "s-3", Action: "purchase", Backfill: true, OccurredAt: testNow.Add(-2 * liveWindow), ClientEventID: "old-1"},
	})
	require.NoError(t, err)

	noTime, future := rejected(t, errs.Items[0].Err), rejected(t, errs.Items[1].Err)
	assert.Contains(t, noTime, "needs occurredAt")
	assert.Contains(t, future, "future")
	assert.NoError(t, errs.Items[2].Err, "history older than the live window is exactly what a backfill is for")
}

// The same client id twice in one batch is one Event, recorded and published once: a live one
// would otherwise enroll or deliver twice.
func TestRecordPublishesARepeatedClientEventIDOnceInABatch(t *testing.T) {
	env := testhelper.Setup(t)
	in := eventrecording.Input{SubjectID: "s-1", Action: "purchase", ClientEventID: "order-1"}

	require.NoError(t, newModule(env).Record(t.Context(), scoped.New(env.DB, fixtures.AcmeID), []eventrecording.Input{in, in}))

	got := queuedCollected(t, env)
	dedupIDs := lo.Map(got, func(e *events.CollectedEvent, _ int) string { return e.DedupID })
	assert.Equal(t, []string{events.DedupKey(events.SourceAPI, fixtures.AcmeID, "order-1")}, dedupIDs)
	recorded := storedActions(t, env, "s-1")
	assert.Equal(t, []string{"purchase"}, recorded)
}

// A door that takes late Events (an Event source, ADR 0236) records one older than the live window as a
// Backfill; a door that does not (the external API) refuses it.
func TestADoorMayRecordALateLiveEventAsABackfill(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	late := testNow.Add(-liveWindow - time.Hour)

	err := m.Record(t.Context(), acme, []eventrecording.Input{{SubjectID: "s-refused", Action: "purchase", OccurredAt: late}})
	reason := rejected(t, err)
	assert.Contains(t, reason, "backfill", "the external API's door refuses it")

	require.NoError(t, m.Record(t.Context(), acme, []eventrecording.Input{
		{SubjectID: "s-late", Action: "purchase", OccurredAt: late, Door: &eventrecording.Door{LateAsBackfill: true}},
		{SubjectID: "s-live", Action: "purchase", OccurredAt: testNow, Door: &eventrecording.Door{LateAsBackfill: true}},
	}))
	history := lo.SliceToMap(env.StoredEvents(t, "purchase"), func(e *ent.Event) (string, bool) { return e.SubjectID, events.WasHistory(e) })
	assert.True(t, history["s-late"])
	assert.False(t, history["s-live"])
}

// A door has its own space of client event ids: the same id through another door is another Event.
func TestADoorHasItsOwnClientEventIDNamespace(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	acme := scoped.New(env.DB, fixtures.AcmeID)

	require.NoError(t, m.Record(t.Context(), acme, []eventrecording.Input{
		{SubjectID: "s-1", Action: "page_view", ClientEventID: "m-1"},
		{SubjectID: "s-1", Action: "page_view", ClientEventID: "m-1", Door: &eventrecording.Door{Namespace: "segment"}},
	}))
	dedup := lo.Map(queuedCollected(t, env), func(c *events.CollectedEvent, _ int) string { return c.DedupID })
	assert.ElementsMatch(t, []string{
		events.DedupKey(events.SourceAPI, fixtures.AcmeID, "m-1"),
		events.DedupKey("segment", fixtures.AcmeID, "m-1"),
	}, dedup)
}

// The Event of an Event source's Visitor says whose id the Visitor's is, in the platform's word, for
// the Webhook of the customer's Events (ADR 0236); one of the tracker's says nothing.
func TestRecordAnonymousPublishesTheNamespaceOfTheEventSource(t *testing.T) {
	env := testhelper.Setup(t)

	scope := scoped.New(env.DB, fixtures.AcmeID)
	input, err := scope.EventSourceInput().Get(t.Context(), fixtures.EventSourceAcmeRudderStackDefaultID)
	require.NoError(t, err)
	delivery := eventrecording.SourceDelivery{
		Input:    input,
		Platform: "rudderstack",
		Admit:    func(context.Context, *scoped.Scoped) error { return nil },
	}
	require.NoError(t, newModule(env).RecordAnonymous(t.Context(), scope, delivery, eventrecording.AnonymousInput{
		VisitorID: "rs-anonymous",
		Action:    "Platform Viewed", ClientEventID: "rs-view-1",
	}))

	got := queuedCollected(t, env)
	require.Equal(t, []string{"rs-anonymous"}, lo.Map(got, func(e *events.CollectedEvent, _ int) string { return e.VisitorID }))
	assert.Equal(t, visitornamespace.OfPlatform("rudderstack"), got[0].VisitorNamespace)
	assert.Equal(t, int64(fixtures.EventSourceAcmeRudderStackDefaultID), got[0].EventSourceInputID)
}

// A platform whose clock is ahead dates an Event after it was received: it happened by then, so no Event of a
// Visitor is later than the Visitor was last seen (ADR 0215).
func TestRecordAnonymousReadsATimeAheadAsNow(t *testing.T) {
	env := testhelper.Setup(t)
	scope := scoped.New(env.DB, fixtures.AcmeID)
	input, err := scope.EventSourceInput().Get(t.Context(), fixtures.EventSourceAcmeRudderStackDefaultID)
	require.NoError(t, err)

	err = newModule(env).RecordAnonymous(t.Context(), scope, eventrecording.SourceDelivery{
		Input: input, Platform: "rudderstack", Admit: func(context.Context, *scoped.Scoped) error { return nil },
	}, eventrecording.AnonymousInput{
		VisitorID: "rs-ahead", Action: "Platform Viewed", ClientEventID: "rs-ahead-1", OccurredAt: testNow.AddDate(0, 2, 0),
	})

	require.NoError(t, err)
	stored := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.AcmeID), event.VisitorID("rs-ahead")).OnlyX(t.Context())
	assert.WithinDuration(t, testNow, stored.OccurredAt, 0)
}
