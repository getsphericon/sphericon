package visitorretention_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitorcutoff"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors/visitorsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/eventsunchecked"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/usecase/visitorretention"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
	retention "github.com/getsphericon/sphericon/internal/vocabulary/visitorretention"
)

// forever is the end of a try that deletes all there is.
var forever = time.Date(2200, 1, 1, 0, 0, 0, 0, time.UTC)

// sized is the use case in batches of its own, on the fixtures' clock.
func sized(env *testhelper.TestEnv, b visitorretention.Batch) *visitorretention.UseCase {
	return visitorretention.New(env.Bus, testhelper.Module[*workspaces.Module](env), b, env.FixturesNow)
}

// run deletes the Visitors of the Workspace ws past its period, whole.
func run(t *testing.T, env *testhelper.TestEnv, ws int64) {
	t.Helper()
	// test writes: the run is the operation under test: each caller asserts what it left
	outcome := sized(env, visitorretention.DefaultBatch).Run(t.Context(), scoped.New(env.DB, ws), forever)
	require.Equal(t, jobrun.Outcome{}, outcome)
}

// history is the ids of a Workspace's Visitors and Events.
type history struct {
	Visitors []int64
	Events   []int64
}

func historyOf(t *testing.T, env *testhelper.TestEnv, ws int64) history {
	t.Helper()
	s := scoped.New(env.DB, ws)
	return history{
		Visitors: s.Visitor().Query().Order(ent.Asc(visitor.FieldID)).IDsX(t.Context()),
		Events:   s.Event().Query().Order(ent.Asc(event.FieldID)).IDsX(t.Context()),
	}
}

func deletedUpTo(t *testing.T, env *testhelper.TestEnv, ws int64) *time.Time {
	t.Helper()
	upTo, err := testhelper.Module[*workspaces.Module](env).VisitorsDeletedUpTo(t.Context(), scoped.New(env.DB, ws))
	require.NoError(t, err)
	return upTo
}

// Passerby keeps a Visitor 13 months. What stays: the tracker's Visitor seen since, with its older Event, though the
// Event source's Visitor of the same id is past the period; the Contact's Visitor; and every Event of the
// Contact, one of which came from the browser of a Visitor deleted.
func TestAVisitorPastThePeriodIsDeletedWithItsEventsAndBindings(t *testing.T) {
	env := testhelper.Setup(t)

	run(t, env, fixtures.PasserbyID)

	left := historyOf(t, env, fixtures.PasserbyID)
	assert.Equal(t, history{
		Visitors: []int64{fixtures.VisitorPasserbyRegularID, fixtures.VisitorPasserbyReaderID},
		Events: []int64{
			fixtures.EventPasserbyRegularFirstID, fixtures.EventPasserbyRegularLastID,
			fixtures.EventPasserbyReaderID, fixtures.EventPasserbyReaderElsewhereID,
		},
	}, left)
	bound := scoped.New(env.DB, fixtures.PasserbyID).Binding().Query().Where(binding.ID(fixtures.BindingPasserbyLongAgoID)).ExistX(t.Context())
	assert.False(t, bound, "the chat of a Visitor goes with it")
	elsewhere := env.Unscoped.Event.GetX(t.Context(), fixtures.EventPasserbyReaderElsewhereID)
	assert.Equal(t, new(int64(fixtures.ContactPasserbyReaderID)), elsewhere.ContactID)
	assert.Equal(t, new("vis-long-ago"), elsewhere.VisitorID, "a Contact's Event is left as it was")
}

