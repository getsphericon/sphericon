package jobs_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const followUpPurchase = "segment_follow_up_purchase"

// test writes: record live and historical purchases, publish the reviewed Segment and
// advance its scheduler over the inclusive window boundary.
func TestSegmentPurchaseWindowEntersOnlyTheLiveBuyer(t *testing.T) {
	// Noon in New York before the end of daylight saving is 16:00 UTC. Thirty
	// local days later noon is 17:00 UTC, one hour after a 30×24-hour window.
	purchasedAt := time.Date(2026, time.October, 20, 16, 0, 0, 0, time.UTC)
	clock := testhelper.NewClock(purchasedAt)
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

	ctx := t.Context()
	// test writes: the Workspace zone fixes the rolling boundary that the test crosses.
	_, err := actor.SiteWorkspacesSetTimezone(ctx, &siteapi.SiteWorkspaceTimezoneInput{Timezone: "America/New_York"},
		siteapi.SiteWorkspacesSetTimezoneParams{WorkspaceId: ws})
	require.NoError(t, err)
	recordSegmentPurchase(t, env, fixtures.ContactAliceEmail, purchasedAt, false)
	recordSegmentPurchase(t, env, fixtures.ContactAliceEmail, purchasedAt.Add(-30*time.Minute), true)
	recordSegmentPurchase(t, env, fixtures.ContactBobEmail, purchasedAt, true)
	collect := env.CollectAcme(t)
	const visitor = "segment-window-guest-buyer"
	// test writes: the guest purchase must not qualify after identification.
	require.NoError(t, collect.CollectEventsCreate(ctx, &collectapi.CollectEventsInput{Events: []collectapi.CollectEventInput{{
		VisitorId: visitor, Action: followUpPurchase,
		OccurredAt: collectapi.NewOptNilTimestamp(collectapi.Timestamp(purchasedAt)),
	}}}))
	// test writes: stitch the anonymous purchase and verify it cannot start an Enrollment.
	_, err = collect.CollectIdentifyCreate(ctx, &collectapi.CollectIdentifyInput{
		VisitorId: visitor, Email: collectapi.NewOptNilEmailAddress(collectapi.EmailAddress(fixtures.ContactCarolEmail)),
	})
	require.NoError(t, err)

	clock.Advance(2 * time.Hour)
	recordSegmentPurchase(t, env, fixtures.ContactLiamEmail, clock.Now(), false)
	draft, source := publishPurchaseWindow(t, actor)
	tick := func(at time.Time) {
		t.Helper()
		clock.Set(at)
		env.EnqueueJob(t, jobs.DateTickArgs{})
		env.PerformEnqueuedJobs(t, jobs.DateTickArgs{}, jobs.DecideOccurrencesArgs{})
	}
	boundary := time.Date(2026, time.November, 19, 17, 0, 0, 0, time.UTC)
	tick(boundary.Add(-time.Hour)) // initialize without replay after the gap
	tick(boundary)
	atBoundary := segmentEnrollments(t, actor, draft.ID)
	require.Empty(t, atBoundary, "the inclusive lower bound still counts the purchase")

	firstOutsideWindow := boundary.Add(time.Second) // The API reports observations to the second.
	tick(firstOutsideWindow)
	// A second execution and an unrelated change cannot replay an entry or revive the
	// imported or stitched buyer's crossing.
	tick(firstOutsideWindow)
	tagIn(t.Context(), t, env, fixtures.AcmeID, fixtures.ContactBobID, "unrelated purchase follow-up tag")
	tick(boundary.Add(time.Minute))

	runs := segmentEnrollments(t, actor, draft.ID)
	alice := testhelper.EID[siteapi.EntityId](fixtures.ContactAliceID)
	enrolledContacts := lo.Map(runs, func(run siteapi.EnrollmentResource, _ int) siteapi.EntityId { return run.ContactId })
	require.Equal(t, []siteapi.EntityId{alice}, enrolledContacts)
	require.True(t, runs[0].SegmentEntry.Set)
	assert.Equal(t, int(source.Version), int(runs[0].SegmentEntry.Value.Version))
	assert.True(t, firstOutsideWindow.Equal(time.Time(runs[0].SegmentEntry.Value.ObservedAt)))
	// Liam crosses while the observer is offline. Its next run silently
	// establishes a baseline and preserves Alice's single entry.
	tick(boundary.Add(25 * time.Hour))
	afterGap := segmentEnrollments(t, actor, draft.ID)
	afterGapContacts := lo.Map(afterGap, func(run siteapi.EnrollmentResource, _ int) siteapi.EntityId { return run.ContactId })
	assert.Equal(t, []siteapi.EntityId{alice}, afterGapContacts)
	membershipEvents := env.StoredEvents(t, "segment.entered", "segment.exited")
	assert.Empty(t, membershipEvents)

	live, err := actor.SiteAutomationsGet(t.Context(), siteapi.SiteAutomationsGetParams{WorkspaceId: ws, AutomationId: draft.ID})
	require.NoError(t, err)
	require.True(t, live.SegmentObservation.Set)
	assert.True(t, live.SegmentObservation.Value.GapAt.Set)
}

