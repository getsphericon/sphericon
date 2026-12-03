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
	assert.Equal(t, "Spring sale", res.Name)
	assert.Equal(t, "Big news", testhelper.SiteEmailOf(res).Subject)
	assert.Equal(t, siteapi.BroadcastStatusDraft, res.Status)
	assert.Equal(t, int32(0), res.Stats.RecipientsTotal)

	// Fetch the created broadcast back by id (selection by key).
	got, err := c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	gotRes := got
	assert.Equal(t, res.ID, gotRes.ID)

	// Update renames a draft.
	updated, err := c.SiteBroadcastsUpdate(ctx, &siteapi.UpdateBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(res.ID))),
		Name: siteapi.NewOptName("Spring sale (v2)"),
	}, siteapi.SiteBroadcastsUpdateParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	updRes := updated
	assert.Equal(t, "Spring sale (v2)", updRes.Name)

	// Schedule moves it to scheduled with a future time.
	when := time.Now().Add(24 * time.Hour)
	sched, err := c.SiteBroadcastsSchedule(ctx, &siteapi.ScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(res.ID))),
		ScheduledAt: siteapi.Timestamp(when),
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

	// Sending an already-sending broadcast is rejected with 422.
	_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(res.ID)))}, siteapi.SiteBroadcastsSendParams{WorkspaceId: workspaceID, ID: res.ID})
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)

	// Editing a non-draft broadcast is rejected with 422.
	_, err = c.SiteBroadcastsUpdate(ctx, &siteapi.UpdateBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(res.ID))),
		Name: siteapi.NewOptName("nope"),
	}, siteapi.SiteBroadcastsUpdateParams{WorkspaceId: workspaceID, ID: res.ID})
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

// JSON Merge Patch on update: explicit null clears sender name, sender email and the integration;
// absent keys keep their values, the segment among them, which an update changes but never clears
// (ADR 0202). Fixture draft broadcast
// 100 has a sender; segment 1 is an anchor segment.
func TestSiteBroadcastsUpdateNullClearsAbsentKeeps(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: 100}

	// Absent keys keep values: set the segment, the sender stays.
	res, err := c.SiteBroadcastsUpdate(ctx, &siteapi.UpdateBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(params.ID))),
		SegmentId:     siteapi.NewOptEntityId(1),
		IntegrationId: siteapi.NewOptNilEntityId(1),
	}, params)
	require.NoError(t, err)
	got := res
	assert.EqualValues(t, 1, got.SegmentId.Or(0))
	assert.EqualValues(t, 1, got.IntegrationId.Or(0))
	assert.Equal(t, "CodeBasics", testhelper.SiteEmailOf(got).FromName.Or(""))
	assert.Equal(t, "hello@codebasics.dev", string(testhelper.SiteEmailOf(got).FromEmail.Or("")))

	// Explicit nulls clear the sender and the integration.
	var nullIntegration siteapi.OptNilEntityId
	nullIntegration.SetToNull()
	res, err = c.SiteBroadcastsUpdate(ctx, &siteapi.UpdateBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(params.ID))),
		Content:       testhelper.SiteEmailEdit(siteapi.EmailBroadcastContentInput{FromName: nullString(), FromEmail: nullEmail()}),
		IntegrationId: nullIntegration,
	}, params)
	require.NoError(t, err)
	got = res
	assert.Empty(t, testhelper.SiteEmailOf(got).FromName.Or(""))
	assert.Empty(t, testhelper.SiteEmailOf(got).FromEmail.Or(""))
	assert.EqualValues(t, 1, got.SegmentId.Or(0), "the segment is kept")
	assert.Empty(t, got.IntegrationId.Or(0))
	assert.Equal(t, "Summer sale teaser", got.Name, "absent name kept")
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

	_, err := c.SiteBroadcastsUpdate(ctx, &siteapi.UpdateBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(params.ID))),
		SegmentId: siteapi.NewOptEntityId(idStr(fixtures.SegmentGlobexID)),
	}, params)
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)

	_, err = c.SiteBroadcastsUpdate(ctx, &siteapi.UpdateBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, int64(params.ID))),
		IntegrationId: siteapi.NewOptNilEntityId(idStr(fixtures.IntegrationGlobexID)),
	}, params)
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)

	after := env.DB.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, before.SegmentID, after.SegmentID, "a refused update changes nothing")
	assert.Equal(t, before.IntegrationID, after.IntegrationID)
}
