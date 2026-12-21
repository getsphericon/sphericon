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
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

	created, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:      "Spring sale",
		Content:   testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{Subject: siteapi.NewOptString("Big news"), Doc: testhelper.Blocks[[]siteapi.EmailBlock](t, testhelper.ParagraphBlocks("Hi {{ first_name }}"))}),
		SegmentId: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	res := created
	assert.EqualValues(t, "Spring sale", res.Name)
	assert.Equal(t, "Big news", res.Content.Subject)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, res.SendState)
	assert.Equal(t, int32(0), res.Stats.RecipientsTotal)

	// Fetch the created broadcast back by id (selection by key).
	got, err := c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceId: workspaceID, BroadcastId: res.ID})
	require.NoError(t, err)
	gotRes := got
	assert.Equal(t, res.ID, gotRes.ID)

	// Update renames a draft.
	updated, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(res.ID), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Name = "Spring sale (v2)"
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: workspaceID, BroadcastId: res.ID})
	require.NoError(t, err)
	updRes := updated
	assert.EqualValues(t, "Spring sale (v2)", updRes.Name)

	// Schedule moves it to scheduled with a future time.
	when := time.Now().Add(24 * time.Hour)
	sched, err := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(res.ID))),
		Schedule: testhelper.SiteMoment(when),
	}, siteapi.SiteBroadcastsScheduleParams{WorkspaceId: workspaceID, BroadcastId: res.ID})
	require.NoError(t, err)
	schedRes := sched
	assert.Equal(t, siteapi.BroadcastSendStateScheduled, schedRes.SendState)
	assert.False(t, schedRes.Schedule.Null)

	// Send moves it into the sending state.
	sent, err := c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(res.ID)))}, siteapi.SiteBroadcastsSendParams{WorkspaceId: workspaceID, BroadcastId: res.ID})
	require.NoError(t, err)
	sentRes := sent
	assert.Equal(t, siteapi.BroadcastSendStateSending, sentRes.SendState)

	// Sending an already-sending broadcast is rejected with 409: its state takes no send.
	_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(res.ID)))}, siteapi.SiteBroadcastsSendParams{WorkspaceId: workspaceID, BroadcastId: res.ID})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	// Editing a non-draft broadcast is rejected with 409.
	_, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(res.ID), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Name = "nope"
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: workspaceID, BroadcastId: res.ID})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	// A sent broadcast is history: Archive keeps it (it stays addressable).
	env.DeliverQueuedBroadcasts(t)
	_, err = c.SiteBroadcastsArchive(ctx, siteapi.SiteBroadcastsArchiveParams{WorkspaceId: workspaceID, BroadcastId: res.ID})
	require.NoError(t, err)

	_, err = c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceId: workspaceID, BroadcastId: res.ID})
	require.NoError(t, err)
}

// Broadcasts are scoped to the workspace: a workspaceID the user does not own is a 404.
func TestSiteBroadcastsRequireOwnedWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteBroadcastsList(ctx, siteapi.SiteBroadcastsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// An update writes the Broadcast whole (ADR 0203): the fields as read are written back unchanged,
// an empty sender name or email is the Integration's default, and a null integration is the
// Channel's default. Fixture draft broadcast 100 has a sender; segment 1 is an anchor segment.
func TestSiteBroadcastsUpdateWritesTheBroadcastWhole(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: testhelper.EID[siteapi.EntityId](100)}

	// The fields as read are written back: set the segment, the sender stays.
	res, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(params.BroadcastId), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.SegmentId = siteapi.NewNilEntityId(testhelper.EID[siteapi.EntityId](1))
		in.IntegrationId = siteapi.NewNilEntityId(testhelper.EID[siteapi.EntityId](1))
	}), params)
	require.NoError(t, err)
	got := res
	assert.Equal(t, testhelper.EID[siteapi.EntityId](1), got.SegmentId.Or(testhelper.EID[siteapi.EntityId](0)))
	assert.Equal(t, testhelper.EID[siteapi.EntityId](1), got.IntegrationId.Or(testhelper.EID[siteapi.EntityId](0)))
	assert.Equal(t, "CodeBasics", got.Content.FromName)
	assert.Equal(t, "hello@codebasics.dev", got.Content.FromEmail)

	// An empty sender and a null integration clear them.
	res, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(params.BroadcastId), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Content.FromName = ""
		in.Content.FromEmail = ""
		in.IntegrationId = siteapi.NilEntityId{Null: true}
	}), params)
	require.NoError(t, err)
	got = res
	assert.Empty(t, got.Content.FromName)
	assert.Empty(t, got.Content.FromEmail)
	assert.Equal(t, testhelper.EID[siteapi.EntityId](1), got.SegmentId.Or(testhelper.EID[siteapi.EntityId](0)), "the segment written back is kept")
	assert.True(t, got.IntegrationId.Null)
	assert.EqualValues(t, "Summer sale teaser", got.Name, "the name written back is kept")
}

// A segment or integration id of another Workspace is refused with a client error,
// never stored: the scoped client verifies the reference on create and on update.
func TestSiteBroadcastsCreateRefusesAForeignSegmentOrIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}

	_, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:      "forged",
		Content:   testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{}),
		SegmentId: siteapi.NewOptEntityId(idStr(fixtures.SegmentGlobexID)),
	}, workspaceID)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	_, err = c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:          "forged",
		Content:       testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{}),
		IntegrationId: siteapi.NewOptNilEntityId(idStr(fixtures.IntegrationGlobexID)),
		SegmentId:     siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.SegmentAllContactsAcmeID)),
	}, workspaceID)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	stored := env.Unscoped.Broadcast.Query().Where(broadcast.Name("forged")).IDsX(ctx)
	assert.Empty(t, stored, "a refused create stores nothing")
}

func TestSiteBroadcastsUpdateRefusesAForeignSegmentOrIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: idStr(fixtures.BroadcastDraftID)}
	before := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)

	_, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(params.BroadcastId), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.SegmentId = siteapi.NewNilEntityId(idStr(fixtures.SegmentGlobexID))
	}), params)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	_, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(params.BroadcastId), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.IntegrationId = siteapi.NewNilEntityId(idStr(fixtures.IntegrationGlobexID))
	}), params)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	after := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, before.SegmentID, after.SegmentID, "a refused update changes nothing")
	assert.Equal(t, before.IntegrationID, after.IntegrationID)
}
