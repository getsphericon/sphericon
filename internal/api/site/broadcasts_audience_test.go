package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/segmentsaving"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// The frontend creates a draft before its audience is chosen (ADR 0149).
func TestSiteBroadcastsCreateWithoutAnAudience(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewBroadcastForm(gofakeit.New(1))
	form.SegmentID = siteapi.OptEntityID{}

	created, err := john.SiteEmailBroadcastsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, created.SegmentID.Null)
}

// The edit that names a Segment chooses the audience.
func TestSiteBroadcastsUpdateChoosesTheAudience(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.StagedOwnerEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.StagedID), BroadcastID: eid(fixtures.BroadcastStagedDraftNoAudienceID)}
	form := fakeBroadcastForm(gofakeit.New(1))
	form.SegmentID = siteapi.NewNilEntityID(eid(fixtures.SegmentStagedAllID))
	form.IntegrationID = siteapi.NewNilEntityID(eid(fixtures.IntegrationStagedEmailID))

	chosen, err := owner.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilEntityID(eid(fixtures.SegmentStagedAllID)), chosen.SegmentID)
}

// A null segmentId unchooses a draft's audience (ADR 0149, ADR 0203): the editor writes the
// Broadcast whole, so clearing the audience field clears the Segment.
func TestSiteBroadcastsUpdateUnchoosesTheAudience(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := fakeBroadcastForm(gofakeit.New(1))
	form.SegmentID = siteapi.NilEntityID{Null: true}

	unchosen, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, unchosen.SegmentID.Null)
}

// Schedule refuses a draft with no audience under segmentId.
func TestSiteBroadcastsScheduleRefusesADraftWithoutAnAudience(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.StagedOwnerEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.StagedID), BroadcastID: eid(fixtures.BroadcastStagedDraftNoAudienceID)}
	form := scheduleForm(testhelper.SiteLocal(time.Now().Add(time.Hour)))

	_, err := owner.SiteBroadcastsSchedule(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, siteapi.SiteErrorFields{"segmentId": "choose the segment the broadcast goes to before you send or schedule it"}, refused.Fields)
}

func TestSiteBroadcastsSendRefusesADraftWithoutAnAudience(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.StagedOwnerEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.StagedID), BroadcastID: eid(fixtures.BroadcastStagedDraftNoAudienceID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := owner.SiteBroadcastsSend(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, siteapi.SiteErrorFields{"segmentId": "choose the segment the broadcast goes to before you send or schedule it"}, refused.Fields)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastStagedDraftNoAudienceID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
}

// The review of a draft with no audience lists the same refusal rather than answer it, and counts no
// Recipients.
func TestSiteBroadcastsReviewListsTheMissingAudience(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.StagedOwnerEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.StagedID), BroadcastID: eid(fixtures.BroadcastStagedDraftNoAudienceID)}

	review, err := owner.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteReviewRefusal{{
		Message: "choose the segment the broadcast goes to before you send or schedule it", Field: siteapi.NewOptString("segmentId"),
	}}, review.Refusals)
	assert.False(t, review.Recipients.Set, "no audience, no count")
}

// Schedule answers the Recipients the Broadcast would take at that moment (ADR 0149): Reach has two
// pro Contacts, and the suppressed one is matched but not reached.
func TestSiteBroadcastsScheduleAnswersTheRecipientsAtThatMoment(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ReachOwnerEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.ReachID), BroadcastID: eid(fixtures.BroadcastReachProDraftID)}
	form := scheduleForm(testhelper.SiteLocal(time.Now().Add(time.Hour)))

	scheduled, err := owner.SiteBroadcastsSchedule(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptInt32(1), scheduled.Recipients)
	assert.Equal(t, siteapi.NewNilVersionNumber(1), scheduled.SegmentVersion, "it pins the Segment's version")
}

// The Segment's preview matches both pro Contacts of Reach and reaches the one Schedule answers.
func TestSiteSegmentsPreviewLeavesASuppressedContactOutOfTheRecipients(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ReachOwnerEmail)
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.ReachID)}
	form := &siteapi.SitePreviewSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"pro"}}]}`)),
		Channel: siteapi.NewOptBroadcastChannel(siteapi.BroadcastChannelEmail),
	}

	preview, err := owner.SiteSegmentsPreview(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(2), preview.Count)
	assert.Equal(t, int32(1), preview.Recipients.Value)
}

// Scheduling a scheduled Broadcast again pins the Segment's then latest version (ADR 0316): the
// Segment's Condition was edited since the first schedule, and the second one answers the new
// version and sends to its Contacts, where the first one's version would have sent to others.
func TestSiteBroadcastsScheduleAgainPinsTheSegmentsLatestVersion(t *testing.T) {
	env := testhelper.Setup(t)
	scheduleAs(t, env, johnInApp, fixtures.BroadcastProSegmentID)
	// test writes: a second Schedule pins the version the Segment was edited to since the first one
	_, err := testhelper.Module[*segmentsaving.UseCase](env).Update(t.Context(), actingAs(env, johnInApp), fixtures.SegmentProPlanID, segments.UpdateInput{
		Condition: patch.Set(testhelper.SegmentCondition(t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"free"}}]}`)),
	})
	require.NoError(t, err)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastProSegmentID)}
	form := scheduleForm(testhelper.SiteLocal(time.Now().Add(time.Hour)))
	form.Revision = siteapi.Revision(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastProSegmentID))

	scheduled, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilVersionNumber(2), scheduled.SegmentVersion)
	env.DeliverQueuedBroadcasts(t)
	rows := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(fixtures.BroadcastProSegmentID)).AllX(t.Context())
	sentTo := lo.Map(rows, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID })
	assert.Contains(t, sentTo, int64(fixtures.ContactNoahID), "a free Contact matches the version the second schedule pinned")
	assert.NotContains(t, sentTo, int64(fixtures.ContactLiamID), "a pro Contact matches only the version the Broadcast left")
}
