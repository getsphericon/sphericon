package automations_test

import (
	"encoding/json"
	"regexp"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// groupOf is the group whose entries are the leaves written as JSON, all of which must hold.
func groupOf(t *testing.T, entries ...string) conditiontree.Group {
	t.Helper()
	g := conditiontree.Group{Kind: conditiontree.KindGroup, Combinator: conditiontree.And, Entries: []json.RawMessage{}}
	for _, e := range entries {
		require.True(t, json.Valid([]byte(e)), e)
		g.Entries = append(g.Entries, json.RawMessage(e))
	}
	return g
}

// waitCondition is the Wait for event's Condition of the leaves written as JSON.
func waitCondition(t *testing.T, entries ...string) *conditiontree.WaitForEvent {
	t.Helper()
	return &conditiontree.WaitForEvent{Group: groupOf(t, entries...)}
}

// order is order.completed of the Contact, of the total, occurred now.
func (w waiting) order(t *testing.T, c *ent.Contact, total float64) {
	t.Helper()
	// test writes: the order's arrival is the operation under test: it wakes the Enrollment standing on the Wait for event
	handStored(t, w.env, c.ID, "order.completed", collected(c.ID, "order.completed", w.clock.Now(), map[string]any{"total": total}))
}

// With the matcher order.completed where total is over 100, an order of 50 leaves the Contact
// waiting and a later order of 150 takes `arrived` (ADR 0180).
func TestAWaitForEventArrivesOnlyOnAnEventItsMatchersFilterPasses(t *testing.T) {
	w := waitOn(t, fixtures.AutomationRunWaitsForBigOrderID)
	c, runID := w.contact, w.runID

	w.clock.Advance(time.Minute)
	w.order(t, c, 50)
	afterSmall := w.standsOn(t, runID)
	w.clock.Advance(time.Minute)
	w.order(t, c, 150)

	assert.Equal(t, w.wait, afterSmall, "a small order leaves the Contact waiting")
	standsOn := w.standsOn(t, runID)
	assert.Equal(t, w.arrived, standsOn)
}

// A Wait for event awaiting two matchers takes `arrived` on an Event of either.
func TestAWaitForEventAwaitingTwoMatchersArrivesOnEither(t *testing.T) {
	for name, record := range map[string]func(t *testing.T, w waiting, c *ent.Contact){
		"a large order": func(t *testing.T, w waiting, c *ent.Contact) {
			t.Helper()
			w.order(t, c, 150)
		},
		"a booked call": func(t *testing.T, w waiting, c *ent.Contact) {
			t.Helper()
			// test writes: the booked call's arrival is the operation under test
			handStored(t, w.env, c.ID, "call.booked", collected(c.ID, "call.booked", w.clock.Now(), nil))
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := waitOn(t, fixtures.AutomationRunWaitsForBigOrderOrCallID)
			c, runID := w.contact, w.runID

			w.clock.Advance(time.Minute)
			record(t, w, c)

			standsOn := w.standsOn(t, runID)
			assert.Equal(t, w.arrived, standsOn)
		})
	}
}

// A Wait for event's Condition is read on the Contact's live data and the Event the Enrollment
// began with when the awaited Event is handled: a matching Event arrives only when it holds.
func TestAWaitForEventArrivesOnlyWhenItsConditionHolds(t *testing.T) {
	for name, c := range map[string]struct {
		run   int64
		takes func(w waiting) automationstep.ID
	}{
		"has a tag it lacks": {fixtures.AutomationRunWaitsWhileVipID, func(w waiting) automationstep.ID { return w.wait }},
		"lacks that tag":     {fixtures.AutomationRunWaitsUnlessVipID, func(w waiting) automationstep.ID { return w.arrived }},
		"its trigger's plan": {fixtures.AutomationRunWaitsOnProPlanID, func(w waiting) automationstep.ID { return w.arrived }},
		"another plan":       {fixtures.AutomationRunWaitsOnTeamPlanID, func(w waiting) automationstep.ID { return w.wait }},
	} {
		t.Run(name, func(t *testing.T) {
			// Each fixture Enrollment was begun by its trigger with the plan `pro`.
			w := waitOn(t, c.run)
			contact, runID := w.contact, w.runID

			w.clock.Advance(time.Minute)
			w.order(t, contact, 10)

			standsOn := w.standsOn(t, runID)
			assert.Equal(t, c.takes(w), standsOn)
		})
	}
}

