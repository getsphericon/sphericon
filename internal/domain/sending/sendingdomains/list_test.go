package sendingdomains_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestListPagesTheWorkspaceSendingDomainsAscendingByID(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*sendingdomains.Module](env)
	domainID := func(v sendingdomains.View, _ int) int64 { return v.Domain.ID }

	all, err := m.List(t.Context(), env.DB.Scoped(fixtures.AcmeID), pagination.Params{Page: 1, PageSize: 100}, "")
	require.NoError(t, err)
	want, err := env.DB.Scoped(fixtures.AcmeID).SendingDomain().Query().Order(ent.Asc(sendingdomain.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	allIDs := lo.Map(all.Items, domainID)
	require.Equal(t, want, allIDs, "every Sending domain of the Workspace, ascending by id")

	other, err := m.List(t.Context(), env.DB.Scoped(fixtures.GlobexID), pagination.Params{Page: 1, PageSize: 100}, "")
	require.NoError(t, err)
	otherIDs := lo.Map(other.Items, domainID)
	require.Equal(t, []int64{fixtures.SendingDomainGlobexID}, otherIDs)
}
