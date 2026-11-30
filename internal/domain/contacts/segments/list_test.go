package segments_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestListPagesTheWorkspaceSegmentsAscendingByID(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*segments.Module](env)

	all, err := m.List(t.Context(), env.DB.Scoped(fixtures.AcmeID), pagination.Params{Page: 1, PageSize: 100}, segments.ListFilter{})
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(all.Items), 2)
	ids := lo.Map(all.Items, func(sg *ent.Segment, _ int) int64 { return sg.ID })
	assert.IsIncreasing(t, ids)

	second, err := m.List(t.Context(), env.DB.Scoped(fixtures.AcmeID), pagination.Params{Page: 2, PageSize: 1}, segments.ListFilter{})
	require.NoError(t, err)
	require.Len(t, second.Items, 1)
	assert.Equal(t, all.Items[1].ID, second.Items[0].ID)
	assert.Equal(t, all.TotalItems, second.TotalPages)

	other, err := m.List(t.Context(), env.DB.Scoped(fixtures.GlobexID), pagination.Params{Page: 1, PageSize: 100}, segments.ListFilter{})
	require.NoError(t, err)
	require.Len(t, other.Items, 1)
	assert.Equal(t, int64(fixtures.SegmentGlobexID), other.Items[0].ID)
}

func TestListSearchesWithinTheSelectedArchiveView(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*segments.Module](env)
	ws := env.DB.Scoped(fixtures.AcmeID)
	first := pagination.Params{Page: 1, PageSize: 1}

	archived, err := m.List(t.Context(), ws, first, segments.ListFilter{Archived: true, Search: "ARCHIVED AUDI"})
	require.NoError(t, err)
	require.Len(t, archived.Items, 1)
	assert.Equal(t, fixtures.SegmentArchivedName, archived.Items[0].Name)
	assert.Equal(t, 1, archived.TotalItems)

	current, err := m.List(t.Context(), ws, first, segments.ListFilter{Search: "ARCHIVED AUDI"})
	require.NoError(t, err)
	assert.Empty(t, current.Items)
}
