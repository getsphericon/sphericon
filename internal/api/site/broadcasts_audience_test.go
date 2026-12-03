package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The console creates a draft before its audience is chosen (ADR 0202): it names no Segment,
// Schedule refuses it, and the edit that names the Segment of all contacts lets it be scheduled.
func TestSiteBroadcastCreatedWithoutAnAudienceIsScheduledOnceChosen(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created, err := c.SiteBroadcastsCreate(ctx, &siteapi.CreateBroadcastInput{
		Name:    "Spring news",
		Content: testhelper.SiteEmail(siteapi.EmailBroadcastContentInput{}),
	}, siteapi.SiteBroadcastsCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	require.True(t, created.SegmentId.IsNull(), "a create that leaves segmentId out chooses no audience")
	schedule := func(revision siteapi.Revision) error {
		_, err := c.SiteBroadcastsSchedule(ctx, &siteapi.ScheduleBroadcastInput{
			Revision:    revision,
			ScheduledAt: siteapi.Timestamp(time.Now().Add(time.Hour)),
		}, siteapi.SiteBroadcastsScheduleParams{WorkspaceId: fixtures.AcmeID, ID: created.ID})
		return err
	}

	refusedErr := schedule(created.Revision)
	chosen, err := c.SiteBroadcastsUpdate(ctx, &siteapi.UpdateBroadcastInput{
		Revision:  created.Revision,
		SegmentId: siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	}, siteapi.SiteBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: created.ID})
	require.NoError(t, err)

	refused := testhelper.SiteRefusal(t, refusedErr, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Or(""), "choose the segment the broadcast goes to")
	require.NoError(t, schedule(chosen.Revision))
}

// Schedule answers the Recipients the Broadcast would take at that moment (ADR 0149): the figure
// the preview gives for its audience on its Channel, which leaves a suppressed Contact out.
func TestSiteScheduleAnswersTheRecipientsAtThatMoment(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	env.SuppressDestination(ctx, fixtures.ContactLiamEmail)
	preview, err := c.SiteSegmentsPreview(ctx, &siteapi.SitePreviewSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"pro"}}]}`)),
		Channel: siteapi.NewOptBroadcastChannel(siteapi.BroadcastChannelEmail),
	}, siteapi.SiteSegmentsPreviewParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	require.Less(t, preview.Recipients.Value, preview.Count, "the suppressed pro Contact is matched but not reached")
	id := idStr(fixtures.BroadcastProSegmentID)

	scheduled, err := c.SiteBroadcastsSchedule(ctx, &siteapi.ScheduleBroadcastInput{
		Revision:    siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastProSegmentID)),
		ScheduledAt: siteapi.Timestamp(time.Now().Add(time.Hour)),
	}, siteapi.SiteBroadcastsScheduleParams{WorkspaceId: fixtures.AcmeID, ID: id})

	require.NoError(t, err)
	assert.Equal(t, preview.Recipients, scheduled.Recipients)
}
