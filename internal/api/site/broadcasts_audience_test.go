package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The console creates a draft before its audience is chosen (ADR 0202): it names no Segment,
// Schedule and the review refuse it under segmentId, and the edit that names the Segment of all
// contacts lets it be scheduled.
func TestSiteBroadcastCreatedWithoutAnAudienceIsScheduledOnceChosen(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:    "Spring news",
		Content: testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{}),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	require.True(t, created.SegmentId.IsNull(), "a create that leaves segmentId out chooses no audience")
	schedule := func(revision siteapi.Revision) error {
		_, err := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{
			Revision: revision,
			Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour)),
		}, siteapi.SiteBroadcastsScheduleParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: created.ID})
		return err
	}

	refusedErr := schedule(created.Revision)
	reviewOfDraft, reviewErr := c.SiteBroadcastsReview(ctx, siteapi.SiteBroadcastsReviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: created.ID})
	chosen, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(created.ID), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.SegmentId = siteapi.NewNilEntityId(testhelper.EID[siteapi.EntityId](fixtures.SegmentAllContactsAcmeID))
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: created.ID})
	require.NoError(t, err)

	refused := testhelper.SiteRefusal(t, refusedErr, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "choose the segment the broadcast goes to")
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/segmentId", "the refusal is placed on segmentId")
	require.NoError(t, reviewErr, "the review lists the refusal, it does not answer it")
	reviewed := reviewOfDraft
	assert.Equal(t, []siteapi.ReviewRefusal{{
		Code: siteapi.ProblemCodeInvalidRequest, Message: reviewed.Refusals[0].Message, Field: siteapi.NewOptString("/segmentId"),
	}}, reviewed.Refusals)
	assert.False(t, reviewed.Recipients.Set, "no audience, no count")
	require.NoError(t, schedule(chosen.Revision))
}

// A null segmentId unchooses a draft's audience (ADR 0202, ADR 0203): the editor writes the
// Broadcast whole, so clearing the audience field clears the Segment, and Schedule then refuses it
// under segmentId.
func TestSiteBroadcastAudienceIsUnchosenByANullSegment(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: idStr(fixtures.BroadcastDraftID)}

	unchosen, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		require.False(t, in.SegmentId.Null, "the draft has a chosen audience")
		in.SegmentId = siteapi.NilEntityId{Null: true}
	}), params)
	require.NoError(t, err)
	assert.True(t, unchosen.SegmentId.Null)

	_, err = c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{
		Revision: unchosen.Revision,
		Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour)),
	}, siteapi.SiteBroadcastsScheduleParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: params.BroadcastId})
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/segmentId")
}

// Schedule answers the Recipients the Broadcast would take at that moment (ADR 0149): the figure
// the preview gives for its audience on its Channel, which leaves a suppressed Contact out.
func TestSiteScheduleAnswersTheRecipientsAtThatMoment(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.ReachOwnerEmail)
	preview, err := c.SiteSegmentsPreview(ctx, &siteapi.SitePreviewSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"pro"}}]}`)),
		Channel: siteapi.NewOptBroadcastChannel(siteapi.BroadcastChannelEmail),
	}, siteapi.SiteSegmentsPreviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.ReachID)})
	require.NoError(t, err)
	require.EqualValues(t, 2, preview.Count, "Reach has two pro Contacts")
	require.EqualValues(t, 1, preview.Recipients.Value, "the suppressed pro Contact is matched but not reached")
	id := idStr(fixtures.BroadcastReachProDraftID)

	scheduled, err := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{
		Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastReachProDraftID)),
		Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour)),
	}, siteapi.SiteBroadcastsScheduleParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.ReachID), BroadcastId: id})

	require.NoError(t, err)
	assert.Equal(t, preview.Recipients, scheduled.Recipients)
}

// Scheduling a scheduled Broadcast again pins the Segment's then latest version (ADR 0316): the
// Segment's Condition is edited between the two schedules, and the second one answers the new
// version and sends to its Contacts, where the first one's version would have sent to others.
func TestSiteSchedulingAScheduledBroadcastAgainPinsTheSegmentsLatestVersion(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	id := testhelper.EID[siteapi.EntityId](fixtures.BroadcastProSegmentID)
	schedule := func() *siteapi.SiteBroadcastSummary {
		t.Helper()
		// test writes: scheduling through the console is the operation under test.
		scheduled, err := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{
			Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastProSegmentID)),
			Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour)),
		}, siteapi.SiteBroadcastsScheduleParams{WorkspaceId: workspace, BroadcastId: id})
		require.NoError(t, err)
		return scheduled
	}

	assert.Equal(t, siteapi.NewNilVersionNumber(1), schedule().SegmentVersion)
	// test writes: the edit of the Segment between the two schedules is the setup of the scenario.
	_, err := c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"free"}}]}`)),
	}, siteapi.SiteSegmentsUpdateParams{WorkspaceId: workspace, SegmentId: testhelper.EID[siteapi.EntityId](fixtures.SegmentProPlanID)})
	require.NoError(t, err)

	assert.Equal(t, siteapi.NewNilVersionNumber(2), schedule().SegmentVersion, "the second schedule pins the version the edit made")
	env.DeliverQueuedBroadcasts(t)

	rows, err := env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastProSegmentID)).WithContact().All(ctx)
	require.NoError(t, err)
	got := lo.Map(rows, func(r *ent.BroadcastRecipient, _ int) string { return lo.FromPtr(r.Edges.Contact.Email).String() })
	assert.Contains(t, got, fixtures.ContactNoahEmail, "a free Contact matches the version the second schedule pinned")
	assert.NotContains(t, got, fixtures.ContactLiamEmail, "a pro Contact matches only the version the Broadcast left")
}
