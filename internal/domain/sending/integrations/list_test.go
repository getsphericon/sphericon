package integrations_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestListPagesTheWorkspaceIntegrationsAscendingByID(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*integrations.Module](env)
	s := scoped.New(env.DB, fixtures.AcmeID)
	viewID := func(v integrations.View, _ int) int64 { return v.Row.ID }

	first, err := m.List(t.Context(), s, pagination.Params{Page: 1, PageSize: 1})
	require.NoError(t, err)
	firstIDs := lo.Map(first.Items, viewID)
	require.Equal(t, []int64{fixtures.IntegrationAcmeDefaultID}, firstIDs)
	assert.Equal(t, first.TotalItems, first.TotalPages, "one Integration a page")

	second, err := m.List(t.Context(), s, pagination.Params{Page: 2, PageSize: 1})
	require.NoError(t, err)
	secondIDs := lo.Map(second.Items, viewID)
	require.Equal(t, []int64{fixtures.IntegrationAcmeSesID}, secondIDs)

	var pages [][]int64
	for page := 1; page <= first.TotalPages; page++ {
		p, err := m.List(t.Context(), s, pagination.Params{Page: page, PageSize: 1})
		require.NoError(t, err)
		pages = append(pages, lo.Map(p.Items, viewID))
	}
	ids, err := s.Integration().Query().Order(ent.Asc(integration.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	wantPages := lo.Chunk(ids, 1)
	assert.Equal(t, wantPages, pages, "a page for each Integration of the Workspace, ascending by id")
}