// The Analytics store and the Warehouse feeds drop what the removals name (ADR 0347, ADR 0417).
func TestEveryEventDeletedIsRemovedFromTheCopies(t *testing.T) {
	env := testhelper.Setup(t)

	run(t, env, fixtures.PasserbyID)

	removals := env.Unscoped.AnalyticsRemoval.Query().Where(analyticsremoval.WorkspaceID(fixtures.PasserbyID)).AllX(t.Context())
	type removal struct {
		kind    analyticsremovalkind.Kind
		subject int64
	}
	removed := lo.Map(removals, func(r *ent.AnalyticsRemoval, _ int) removal { return removal{r.Kind, lo.FromPtr(r.SubjectID)} })
	assert.ElementsMatch(t, []removal{
		{analyticsremovalkind.Event, fixtures.EventPasserbyLongAgoFirstID},
		{analyticsremovalkind.Event, fixtures.EventPasserbyLongAgoLastID},
		{analyticsremovalkind.Event, fixtures.EventPasserbyGuestOrderID},
	}, removed)
}

// The Order of a guest whose Visitor and Event are gone stays as it was, 80.00 of the revenue of its day.
func TestAGuestsOrderStaysAndCountsInRevenue(t *testing.T) {
	env := testhelper.Setup(t)
	passerby := scoped.New(env.DB, fixtures.PasserbyID)
	days := reportday.Trailing(env.FixturesNow().AddDate(0, 0, -450), time.UTC, 7)

	run(t, env, fixtures.PasserbyID)

	guests := passerby.Order().Query().Where(order.ID(fixtures.OrderPasserbyGuestID)).OnlyX(t.Context())
	assert.Nil(t, guests.ContactID)
	revenue, err := testhelper.Module[*orders.Revenues](env).WorkspaceRevenueOver(t.Context(), passerby, days, days.Steps())
	require.NoError(t, err)
	assert.Equal(t, testhelper.USD("80.00"), revenue.Current.Total)
}

// It is upkeep and no Erasure: no contact.erased, whose webhook would follow, and no Event of another kind.
func TestTheDeletionIsToldToNobody(t *testing.T) {
	env := testhelper.Setup(t)

	run(t, env, fixtures.PasserbyID)

	published := env.QueuedEnvelopes(t)
	assert.Empty(t, published)
	deliveries := scoped.New(env.DB, fixtures.PasserbyID).WebhookDelivery().Query().IDsX(t.Context())
	assert.Empty(t, deliveries)
}

// Each Workspace is held to its own period: Passerby's Visitor of 40 days ago is past Drifter's month, and both have
// one of the id vis-long-ago.
func TestEachWorkspaceIsHeldToItsOwnPeriod(t *testing.T) {
	env := testhelper.Setup(t)
	passerby := historyOf(t, env, fixtures.PasserbyID)

	run(t, env, fixtures.DrifterID)

	left := historyOf(t, env, fixtures.DrifterID)
	assert.Equal(t, history{
		Visitors: []int64{fixtures.VisitorDrifterFreshID},
		Events:   []int64{fixtures.EventDrifterFreshFirstID, fixtures.EventDrifterFreshLastID},
	}, left)
	untouched, moment := historyOf(t, env, fixtures.PasserbyID), deletedUpTo(t, env, fixtures.PasserbyID)
	assert.Equal(t, passerby, untouched, "another Workspace's run deletes nothing of it")
	assert.Nil(t, moment)
}

// A try whose time is up yields after its batch, and the next goes on with what is left.
func TestABatchTakesTheVisitorsItsEventsLeaveRoomFor(t *testing.T) {
	env := testhelper.Setup(t)
	passerby := scoped.New(env.DB, fixtures.PasserbyID)
	small := sized(env, visitorretention.Batch{Visitors: 10, Events: 1, OfVisitor: 10})

	// test writes: one batch of the run is the operation under test
	outcome := small.Run(t.Context(), passerby, env.FixturesNow())

	assert.Equal(t, jobrun.Outcome{Yield: true}, outcome)
	left := historyOf(t, env, fixtures.PasserbyID)
	assert.Equal(t, allButLongAgo, left, "the longest unseen goes whole, with more Events than a batch takes")
}

