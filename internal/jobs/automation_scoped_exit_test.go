package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/changesource"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

const (
	scopedExitDelayedEntry     = "scoped_exit_delayed"
	scopedExitEligibilityEntry = "scoped_exit_eligibility"
	scopedExitReturnEntry      = "scoped_exit_return"
)

func enrollInOptOutSequence(t *testing.T, env *testhelper.TestEnv, s *scoped.Scoped, contactID int64, action string, at time.Time) {
	t.Helper()
	in := automations.OnEventInput{ContactID: contactID, Event: automations.Event{Action: action, OccurredAt: at}}
	// test writes: record the Event whose matching Enrollment the test exercises.
	in = testhelper.PublishedAutomationOccurrence(t.Context(), t, env, s.WorkspaceID(), in)
	// test writes: evaluate the triggering Event that began the Enrollment under test.
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), s, in))
}

func TestScopedEmailExitMatchesTheSourceLeftDuringDelayedEntry(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source func(int64) sendingsource.Source
		want   runstate.ProgressState
	}{
		{"this automation", sendingsource.Automation, runstate.ProgressStateExited},
		{"its topic", func(int64) sendingsource.Source { return sendingsource.Topic(fixtures.TopicScopedEmailExitID) }, runstate.ProgressStateExited},
		{"another automation", func(int64) sendingsource.Source { return sendingsource.Automation(fixtures.AutomationWelcomeSeriesID) }, runstate.ProgressStateCompleted},
		{"another topic", func(int64) sendingsource.Source { return sendingsource.Topic(fixtures.TopicScopedEmailExitOtherID) }, runstate.ProgressStateCompleted},
		{"broadcasts", func(int64) sendingsource.Source { return sendingsource.Broadcasts() }, runstate.ProgressStateCompleted},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }), testhelper.Committed()) // the Steps send through the run fence
			s := scoped.New(env.DB, fixtures.AcmeID)
			id := int64(fixtures.AutomationScopedExitDelayedID)

			// Record the opt-out after the Trigger occurred and before entry is evaluated.
			// The ordinary exit matcher must check Events that arrived during delayed entry.
			src := tc.source(id)
			// test writes: record the opted-out source through the same path as an email link.
			env.OptOutByLink(t, linktarget.Unsubscribe{
				Channel: channels.Email, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
				Destination: fixtures.ContactAliceEmail, Source: src,
				OutboundMessageID: fixtures.OutboundMessageAutomationTrackedID,
			})
			env.QueuedOne(t, systemevent.EmailUnsubscribed, map[string]any{
				"sendingSource": string(src.Kind()), "outboundMessageId": fixtures.OutboundMessageAutomationTrackedID,
			})
			// test writes: evaluate the earlier trigger after the new opt-out was recorded.
			enrollInOptOutSequence(t, env, s, fixtures.ContactAliceID, scopedExitDelayedEntry, now.Add(-time.Minute))
			runSteps(t, env)

			runID := enrollmentOf(t, env, id, fixtures.ContactAliceID)
			run, err := testhelper.Module[*automations.Module](env).Enrollment(t.Context(), s, runID)
			require.NoError(t, err)
			assert.Equal(t, tc.want, run.ProgressState)
		})
	}
}

