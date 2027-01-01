package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/tag"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// freePlanCondition asks for the free plan.
const freePlanCondition = `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"free"}}]}`

// audienceScopes is what these tests' token holds: it reads what it writes (ADR 0119), and sends.
var audienceScopes = []apitokens.Scope{
	apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsSend,
	apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite,
	apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite,
}

// recipientEmails is the addresses of the Broadcast's Recipients.
func recipientEmails(t *testing.T, env *testhelper.TestEnv, broadcastID int64) []string {
	t.Helper()
	rows, err := env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(broadcastID)).
		WithContact().
		All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.BroadcastRecipient, _ int) string { return lo.FromPtr(r.Edges.Contact.Email).String() })
}

// rebuyBroadcasts is the script of Rebuy that drafts and schedules its Broadcasts.
func rebuyBroadcasts(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RebuyID,
		apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsSend))
}

// inAnHour is a Schedule at an hour from now.
func inAnHour() *externalapi.ScheduleBroadcastInput {
	return &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))}
}

// A scheduled Broadcast keeps the Segment version it pinned when it was scheduled (ADR 0316): a
// token that can edit the Segment cannot change who receives it.
func TestExternalASegmentEditDoesNotMoveThePinOfAScheduledBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, audienceScopes...)
	form := &externalapi.UpdateSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(
		testhelper.ConditionInput[externalapi.SegmentConditionInput](t, freePlanCondition))}
	segmentID := lo.FromPtr(env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastScheduledID).SegmentID)
	params := externalapi.SegmentsUpdateParams{SegmentID: entityIDString(segmentID), IfMatch: testhelper.ETag(1)}

	updated, err := c.SegmentsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.VersionNumber(2), updated.Response.Version)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastScheduledID)
	assert.Equal(t, int64(1), lo.FromPtr(stored.SegmentVersion))
}

// Rebuy's thank-you pinned version 1 of its Segment, the Tag buyer, which Pat and Rex hold; the
// Segment's latest version, the repeat buyers, holds Rex alone. The send reaches the pinned version.
func TestExternalScheduledBroadcastSendsToTheSegmentVersionPinnedAtSchedule(t *testing.T) {
	env := testhelper.Setup(t)
	scheduled := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastRebuyScheduledID)
	env.EnqueueJob(t, broadcasts.SendArgs{WorkspaceID: fixtures.RebuyID, BroadcastID: scheduled.ID, ScheduledAt: scheduled.ScheduledAt})

	env.DeliverQueuedBroadcasts(t)

	got := recipientEmails(t, env, fixtures.BroadcastRebuyScheduledID)
	assert.ElementsMatch(t, []string{fixtures.ContactRebuyPatEmail, fixtures.ContactRebuyRexEmail}, got)
}

// Scheduling a scheduled Broadcast again adopts the Segment's latest version (ADR 0316, story 13).
func TestExternalSchedulingAScheduledBroadcastAgainPinsTheSegmentsLatestVersion(t *testing.T) {
	env := testhelper.Setup(t)
	c := rebuyBroadcasts(t, env)
	params := externalapi.EmailBroadcastsScheduleParams{BroadcastID: entityIDString(fixtures.BroadcastRebuyScheduledID), IfMatch: testhelper.ETag(1)}

	scheduled, err := c.EmailBroadcastsSchedule(t.Context(), inAnHour(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilVersionNumber(2), scheduled.Response.SegmentVersion)
	assert.Equal(t, externalapi.NewOptInt32(1), scheduled.Response.Recipients)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastRebuyScheduledID)
	assert.Equal(t, int64(2), lo.FromPtr(stored.SegmentVersion))
	assert.Equal(t, testhelper.ETag(stored.Revision), scheduled.ETag)
}

// A Tag named only in the Segment version a scheduled Broadcast pinned is in Definition use by that
// Broadcast (ADR 0316).
func TestExternalTagNamedInAScheduledBroadcastsPinnedVersionIsInDefinitionUse(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	err := c.TagsDelete(t.Context(), externalapi.TagsDeleteParams{TagID: entityIDString(fixtures.TagRenewalDueID)})

	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	users := lo.Map(refused.UsedBy, func(u externalapi.UsedBy, _ int) string { return string(u.Kind) + ":" + u.Name })
	assert.Equal(t, []string{string(externalapi.UsedByKindBroadcast) + ":" + fixtures.BroadcastScheduledRenewalName}, users)
	kept := env.Unscoped.Tag.Query().Where(tag.ID(fixtures.TagRenewalDueID)).ExistX(t.Context())
	assert.True(t, kept)
}

