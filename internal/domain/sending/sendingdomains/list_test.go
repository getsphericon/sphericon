package sendingdomains_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestListPagesTheWorkspaceSendingDomainsAscendingByID(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*sendingdomains.Module](env)
	domainID := func(v sendingdomains.View, _ int) int64 { return v.Domain.ID }

	all, err := m.List(t.Context(), scoped.New(env.DB, fixtures.AcmeID), pagination.Params{Page: 1, PageSize: 100}, sendingdomains.ListFilter{})
	require.NoError(t, err)
	allIDs := lo.Map(all.Items, domainID)
	named := []int64{fixtures.SendingDomainVerifiedID, fixtures.SendingDomainUnverifiedID, fixtures.SendingDomainCodebasicsID,
		fixtures.SendingDomainLaunchID, fixtures.SendingDomainLostID}
	listedNamed := lo.Filter(allIDs, func(id int64, _ int) bool { return lo.Contains(named, id) })
	require.Equal(t, named, listedNamed, "the Workspace's Sending domains, ascending by id")
	assert.IsIncreasing(t, allIDs)

	other, err := m.List(t.Context(), scoped.New(env.DB, fixtures.GlobexID), pagination.Params{Page: 1, PageSize: 100}, sendingdomains.ListFilter{})
	require.NoError(t, err)
	otherIDs := lo.Map(other.Items, domainID)
	require.Contains(t, otherIDs, int64(fixtures.SendingDomainGlobexID))
	require.Empty(t, lo.Intersect(otherIDs, allIDs), "each Workspace lists its own Sending domains")
}