func TestScopedEmailExitStopsQueuedStepsOnEveryChannel(t *testing.T) {
	for _, tc := range []struct {
		name    string
		id      int64
		action  string
		state   runstate.ProgressState
		texts   []string
		reached []int
		skipped *automationstep.SkipReason
	}{
		{
			name: "with a matching exit", id: fixtures.AutomationScopedExitStopsQueuedID, action: "scoped_exit_queued",
			state: runstate.ProgressStateExited, reached: []int{0},
		},
		{
			name: "without an exit", id: fixtures.AutomationScopedExitContinuesQueuedID, action: "scoped_exit_unconfigured",
			state: runstate.ProgressStateCompleted, reached: []int{0, 1, 2},
			texts: []string{fixtures.ContactJcSmsTessPhone}, skipped: new(automationstep.SkipUnsubscribedEverything),
		},
		{
			name: "with a filter that misses the opt-out", id: fixtures.AutomationScopedExitContinuesFilteredID, action: "scoped_exit_filtered",
			state: runstate.ProgressStateCompleted, reached: []int{0, 1, 2},
			texts: []string{fixtures.ContactJcSmsTessPhone}, skipped: new(automationstep.SkipUnsubscribedEverything),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }), testhelper.Committed()) // the Steps send through the run fence
			s := scoped.New(env.DB, fixtures.JcSmsID)
			// test writes: start the active Enrollment whose queued work is under test.
			enrollInOptOutSequence(t, env, s, fixtures.ContactJcSmsTessID, tc.action, now.Add(-time.Minute))

			// test writes: record the Channel-wide refusal while the Enrollment has Steps queued.
			env.OptOutByLink(t, linktarget.Unsubscribe{
				Channel: channels.Email, WorkspaceID: fixtures.JcSmsID, ContactID: fixtures.ContactJcSmsTessID,
				Destination: fixtures.ContactJcSmsTessEmail, Source: sendingsource.Everything(),
			})
			// The queued Steps can be worked before the asynchronous Event reactions.
			runSteps(t, env)
			env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})

			runID := enrollmentOf(t, env, tc.id, fixtures.ContactJcSmsTessID)
			m := testhelper.Module[*automations.Module](env)
			run, err := m.Enrollment(t.Context(), s, runID)
			require.NoError(t, err)
			assert.Equal(t, tc.state, run.ProgressState)
			assert.Empty(t, env.CustomerMail.Messages())
			assert.ElementsMatch(t, tc.texts, recipientsOf(env.SMS.Texts()))
			records := run.Edges.StepRecords
			want := lo.Map(tc.reached, func(pos int, _ int) automationstep.ID {
				return env.StepIDAt(t, runID, pos)
			})
			require.Equal(t, want, recordStepIDs(records))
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
		{"topic", func(int64) sendingsource.Source { return sendingsource.Topic(fixtures.TopicScopedEmailExitID) }, []string{"Other Topic", "No Topic"}, source, source, false},
		{"all email before entry", func(int64) sendingsource.Source { return sendingsource.Everything() }, nil, everything, everything, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }), testhelper.Committed()) // the Steps send through the run fence
			s := scoped.New(env.DB, fixtures.AcmeID)
			m := testhelper.Module[*automations.Module](env)
			covered := int64(fixtures.AutomationScopedExitCoveredID)
			shared := int64(fixtures.AutomationScopedExitSameTopicID)

			recordRefusalAroundEnrollment(t, env, s, &now, tc.source(covered), tc.refusalBeforeEnrollment)
			env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
			env.RunQueuedSteps(t, env.Steps())

			sent := mailSubjects(env)
			assert.ElementsMatch(t, tc.sent, sent)
			plan := customFieldOf(t, env, fixtures.ContactAliceID, fixtures.CustomFieldAcmePlanKey)
			assert.Equal(t, "pro", plan)
			for id, reason := range map[int64]*automationstep.SkipReason{covered: tc.coveredReason, shared: tc.sharedReason} {
				runID := enrollmentOf(t, env, id, fixtures.ContactAliceID)
				run, err := m.Enrollment(t.Context(), s, runID)
				require.NoError(t, err)
				assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState)
				records := run.Edges.StepRecords
				require.NotEmpty(t, records)
				assert.Equal(t, reason, records[0].SkipReason)
			}
		})
	}
}

