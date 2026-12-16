package jobs_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

const scopedExitEntry = "scoped_exit_entry"

func publishOptOutSequence(t *testing.T, env *testhelper.TestEnv, s *ent.Scoped, topic *int64, exits []eventmatcher.Matcher, steps ...automationstep.Step) int64 {
	t.Helper()
	ctx := t.Context()
	m := testhelper.Module[*automations.Module](env)
	// test writes: the sequence whose exit and queued steps are under test.
	draft, err := m.Create(ctx, s, automations.CreateInput{
		Name: "Scoped opt-out exit", TopicID: topic,
		Trigger:    automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: scopedExitEntry}},
		ExitEvents: exits, Steps: new(automationstep.Root(steps...)),
	})
	require.NoError(t, err)
	// test writes: publish the version that can enroll the Contact.
	_, err = m.Publish(ctx, s, draft.ID, testhelper.AutomationRevisionIn(ctx, t, s, draft.ID))
	require.NoError(t, err)
	return draft.ID
}

func enrollInOptOutSequence(t *testing.T, env *testhelper.TestEnv, s *ent.Scoped, contactID int64, at time.Time) {
	t.Helper()
	in := automations.OnEventInput{ContactID: contactID, Event: automations.Event{Action: scopedExitEntry, OccurredAt: at}}
	// test writes: evaluate the triggering Event that began the Enrollment under test.
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), s, in))
}

func TestScopedEmailExitMatchesTheSourceLeftDuringDelayedEntry(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source func(int64) sendingsource.Source
		want   automationrun.ProgressState
	}{
		{"this automation", sendingsource.Automation, automationrun.ProgressStateExited},
		{"its topic", func(int64) sendingsource.Source { return sendingsource.Topic(fixtures.TopicPromotionsID) }, automationrun.ProgressStateExited},
		{"another automation", func(int64) sendingsource.Source { return sendingsource.Automation(fixtures.AutomationWelcomeSeriesID) }, automationrun.ProgressStateCompleted},
		{"another topic", func(int64) sendingsource.Source { return sendingsource.Topic(fixtures.TopicProductUpdatesID) }, automationrun.ProgressStateCompleted},
		{"broadcasts", func(int64) sendingsource.Source { return sendingsource.Broadcasts() }, automationrun.ProgressStateCompleted},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
			s := env.DB.Scoped(fixtures.AcmeID)
			// test writes: publish the scoped exit that will be evaluated at entry.
			id := publishOptOutSequence(t, env, s, new(int64(fixtures.TopicPromotionsID)),
				[]eventmatcher.Matcher{{Action: systemevent.EmailUnsubscribed, CoversAutomationEmail: true}},
				automationstep.New(automationstep.End{}))

			// Record the opt-out after the Trigger occurred and before entry is evaluated.
			// Neither automatic exit can act on an Enrollment that has yet to be made.
			src := tc.source(id)
			// test writes: record the opted-out source through the same path as an email link.
			require.NoError(t, testhelper.Module[*unsubscriberecording.UseCase](env).RecordLink(t.Context(), s, linktarget.Unsubscribe{
				Channel: channels.Email, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
				Destination: fixtures.ContactAliceEmail, Source: src,
				OutboundMessageID: fixtures.OutboundMessageAutomationTrackedID,
			}))
			env.QueuedOne(t, systemevent.EmailUnsubscribed, map[string]any{
				"sendingSource": string(src.Kind()), "outboundMessageId": fixtures.OutboundMessageAutomationTrackedID,
			})
			// test writes: evaluate the earlier trigger after the new opt-out was recorded.
			enrollInOptOutSequence(t, env, s, fixtures.ContactAliceID, now.Add(-time.Minute))
			runSteps(t, env)

			runID := enrollmentOf(t, env, id, fixtures.ContactAliceID)
			run, err := testhelper.Module[*automations.Module](env).Enrollment(t.Context(), s, id, runID)
			require.NoError(t, err)
			assert.Equal(t, tc.want, run.ProgressState)
		})
	}
}

func TestScopedEmailExitStopsQueuedStepsOnEveryChannel(t *testing.T) {
	email := automationstep.Step{ID: automationstep.NewID(), Payload: automationstep.Email{
		IntegrationID: new(int64(fixtures.IntegrationJcSmsEmailID)), Subject: "Email",
		Doc: json.RawMessage(testhelper.ParagraphBlocks("A queued email.")),
	}}
	sms := automationstep.Step{ID: automationstep.NewID(), Payload: automationstep.SMS{
		IntegrationID: new(int64(fixtures.IntegrationJcSmsServiceID)), Text: "A queued text. Stop: {{ unsubscribe_url }}",
	}}
	end := automationstep.Step{ID: automationstep.NewID(), Payload: automationstep.End{}}
	for _, tc := range []struct {
		name    string
		exits   []eventmatcher.Matcher
		state   automationrun.ProgressState
		texts   []string
		reached []automationstep.ID
		skipped *automationstep.SkipReason
	}{
		{
			name: "with the scoped exit", exits: []eventmatcher.Matcher{{Action: systemevent.EmailUnsubscribed, CoversAutomationEmail: true}},
			state: automationrun.ProgressStateExited, reached: []automationstep.ID{email.ID},
		},
		{
			name: "without an exit", state: automationrun.ProgressStateCompleted,
			texts: []string{fixtures.ContactJcSmsTessPhone}, reached: []automationstep.ID{email.ID, sms.ID, end.ID}, skipped: new(automationstep.SkipUnsubscribedEverything),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
			env.JcSmsServiceTwilio(t)
			s := env.DB.Scoped(fixtures.JcSmsID)
			// test writes: publish the exit and the queued Steps that it can stop.
			id := publishOptOutSequence(t, env, s, nil, tc.exits, email, sms, end)
			// test writes: start the active Enrollment whose queued work is under test.
			enrollInOptOutSequence(t, env, s, fixtures.ContactJcSmsTessID, now.Add(-time.Minute))

			// test writes: record the Channel-wide refusal while the Enrollment has Steps queued.
			require.NoError(t, testhelper.Module[*unsubscriberecording.UseCase](env).RecordLink(t.Context(), s, linktarget.Unsubscribe{
				Channel: channels.Email, WorkspaceID: fixtures.JcSmsID, ContactID: fixtures.ContactJcSmsTessID,
				Destination: fixtures.ContactJcSmsTessEmail, Source: sendingsource.Everything(),
			}))
			env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
			runSteps(t, env)

			runID := enrollmentOf(t, env, id, fixtures.ContactJcSmsTessID)
			m := testhelper.Module[*automations.Module](env)
			run, err := m.Enrollment(t.Context(), s, id, runID)
			require.NoError(t, err)
			assert.Equal(t, tc.state, run.ProgressState)
			assert.Empty(t, env.CustomerMail.Messages())
			assert.ElementsMatch(t, tc.texts, recipientsOf(env.Twilio.Messages()))
			records, err := m.StepRecords(t.Context(), s, id, runID)
			require.NoError(t, err)
			reached := recordStepIDs(records)
			require.Equal(t, tc.reached, reached)
			assert.Equal(t, tc.skipped, records[0].SkipReason)
		})
	}
}
