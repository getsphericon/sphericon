package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Entry policy `again` through the steps an Enrollment runs (ADR 0127, ADR 0081): an opt-out
// from the Automation exits the Enrollment active when it arrives, and a later Enrollment of the
// same Contact runs, its sends to the Destination that refused the Automation skipped.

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
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), env.DB.Scoped(ws), in))
}

// Tess unsubscribed from Automation A by email while its Enrollment ran: that Enrollment exits. An
// order two hours later enrolls her again under `again`, her second Enrollment: A's email to her is
// Skipped with unsubscribed_source and the Enrollment moves on, its Tag step runs, its text to her
// phone, which did not refuse A, goes, and it completes. An order a minute later is within the
// cooldown of that Enrollment's beginning. Fixtures: JcSms holds Tess with an email and a confirmed phone.
func TestAContactUnsubscribedFromAnAutomationReentersItUnderAgain(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.JcSmsTwilio(t)
	s := env.DB.Scoped(fixtures.JcSmsID)
	m := testhelper.Module[*automations.Module](env)
	created := env.Unscoped.Automation.GetX(ctx, fixtures.AutomationJbEntryAgainID)
	orderAt(t, env, fixtures.JcSmsID, created.ID, fixtures.ContactJcSmsTessID, time.Now().Add(-2*time.Hour))
	// test writes: the unsubscribe from the Automation's own sending source, made while the first Enrollment runs, is the change under
	// test: it exits that Enrollment and is what the second one's email is skipped for.
	_, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.JcSmsID, apitokens.ScopeContactsWrite)).UnsubscribesCreate(ctx, &externalapi.CreateUnsubscribeInput{
		Destination: fixtures.ContactJcSmsTessEmail, SendingSource: testhelper.SendingSourceIn(sendingsource.Automation(created.ID)),
	}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)

	orderAt(t, env, fixtures.JcSmsID, created.ID, fixtures.ContactJcSmsTessID, time.Now())
	// Its steps hold no wait: they run on the wall clock, so the Enrollment ends now.
	env.RunQueuedSteps(t, stepperAt(env, testhelper.Module[*outboundmessages.Module](env), time.Now))
	orderAt(t, env, fixtures.JcSmsID, created.ID, fixtures.ContactJcSmsTessID, time.Now().Add(time.Minute))

	runs := byOrdinalOf(t, env, created.ID, fixtures.ContactJcSmsTessID)
	ordinals := lo.Map(runs, func(r *ent.AutomationRun, _ int) int { return r.Ordinal })
	require.Equal(t, []int{1, 2}, ordinals)
	assert.Equal(t, automationrun.ProgressStateExited, runs[0].ProgressState, "the unsubscribe exited the Enrollment active when it arrived")
	second := runs[1]
	assert.Equal(t, automationrun.ProgressStateCompleted, second.ProgressState, "the opt-out does not exit an Enrollment that began after it")
	sends := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(second.ID)).AllX(ctx)
	sentOn := lo.Map(sends, func(msg *ent.OutboundMessage, _ int) channels.Channel { return msg.Channel })
	require.ElementsMatch(t, []channels.Channel{channels.Email, channels.SMS}, sentOn)
	byChannel := lo.KeyBy(sends, func(msg *ent.OutboundMessage) channels.Channel { return msg.Channel })
	assert.Equal(t, outboundmessage.DeliveryStateSkipped, byChannel[channels.Email].DeliveryState)
	assert.Equal(t, skipreason.UnsubscribedSource, lo.FromPtr(byChannel[channels.Email].SkippedReason))
	assert.Equal(t, outboundmessage.DeliveryStateSent, byChannel[channels.SMS].DeliveryState)
	texts := env.Twilio.Messages()
	textedTo := recipientsOf(texts)
	assert.Equal(t, []string{fixtures.ContactJcSmsTessPhone}, textedTo)
	tags := tagNames(t, env, fixtures.ContactJcSmsTessID)
	assert.Contains(t, tags, "repeat-buyer")
	page, err := m.SkippedEntries(ctx, s, pagination.Params{Page: 1, PageSize: 100}, automations.SkippedEntriesFilter{AutomationID: created.ID, ContactID: fixtures.ContactJcSmsTessID})
	require.NoError(t, err)
	reasons := lo.Map(page.Items, func(e *ent.AutomationSkippedEntry, _ int) automationskippedentry.Reason { return e.Reason })
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonCooldown}, reasons)
}