// Its Segment of origin, whose latest version names no Tag, is free to archive.
func TestExternalTheSegmentOfAScheduledBroadcastIsArchived(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)

	_, err := c.SegmentsArchive(t.Context(), externalapi.SegmentsArchiveParams{SegmentID: entityIDString(fixtures.SegmentRenewalAudienceID)})

	require.NoError(t, err)
	stored := env.Unscoped.Segment.GetX(t.Context(), fixtures.SegmentRenewalAudienceID)
	assert.NotNil(t, stored.ArchivedAt)
}

// Unscheduling drops the pin that held the Tag.
func TestExternalUnschedulingABroadcastDropsItsPin(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, audienceScopes...)
	params := externalapi.EmailBroadcastsUnscheduleParams{BroadcastID: entityIDString(fixtures.BroadcastScheduledRenewalID)}

	unscheduled, err := c.EmailBroadcastsUnschedule(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, unscheduled.Response.SegmentVersion.IsNull())
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastScheduledRenewalID)
	assert.Nil(t, stored.SegmentVersion)
}

// Once the Broadcast is sent nothing can act on the version it pinned, and the Tag it names goes:
// the Segment's latest version names none.
func TestExternalTagOfAPinnedVersionIsReleasedOnceTheBroadcastIsSent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RebuyID, apitokens.ScopeContactsWrite))
	scheduled := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastRebuyScheduledID)
	env.EnqueueJob(t, broadcasts.SendArgs{WorkspaceID: fixtures.RebuyID, BroadcastID: scheduled.ID, ScheduledAt: scheduled.ScheduledAt})
	env.DeliverQueuedBroadcasts(t)

	err := c.TagsDelete(t.Context(), externalapi.TagsDeleteParams{TagID: entityIDString(fixtures.TagRebuyBuyerID)})

	require.NoError(t, err, "a sent Broadcast pins nothing that can still act")
	kept, err := env.Unscoped.Tag.Query().Where(tag.ID(fixtures.TagRebuyBuyerID)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, kept)
}

// A draft follows its Segment's latest version (ADR 0316): of Rebuy's two buyers the latest
// version, the repeat buyers, holds one.
func TestExternalDraftsReviewCountFollowsTheSegmentsLatestVersion(t *testing.T) {
	env := testhelper.Setup(t)
	c := rebuyBroadcasts(t, env)

	review, err := c.EmailBroadcastsReview(t.Context(), externalapi.EmailBroadcastsReviewParams{BroadcastID: entityIDString(fixtures.BroadcastRebuyDraftID)})

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewOptInt32(1), review.Recipients)
}

func TestExternalADraftPinsNoSegmentVersion(t *testing.T) {
	env := testhelper.Setup(t)
	c := rebuyBroadcasts(t, env)

	read, err := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.EmailBroadcastsGetParams{BroadcastID: entityIDString(fixtures.BroadcastRebuyDraftID)})

	require.NoError(t, err)
	assert.True(t, read.SegmentVersion.IsNull(), "a draft follows the latest version")
}

// A create names a Broadcast's Segment or leaves its audience to be chosen later (ADR 0149).
func TestExternalBroadcastCreateNamesItsAudience(t *testing.T) {
	for name, tc := range map[string]struct {
		sent   externalapi.OptEntityID
		stored *int64
	}{
		"left out is chosen later": {externalapi.OptEntityID{}, nil},
		"an id is that segment":    {externalapi.NewOptEntityID(proSegment), new(int64(fixtures.SegmentProPlanID))},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, audienceScopes...)
			form := &externalapi.CreateEmailBroadcastInput{
				Name:      "Spring news",
				Variants:  testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{Subject: externalapi.NewOptString("Spring")}),
				SegmentID: tc.sent,
			}

			// test writes: the create over /api is the operation under test: the audience the Broadcast is created with
			created, err := testhelper.CreateEmailBroadcast(t.Context(), c, form)

			require.NoError(t, err)
			stored := env.Unscoped.Broadcast.GetX(t.Context(), testhelper.Key(created.Response.ID))
			assert.Equal(t, tc.stored, stored.SegmentID)
			assert.Equal(t, tc.stored == nil, created.Response.SegmentID.Null)
		})
	}
}

