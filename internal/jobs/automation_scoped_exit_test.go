package jobs_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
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
			// The ordinary exit matcher must check Events that arrived during delayed entry.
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

func TestAnEmailOptOutOnlySkipsTheSendingSourcesItCovers(t *testing.T) {
	source := new(automationstep.SkipUnsubscribedSource)
	everything := new(automationstep.SkipUnsubscribedEverything)
	for _, tc := range []struct {
		name                        string
		source                      func(int64) sendingsource.Source
		sent                        []string
		coveredReason, sharedReason *automationstep.SkipReason
		refusalBeforeEnrollment     bool
	}{
		{"automation", sendingsource.Automation, []string{"Same Topic", "Other Topic", "No Topic"}, source, nil, false},
		{"topic", func(int64) sendingsource.Source { return sendingsource.Topic(fixtures.TopicPromotionsID) }, []string{"Other Topic", "No Topic"}, source, source, false},
		{"all email before entry", func(int64) sendingsource.Source { return sendingsource.Everything() }, nil, everything, everything, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
			s := env.DB.Scoped(fixtures.AcmeID)
			m := testhelper.Module[*automations.Module](env)
			topic := new(int64(fixtures.TopicPromotionsID))
			covered := publishOptOutSequence(t, env, s, topic, nil, testEmailStep("Covered"),
				setFieldStep(fixtures.CustomFieldAcmePlanKey, literal("pro")))
			shared := publishOptOutSequence(t, env, s, topic, nil, testEmailStep("Same Topic"))
			publishOptOutSequence(t, env, s, new(int64(fixtures.TopicProductUpdatesID)), nil, testEmailStep("Other Topic"))
			publishOptOutSequence(t, env, s, nil, nil, testEmailStep("No Topic"))

			recordRefusalAroundEnrollment(t, env, s, &now, tc.source(covered), tc.refusalBeforeEnrollment)
			env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
			env.RunQueuedSteps(t, env.Steps())

			sent := mailSubjects(env)
			assert.ElementsMatch(t, tc.sent, sent)
			plan := customFieldOf(t, env, fixtures.ContactAliceID, fixtures.CustomFieldAcmePlanKey)
			assert.Equal(t, "pro", plan)
			for id, reason := range map[int64]*automationstep.SkipReason{covered: tc.coveredReason, shared: tc.sharedReason} {
				runID := enrollmentOf(t, env, id, fixtures.ContactAliceID)
				run, err := m.Enrollment(t.Context(), s, id, runID)
				require.NoError(t, err)
				assert.Equal(t, automationrun.ProgressStateCompleted, run.ProgressState)
				records, err := m.StepRecords(t.Context(), s, id, runID)
				require.NoError(t, err)
				require.NotEmpty(t, records)
				assert.Equal(t, reason, records[0].SkipReason)
			}
		})
	}
}