// A Condition whose answer is unknown leaves the Contact waiting (ADR 0124): a count of opens is
// unknown for a Contact whose address refused tracking (ADR 0123), so a Condition that holds for any
// tracked Contact, opened or not, holds for the tracked one and leaves the untracked one waiting.
func TestAWaitForEventsUnknownConditionLeavesTheContactWaiting(t *testing.T) {
	w := waitOn(t, fixtures.AutomationRunWaitsOnOpensTrackedID)
	tracked, trackedRun := w.contact, w.runID
	// Ruth's address refused tracking in the fixtures, and her Enrollment stands on the same Wait for event.
	untracked, err := w.env.Unscoped.Contact.Get(t.Context(), fixtures.ContactOrScenariosRuthID)
	require.NoError(t, err)
	untrackedRun := int64(fixtures.AutomationRunWaitsOnOpensUntrackedID)

	w.clock.Advance(time.Minute)
	w.order(t, tracked, 10)
	w.order(t, untracked, 10)

	trackedStandsOn := w.standsOn(t, trackedRun)
	assert.Equal(t, w.arrived, trackedStandsOn)
	untrackedStandsOn := w.standsOn(t, untrackedRun)
	assert.Equal(t, w.wait, untrackedStandsOn, "unknown is no match")
}

// The timeout's lookup applies the same matchers and Condition: it skips a recorded Event its
// matcher's filter fails, and one recorded while the Condition fails, and takes `timed_out`; an
// Event both pass takes `arrived`.
func TestTheTimeoutSkipsAnEventThatFailsTheFilterOrTheCondition(t *testing.T) {
	for name, c := range map[string]struct {
		run   int64
		total float64
		takes func(w waiting) automationstep.ID
	}{
		"a large order":         {fixtures.AutomationRunWaitsForBigOrderUnlessVipID, 150, func(w waiting) automationstep.ID { return w.arrived }},
		"a small order":         {fixtures.AutomationRunWaitsForBigOrderUnlessVipID, 50, func(w waiting) automationstep.ID { return w.timedOut }},
		"its condition failing": {fixtures.AutomationRunWaitsForBigOrderWhileVipID, 150, func(w waiting) automationstep.ID { return w.timedOut }},
	} {
		t.Run(name, func(t *testing.T) {
			w := waitOn(t, c.run)
			contact, runID := w.contact, w.runID
			deadline := w.clock.Now().Add(waitTimeout)

			w.clock.Set(deadline.Add(5 * time.Minute))
			// Recorded within the window, its trigger job not yet run.
			order := collected(contact.ID, "order.completed", deadline.Add(-time.Minute), map[string]any{"total": c.total})
			// test writes: the order recorded within the window, which the timeout's job finds, is the operation under test
			require.NoError(t, w.env.Bus.Publish(t.Context(), order))
			w.timeout(t, runID)

			standsOn := w.standsOn(t, runID)
			assert.Equal(t, c.takes(w), standsOn)
		})
	}
}

// The Condition is read when the awaited Event is handled (ADR 0124): an order handled while it
// failed leaves the Contact waiting, and the timeout does not take `arrived` on it once the
// Contact's data makes the Condition hold. An order the timeout handles first is read then, and
// takes `arrived`.
func TestTheTimeoutTakesNoEventWhoseConditionFailedWhenItWasHandled(t *testing.T) {
	for name, c := range map[string]struct {
		recordLate func(t *testing.T, w waiting, contact *ent.Contact, deadline time.Time)
		takes      func(w waiting) automationstep.ID
	}{
		"only the order handled while it failed": {
			func(*testing.T, waiting, *ent.Contact, time.Time) {},
			func(w waiting) automationstep.ID { return w.timedOut },
		},
		"an order recorded late besides": {
			func(t *testing.T, w waiting, contact *ent.Contact, deadline time.Time) {
				t.Helper()
				// Recorded within the window, its trigger job not yet run.
				late := collected(contact.ID, "order.completed", deadline.Add(-time.Minute), map[string]any{"total": 20})
				// test writes: the order recorded late, which the timeout's job reads, is the operation under test
				require.NoError(t, w.env.Bus.Publish(t.Context(), late))
			},
			func(w waiting) automationstep.ID { return w.arrived },
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := waitOn(t, fixtures.AutomationRunWaitsWhileVipID)
			contact, runID := w.contact, w.runID
			deadline := w.clock.Now().Add(waitTimeout)

			w.clock.Advance(time.Minute)
			w.order(t, contact, 10)
			handled := w.standsOn(t, runID)
			// test writes: the Tag arriving after the order was handled is the change under test
			_, err := testhelper.Module[*contacts.Module](w.env).ApplyTag(t.Context(), scoped.New(w.env.DB, fixtures.OrScenariosID), contact.ID, "waits-vip")
			require.NoError(t, err)
			w.clock.Set(deadline.Add(5 * time.Minute))
			c.recordLate(t, w, contact, deadline)
			w.timeout(t, runID)

			assert.Equal(t, w.wait, handled, "the order handled while the Condition failed leaves the Contact waiting")
			standsOn := w.standsOn(t, runID)
			assert.Equal(t, c.takes(w), standsOn)
		})
	}
}

