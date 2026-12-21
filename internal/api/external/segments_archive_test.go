package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func listedSegmentIDs(t *testing.T, c *externalapi.Client, archived bool) []externalapi.EntityID {
	t.Helper()
	list, err := c.SegmentsList(t.Context(), externalapi.SegmentsListParams{
		PageSize: externalapi.NewOptInt32(100),
		Archived: externalapi.NewOptBool(archived),
	})
	require.NoError(t, err)
	return lo.Map(list.Items, func(s externalapi.SegmentResource, _ int) externalapi.EntityID { return s.ID })
}

// /api archives, lists and restores a Segment.
func TestExternalSegmentsArchiveAndRestore(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite, apitokens.ScopeSegmentsRead)
	ctx := t.Context()

	id := entityIDString(fixtures.SegmentRetiredID)
	archived, err := c.SegmentsArchive(ctx, externalapi.SegmentsArchiveParams{SegmentID: id})
	require.NoError(t, err)
	assert.False(t, archived.Response.ArchivedAt.IsNull())
	live := listedSegmentIDs(t, c, false)
	assert.NotContains(t, live, id)
	archivedIDs := listedSegmentIDs(t, c, true)
	assert.Contains(t, archivedIDs, id)

	_, err = c.SegmentsGet(ctx, externalapi.SegmentsGetParams{SegmentID: id})
	require.NoError(t, err)

	restored, err := c.SegmentsUnarchive(ctx, externalapi.SegmentsUnarchiveParams{SegmentID: id})
	require.NoError(t, err)
	assert.True(t, restored.Response.ArchivedAt.IsNull())
	relisted := listedSegmentIDs(t, c, false)
	assert.Contains(t, relisted, id)
}

// A draft is not Live use (ADR 0099): /api archives a Segment only a draft names, and scheduling
// that draft is then refused with 400 naming the Segment.
func TestExternalSegmentOnlyADraftNamesIsArchivedAndTheDraftIsNotScheduled(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite, apitokens.ScopeBroadcastsSend)
	ctx := t.Context()

	archived, err := c.SegmentsArchive(ctx, externalapi.SegmentsArchiveParams{SegmentID: entityIDString(fixtures.SegmentProPlanID)})
	require.NoError(t, err)
	_, err = c.EmailBroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
		externalapi.EmailBroadcastsScheduleParams{IfMatch: testhelper.ETag(env.BroadcastRevision(ctx, t, fixtures.BroadcastProSegmentID)), BroadcastID: entityIDString(fixtures.BroadcastProSegmentID)})

	assert.False(t, archived.Response.ArchivedAt.IsNull())
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Value, fixtures.SegmentProPlanName)
}

// An archived Segment is read-only to /api until it is unarchived (ADR 0100).
func TestExternalArchivedSegmentIsReadOnly(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)

	_, err := c.SegmentsUpdate(t.Context(), &externalapi.UpdateSegmentInput{Name: externalapi.NewOptName("Renamed")},
		externalapi.SegmentsUpdateParams{SegmentID: entityIDString(fixtures.SegmentArchivedID), IfMatch: testhelper.ETag(env.SegmentRevision(t.Context(), t, fixtures.SegmentArchivedID))})

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
}