// A Visitor with more Events than one is deleted with is left whole, and the run goes on with the others: here the
// longest unseen, which every batch would begin with.
func TestAVisitorWithTooManyEventsIsLeftWholeAndHoldsUpNoOther(t *testing.T) {
	env := testhelper.Setup(t)
	small := sized(env, visitorretention.Batch{Visitors: 1, Events: 10, OfVisitor: 1})

	// test writes: the run is the operation under test
	outcome := small.Run(t.Context(), scoped.New(env.DB, fixtures.PasserbyID), forever)

	assert.Equal(t, jobrun.Outcome{}, outcome)
	left := historyOf(t, env, fixtures.PasserbyID)
	assert.Equal(t, history{
		Visitors: []int64{fixtures.VisitorPasserbyLongAgoID, fixtures.VisitorPasserbyRegularID, fixtures.VisitorPasserbyReaderID},
		Events: []int64{
			fixtures.EventPasserbyLongAgoFirstID, fixtures.EventPasserbyLongAgoLastID,
			fixtures.EventPasserbyRegularFirstID, fixtures.EventPasserbyRegularLastID,
			fixtures.EventPasserbyReaderID, fixtures.EventPasserbyReaderElsewhereID,
		},
	}, left)
}

// Between two batches of a run a Visitor is identified, or comes back: the next batch finds it changed.
func TestAVisitorIdentifiedOrSeenDuringTheRunKeepsItsHistory(t *testing.T) {
	guest := visitors.Ref{EventSourceID: new(int64(fixtures.EventSourcePasserbyID)), VisitorID: "vis-twin"}
	for name, comesBack := range map[string]func(*testing.T, *visitors.Module, *scoped.Scoped) error{
		"identified": func(t *testing.T, m *visitors.Module, s *scoped.Scoped) error {
			t.Helper()
			// test writes: the Identify during the run is the operation under test
			_, err := m.BindIn(t.Context(), s, visitors.BindInput{Visitor: guest, ContactID: fixtures.ContactPasserbyReaderID})
			return err
		},
		"seen again": func(t *testing.T, m *visitors.Module, s *scoped.Scoped) error {
			t.Helper()
			// test writes: the visit during the run is the operation under test
			_, err := m.SeeIn(t.Context(), s, guest)
			return err
		},
	} {
		t.Run(name+" between two batches", func(t *testing.T) {
			env := testhelper.Setup(t)
			passerby := scoped.New(env.DB, fixtures.PasserbyID)
			oneByOne := sized(env, visitorretention.Batch{Visitors: 1, Events: 10, OfVisitor: 10})
			// test writes: the first batch, before the Visitor comes back
			first := oneByOne.Run(t.Context(), passerby, env.FixturesNow())
			require.True(t, first.Yield)
			require.NoError(t, env.Bus.WithinScopedTx(t.Context(), passerby, func(ts *scoped.Scoped) error {
				// test writes: the Identify or the visit that commits between the batches is what the next must see
				return comesBack(t, testhelper.Module[*visitors.Module](env), ts)
			}))

			outcome := oneByOne.Run(t.Context(), passerby, forever)

			assert.Equal(t, jobrun.Outcome{}, outcome)
			left := historyOf(t, env, fixtures.PasserbyID)
			assert.Equal(t, allButLongAgo, left)
		})
		t.Run(name+" while a batch is taken", func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.Committed())
			release := env.HoldOpen(t, scoped.New(env.DB, fixtures.PasserbyID), func(ts *scoped.Scoped) error {
				// test writes: the Identify or the visit under way is what the run must leave alone
				return comesBack(t, testhelper.Module[*visitors.Module](env), ts)
			})

			run(t, env, fixtures.PasserbyID)

			release()
			during := historyOf(t, env, fixtures.PasserbyID)
			assert.Equal(t, allButLongAgo, during)
			run(t, env, fixtures.PasserbyID)
			after := historyOf(t, env, fixtures.PasserbyID)
			assert.Equal(t, allButLongAgo, after)
		})
	}
}

