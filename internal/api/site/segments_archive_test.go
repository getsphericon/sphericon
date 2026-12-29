package site_test

import (
	"context"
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

func listSegments(t *testing.T, c *siteapi.Client, archived bool) []int64 {
	t.Helper()
	list, err := c.SiteSegmentsList(t.Context(), siteapi.SiteSegmentsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		PageSize:    siteapi.NewOptInt32(100),
		Archived:    siteapi.NewOptBool(archived),
	})
	require.NoError(t, err)
	return lo.Map(list.Items, func(s siteapi.SiteSegmentListItem, _ int) int64 { return testhelper.Key(s.ID) })
}

func archiveSegment(c *siteapi.Client, id int64) (*siteapi.SiteSegmentResource, error) {
	// test writes: archiving the Segment is the operation under test: every caller asserts its result, its audit entry or its effect on the Broadcasts that name it
	return c.SiteSegmentsArchive(context.Background(), siteapi.SiteSegmentsArchiveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SegmentID: idStr(id)})
}

func unarchiveSegment(c *siteapi.Client, id int64) (*siteapi.SiteSegmentResource, error) {
	// test writes: restoring the Segment is the operation under test: every caller asserts its result, its audit entry or its refusal
	return c.SiteSegmentsUnarchive(context.Background(), siteapi.SiteSegmentsUnarchiveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SegmentID: idStr(id)})
}

// A draft is not Live use (ADR 0099, ADR 0100): a Segment only a draft Broadcast names is
// archived, and scheduling that draft is then refused, naming the archived Segment; the draft stays
// a draft.
func TestSiteSegmentOnlyADraftNamesIsArchivedAndTheDraftIsNotScheduled(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	archived, err := archiveSegment(c, fixtures.SegmentProPlanID)
	require.NoError(t, err)
	assert.False(t, archived.ArchivedAt.IsNull())

	_, err = c.SiteBroadcastsSchedule(t.Context(), &siteapi.SiteScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, testhelper.Key(idStr(fixtures.BroadcastProSegmentID)))), Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))},
		siteapi.SiteBroadcastsScheduleParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: idStr(fixtures.BroadcastProSegmentID)})
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), fixtures.SegmentProPlanName)

	draft, err := c.SiteBroadcastsGet(t.Context(), siteapi.SiteBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: idStr(fixtures.BroadcastProSegmentID)})
	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, draft.SendState)
}

// An archived Segment is read-only until it is unarchived (ADR 0100): an edit answers 409 and
// changes nothing; after Unarchive the same edit is saved.
func TestSiteArchivedSegmentIsReadOnlyUntilUnarchived(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	rename := func() (*siteapi.SiteSegmentResource, error) {
		return c.SiteSegmentsUpdate(t.Context(), &siteapi.SiteUpdateSegmentInput{Name: siteapi.NewOptName("Renamed")},
			siteapi.SiteSegmentsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SegmentID: idStr(fixtures.SegmentArchivedID)})
	}

	_, refused := rename()
	kept, err := c.SiteSegmentsGet(t.Context(), siteapi.SiteSegmentsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SegmentID: idStr(fixtures.SegmentArchivedID)})
	require.NoError(t, err)
	_, err = unarchiveSegment(c, fixtures.SegmentArchivedID)
	require.NoError(t, err)
	renamed, err := rename()
	require.NoError(t, err)

	testhelper.SiteRefusal(t, refused, http.StatusConflict)
	assert.Equal(t, fixtures.SegmentArchivedName, kept.Name)
	assert.Equal(t, "Renamed", renamed.Name)
}

// A scheduled Broadcast pins a version of its Segment (ADR 0316), so its Segment is archived, and the
// Broadcast still names it and the version it goes on sending from.
func TestSiteSegmentOfAScheduledBroadcastIsArchived(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	archived, err := archiveSegment(c, fixtures.SegmentRenewalAudienceID)
	require.NoError(t, err)
	assert.False(t, archived.ArchivedAt.IsNull())

	b, err := c.SiteBroadcastsGet(t.Context(), siteapi.SiteBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: idStr(fixtures.BroadcastScheduledRenewalID)})
	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateScheduled, b.SendState)
	assert.Equal(t, idStr(fixtures.SegmentRenewalAudienceID), b.Segment.Value.ID)
	assert.Equal(t, siteapi.NewNilVersionNumber(1), b.SegmentVersion)
}

// A Segment that only a failed or sent Broadcast used is archived; the Broadcast keeps its
// reference, the Segment leaves the default list, shows with archived=true, can still be
// opened, and comes back when restored.
func TestSiteSegmentArchiveAndRestore(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := int64(fixtures.SegmentRetiredID)

	archived, err := archiveSegment(c, id)
	require.NoError(t, err)
	assert.False(t, archived.ArchivedAt.IsNull())

	listed := listSegments(t, c, false)
	assert.NotContains(t, listed, id)
	shown := listSegments(t, c, true)
	assert.Contains(t, shown, id)
	assert.Contains(t, shown, int64(fixtures.SegmentArchivedID))
	assert.NotContains(t, shown, int64(fixtures.SegmentActiveID))

	_, err = c.SiteSegmentsGet(ctx, siteapi.SiteSegmentsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SegmentID: idStr(id)})
	require.NoError(t, err, "an archived segment can still be opened")

	failed, err := env.DB.Scoped(fixtures.AcmeID).Broadcast().Get(ctx, fixtures.BroadcastFailedID)
	require.NoError(t, err)
	assert.Equal(t, id, lo.FromPtr(failed.SegmentID))

	restored, err := unarchiveSegment(c, id)
	require.NoError(t, err)
	assert.True(t, restored.ArchivedAt.IsNull())
	relisted := listSegments(t, c, false)
	assert.Contains(t, relisted, id)
}

// A sent Broadcast's report still names the Segment it was sent to after that Segment is archived.
func TestSiteSentBroadcastStillNamesItsArchivedSegment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	broadcast, err := c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: idStr(fixtures.BroadcastArchivedID)})
	require.NoError(t, err)
	segment, ok := broadcast.Segment.Get()
	require.True(t, ok)
	assert.Equal(t, testhelper.EID[siteapi.EntityID](fixtures.SegmentArchivedID), segment.ID)

	seg, err := c.SiteSegmentsGet(ctx, siteapi.SiteSegmentsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SegmentID: segment.ID})
	require.NoError(t, err)
	assert.Equal(t, fixtures.SegmentArchivedName, seg.Name)
}

// An archive does not hold the name: a new Segment may take an archived one's name.
func TestSiteSegmentNameIsFreeAfterArchive(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteSegmentsCreate(t.Context(), &siteapi.CreateSegmentInput{
		Name:      fixtures.SegmentArchivedName,
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
}

// Archive and Unarchive are recorded in the Audit log with their actor, as the owner names them
// (ADR 0100).
func TestSiteSegmentArchiveIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := archiveSegment(c, fixtures.SegmentRetiredID)
	require.NoError(t, err)
	_, err = unarchiveSegment(c, fixtures.SegmentRetiredID)
	require.NoError(t, err)

	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	assert.Equal(t, []auditaction.Action{"segment.archive", "segment.unarchive"}, actions)
	assert.Equal(t, events.ActorUser, entries[0].Actor.Kind)
	assert.Equal(t, fixtures.SegmentRetiredName, entries[0].TargetName)
}
