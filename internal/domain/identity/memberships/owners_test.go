package memberships_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestOwnersAreTheOwnerMembershipsWithTheirUsers(t *testing.T) {
	env := testhelper.Setup(t)

	owners, err := testhelper.Module[*memberships.Module](env).Owners(t.Context(), scoped.New(env.DB, fixtures.InitechID))
	require.NoError(t, err)

	emails := lo.Map(owners, func(m *ent.Membership, _ int) string { return m.Edges.User.Email.String() })
	assert.ElementsMatch(t, []string{fixtures.InitechOwnerOlgaEmail, fixtures.InitechCoOwnerOwenEmail}, emails)
}

func TestOwnersOfListsOwnersAcrossWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)

	owners, err := testhelper.Module[*memberships.Module](env).OwnersOf(t.Context(), fixtures.InitechID, fixtures.AcmeID)
	require.NoError(t, err)

	workspaces := lo.Uniq(lo.Map(owners, func(m *ent.Membership, _ int) int64 { return m.WorkspaceID }))
	assert.ElementsMatch(t, []int64{fixtures.InitechID, fixtures.AcmeID}, workspaces)
}