// allButLongAgo is Passerby's history without its Visitor nobody identified and never seen again: what stays when
// the other one past the period, of its Event source, is kept with its Event.
var allButLongAgo = history{
	Visitors: []int64{fixtures.VisitorPasserbyGuestID, fixtures.VisitorPasserbyRegularID, fixtures.VisitorPasserbyReaderID},
	Events: []int64{
		fixtures.EventPasserbyGuestOrderID, fixtures.EventPasserbyRegularFirstID, fixtures.EventPasserbyRegularLastID,
		fixtures.EventPasserbyReaderID, fixtures.EventPasserbyReaderElsewhereID,
	},
}

// A visit that arrives while its Visitor is being deleted waits for the deletion, and starts a new Visitor.
func TestAVisitDuringTheDeletionStartsANewHistory(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	drifter := scoped.New(env.DB, fixtures.DrifterID)
	release := env.HoldOpen(t, drifter, func(ts *scoped.Scoped) error {
		steps := visitorsunchecked.New()
		// test writes: the deletion under way is what the visit meets
		taken, err := steps.TakeUnidentifiedIn(t.Context(), ts, visitorsunchecked.TakeUnidentifiedInInput{
			Before: visitorcutoff.Before(env.FixturesNow(), retention.OneMonth), Limit: 10,
		})
		if err != nil {
			return err
		}
		// test writes: the deletion under way is what the visit meets
		return steps.DeleteIn(t.Context(), ts, lo.Map(taken, func(v *ent.Visitor, _ int) int64 { return v.ID }))
	})
	seen := make(chan error, 1)
	go func() {
		seen <- env.Bus.WithinScopedTx(t.Context(), drifter, func(ts *scoped.Scoped) error {
			// test writes: the visit is the operation under test
			_, err := testhelper.Module[*visitors.Module](env).SeeIn(t.Context(), ts, visitors.Ref{VisitorID: "vis-long-ago"})
			return err
		})
	}()
	require.Eventually(t, func() bool {
		waiting, err := testhelper.LockWaiters(t.Context(), env.SQLDB)
		return err == nil && waiting > 0
	}, 10*time.Second, 10*time.Millisecond, "the visit did not reach the Visitor")

	release()

	err := testhelper.Receive(t, seen, "the visit ends")
	require.NoError(t, err)
	assertStartedAnew(t, env)
}

// An Erasure by visitor id takes the Visitor before its Events, as the deletion does: it waits for a deletion
// that has taken the same Visitor, and neither refuses the other.
func TestAnErasureByVisitorIDWaitsForTheDeletionOfTheSameVisitor(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	drifter := scoped.New(env.DB, fixtures.DrifterID)
	visitorSteps, eventSteps := visitorsunchecked.New(), eventsunchecked.New(env.Bus.Registry())
	erased := make(chan error, 1)

	err := env.Bus.WithinScopedTx(t.Context(), drifter, func(ts *scoped.Scoped) error {
		// test writes: the steps of the deletion, in its order, are what the Erasure meets
		taken, err := visitorSteps.TakeUnidentifiedIn(t.Context(), ts, visitorsunchecked.TakeUnidentifiedInInput{
			Before: visitorcutoff.Before(env.FixturesNow(), retention.OneMonth), Limit: 1,
		})
		require.NoError(t, err)
		go func() {
			// test writes: the Erasure beside the deletion is the operation under test
			erased <- testhelper.Module[*contacterasure.UseCase](env).Erase(t.Context(), drifter, contacterasure.Identifier{VisitorID: new("vis-long-ago")},
				contacterasure.Requester{Kind: contactevents.RequestedByUser, ID: fixtures.DrifterOwnerID})
		}()
		require.Eventually(t, func() bool {
			waiting, err := testhelper.LockWaiters(t.Context(), env.SQLDB)
			return err == nil && waiting > 0
		}, 10*time.Second, 10*time.Millisecond, "the erasure did not reach the Visitor")
		// test writes: the deletion goes on to the Events of the Visitor it took
		if err := eventSteps.EraseSubject(t.Context(), ts, eventsunchecked.Subject{Visitors: []events.VisitorRef{{VisitorID: "vis-long-ago"}}}); err != nil {
			return err
		}
		// test writes: the deletion ends with the Visitor
		return visitorSteps.DeleteIn(t.Context(), ts, lo.Map(taken, func(v *ent.Visitor, _ int) int64 { return v.ID }))
	})

	require.NoError(t, err, "the deletion does not deadlock with the Erasure")
	refused := testhelper.Receive(t, erased, "the erasure ends")
	require.NoError(t, refused)
	left := drifter.Visitor().Query().Where(visitor.VisitorID("vis-long-ago")).ExistX(t.Context())
	assert.False(t, left)
}

