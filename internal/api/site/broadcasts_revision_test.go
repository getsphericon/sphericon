package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// The editor loaded the draft; then its segment was changed through PUT …/segment. Send now from
// that editor names the revision it showed: a 409 revision_changed, and nothing is sent (ADR 0119).
func TestSiteSendNowFromAnEditorLoadedBeforeASegmentChangeIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteBroadcastsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: idStr(fixtures.BroadcastDraftID)}
	shown, err := c.SiteBroadcastsGet(ctx, params)
	require.NoError(t, err)

	api := env.ExternalScoped(t, apitokens.ScopeBroadcastsWrite)
	// test writes: the segment change over the external API is the concurrent edit that makes the loaded editor stale
	_, err = api.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{
		SegmentId: testhelper.EID[externalapi.EntityId](fixtures.SegmentProPlanID),
	}, externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(shown.Revision))), BroadcastId: testhelper.EID[externalapi.EntityId](fixtures.BroadcastDraftID)})
	require.NoError(t, err)

	_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: shown.Revision},
		siteapi.SiteBroadcastsSendParams(params))

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.ProblemCodeRevisionChanged, refused.Code)
	stored := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, sendstate.Draft, stored.SendState, "nothing is sent")
	assert.Equal(t, int64(fixtures.SegmentProPlanID), *stored.SegmentID)
}

// Two Saves of a draft made on one read: the revision a Save carries is not compared, so the second
// is written over the first (ADR 0205). Schedule names the revision it was made on and is compared
// (ADR 0119): one on the revision before the Saves is a 409 revision_changed.
func TestSiteBroadcastSavesOnOneReadAreWrittenAndAStaleScheduleIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	update := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: idStr(fixtures.BroadcastDraftID)}
	read := siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastDraftID))
	first := testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Name = "First"
	})
	second := testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Name = "Second"
	})

	_, firstErr := c.SiteEmailBroadcastsUpdate(ctx, first, update)
	saved, secondErr := c.SiteEmailBroadcastsUpdate(ctx, second, update)
	_, scheduled := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{Revision: read, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))},
		siteapi.SiteBroadcastsScheduleParams(update))

	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	refused := testhelper.SiteRefusal(t, scheduled, http.StatusConflict)
	assert.Equal(t, siteapi.ProblemCodeRevisionChanged, refused.Code)
	stored := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, "Second", stored.Name)
	assert.Equal(t, sendstate.Draft, stored.SendState)
	assert.EqualValues(t, saved.Revision, stored.Revision)
}

// A Broadcast past draft is refused for what it is, whatever revision the request carries: reading
// it again would change nothing, so it is not a revision_changed.
func TestSiteBroadcastPastDraftIsRefusedForItsStatusBeforeItsRevision(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	stale := siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastSentID) + 5)

	_, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastSentID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Revision, in.Name = asRead(stale), "x"
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: idStr(fixtures.BroadcastSentID)})
	notDraft := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.NotEqual(t, siteapi.ProblemCodeRevisionChanged, notDraft.Code)

	_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: stale},
		siteapi.SiteBroadcastsSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: idStr(fixtures.BroadcastSentID)})
	notSendable := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.NotEqual(t, siteapi.ProblemCodeRevisionChanged, notSendable.Code)
}
