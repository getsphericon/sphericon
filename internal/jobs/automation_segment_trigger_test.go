package jobs_test

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// test writes: drive a reviewed Trigger through the real scheduler, and apply the Tags whose
// origin and observation order determine whether each Contact enters.
func TestSegmentObservationEnrollsOnlyOnLiveCrossing(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	const tagName = "segment observation ready"
	tagIn(ctx, t, env, fixtures.AcmeID, fixtures.ContactAliceID, tagName)
	// test writes: the saved Tag condition is the source copied by the trigger under test.
	source, err := actor.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name: "Ready for follow-up",
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"segment observation ready","operator":"has"}]}`),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)
	// test writes: save the Segment trigger whose entries this scenario follows.
	draft, err := actor.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Segment follow-up",
		Trigger: testhelper.ConditionInput[siteapi.AutomationTriggerInput](t,
			fmt.Sprintf(`{"kind":"segment","segmentId":%q}`, source.ID)),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)
	// test writes: publishing starts the observation interval under test.
	published, err := actor.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: draft.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceId: ws, AutomationId: draft.ID})
	require.NoError(t, err)

	require.True(t, published.SegmentObservation.Set)
	assert.False(t, published.SegmentObservation.Value.ObservedAt.Set)
	tick := func() {
		t.Helper()
		clock.Advance(time.Minute)
		env.EnqueueJob(t, jobs.DateTickArgs{})
		env.PerformEnqueuedJobs(t, jobs.DateTickArgs{}, jobs.DecideOccurrencesArgs{})
	}
	enrollments := func() []siteapi.EnrollmentResource {
		t.Helper()
		page, err := actor.SiteEnrollmentsList(ctx, siteapi.SiteEnrollmentsListParams{WorkspaceId: ws, AutomationId: draft.ID})
		require.NoError(t, err)
		return page.Items
	}
	tick()
	require.Empty(t, enrollments())

	tagIn(events.WithCause(ctx, events.Backfill()), t, env, fixtures.AcmeID, fixtures.ContactLiamID, tagName)
	tick()
	tagIn(ctx, t, env, fixtures.AcmeID, fixtures.ContactLiamID, "Unrelated follow-up tag")
	tick()
	require.Empty(t, enrollments())

	tagIn(ctx, t, env, fixtures.AcmeID, fixtures.ContactBobID, tagName)
	tick()
	tick()
	runs := enrollments()
	bob := testhelper.EID[siteapi.EntityId](fixtures.ContactBobID)
	runContacts := lo.Map(runs, func(run siteapi.EnrollmentResource, _ int) siteapi.EntityId { return run.ContactId })
	require.Equal(t, []siteapi.EntityId{bob}, runContacts)
	require.True(t, runs[0].SegmentEntry.Set)
	assert.Equal(t, int(source.Version), int(runs[0].SegmentEntry.Value.Version))
	assert.Equal(t, clock.Now().Add(-time.Minute).Unix(), time.Time(runs[0].SegmentEntry.Value.ObservedAt).Unix())

	people := testhelper.Module[*contacts.Module](env)
	// test writes: Bob must leave before a later re-entry can be distinguished from a repeat scan.
	require.NoError(t, people.RemoveTag(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.ContactBobID, tagName))
	tick()
	tagIn(ctx, t, env, fixtures.AcmeID, fixtures.ContactBobID, tagName)
	tick()
	tick()
	skips, err := actor.SiteSkippedEntriesList(ctx, siteapi.SiteSkippedEntriesListParams{
		WorkspaceId: ws, AutomationId: draft.ID,
	})
	require.NoError(t, err)
	reasons := lo.Map(skips.Items, func(skip siteapi.SkippedEntryResource, _ int) siteapi.SkippedEntryReason {
		assert.Equal(t, bob, skip.ContactId)
		assert.False(t, skip.EventSourceId.Set)
		return skip.Reason
	})
	assert.Equal(t, []siteapi.SkippedEntryReason{siteapi.SkippedEntryReasonOnce}, reasons)

	clock.Advance(25 * time.Hour)
	tagIn(ctx, t, env, fixtures.AcmeID, fixtures.ContactCarolID, tagName)
	tick()
	afterGap := enrollments()
	afterGapContacts := lo.Map(afterGap, func(run siteapi.EnrollmentResource, _ int) siteapi.EntityId { return run.ContactId })
	assert.Equal(t, []siteapi.EntityId{bob}, afterGapContacts)
	live, err := actor.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceId: ws, AutomationId: draft.ID})
	require.NoError(t, err)
	require.True(t, live.SegmentObservation.Set)
	assert.True(t, live.SegmentObservation.Value.GapAt.Set)

	// test writes: creating a matching Contact is itself the live entry under test.
	newcomer, err := actor.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{
		Email: siteapi.NewOptString("segment-newcomer@example.com"),
		Tags:  []string{tagName},
	}, siteapi.SiteContactsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)
	tick()
	afterCreation := enrollments()
	afterCreationContacts := lo.Map(afterCreation, func(run siteapi.EnrollmentResource, _ int) siteapi.EntityId { return run.ContactId })
	assert.ElementsMatch(t, []siteapi.EntityId{bob, newcomer.ID}, afterCreationContacts)

	// test writes: Alice leaves before deactivation so her later return falls in the inactive interval.
	require.NoError(t, people.RemoveTag(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.ContactAliceID, tagName))
	tick()
	// test writes: deactivation opens the interval whose entries must be ignored.
	off, err := actor.SiteAutomationsDeactivate(ctx, siteapi.SiteAutomationsDeactivateParams{WorkspaceId: ws, AutomationId: draft.ID})
	require.NoError(t, err)
	tagIn(ctx, t, env, fixtures.AcmeID, fixtures.ContactAliceID, tagName)
	// test writes: Liam must be outside the Segment at the second activation.
	require.NoError(t, people.RemoveTag(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.ContactLiamID, tagName))
	// test writes: republishing sets the baseline against which the first sweep is checked.
	rearmed, err := actor.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: off.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceId: ws, AutomationId: draft.ID})
	require.NoError(t, err)
	require.True(t, rearmed.SegmentObservation.Set)
	assert.False(t, rearmed.SegmentObservation.Value.ObservedAt.Set)
	// The initial baseline includes Alice. These two Contacts cross after
	// activation and before the first scheduler pass has a chance to see them.
	tagIn(ctx, t, env, fixtures.AcmeID, fixtures.ContactLiamID, tagName)
	// test writes: create a matching Contact between activation and the first sweep.
	initialNewcomer, err := actor.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{
		Email: siteapi.NewOptString("segment-during-initialization@example.com"),
		Tags:  []string{tagName},
	}, siteapi.SiteContactsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)
	tick()
	afterRearm := enrollments()
	afterRearmContacts := lo.Map(afterRearm, func(run siteapi.EnrollmentResource, _ int) siteapi.EntityId { return run.ContactId })
	assert.ElementsMatch(t, []siteapi.EntityId{bob, newcomer.ID, initialNewcomer.ID, testhelper.EID[siteapi.EntityId](fixtures.ContactLiamID)}, afterRearmContacts)

	membershipEvents := env.StoredEvents(t, "segment.entered", "segment.exited")
	assert.Empty(t, membershipEvents)
}

// test writes: rename and edit the Segment, and publish the Automation again after each, to read
// whether the observation stood or began again.
func TestSegmentObservationSurvivesARenameAndBeginsSilentlyOnANewVersion(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	const oldTag, newTag = "pinned version one", "pinned version two"
	// test writes: the Segment the Trigger pins
	source, err := actor.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name: "Pinned audience",
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"pinned version one","operator":"has"}]}`),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)
	selected := testhelper.ConditionInput[siteapi.AutomationTriggerInput](t,
		fmt.Sprintf(`{"kind":"segment","segmentId":%q}`, source.ID))
	// test writes: the Trigger under test
	draft, err := actor.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{Name: "Pinned follow-up", Trigger: selected},
		siteapi.SiteAutomationsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)
	// test writes: publishing starts the observation
	published, err := actor.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: draft.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceId: ws, AutomationId: draft.ID})
	require.NoError(t, err)
	tick := func() {
		t.Helper()
		clock.Advance(time.Minute)
		env.EnqueueJob(t, jobs.DateTickArgs{})
		env.PerformEnqueuedJobs(t, jobs.DateTickArgs{}, jobs.DecideOccurrencesArgs{})
	}
	enrolled := func() []siteapi.EntityId {
		t.Helper()
		page, err := actor.SiteEnrollmentsList(ctx, siteapi.SiteEnrollmentsListParams{WorkspaceId: ws, AutomationId: draft.ID})
		require.NoError(t, err)
		return lo.Map(page.Items, func(run siteapi.EnrollmentResource, _ int) siteapi.EntityId { return run.ContactId })
	}
	republish := func(from siteapi.Revision) siteapi.SiteAutomationResource {
		t.Helper()
		// test writes: a draft saved from the live version
		edited, err := actor.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
			Revision: jx.Raw(strconv.FormatInt(int64(from), 10)), Trigger: siteapi.NewOptAutomationTriggerInput(selected),
		}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: ws, AutomationId: draft.ID})
		require.NoError(t, err)
		// test writes: publishing again is the pin under test
		out, err := actor.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: edited.Revision},
			siteapi.SiteAutomationsPublishParams{WorkspaceId: ws, AutomationId: draft.ID})
		require.NoError(t, err)
		return *out
	}
	tick()
	tick()
	started := published.SegmentObservation.Value.StartedAt

	// A rename makes no version: publishing again keeps the observation, so what it saw stands.
	// test writes: a new Segment version is the change under test
	_, err = actor.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{Name: siteapi.NewOptName("Renamed audience")},
		siteapi.SiteSegmentsUpdateParams{WorkspaceId: ws, SegmentId: source.ID})
	require.NoError(t, err)
	tagIn(ctx, t, env, fixtures.AcmeID, fixtures.ContactBobID, oldTag)
	tick()
	tick()
	bob := testhelper.EID[siteapi.EntityId](fixtures.ContactBobID)
	require.Equal(t, []siteapi.EntityId{bob}, enrolled())
	kept := republish(published.Revision)
	assert.True(t, kept.SegmentObservation.Value.ObservedAt.Set, "the observation went on")
	assert.Equal(t, started, kept.SegmentObservation.Value.StartedAt)

	// A new version is a new observation: a Contact inside it at Publish is the silent baseline, and
	// only one who crosses after it enrolls.
	// test writes: the Contacts entering decide what the new baseline holds
	_, err = actor.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"pinned version two","operator":"has"}]}`)),
	}, siteapi.SiteSegmentsUpdateParams{WorkspaceId: ws, SegmentId: source.ID})
	require.NoError(t, err)
	tagIn(ctx, t, env, fixtures.AcmeID, fixtures.ContactAliceID, newTag)
	adopted := republish(kept.Revision)
	assert.False(t, adopted.SegmentObservation.Value.ObservedAt.Set, "a new baseline starts at Publish")
	tick()
	tick()
	assert.Equal(t, []siteapi.EntityId{bob}, enrolled(), "the Contact inside at Publish is the baseline, not an entry")
	tagIn(ctx, t, env, fixtures.AcmeID, fixtures.ContactCarolID, newTag)
	tick()
	tick()
	carol := testhelper.EID[siteapi.EntityId](fixtures.ContactCarolID)
	assert.ElementsMatch(t, []siteapi.EntityId{bob, carol}, enrolled())
}