func publishPurchaseWindow(t *testing.T, actor *siteapi.Client) (*siteapi.SiteAutomationResource, *siteapi.SiteSegmentResource) {
	t.Helper()
	ctx := t.Context()
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	// test writes: save the purchase window whose two time boundaries the observer evaluates.
	source, err := actor.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name: "Past buyers without a recent purchase",
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, fmt.Sprintf(`{
			"kind":"group","combinator":"and","entries":[
				{"kind":"event","selection":{"kind":"customer","action":%q},"operator":"atLeast","times":1},
				{"kind":"event","selection":{"kind":"customer","action":%q},"operator":"atMost","times":0,"withinDays":30}
			]}`, followUpPurchase, followUpPurchase)),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)
	// test writes: bind the reviewed purchase window to the Automation under test.
	draft, err := actor.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Follow up with past buyers",
		Trigger: testhelper.ConditionInput[siteapi.AutomationTriggerInput](t,
			fmt.Sprintf(`{"kind":"segment","segmentId":%q}`, source.ID)),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)
	// test writes: activation captures the purchase baseline before time advances.
	published, err := actor.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: draft.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceId: ws, AutomationId: draft.ID})
	require.NoError(t, err)
	return published, source
}

func segmentEnrollments(t *testing.T, actor *siteapi.Client, automationID siteapi.EntityId) []siteapi.EnrollmentResource {
	t.Helper()
	page, err := actor.SiteEnrollmentsList(t.Context(), siteapi.SiteEnrollmentsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: automationID,
	})
	require.NoError(t, err)
	return page.Items
}

func recordSegmentPurchase(t *testing.T, env *testhelper.TestEnv, email string, at time.Time, historical bool) {
	t.Helper()
	actor := env.ExternalAnchor(t)
	// test writes: submit the live or imported purchase whose eligibility is being compared.
	outcome, err := actor.EventsCreate(t.Context(), &externalapi.RecordEventsInput{
		Backfill: externalapi.NewOptBool(historical),
		Events: []externalapi.EventInput{{
			Action: followUpPurchase, SubjectId: email,
			Email:      externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)),
			OccurredAt: externalapi.NewOptNilTimestamp(externalapi.Timestamp(at)),
		}},
	}, externalapi.EventsCreateParams{})
	require.NoError(t, err)
	statuses := lo.Map(outcome.Results, func(result externalapi.EventResult, _ int) externalapi.EventResultStatus {
		return result.Status
	})
	require.Equal(t, []externalapi.EventResultStatus{externalapi.EventResultStatusAccepted}, statuses, "%+v", outcome.Results)
}

// test writes: hold a second purchase in the real intake transaction across the
// observation. The worker must wait to see it and decline the now-stale crossing.
func TestSegmentPurchaseWindowWaitsForTheNewPurchase(t *testing.T) {
	purchasedAt := time.Now().UTC().Truncate(time.Second)
	clock := testhelper.NewClock(purchasedAt)
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.Committed())
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	recordSegmentPurchase(t, env, fixtures.ContactAliceEmail, purchasedAt, false)
	draft, _ := publishPurchaseWindow(t, actor)
	worker := jobs.NewDecideOccurrencesWorker(env.Unscoped, testhelper.Module[*automations.StepExecution](env))
	job := &river.Job[jobs.DecideOccurrencesArgs]{Args: jobs.DecideOccurrencesArgs{
		Workspace: jobkind.Workspace{WorkspaceID: fixtures.AcmeID}, AutomationID: testhelper.Key(draft.ID),
	}}
	boundary := purchasedAt.AddDate(0, 0, 30)
	clock.Set(boundary)
	require.NoError(t, worker.Work(ctx, job))
	clock.Set(boundary.Add(time.Minute))
	release := env.HoldOpen(t, s, func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: hold the purchase transaction open while the Segment observer runs.
		return testhelper.Module[*orders.Module](env).AcceptIn(ctx, ts, &events.CollectedEvent{
			WorkspaceID: fixtures.AcmeID,
			ContactID:   fixtures.ContactAliceID,
			SubjectID:   fixtures.ContactAliceEmail,
			Action:      followUpPurchase,
			OccurredAt:  clock.Now(),
		}, func(context.Context) error { return nil })
	})
	errs := env.QueueBehind(t, release, testhelper.Writer{Name: "observe", Run: func() error {
		return worker.Work(ctx, job)
	}})
	require.NoError(t, errs["observe"])
	runs := segmentEnrollments(t, actor, draft.ID)
	require.Empty(t, runs)
}