func recordRefusalAroundEnrollment(t *testing.T, env *testhelper.TestEnv, s *scoped.Scoped, now *time.Time, source sendingsource.Source, before bool) {
	t.Helper()
	if !before {
		enrollInOptOutSequence(t, env, s, fixtures.ContactAliceID, scopedExitEligibilityEntry, *now)
	}
	*now = now.Add(time.Minute)
	api := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	// test writes: refuse email from the selected Sending source through the API.
	_, err := api.UnsubscribesCreate(t.Context(), aliceOptOutInput(source), externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
	if before {
		*now = now.Add(time.Minute)
		enrollInOptOutSequence(t, env, s, fixtures.ContactAliceID, scopedExitEligibilityEntry, *now)
	}
}

// The exit is applied in the transaction of the opt-out, so it is part of the change of the API token that
// recorded it, by which a Webhook endpoint leaves both out (ADR 0420).
func TestAnExitAppliedWithAnOptOutCarriesTheTokenOfItsRequest(t *testing.T) {
	now := time.Now()
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	// test writes: start the Enrollment the opt-out ends.
	enrollInOptOutSequence(t, env, scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactAliceID, scopedExitReturnEntry, now)
	now = now.Add(time.Minute)

	// test writes: record the opt-out through the API.
	_, err := env.ExternalScoped(t, apitokens.ScopeContactsWrite).UnsubscribesCreate(t.Context(),
		aliceOptOutInput(sendingsource.Topic(fixtures.TopicScopedEmailExitID)), externalapi.UnsubscribesCreateParams{})

	require.NoError(t, err)
	sources := lo.Uniq(lo.Map(env.QueuedEnvelopes(t, systemevent.AutomationExited), func(e events.Envelope, _ int) events.ChangeSource { return e.ChangeSource }))
	token := env.ScopedToken(t, fixtures.AcmeID, apitokens.ScopeContactsWrite)
	assert.Equal(t, []events.ChangeSource{{Kind: changesource.APIToken, APITokenID: token.ID}}, sources)
}

func TestReturningToATopicRestoresLaterEmailWithoutRevivingAnExitedEnrollment(t *testing.T) {
	ctx := t.Context()
	now := time.Now()
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }), testhelper.Committed()) // the Steps send through the run fence
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	topicID := int64(fixtures.TopicScopedEmailExitID)
	exiting := int64(fixtures.AutomationScopedExitReturnExitedID)
	continuing := int64(fixtures.AutomationScopedExitReturnContinuingID)
	// test writes: start both Enrollments before the Contact opts out and returns.
	enrollInOptOutSequence(t, env, s, fixtures.ContactAliceID, scopedExitReturnEntry, now)
	endedID := enrollmentOf(t, env, exiting, fixtures.ContactAliceID)
	runningID := enrollmentOf(t, env, continuing, fixtures.ContactAliceID)
	earlier := env.StepIDAt(t, runningID, 0)
	wait := env.StepIDAt(t, runningID, 1)
	later := env.StepIDAt(t, runningID, 2)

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
	running, err := m.Enrollment(ctx, s, runningID)
	require.NoError(t, err)
	records := running.Edges.StepRecords
	reached := recordStepIDs(records)
	require.Equal(t, []automationstep.ID{earlier, wait}, reached)
	require.Equal(t, new(automationstep.SkipUnsubscribedSource), records[0].SkipReason)
	exited, err := m.Enrollment(ctx, s, endedID)
	require.NoError(t, err)
	require.Equal(t, runstate.ProgressStateExited, exited.ProgressState)

	now = now.Add(time.Minute)
	// test writes: lift precisely the Topic opt-out before the next email is due.
	lifted, err := api.UnsubscribeLiftsCreate(ctx, body, externalapi.UnsubscribeLiftsCreateParams{})
	require.NoError(t, err)
	require.True(t, lifted.Lifted)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})

	now = now.Add(10 * time.Minute)
	env.RunQueuedSteps(t, env.Steps())
	sent = mailSubjects(env)
	assert.Equal(t, []string{"Later email"}, sent)
	plan := customFieldOf(t, env, fixtures.ContactAliceID, fixtures.CustomFieldAcmePlanKey)
	assert.Nil(t, plan, "the exited Enrollment did no later work")
	running, err = m.Enrollment(ctx, s, runningID)
	require.NoError(t, err)
	records = running.Edges.StepRecords
	reached = recordStepIDs(records)
	require.Equal(t, []automationstep.ID{earlier, wait, later}, reached)
	assert.Equal(t, new(automationstep.SkipUnsubscribedSource), records[0].SkipReason, "the earlier skip stays recorded")

	now = now.Add(time.Minute)
	// test writes: a later real Trigger still has to satisfy the default once Entry policy.
	publishIn(ctx, t, env, &events.CollectedEvent{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Action: scopedExitReturnEntry, OccurredAt: now})
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	env.RunQueuedSteps(t, env.Steps())
	for id, want := range map[int64]struct {
		runID int64
		state runstate.ProgressState
	}{exiting: {endedID, runstate.ProgressStateExited}, continuing: {runningID, runstate.ProgressStateCompleted}} {
		page, err := m.Enrollments(ctx, s, pagination.Params{}, automations.EnrollmentsFilter{AutomationID: id})
		require.NoError(t, err)
		ids := lo.Map(page.Items, func(run *ent.AutomationRun, _ int) int64 { return run.ID })
		require.Equal(t, []int64{want.runID}, ids, "the return and later Trigger kept the original Enrollment")
		assert.Equal(t, want.state, page.Items[0].ProgressState)
		skipped, err := m.SkippedEntries(ctx, s, pagination.Params{}, automations.SkippedEntriesFilter{
			AutomationID: id, ContactID: fixtures.ContactAliceID,
		})
		require.NoError(t, err)
		reasons := lo.Map(skipped.Items, func(entry *ent.AutomationSkippedEntry, _ int) automationstep.SkipReason { return entry.Reason })
		assert.Equal(t, []automationstep.SkipReason{automationstep.SkipOnce}, reasons)
	}
	sent = mailSubjects(env)
	assert.Equal(t, []string{"Later email"}, sent)
}

func aliceOptOutInput(source sendingsource.Source) *externalapi.CreateUnsubscribeInput {
	return &externalapi.CreateUnsubscribeInput{
		Destination: fixtures.ContactAliceEmail, SendingSource: testhelper.SendingSourceIn(source),
	}
}

func mailSubjects(env *testhelper.TestEnv) []string {
	return lo.Map(env.CustomerMail.Messages(), func(m messaging.EmailMessage, _ int) string { return m.Subject })
}
