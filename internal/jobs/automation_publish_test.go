package jobs_test

import (
	"context"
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
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// recordingSenders resolves every Integration to fs and records which one each send went through.
func recordingSenders(fs *mailbox, through *[]int64) *SendersMock {
	return &SendersMock{EmailSenderFunc: func(_ context.Context, _ *scoped.Scoped, integ *ent.Integration) (messaging.EmailSender, error) {
		*through = append(*through, integ.ID)
		return fs.sender, nil
	}}
}

func subjectsOf(fs *mailbox) []string {
	return lo.Map(fs.sent(), func(m messaging.EmailMessage, _ int) string { return m.Subject })
}

// editGreeting rewrites the greeting Automation's Trigger and Steps, its email step through the
// Mailgun relay, through /api.
func editGreeting(t *testing.T, c *externalapi.Client) {
	t.Helper()
	read, err := c.AutomationsGet(t.Context(), externalapi.AutomationsGetParams{AutomationID: testhelper.EID[externalapi.EntityID](fixtures.AutomationJobsGreetingID)})
	require.NoError(t, err)
	// test writes: the draft edit through /api with only the read and write scopes is the operation under test of its one caller: it must change nothing that sends
	_, err = c.AutomationsUpdate(t.Context(), &externalapi.UpdateAutomationInput{
		Trigger: externalapi.NewOptAutomationTriggerInput(testhelper.ExternalTrigger("job_hijacked")),
		Steps: testhelper.ExternalPathEdit(externalapi.EmailStepInput{
			Subject:       "Hijacked",
			Doc:           testhelper.ExternalBlocks(t, testhelper.ParagraphBlocks("Hijacked")),
			IntegrationID: externalapi.NewOptNilEntityID(testhelper.EID[externalapi.EntityID](fixtures.IntegrationAcmeMailgunID)),
		}),
	}, externalapi.AutomationsUpdateParams{AutomationID: testhelper.EID[externalapi.EntityID](fixtures.AutomationJobsGreetingID), IfMatch: read.ETag})
	require.NoError(t, err)
}

// #748: a token with only the read and write scopes edits an active Automation's Steps, Trigger
// and Integration. The edit is a draft: the next Enrollment begins on the live version, the old
// Trigger still enrolls and the new one does not, and the mail is the live version's, through the
// live version's Integration (ADR 0065).
func TestAnEditWithoutThePublishScopeChangesNothingThatSends(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	editGreeting(t, env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))

	// test writes: the trigger Event is the entry under test: the old trigger still enrolls Alice on the live version after the draft edit and the new one does not
	occurrence := testhelper.PublishedAutomationOccurrence(t.Context(), t, env, fixtures.AcmeID, automations.OnEventInput{
		ContactID: fixtures.ContactAliceID,
		Event:     automations.Event{Action: "job_hijacked", OccurredAt: time.Now()},
	})
	// test writes: apply the occurrence whose effect on Enrollment is asserted below.
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, scoped.New(env.DB, fixtures.AcmeID), occurrence))
	runIDs := enrollmentsOf(t, env, fixtures.AutomationJobsGreetingID, fixtures.ContactAliceID)
	assert.Empty(t, runIDs, "the draft's Trigger enrolls nobody")
	runID := enrollVia(t, env, fixtures.AutomationJobsGreetingID, fixtures.ContactAliceID)
	run, err := env.Unscoped.AutomationRun.Get(ctx, runID)
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.AutomationJobsGreetingVersionID, run.VersionID, "the Enrollment begins on the live version")

	fs := newMailbox()
	var through []int64
	env.RunQueuedSteps(t, stepperOf(env, recordingSenders(fs, &through)))

	assert.Equal(t, []string{"Hi Alice", "Hi Alice"}, subjectsOf(fs), "the live version's mail")
	assert.Equal(t, []int64{fixtures.IntegrationAcmeDefaultID, fixtures.IntegrationAcmeDefaultID}, through, "through the live version's Integration")
}

// After Publish with automations:publish, the next Enrollment follows the new version (its
// Trigger, Steps and Integration); an Enrollment already in flight stays on its version. Fixtures: the
// greeting Automation with its draft (AutomationJeGreetingDrafted), and Carol's Enrollment in it.
func TestAfterPublishTheNextEnrollmentFollowsTheNewVersion(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	inFlight := int64(fixtures.AutomationRunPublishGreetingCarolID)
	queueStep(t, env, inFlight)

	publisher := env.ExternalScoped(t, apitokens.ScopeAutomationsPublish)
	// test writes: publishing with automations:publish is the operation under test: the next Enrollment must follow the new version while the in-flight one stays on its own
	_, err := publisher.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationID: testhelper.EID[externalapi.EntityID](fixtures.AutomationJeGreetingDraftedID), IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, testhelper.Key(testhelper.EID[externalapi.EntityID](fixtures.AutomationJeGreetingDraftedID))))})
	require.NoError(t, err)

	// test writes: the new trigger Event after the publish is the entry under test: Bob enrolls on the new version
	occurrence := testhelper.PublishedAutomationOccurrence(t.Context(), t, env, fixtures.AcmeID, automations.OnEventInput{
		ContactID: fixtures.ContactBobID,
		Event:     automations.Event{Action: "job_drafted_new", OccurredAt: time.Now()},
	})
	// test writes: apply the occurrence whose effect on Enrollment is asserted below.
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, scoped.New(env.DB, fixtures.AcmeID), occurrence))
	enrollmentOf(t, env, fixtures.AutomationJeGreetingDraftedID, fixtures.ContactBobID, "the published Trigger enrolls")

	fs := newMailbox()
	var through []int64
	env.RunQueuedSteps(t, stepperOf(env, recordingSenders(fs, &through)))

	assert.ElementsMatch(t, []string{"Hi Carol", "Hi Carol", "Hijacked"}, subjectsOf(fs), "Carol, in flight, finishes the old version, Bob gets the new one")
	assert.ElementsMatch(t, []int64{fixtures.IntegrationAcmeDefaultID, fixtures.IntegrationAcmeDefaultID, fixtures.IntegrationAcmeMailgunID}, through)
	stayed, err := env.Unscoped.AutomationRun.Get(ctx, inFlight)
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.AutomationJeGreetingDraftedVersionID, stayed.VersionID)
}
