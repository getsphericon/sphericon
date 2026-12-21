package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// The Entry policy `again` through the steps an Enrollment runs (ADR 0127, ADR 0081): an opt-out
// from the Automation skips covered sends in both the active Enrollment and a later Enrollment.

// byOrdinalOf is the Contact's Enrollments in the Automation, the first first.
func byOrdinalOf(t *testing.T, env *testhelper.TestEnv, automationID, contactID int64) []*ent.AutomationRun {
	t.Helper()
	return env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(automationID), automationrun.ContactID(contactID)).
		Order(ent.Asc(automationrun.FieldOrdinal)).
		AllX(t.Context())
}

// orderAt hands the Contact's trigger of the fixture Automation of the Workspace ws, occurred at, to the Automations, as its
// trigger job does.
func orderAt(t *testing.T, env *testhelper.TestEnv, ws, automationID, contactID int64, at time.Time) {
	t.Helper()
	in := automations.OnEventInput{ContactID: contactID, Event: automations.Event{Action: triggerOf(t, env, automationID), OccurredAt: at}}
	// test writes: the order Event is the entry the entry-policy tests assert: each decides from the Contact's earlier Enrollments whether it enrolls, skips or waits out a cooldown
	occurrence := testhelper.PublishedAutomationOccurrence(t.Context(), t, env, ws, in)
	// test writes: apply the occurrence whose effect on Enrollment is asserted below.
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), env.DB.Scoped(ws), occurrence))
}

// Tess unsubscribes from Automation A by email while enrolled. Both her active Enrollment and
// a later Enrollment under `again` skip email, run the Tag Step and send SMS. A third order is within the
// cooldown of that Enrollment's beginning. Fixtures: JcSms holds Tess with an email and a confirmed phone.
func TestAContactUnsubscribedFromAnAutomationReentersItUnderAgain(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed()) // the Steps send through the run fence
	ctx := t.Context()
	env.JcSmsTwilio(t)
	s := env.DB.Scoped(fixtures.JcSmsID)
	m := testhelper.Module[*automations.Module](env)
	created := env.Unscoped.Automation.GetX(ctx, fixtures.AutomationJbEntryAgainID)
	orderAt(t, env, fixtures.JcSmsID, created.ID, fixtures.ContactJcSmsTessID, time.Now().Add(-2*time.Hour))
	// test writes: the unsubscribe from the Automation's own sending source, made while the first Enrollment runs, is the change under
	// test: both Enrollments skip email and progress.
	_, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.JcSmsID, apitokens.ScopeContactsWrite)).UnsubscribesCreate(ctx, &externalapi.CreateUnsubscribeInput{
		Destination: fixtures.ContactJcSmsTessEmail, SendingSource: testhelper.SendingSourceIn(sendingsource.Automation(created.ID)),
	}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)

	// Finish the first Enrollment before its next Trigger occurs.
	env.RunQueuedSteps(t, env.Steps())
	orderAt(t, env, fixtures.JcSmsID, created.ID, fixtures.ContactJcSmsTessID, time.Now())
	env.RunQueuedSteps(t, env.Steps())
	orderAt(t, env, fixtures.JcSmsID, created.ID, fixtures.ContactJcSmsTessID, time.Now().Add(time.Minute))

	runs := byOrdinalOf(t, env, created.ID, fixtures.ContactJcSmsTessID)
	ordinals := lo.Map(runs, func(r *ent.AutomationRun, _ int) int { return r.Ordinal })
	require.Equal(t, []int{1, 2}, ordinals)
	assert.Equal(t, runstate.ProgressStateCompleted, runs[0].ProgressState, "the active Enrollment completed")
	first, err := m.Enrollment(ctx, s, created.ID, runs[0].ID)
	require.NoError(t, err)
	records := first.Edges.StepRecords
	require.NotEmpty(t, records)
	assert.Equal(t, new(automationstep.SkipUnsubscribedSource), records[0].SkipReason, "the active Enrollment skipped its email")
	second := runs[1]
	assert.Equal(t, runstate.ProgressStateCompleted, second.ProgressState, "the later Enrollment completed")
	sends := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(second.ID)).AllX(ctx)
	sentOn := lo.Map(sends, func(msg *ent.OutboundMessage, _ int) channels.Channel { return msg.Channel })
	require.ElementsMatch(t, []channels.Channel{channels.Email, channels.SMS}, sentOn)
	byChannel := lo.KeyBy(sends, func(msg *ent.OutboundMessage) channels.Channel { return msg.Channel })
	assert.Equal(t, deliverystate.Skipped, byChannel[channels.Email].DeliveryState)
	assert.Equal(t, skipreason.UnsubscribedSource, lo.FromPtr(byChannel[channels.Email].SkippedReason))
	assert.Equal(t, deliverystate.Sent, byChannel[channels.SMS].DeliveryState)
	texts := env.Twilio.Messages()
	textedTo := recipientsOf(texts)
	assert.Equal(t, []string{fixtures.ContactJcSmsTessPhone, fixtures.ContactJcSmsTessPhone}, textedTo)
	tags := tagNames(t, env, fixtures.ContactJcSmsTessID)
	assert.Contains(t, tags, "repeat-buyer")
	page, err := m.SkippedEntries(ctx, s, pagination.Params{Page: 1, PageSize: 100}, automations.SkippedEntriesFilter{AutomationID: created.ID, ContactID: fixtures.ContactJcSmsTessID})
	require.NoError(t, err)
	reasons := lo.Map(page.Items, func(e *ent.AutomationSkippedEntry, _ int) automationstep.SkipReason { return e.Reason })
	assert.Equal(t, []automationstep.SkipReason{automationstep.SkipCooldown}, reasons)
}

