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
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	created, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:      "Spring sale",
		Content:   testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{Subject: siteapi.NewOptString("Big news"), Doc: testhelper.Blocks[[]siteapi.EmailBlock](t, testhelper.ParagraphBlocks("Hi {{ first_name }}"))}),
		SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	res := created
	assert.EqualValues(t, "Spring sale", res.Name)
	assert.Equal(t, "Big news", res.Content.Subject)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, res.SendState)
	assert.Equal(t, int32(0), res.Stats.RecipientsTotal)

	// Fetch the created broadcast back by id (selection by key).
	got, err := c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: workspaceID, BroadcastID: res.ID})
	require.NoError(t, err)
	gotRes := got
	assert.Equal(t, res.ID, gotRes.ID)

	// Update renames a draft.
	updated, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(res.ID), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Name = "Spring sale (v2)"
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: workspaceID, BroadcastID: res.ID})
	require.NoError(t, err)
	updRes := updated
	assert.EqualValues(t, "Spring sale (v2)", updRes.Name)

	// Schedule moves it to scheduled with a future time.
	when := time.Now().Add(24 * time.Hour)
	sched, err := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(res.ID))),
		Schedule: testhelper.SiteMoment(when),
	}, siteapi.SiteBroadcastsScheduleParams{WorkspaceID: workspaceID, BroadcastID: res.ID})
	require.NoError(t, err)
	schedRes := sched
	assert.Equal(t, siteapi.BroadcastSendStateScheduled, schedRes.SendState)
	assert.False(t, schedRes.Schedule.Null)

	// Send moves it into the sending state.
	sent, err := c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(res.ID)))}, siteapi.SiteBroadcastsSendParams{WorkspaceID: workspaceID, BroadcastID: res.ID})
	require.NoError(t, err)
	sentRes := sent
	assert.Equal(t, siteapi.BroadcastSendStateSending, sentRes.SendState)

	// Sending an already-sending broadcast is rejected with 409: its state takes no send.
	_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(res.ID)))}, siteapi.SiteBroadcastsSendParams{WorkspaceID: workspaceID, BroadcastID: res.ID})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	// Editing a non-draft broadcast is rejected with 409.
	_, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(res.ID), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Name = "nope"
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: workspaceID, BroadcastID: res.ID})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	// A sent broadcast is history: Archive keeps it (it stays addressable).
	env.DeliverQueuedBroadcasts(t)
	_, err = c.SiteBroadcastsArchive(ctx, siteapi.SiteBroadcastsArchiveParams{WorkspaceID: workspaceID, BroadcastID: res.ID})
	require.NoError(t, err)

	_, err = c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: workspaceID, BroadcastID: res.ID})
	require.NoError(t, err)
}

// Broadcasts are scoped to the workspace: a workspaceID the user does not own is a 404.
func TestSiteBroadcastsRequireOwnedWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteBroadcastsList(ctx, siteapi.SiteBroadcastsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// An update writes the Broadcast whole (ADR 0203): the fields as read are written back unchanged,
// an empty sender name or email is the Integration's default, and a null integration is the
// Channel's default. Fixture draft broadcast 100 has a sender; segment 1 is an anchor segment.
func TestSiteBroadcastsUpdateWritesTheBroadcastWhole(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](100)}

	// The fields as read are written back: set the segment, the sender stays.
	res, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(params.BroadcastID), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.SegmentID = siteapi.NewNilEntityID(testhelper.EID[siteapi.EntityID](1))
		in.IntegrationID = siteapi.NewNilEntityID(testhelper.EID[siteapi.EntityID](1))
	}), params)
	require.NoError(t, err)
	got := res
	assert.Equal(t, testhelper.EID[siteapi.EntityID](1), got.SegmentID.Or(testhelper.EID[siteapi.EntityID](0)))
	assert.Equal(t, testhelper.EID[siteapi.EntityID](1), got.IntegrationID.Or(testhelper.EID[siteapi.EntityID](0)))
	assert.Equal(t, "CodeBasics", got.Content.FromName)
	assert.Equal(t, "hello@codebasics.dev", got.Content.FromEmail)

	// An empty sender and a null integration clear them.
	res, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(params.BroadcastID), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Content.FromName = ""
		in.Content.FromEmail = ""
		in.IntegrationID = siteapi.NilEntityID{Null: true}
	}), params)
	require.NoError(t, err)
	got = res
	assert.Empty(t, got.Content.FromName)
	assert.Empty(t, got.Content.FromEmail)
	assert.Equal(t, testhelper.EID[siteapi.EntityID](1), got.SegmentID.Or(testhelper.EID[siteapi.EntityID](0)), "the segment written back is kept")
	assert.True(t, got.IntegrationID.Null)
	assert.EqualValues(t, "Summer sale teaser", got.Name, "the name written back is kept")
}

// A segment or integration id of another Workspace is refused with a client error,
// never stored: the scoped client verifies the reference on create and on update.
func TestSiteBroadcastsCreateRefusesAForeignSegmentOrIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}

	_, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:      "forged",
		Content:   testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{}),
		SegmentID: siteapi.NewOptEntityID(idStr(fixtures.SegmentGlobexID)),
	}, workspaceID)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	_, err = c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:          "forged",
		Content:       testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{}),
		IntegrationID: siteapi.NewOptNilEntityID(idStr(fixtures.IntegrationGlobexID)),
		SegmentID:     siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
	}, workspaceID)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	stored := env.Unscoped.Broadcast.Query().Where(broadcast.Name("forged")).IDsX(ctx)
	assert.Empty(t, stored, "a refused create stores nothing")
}

func TestSiteBroadcastsUpdateRefusesAForeignSegmentOrIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: idStr(fixtures.BroadcastDraftID)}
	before := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)

	_, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(params.BroadcastID), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.SegmentID = siteapi.NewNilEntityID(idStr(fixtures.SegmentGlobexID))
	}), params)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	_, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(params.BroadcastID), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.IntegrationID = siteapi.NewNilEntityID(idStr(fixtures.IntegrationGlobexID))
	}), params)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	after := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, before.SegmentID, after.SegmentID, "a refused update changes nothing")
	assert.Equal(t, before.IntegrationID, after.IntegrationID)
}