func recordRefusalAroundEnrollment(t *testing.T, env *testhelper.TestEnv, s *ent.Scoped, now *time.Time, source sendingsource.Source, before bool) {
	t.Helper()
	if !before {
		enrollInOptOutSequence(t, env, s, fixtures.ContactAliceID, *now)
	}
	*now = now.Add(time.Minute)
	api := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	// test writes: refuse email from the selected Sending source through the API.
	_, err := api.UnsubscribesCreate(t.Context(), aliceOptOutInput(source), externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
	if before {
		*now = now.Add(time.Minute)
		enrollInOptOutSequence(t, env, s, fixtures.ContactAliceID, *now)
	}
}

func TestReturningToATopicRestoresLaterEmailWithoutRevivingAnExitedEnrollment(t *testing.T) {
	ctx := t.Context()
	now := time.Now()
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	s := env.DB.Scoped(fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	topicID := int64(fixtures.TopicPromotionsID)
	exiting := publishOptOutSequence(t, env, s, &topicID,
		[]eventmatcher.Matcher{{Action: systemevent.EmailUnsubscribed, CoversAutomationEmail: true}},
		testEmailStep("Exited email"), setFieldStep(fixtures.CustomFieldAcmePlanKey, literal("unexpected")))
	earlier := testEmailStep("Earlier email")
	wait := automationstep.New(automationstep.Wait{Seconds: 600})
	later := testEmailStep("Later email")
	continuing := publishOptOutSequence(t, env, s, &topicID, nil, earlier, wait, later)
	enrollInOptOutSequence(t, env, s, fixtures.ContactAliceID, now)
	endedID := enrollmentOf(t, env, exiting, fixtures.ContactAliceID)
	runningID := enrollmentOf(t, env, continuing, fixtures.ContactAliceID)

	now = now.Add(time.Minute)
	api := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	body := aliceOptOutInput(sendingsource.Topic(topicID))
	// test writes: record an API opt-out so the normal API return can later lift it.
	_, err := api.UnsubscribesCreate(ctx, body, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	workedExit := env.RunNextStep(t, env.Steps())
	require.True(t, workedExit)
	workedSkip := env.RunNextStep(t, env.Steps())
	require.True(t, workedSkip)
	sent := mailSubjects(env)
	require.Empty(t, sent)
	records, err := m.StepRecords(ctx, s, continuing, runningID)
	require.NoError(t, err)
	reached := recordStepIDs(records)
	require.Equal(t, []automationstep.ID{earlier.ID, wait.ID}, reached)
	require.Equal(t, new(automationstep.SkipUnsubscribedSource), records[0].SkipReason)
	exited, err := m.Enrollment(ctx, s, exiting, endedID)
	require.NoError(t, err)
	require.Equal(t, automationrun.ProgressStateExited, exited.ProgressState)

	now = now.Add(time.Minute)
	// test writes: lift precisely the Topic opt-out before the next email is due.
	lifted, err := api.UnsubscribesLift(ctx, body, externalapi.UnsubscribesLiftParams{})
	require.NoError(t, err)
	require.True(t, lifted.Lifted)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})

	now = now.Add(10 * time.Minute)
	env.RunQueuedSteps(t, env.Steps())
	sent = mailSubjects(env)
	assert.Equal(t, []string{"Later email"}, sent)
	plan := customFieldOf(t, env, fixtures.ContactAliceID, fixtures.CustomFieldAcmePlanKey)
	assert.Nil(t, plan, "the exited Enrollment did no later work")
	records, err = m.StepRecords(ctx, s, continuing, runningID)
	require.NoError(t, err)
	reached = recordStepIDs(records)
	require.Equal(t, []automationstep.ID{earlier.ID, wait.ID, later.ID}, reached)
	assert.Equal(t, new(automationstep.SkipUnsubscribedSource), records[0].SkipReason, "the earlier skip stays recorded")

	now = now.Add(time.Minute)
	// test writes: a later real Trigger still has to satisfy the default once Entry policy.
	publishIn(ctx, t, env, &events.CollectedEvent{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Action: scopedExitEntry, OccurredAt: now})
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	env.RunQueuedSteps(t, env.Steps())
	for id, want := range map[int64]struct {
		runID int64
		state automationrun.ProgressState
	}{exiting: {endedID, automationrun.ProgressStateExited}, continuing: {runningID, automationrun.ProgressStateCompleted}} {
		page, err := m.Enrollments(ctx, s, pagination.Params{}, automations.EnrollmentsFilter{AutomationID: id})
		require.NoError(t, err)
		ids := lo.Map(page.Items, func(run *ent.AutomationRun, _ int) int64 { return run.ID })
		require.Equal(t, []int64{want.runID}, ids, "the return and later Trigger kept the original Enrollment")
		assert.Equal(t, want.state, page.Items[0].ProgressState)
		skipped, err := m.SkippedEntries(ctx, s, pagination.Params{}, automations.SkippedEntriesFilter{
			AutomationID: id, ContactID: fixtures.ContactAliceID,
		})
		require.NoError(t, err)
		reasons := lo.Map(skipped.Items, func(entry *ent.AutomationSkippedEntry, _ int) automationskippedentry.Reason { return entry.Reason })
		assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonOnce}, reasons)
	}
	sent = mailSubjects(env)
	assert.Equal(t, []string{"Later email"}, sent)
}

func testEmailStep(subject string) automationstep.Step {
	return automationstep.New(automationstep.Email{Subject: subject, Doc: paragraphDoc(subject)})
}

func aliceOptOutInput(source sendingsource.Source) *externalapi.CreateUnsubscribeInput {
	return &externalapi.CreateUnsubscribeInput{
		Destination: fixtures.ContactAliceEmail, SendingSource: testhelper.SendingSourceIn(source),
	}
}

func mailSubjects(env *testhelper.TestEnv) []string {
	return lo.Map(env.CustomerMail.Messages(), func(m messaging.EmailMessage, _ int) string { return m.Subject })
}