// An opt-out from the Automation's own sending source skips its sends instead of sending, and the
// Enrollment moves on through its steps to the end: the opt-out is about messages (ADR 0127). Leo
// opted out of the Welcome series' own sending source.
func TestAnOptOutFromTheAutomationSkipsItsSendsAndTheEnrollmentMovesOn(t *testing.T) {
	env := testhelper.Setup(t)
	runID := enrollVia(t, env, fixtures.AutomationWelcomeSeriesID, fixtures.ContactOptedOutOfWelcomeID)

	fs := &fakeSender{}
	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs)))

	assert.Empty(t, fs.sent, "ineligible destination receives no email")
	assert.Equal(t, automationrun.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
	records := stepRecordsOf(t, env, runID)
	require.NotEmpty(t, records)
	assert.Equal(t, skipreason.UnsubscribedSource, lo.FromPtr(records[0].SkipReason), "the send it skipped says why")
}

// Under `again` with a cooldown, a click of the Automation's own email after its Enrollment ended
// enrolls Uma once more; a click within the cooldown of that Enrollment's beginning, though it
// ended too, records `cooldown` (ADR 0053, ADR 0127).
func TestAClickOnTheAutomationsOwnEmailReentersItOncePerCooldownUnderAgain(t *testing.T) {
	env := testhelper.Setup(t)
	onClick := int64(fixtures.AutomationJbOuroborosOnClickAgainID)
	click := func(at time.Time) *events.EmailEngagement {
		return &events.EmailEngagement{
			Action: systemevent.EmailClicked, WorkspaceID: fixtures.JcClickAgainID, ContactID: fixtures.ContactJcClickAgainUmaID,
			Email: fixtures.ContactJcClickAgainUmaEmail, AutomationID: onClick, ObservedAt: at,
		}
	}
	publishIn(t.Context(), t, env, click(time.Now().Add(-3*time.Hour)))
	env.PerformEnqueuedJobs(t)
	// test writes: ending Uma's first Enrollment is the transition the second click is checked against, and the returned `exited` is asserted: under `again` the click re-enrolls her only because that Enrollment ended, which no earlier state of a fixture could give since her first Enrollment is made by the first click
	exited, err := env.ExitEnrollment(t.Context(), env.DB.Scoped(fixtures.JcClickAgainID), onClick, fixtures.ContactJcClickAgainUmaID)
	require.NoError(t, err)

	publishIn(t.Context(), t, env, click(time.Now()))
	env.PerformEnqueuedJobs(t)
	// test writes: ending the second Enrollment, whose `exitedAgain` is asserted, is what makes the third click's `cooldown` skip meaningful: it falls within the cooldown of that Enrollment's beginning though the Enrollment ended; the Enrollment exists only once the second click makes it
	exitedAgain, err := env.ExitEnrollment(t.Context(), env.DB.Scoped(fixtures.JcClickAgainID), onClick, fixtures.ContactJcClickAgainUmaID)
	require.NoError(t, err)
	publishIn(t.Context(), t, env, click(time.Now().Add(time.Minute)))
	env.PerformEnqueuedJobs(t)

	runs := byOrdinalOf(t, env, onClick, fixtures.ContactJcClickAgainUmaID)
	ordinals := lo.Map(runs, func(r *ent.AutomationRun, _ int) int { return r.Ordinal })
	skips := skipsOf(t, env, fixtures.JcClickAgainID, onClick, fixtures.ContactJcClickAgainUmaID)
	assert.True(t, exited)
	assert.True(t, exitedAgain)
	assert.Equal(t, []int{1, 2}, ordinals, "the click after the end enrolled her once more")
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonCooldown}, skips)
}