// A Schedule refuses a draft that names no Segment.
func TestExternalADraftWithNoAudienceIsNotScheduled(t *testing.T) {
	env := testhelper.Setup(t)
	c := rebuyBroadcasts(t, env)
	params := externalapi.EmailBroadcastsScheduleParams{BroadcastID: entityIDString(fixtures.BroadcastRebuyNoAudienceDraftID), IfMatch: testhelper.ETag(1)}

	_, err := c.EmailBroadcastsSchedule(t.Context(), inAnHour(), params)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastRebuyNoAudienceDraftID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
	assert.Nil(t, stored.ScheduledAt)
	assertNoSendJobQueued(t, env)
}

// A Broadcast's Segment is a value that can be absent (ADR 0330): GET reads it, PUT sets it and
// DELETE leaves the audience to be chosen again.
func TestExternalBroadcastSegmentIsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := rebuyBroadcasts(t, env)
	params := externalapi.EmailBroadcastsGetSegmentParams{BroadcastID: entityIDString(fixtures.BroadcastRebuyDraftID)}

	read, err := c.EmailBroadcastsGetSegment(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, entityIDString(fixtures.SegmentRebuyBuyersID), read.Response.Segment.Value.ID)
	assert.Equal(t, externalapi.Revision(2), read.Response.Revision)
}

func TestExternalBroadcastSegmentIsCleared(t *testing.T) {
	env := testhelper.Setup(t)
	c := rebuyBroadcasts(t, env)
	params := externalapi.EmailBroadcastsDeleteSegmentParams{BroadcastID: entityIDString(fixtures.BroadcastRebuyDraftID), IfMatch: testhelper.ETag(2)}

	// test writes: clearing over /api is the operation under test
	err := c.EmailBroadcastsDeleteSegment(t.Context(), params)

	require.NoError(t, err)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastRebuyDraftID)
	assert.Nil(t, stored.SegmentID)
}

// The draft was edited once, so the ETag of revision 1 is what an earlier read held.
func TestExternalBroadcastSegmentClearOnAStaleRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := rebuyBroadcasts(t, env)
	params := externalapi.EmailBroadcastsDeleteSegmentParams{BroadcastID: entityIDString(fixtures.BroadcastRebuyDraftID), IfMatch: testhelper.ETag(1)}

	// test writes: the refusal of the clear is under test
	err := c.EmailBroadcastsDeleteSegment(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusPreconditionFailed)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastRebuyDraftID)
	assert.Equal(t, new(int64(fixtures.SegmentRebuyBuyersID)), stored.SegmentID)
}

// Schedule answers the Recipients the Broadcast would take at that moment (ADR 0149): of Reach's
// two pro Contacts the suppressed one is matched and not reached.
func TestExternalScheduleAnswersTheRecipientsAtThatMoment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ReachID, audienceScopes...))
	params := externalapi.EmailBroadcastsScheduleParams{BroadcastID: entityIDString(fixtures.BroadcastReachProDraftID), IfMatch: testhelper.ETag(1)}

	scheduled, err := c.EmailBroadcastsSchedule(t.Context(), inAnHour(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewOptInt32(1), scheduled.Response.Recipients)
}

// A Broadcast whose audience cannot be counted at Schedule (its Segment's rule names a field that
// no longer exists) is refused with the reason and stays a draft.
func TestExternalScheduleRefusesAnAudienceItCannotCount(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.CrackedID, audienceScopes...))
	params := externalapi.EmailBroadcastsScheduleParams{BroadcastID: entityIDString(fixtures.BroadcastCrackedDraftID), IfMatch: testhelper.ETag(1)}

	_, err := c.EmailBroadcastsSchedule(t.Context(), inAnHour(), params)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "audience cannot be counted")
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastCrackedDraftID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
	assert.Nil(t, stored.ScheduledAt)
	assertNoSendJobQueued(t, env)
}