// A save is refused when a Wait for event's matcher filter names a Broadcast the Workspace does not
// have (ADR 0153), naming the Step's id and kind as its other refusals do.
func TestAWaitForEventsFilterNamingAnUnknownBroadcastIsRefusedNamingTheStep(t *testing.T) {
	env := testhelper.Setup(t)
	opened := eventmatcher.Matcher{Action: systemevent.EmailOpened, Filter: &conditiontree.EventFilter{Group: groupOf(t,
		`{"kind":"sentBy","sender":"broadcast","id":"999999"}`)}}
	steps := automationstep.Root(automationstep.Step{ID: purchaseID, Payload: automationstep.WaitForEvent{
		Name: "opened", TimeoutSeconds: int(waitTimeout / time.Second), Awaits: automationstep.AwaitedEvent{Matchers: []eventmatcher.Matcher{opened}},
		Arrived: automationstep.Root(), TimedOut: automationstep.Root(),
	}})

	err := saveVersion(t, env, steps)

	require.ErrorIs(t, err, automations.ErrUnknownReference)
	require.ErrorContains(t, err, "step "+purchaseID.String()+" (wait_for_event): an awaited event: filter: entry 0: ")
}

// The Events a wait's wake declined are one parameter of the timeout's lookup however many there
// are: a Step record that declined more Events than a statement takes parameters still times out,
// and still arrives on an Event recorded late that it never declined.
func TestTheTimeoutReadsAnyNumberOfDeclinedEvents(t *testing.T) {
	w := waitOn(t, fixtures.AutomationRunDeclinedManyID)
	runID := w.runID
	record, err := w.env.Unscoped.AutomationStepRecord.Get(t.Context(), fixtures.AutomationStepRecordDeclinedManyID)
	require.NoError(t, err)
	// More declined Events than the 65,535 parameters a statement takes, none of them recorded.
	require.Contains(t, record.DeclinedEventIds, int64(1_000_070_000), "the record names the 70,001 ids from 1,000,000,000 on")
	deadline := lo.FromPtr(record.DueAt)

	w.clock.Set(deadline.Add(5 * time.Minute))
	// Recorded within the window, its trigger job not yet run.
	// test writes: the order recorded late, which the timeout's job finds, is the operation under test
	require.NoError(t, w.env.Bus.Publish(t.Context(), collected(w.contact.ID, "order.completed", deadline.Add(-time.Minute), nil)))
	w.timeout(t, runID)

	standsOn := w.standsOn(t, runID)
	assert.Equal(t, w.arrived, standsOn)
}

// An Event handled while the Condition was unknown is declined as one handled while it was false
// (ADR 0124): once the Contact grants tracking and the Condition holds, the timeout does not take
// `arrived` on it.
func TestTheTimeoutTakesNoEventWhoseConditionWasUnknownWhenItWasHandled(t *testing.T) {
	// Ruth's address refused tracking in the fixtures.
	w := waitOn(t, fixtures.AutomationRunWaitsOnOpensUntrackedID)
	contact, runID := w.contact, w.runID
	deadline := w.clock.Now().Add(waitTimeout)

	w.clock.Advance(time.Minute)
	w.order(t, contact, 10)
	handled := w.standsOn(t, runID)
	ctx := t.Context()
	out := testhelper.Module[*outboundmessages.Module](w.env)
	const subject = "Update your preferences"
	req := outboundmessages.Preference(outboundmessages.PreferenceMessage{
		Request: "waits-on-opens-untracked",
		Target: linktarget.Preference{
			WorkspaceID: fixtures.OrScenariosID, Channel: channels.Email, Destination: fixtures.ContactOrScenariosRuthEmail,
		},
		Contact: contact,
		Sender:  workspaces.ConfirmationEmail{FromEmail: "hello@codebasics.dev", Subject: subject},
	})
	// test writes: deliver the fresh Preference link that proves Ruth's Destination.
	sent, err := out.Send(ctx, scoped.New(w.env.DB, fixtures.OrScenariosID), req)
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, sent.Outcome)
	mail, found := lo.Find(w.env.CustomerMail.Messages(), func(msg messaging.EmailMessage) bool {
		return msg.To == fixtures.ContactOrScenariosRuthEmail && msg.Subject == subject
	})
	require.True(t, found)
	link := regexp.MustCompile(`/e/u/([A-Za-z0-9_.-]+)`)
	token, err := lo.Nth(link.FindStringSubmatch(mail.HTML), 1)
	require.NoError(t, err, "the email carries the fresh Preference link")

	visitor := w.env.SiteAnonymous(t)
	// test writes: the person lifts the refusal on the page before the timeout.
	_, err = visitor.SitePublicPreferencesCreateEngagementTrackingGrant(ctx, siteapi.SitePublicPreferencesCreateEngagementTrackingGrantParams{Token: token})
	require.NoError(t, err)
	page, err := visitor.SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	require.True(t, page.Tracking.IsSet())
	require.Equal(t, siteapi.EngagementTrackingReadingGranted, page.Tracking.Value.State)
	w.clock.Set(deadline.Add(5 * time.Minute))
	w.timeout(t, runID)

	assert.Equal(t, w.wait, handled, "an unknown Condition leaves the Contact waiting")
	standsOn := w.standsOn(t, runID)
	assert.Equal(t, w.timedOut, standsOn, "nor does the timeout read it again")
}