// A browser that comes back with the id of a Visitor deleted before is a new Visitor, of nobody known.
func TestABrowserThatComesBackAfterTheDeletionStartsANewHistory(t *testing.T) {
	env := testhelper.Setup(t)
	run(t, env, fixtures.DrifterID)

	// test writes: the visit is the operation under test
	result, err := testhelper.Module[*visitors.Module](env).Collect(t.Context(), scoped.New(env.DB, fixtures.DrifterID), visitors.CollectInput{
		Events:        []visitors.CollectEventInput{{VisitorID: "vis-long-ago", Action: "page_view", ClientEventID: "back-1"}},
		SentAt:        env.FixturesNow(),
		MaxEventBytes: 1000,
	})

	require.NoError(t, err)
	refused := lo.FilterMap(result.Items, func(i batch.Item[struct{}], _ int) (error, bool) { return i.Err, i.Err != nil })
	require.Empty(t, refused)
	assertStartedAnew(t, env)
}

// assertStartedAnew checks that Drifter's browser vis-long-ago is one new Visitor of no Contact.
func assertStartedAnew(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	back := scoped.New(env.DB, fixtures.DrifterID).Visitor().Query().Where(visitor.VisitorID("vis-long-ago")).OnlyX(t.Context())
	assert.NotEqual(t, int64(fixtures.VisitorDrifterLongAgoID), back.ID)
	assert.Nil(t, back.ContactID)
}

// A run moves the moment to the one it deleted up to: a month ago for Drifter.
func TestARunMovesTheMomentToWhereItDeletedUpTo(t *testing.T) {
	env := testhelper.Setup(t)

	run(t, env, fixtures.DrifterID)

	moment := deletedUpTo(t, env, fixtures.DrifterID)
	require.NotNil(t, moment)
	assert.WithinDuration(t, env.FixturesNow().AddDate(0, 0, -30), *moment, 4*24*time.Hour)
}

// Lingerer's period was made longer, 25 months, after a deletion up to 100 days ago. Neither a run that finds no
// Visitor past it nor a deletion up to an earlier moment moves the moment back.
func TestTheMomentOfTheDeletionNeverMovesBack(t *testing.T) {
	for name, deletion := range map[string]func(*testing.T, *testhelper.TestEnv) error{
		"a run that deletes nothing": func(t *testing.T, env *testhelper.TestEnv) error {
			t.Helper()
			return sized(env, visitorretention.DefaultBatch).Run(t.Context(), scoped.New(env.DB, fixtures.LingererID), forever).Err
		},
		"a deletion up to an earlier moment": func(t *testing.T, env *testhelper.TestEnv) error {
			t.Helper()
			// test writes: the deletion is the operation under test
			return testhelper.Module[*workspaces.Module](env).VisitorsDeletedIn(t.Context(), scoped.New(env.DB, fixtures.LingererID), env.FixturesNow().AddDate(-2, 0, 0))
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			before := deletedUpTo(t, env, fixtures.LingererID)

			// test writes: the deletion is the operation under test
			err := deletion(t, env)

			require.NoError(t, err)
			after := deletedUpTo(t, env, fixtures.LingererID)
			require.NotNil(t, before)
			assert.Equal(t, before, after)
		})
	}
}
