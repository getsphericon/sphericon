package segments_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestListPagesTheWorkspaceSegmentsAscendingByID(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*segments.Module](env)

	all, err := m.List(t.Context(), scoped.New(env.DB, fixtures.AcmeID), pagination.Params{Page: 1, PageSize: 100}, segments.ListFilter{})
	require.NoError(t, err)
	segmentID := func(sg *ent.Segment, _ int) int64 { return sg.ID }
	ids := lo.Map(all.Items, segmentID)
	firstTwo := lo.Slice(ids, 0, 2)
	require.Equal(t, []int64{fixtures.SegmentActiveID, fixtures.SegmentNewsletterID}, firstTwo)
	assert.IsIncreasing(t, ids)

	second, err := m.List(t.Context(), scoped.New(env.DB, fixtures.AcmeID), pagination.Params{Page: 2, PageSize: 1}, segments.ListFilter{})
	require.NoError(t, err)
	secondIDs := lo.Map(second.Items, segmentID)
	assert.Equal(t, []int64{fixtures.SegmentNewsletterID}, secondIDs)
	assert.Equal(t, all.TotalItems, second.TotalPages)

	other, err := m.List(t.Context(), scoped.New(env.DB, fixtures.GlobexID), pagination.Params{Page: 1, PageSize: 100}, segments.ListFilter{})
	require.NoError(t, err)
	otherIDs := lo.Map(other.Items, segmentID)
	assert.Subset(t, otherIDs, []int64{fixtures.SegmentGlobexID, fixtures.SegmentAllContactsGlobexID})
	assert.NotContains(t, otherIDs, int64(fixtures.SegmentActiveID), "each Workspace lists its own Segments")
}

func TestListSearchesWithinTheSelectedArchiveView(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*segments.Module](env)
	ws := scoped.New(env.DB, fixtures.AcmeID)
	first := pagination.Params{Page: 1, PageSize: 1}

	archived, err := m.List(t.Context(), ws, first, segments.ListFilter{Archived: true, Search: "ARCHIVED AUDI"})
	require.NoError(t, err)
	archivedNames := lo.Map(archived.Items, func(sg *ent.Segment, _ int) string { return sg.Name })
	assert.Equal(t, []string{fixtures.SegmentArchivedName}, archivedNames)
	assert.Equal(t, 1, archived.TotalItems)

	current, err := m.List(t.Context(), ws, first, segments.ListFilter{Search: "ARCHIVED AUDI"})
	require.NoError(t, err)
	assert.Empty(t, current.Items)
}