// An opt-out from the Automation's own sending source skips its sends instead of sending, and the
// Enrollment moves on through its steps to the end: the opt-out is about messages (ADR 0127). Leo
// opted out of the Welcome series' own sending source.
func TestAnOptOutFromTheAutomationSkipsItsSendsAndTheEnrollmentMovesOn(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed()) // the Steps send through the run fence
	runID := int64(fixtures.AutomationRunJobsWelcomeLeoID)
	queueStep(t, env, runID)

	fs := newMailbox()
	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs.sender)))

	assert.Empty(t, fs.sent(), "ineligible destination receives no email")
	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
	records := stepRecordsOf(t, env, runID)
	require.NotEmpty(t, records)
	assert.Equal(t, automationstep.SkipUnsubscribedSource, lo.FromPtr(records[0].SkipReason), "the send it skipped says why")
}

// Under `again` with a cooldown, a click of the Automation's own email after its Enrollment ended
// enrolls Uma once more; a click within the cooldown of that Enrollment's beginning, though it
// ended too, records `cooldown` (ADR 0053, ADR 0127).
func TestAClickOnTheAutomationsOwnEmailReentersItOncePerCooldownUnderAgain(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed()) // the Steps send through the run fence
	onClick := int64(fixtures.AutomationJbOuroborosOnClickAgainID)
	click := func(at time.Time) *sendingevents.MessageClick {
		return &sendingevents.MessageClick{
			Channel: channels.Email, WorkspaceID: fixtures.JcClickAgainID, ContactID: fixtures.ContactJcClickAgainUmaID,
			Email: fixtures.ContactJcClickAgainUmaEmail, AutomationID: onClick, ObservedAt: at,
		}
	}
	// Uma's first Enrollment, begun three hours ago, has ended in the fixtures.
	publishIn(t.Context(), t, env, click(time.Now()))
	env.PerformEnqueuedJobs(t)
	// test writes: ending the second Enrollment, whose `exitedAgain` is asserted, is what makes the third click's `cooldown` skip meaningful: it falls within the cooldown of that Enrollment's beginning though the Enrollment ended; the second click, which the test asserts re-enrolls her, makes that Enrollment
	exitedAgain, err := env.ExitEnrollment(t.Context(), env.DB.Scoped(fixtures.JcClickAgainID), onClick, fixtures.ContactJcClickAgainUmaID)
	require.NoError(t, err)
	publishIn(t.Context(), t, env, click(time.Now().Add(time.Minute)))
	env.PerformEnqueuedJobs(t)

	runs := byOrdinalOf(t, env, onClick, fixtures.ContactJcClickAgainUmaID)
	ordinals := lo.Map(runs, func(r *ent.AutomationRun, _ int) int { return r.Ordinal })
	skips := skipsOf(t, env, fixtures.JcClickAgainID, onClick, fixtures.ContactJcClickAgainUmaID)
	assert.True(t, exitedAgain)
	assert.Equal(t, []int{1, 2}, ordinals, "the click after the end enrolled her once more")
	assert.Equal(t, []automationstep.SkipReason{automationstep.SkipCooldown}, skips)
}
