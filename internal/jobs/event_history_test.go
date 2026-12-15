package jobs_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// aliceCreatedAndTagged are the Events a CSV import publishes for a Contact it writes: its
// creation and a Tag added to it.
func aliceCreatedAndTagged() []events.DomainEvent {
	return []events.DomainEvent{
		&contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: fixtures.ContactAliceEmail},
		&contactevents.ContactTagChange{
			Action: systemevent.ContactTagged, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
			Email: fixtures.ContactAliceEmail, Tag: "Imported",
		},
	}
}

// bothEvents are the two Events each case records.
var bothEvents = []string{systemevent.ContactCreated, systemevent.ContactTagged}

// An Event an import brings is history (ADR 0138): it is stored, but queues no evaluation against
// the Automations (so it enrolls no one, ends no Enrollment as an exit or goal and wakes no Wait for
// event), none against the Rules and no webhooks job. With "treat them as new sign-ups" chosen, the
// Events still name the job, but they are live; without a cause, they are live as ever.
func TestAnImportsEventsAreHistoryUnlessTreatedAsNewSignUps(t *testing.T) {
	for name, tc := range map[string]struct {
		cause events.Cause
		// history is whether the Events are stored as history, which no consumer reacts to.
		history bool
		// reactedTo are the Events each reacting consumer queues a job for.
		reactedTo []string
	}{
		"an import":                 {cause: events.Import(7), history: true},
		"an import of new sign-ups": {cause: events.ImportAsNew(7), reactedTo: bothEvents},
		"a Backfill":                {cause: events.Backfill(), history: true},
		"no cause, as a live Event": {cause: events.Cause{}, reactedTo: bothEvents},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			for _, ev := range aliceCreatedAndTagged() {
				publishIn(events.WithCause(t.Context(), tc.cause), t, env, ev)
			}

			stored := lo.Filter(env.StoredEvents(t, systemevent.ContactCreated, systemevent.ContactTagged), func(e *ent.Event, _ int) bool {
				return e.WorkspaceID == fixtures.AcmeID && lo.FromPtr(e.ContactID) == fixtures.ContactAliceID
			})
			envelopes := env.QueuedEnvelopes(t, systemevent.ContactCreated, systemevent.ContactTagged)
			automationJobs := queuedArgs[jobs.EvaluateTriggerArgs](t, env, jobkind.EvaluateTrigger.Kind)
			ruleJobs := queuedArgs[jobs.EvaluateRulesArgs](t, env, jobkind.RuleEvaluate.Kind)
			webhookJobs := env.EventJobs(t, jobs.WebhookEventArgs{}.Kind())

			storedActions := lo.Map(stored, func(e *ent.Event, _ int) string { return e.Action })
			assert.ElementsMatch(t, bothEvents, storedActions, "the Events are stored either way")
			for _, e := range stored {
				assert.Equal(t, tc.history, events.WasHistory(e), "the stored Event's flag is the envelope's")
			}
			for _, e := range envelopes {
				assert.Equal(t, tc.cause, e.Cause, "the envelope names what brought the Event")
			}
			automationActions := lo.Map(automationJobs, func(args jobs.EvaluateTriggerArgs, _ int) string { return args.Action })
			assert.ElementsMatch(t, tc.reactedTo, automationActions)
			ruleActions := lo.Map(ruleJobs, func(args jobs.EvaluateRulesArgs, _ int) string { return args.Action })
			assert.ElementsMatch(t, tc.reactedTo, ruleActions)
			webhookNames := lo.Map(webhookJobs, func(e events.Envelope, _ int) string { return e.Name })
			assert.ElementsMatch(t, tc.reactedTo, webhookNames)
		})
	}
}
