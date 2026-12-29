package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

func archiveParams(id int64) siteapi.SiteBroadcastsArchiveParams {
	return siteapi.SiteBroadcastsArchiveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](id)}
}

func listBroadcasts(t *testing.T, c *siteapi.Client, archived bool) []siteapi.SiteBroadcastSummary {
	t.Helper()
	res, err := c.SiteBroadcastsList(t.Context(), siteapi.SiteBroadcastsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		PageSize:    siteapi.NewOptInt32(100),
		Archived:    siteapi.NewOptBool(archived),
	})
	require.NoError(t, err)
	list := res
	return list.Items
}

func broadcastIDs(items []siteapi.SiteBroadcastSummary) []int64 {
	return lo.Map(items, func(b siteapi.SiteBroadcastSummary, _ int) int64 { return testhelper.Key(b.ID) })
}

// A sent broadcast is archived: it leaves the default list, is listed by archived=true,
// keeps its figures, and comes back when restored.
func TestSiteBroadcastsArchiveAndRestore(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := int64(fixtures.BroadcastSentID)
	before := lo.FindOrElse(listBroadcasts(t, c, false), siteapi.SiteBroadcastSummary{}, func(b siteapi.SiteBroadcastSummary) bool { return testhelper.Key(b.ID) == id })

	getParams := siteapi.SiteBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](id)}
	detailBefore, err := c.SiteBroadcastsGet(ctx, getParams)
	require.NoError(t, err)

	out, err := c.SiteBroadcastsArchive(ctx, archiveParams(id))
	require.NoError(t, err)
	archived := out
	assert.False(t, archived.ArchivedAt.IsNull())
	assert.Equal(t, before.Stats, archived.Stats, "archiving leaves the figures alone")

	kept := broadcastIDs(listBroadcasts(t, c, false))
	assert.NotContains(t, kept, id)
	shown := broadcastIDs(listBroadcasts(t, c, true))
	assert.Contains(t, shown, id)
	assert.Contains(t, shown, int64(fixtures.BroadcastArchivedID))
	assert.NotContains(t, shown, int64(fixtures.BroadcastDraftID))

	detailAfter, err := c.SiteBroadcastsGet(ctx, getParams)
	require.NoError(t, err)
	assert.Equal(t, detailBefore.Stats, detailAfter.Stats)

	back, err := c.SiteBroadcastsUnarchive(ctx, siteapi.SiteBroadcastsUnarchiveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](id)})
	require.NoError(t, err)
	restored := back
	assert.True(t, restored.ArchivedAt.IsNull())
	relisted := broadcastIDs(listBroadcasts(t, c, false))
	assert.Contains(t, relisted, id)
}

// A draft and a failed broadcast are archived too; a scheduled and a sending one are work in
// flight and are refused with 409.
func TestSiteBroadcastsArchiveRefusesWorkInFlight(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	for _, id := range []int64{fixtures.BroadcastDraftID, fixtures.BroadcastFailedID} {
		_, err := c.SiteBroadcastsArchive(ctx, archiveParams(id))
		require.NoError(t, err)
	}

	for _, id := range []int64{fixtures.BroadcastScheduledID, fixtures.BroadcastSendingID} {
		_, err := c.SiteBroadcastsArchive(ctx, archiveParams(id))
		testhelper.SiteRefusal(t, err, http.StatusConflict, "broadcast %d", id)
	}

	_, err := c.SiteBroadcastsArchive(ctx, archiveParams(999999))
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// A draft is archived, not deleted: it leaves the list for the archived view and comes back a
// draft when unarchived.
func TestSiteADraftBroadcastIsArchivedAndUnarchived(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := int64(fixtures.BroadcastDraftID)

	out, err := c.SiteBroadcastsArchive(ctx, archiveParams(id))
	require.NoError(t, err)
	archived := out
	assert.False(t, archived.ArchivedAt.IsNull())
	listed := broadcastIDs(listBroadcasts(t, c, false))
	assert.NotContains(t, listed, id)
	shown := broadcastIDs(listBroadcasts(t, c, true))
	assert.Contains(t, shown, id)

	back, err := c.SiteBroadcastsUnarchive(ctx, siteapi.SiteBroadcastsUnarchiveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](id)})
	require.NoError(t, err)
	restored := back
	assert.True(t, restored.ArchivedAt.IsNull())
	assert.Equal(t, siteapi.BroadcastSendStateDraft, restored.SendState)
	relisted := broadcastIDs(listBroadcasts(t, c, false))
	assert.Contains(t, relisted, id)
}

// An archived draft is read-only until it is unarchived: an edit, a schedule and a send answer
// 409 and leave it as it was.
func TestSiteAnArchivedDraftBroadcastIsReadOnly(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := testhelper.EID[siteapi.EntityID](fixtures.BroadcastDraftID)
	_, err := c.SiteBroadcastsArchive(ctx, archiveParams(fixtures.BroadcastDraftID))
	require.NoError(t, err)

	_, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(id), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Name = "Renamed"
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: id})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	_, err = c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(id))), Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))},
		siteapi.SiteBroadcastsScheduleParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: id})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(id)))}, siteapi.SiteBroadcastsSendParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: id})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	got, err := c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: id})
	require.NoError(t, err)
	kept := got
	assert.EqualValues(t, fixtures.BroadcastDraftName, kept.Name)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, kept.SendState)
}

// The dashboard counts an archived broadcast: archiving moves no figure.
func TestSiteAnalyticsIgnoresArchiving(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteAnalyticsOverviewParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		Range:       siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange90d),
	}
	read := func() *siteapi.SiteAnalyticsOverview {
		res, err := c.SiteAnalyticsOverview(ctx, params)
		require.NoError(t, err)
		ov := res
		return ov
	}
	before := read()

	_, err := c.SiteBroadcastsArchive(ctx, archiveParams(fixtures.BroadcastSentID))
	require.NoError(t, err)

	after := read()
	assert.Equal(t, before, after)
}

// Archive and unarchive are recorded in the Audit log with their actor.
func TestSiteBroadcastsArchiveIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteBroadcastsArchive(ctx, archiveParams(fixtures.BroadcastSentID))
	require.NoError(t, err)
	_, err = c.SiteBroadcastsUnarchive(ctx, siteapi.SiteBroadcastsUnarchiveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastSentID)})
	require.NoError(t, err)

	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	assert.Equal(t, []auditaction.Action{"broadcast.archive", "broadcast.unarchive"}, actions)
	assert.Equal(t, events.ActorUser, entries[0].Actor.Kind)
	assert.Equal(t, "Python crash course is here", entries[0].TargetName)
}
