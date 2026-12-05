package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Acme owner fixture user owns the Acme workspace. Broadcasts live under
// /w/{workspaceID}/broadcasts and start life as drafts.
func TestSiteBroadcastsCRUD(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.EntityId(fixtures.AcmeID)

	created, err := c.SiteBroadcastsCreate(ctx, &siteapi.CreateBroadcastInput{
		Name:      "Spring sale",
		Content:   testhelper.SiteEmail(siteapi.EmailBroadcastContentInput{Subject: siteapi.NewOptString("Big news"), Body: siteapi.NewOptString("<p>Hi {{ first_name }}</p>")}),
		SegmentId: siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	}, siteapi.SiteBroadcastsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	res := created
	assert.EqualValues(t, "Spring sale", res.Name)
	assert.Equal(t, "Big news", testhelper.SiteEmailOf(res).Subject)
	assert.Equal(t, siteapi.BroadcastStatusDraft, res.Status)
	assert.Equal(t, int32(0), res.Stats.RecipientsTotal)

	// Fetch the created broadcast back by id (selection by key).
	got, err := c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	gotRes := got
	assert.Equal(t, res.ID, gotRes.ID)

	// Update renames a draft.
	updated, err := c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, int64(res.ID), func(in *siteapi.SiteUpdateBroadcastInput) {
		in.Name = "Spring sale (v2)"
	}), siteapi.SiteBroadcastsUpdateParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	updRes := updated
	assert.EqualValues(t, "Spring sale (v2)", updRes.Name)

	// Schedule moves it to scheduled with a future time.
	when := time.Now().Add(24 * time.Hour)
	sched, err := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(res.ID))),
		ScheduledAt: testhelper.SiteLocal(when),
	}, siteapi.SiteBroadcastsScheduleParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	schedRes := sched
	assert.Equal(t, siteapi.BroadcastStatusScheduled, schedRes.Status)
	assert.False(t, schedRes.ScheduledAt.Null)

	// Send moves it into the sending state.
	sent, err := c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(res.ID)))}, siteapi.SiteBroadcastsSendParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	sentRes := sent
	assert.Equal(t, siteapi.BroadcastStatusSending, sentRes.Status)

	// Sending an already-sending broadcast is rejected with 409: its state takes no send.
	_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(res.ID)))}, siteapi.SiteBroadcastsSendParams{WorkspaceId: workspaceID, ID: res.ID})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	// Editing a non-draft broadcast is rejected with 409.
	_, err = c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, int64(res.ID), func(in *siteapi.SiteUpdateBroadcastInput) {
		in.Name = "nope"
	}), siteapi.SiteBroadcastsUpdateParams{WorkspaceId: workspaceID, ID: res.ID})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	// A sent broadcast is history: Archive keeps it (it stays addressable).
	env.DeliverQueuedBroadcasts(t)
	_, err = c.SiteBroadcastsArchive(ctx, siteapi.SiteBroadcastsArchiveParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)

	_, err = c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
}

// Broadcasts are scoped to the workspace: a workspaceID the user does not own is a 404.
func TestSiteBroadcastsRequireOwnedWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteBroadcastsList(ctx, siteapi.SiteBroadcastsListParams{WorkspaceId: 999999})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// An update writes the Broadcast whole (ADR 0203): the fields as read are written back unchanged,
// an empty sender name or email is the Integration's default, and a null integration is the
// Channel's default. Fixture draft broadcast 100 has a sender; segment 1 is an anchor segment.
func TestSiteBroadcastsUpdateWritesTheBroadcastWhole(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: 100}

	// The fields as read are written back: set the segment, the sender stays.
	res, err := c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, int64(params.ID), func(in *siteapi.SiteUpdateBroadcastInput) {
		in.SegmentId = siteapi.NewNilEntityId(1)
		in.IntegrationId = siteapi.NewNilEntityId(1)
	}), params)
	require.NoError(t, err)
	got := res
	assert.EqualValues(t, 1, got.SegmentId.Or(0))
	assert.EqualValues(t, 1, got.IntegrationId.Or(0))
	assert.Equal(t, "CodeBasics", testhelper.SiteEmailOf(got).FromName)
	assert.Equal(t, "hello@codebasics.dev", testhelper.SiteEmailOf(got).FromEmail)

	// An empty sender and a null integration clear them.
	res, err = c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, int64(params.ID), func(in *siteapi.SiteUpdateBroadcastInput) {
		testhelper.SiteEmailIn(in).FromName = ""
		testhelper.SiteEmailIn(in).FromEmail = ""
		in.IntegrationId = siteapi.NilEntityId{Null: true}
	}), params)
	require.NoError(t, err)
	got = res
	assert.Empty(t, testhelper.SiteEmailOf(got).FromName)
	assert.Empty(t, testhelper.SiteEmailOf(got).FromEmail)
	assert.EqualValues(t, 1, got.SegmentId.Or(0), "the segment written back is kept")
	assert.True(t, got.IntegrationId.Null)
	assert.EqualValues(t, "Summer sale teaser", got.Name, "the name written back is kept")
}

// A segment or integration id of another Workspace is refused with a client error,
// never stored: the scoped client verifies the reference on create and on update.
func TestSiteBroadcastsCreateRefusesAForeignSegmentOrIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.SiteBroadcastsCreateParams{WorkspaceId: fixtures.AcmeID}

	_, err := c.SiteBroadcastsCreate(ctx, &siteapi.CreateBroadcastInput{
		Name:      "forged",
		Content:   testhelper.SiteEmail(siteapi.EmailBroadcastContentInput{}),
		SegmentId: siteapi.NewOptEntityId(idStr(fixtures.SegmentGlobexID)),
	}, workspaceID)
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)

	_, err = c.SiteBroadcastsCreate(ctx, &siteapi.CreateBroadcastInput{
		Name:          "forged",
		Content:       testhelper.SiteEmail(siteapi.EmailBroadcastContentInput{}),
		IntegrationId: siteapi.NewOptNilEntityId(idStr(fixtures.IntegrationGlobexID)),
		SegmentId:     siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	}, workspaceID)
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)

	stored := env.DB.Broadcast.Query().Where(broadcast.Name("forged")).IDsX(ctx)
	assert.Empty(t, stored, "a refused create stores nothing")
}

func TestSiteBroadcastsUpdateRefusesAForeignSegmentOrIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.BroadcastDraftID)}
	before := env.DB.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)

	_, err := c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, int64(params.ID), func(in *siteapi.SiteUpdateBroadcastInput) {
		in.SegmentId = siteapi.NewNilEntityId(idStr(fixtures.SegmentGlobexID))
	}), params)
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)

	_, err = c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, int64(params.ID), func(in *siteapi.SiteUpdateBroadcastInput) {
		in.IntegrationId = siteapi.NewNilEntityId(idStr(fixtures.IntegrationGlobexID))
	}), params)
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)

	after := env.DB.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, before.SegmentID, after.SegmentID, "a refused update changes nothing")
	assert.Equal(t, before.IntegrationID, after.IntegrationID)
}
