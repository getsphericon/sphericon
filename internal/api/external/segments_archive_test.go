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
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// A draft is not Live use (ADR 0099): /api archives a Segment only a draft names.
func TestExternalSegmentsArchive(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)

	archived, err := c.SegmentsArchive(t.Context(), externalapi.SegmentsArchiveParams{SegmentID: entityIDString(fixtures.SegmentProPlanID)})

	require.NoError(t, err)
	assert.False(t, archived.Response.ArchivedAt.IsNull())
	stored, err := env.Unscoped.Segment.Get(t.Context(), fixtures.SegmentProPlanID)
	require.NoError(t, err)
	assert.NotNil(t, stored.ArchivedAt)
}

// Fixtures: SegmentArchived is the one archived Segment of Acme.
func TestExternalSegmentsListTellsArchivedFromLive(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)
	params := externalapi.SegmentsListParams{PageSize: externalapi.NewOptInt32(100), Archived: externalapi.NewOptBool(true)}

	list, err := c.SegmentsList(t.Context(), params)

	require.NoError(t, err)
	listed := lo.Map(list.Items, func(s externalapi.SegmentSummary, _ int) externalapi.EntityID { return s.ID })
	assert.Equal(t, []externalapi.EntityID{entityIDString(fixtures.SegmentArchivedID)}, listed)
}

func TestExternalSegmentsAnArchivedOneIsStillRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)

	read, err := c.SegmentsGet(t.Context(), externalapi.SegmentsGetParams{SegmentID: entityIDString(fixtures.SegmentArchivedID)})

	require.NoError(t, err)
	assert.False(t, read.Response.ArchivedAt.IsNull())
}

func TestExternalSegmentsUnarchive(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)

	restored, err := c.SegmentsUnarchive(t.Context(), externalapi.SegmentsUnarchiveParams{SegmentID: entityIDString(fixtures.SegmentArchivedID)})

	require.NoError(t, err)
	assert.True(t, restored.Response.ArchivedAt.IsNull())
	stored, err := env.Unscoped.Segment.Get(t.Context(), fixtures.SegmentArchivedID)
	require.NoError(t, err)
	assert.Nil(t, stored.ArchivedAt)
}

// Scheduling a draft that names an archived Segment is refused with 400 naming the Segment.
func TestExternalDraftOfAnArchivedSegmentIsNotScheduled(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.StagedID, apitokens.ScopeBroadcastsSend))
	form := &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))}
	params := externalapi.EmailBroadcastsScheduleParams{BroadcastID: entityIDString(fixtures.BroadcastStagedDraftArchivedSegmentID), IfMatch: testhelper.ETag(1)}

	_, err := c.EmailBroadcastsSchedule(t.Context(), form, params)

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	named, err := env.Unscoped.Segment.Get(t.Context(), fixtures.SegmentStagedArchivedID)
	require.NoError(t, err)
	assert.Contains(t, refused.Detail.Value, named.Name)
	stored, err := env.Unscoped.Broadcast.Get(t.Context(), fixtures.BroadcastStagedDraftArchivedSegmentID)
	require.NoError(t, err)
	assert.Equal(t, sendstate.Draft, stored.SendState)
	assert.Nil(t, stored.ScheduledAt)
	assertNoSendJobQueued(t, env)
}

// An archived Segment is read-only to /api until it is unarchived (ADR 0100).
func TestExternalArchivedSegmentIsReadOnly(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)
	form := &externalapi.UpdateSegmentInput{Name: externalapi.NewOptName("Renamed")}
	params := externalapi.SegmentsUpdateParams{SegmentID: entityIDString(fixtures.SegmentArchivedID), IfMatch: testhelper.ETag(1)}

	_, err := c.SegmentsUpdate(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	stored, err := env.Unscoped.Segment.Get(t.Context(), fixtures.SegmentArchivedID)
	require.NoError(t, err)
	assert.Equal(t, "Archived audience", stored.Name)
	assert.Equal(t, int64(1), stored.Revision)
}
