package connections_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The frontend reads the whole list, so where each account takes a new sender costs no query of its
// own. Neither Workspace has sent anything in the last 24 hours, which the usage of an account is
// counted from: Krusty holds one account, BcRelay nineteen.
func TestAccountsRunTheSameQueriesForOneConnectionAndMany(t *testing.T) {
	env := testhelper.Setup(t)
	module := testhelper.Module[*connections.Module](env)
	one, many := scoped.New(env.DB, fixtures.KrustyID), scoped.New(env.DB, fixtures.BcRelayID)
	n := testhelper.CountQueries(env)

	oneAccounts, err := module.Accounts(t.Context(), one)
	require.NoError(t, err)
	oneQueries := n.Swap(0)
	manyAccounts, err := module.Accounts(t.Context(), many)
	require.NoError(t, err)
	manyQueries := n.Load()

	id := func(a connections.Account, _ int) int64 { return a.Connection.ID }
	assert.Equal(t, []int64{fixtures.ConnectionKrustyID}, lo.Map(oneAccounts, id))
	assert.Subset(t, lo.Map(manyAccounts, id), []int64{fixtures.ConnectionBcRelayReportsFourID, fixtures.ConnectionBcRelayReportsOneID})
	assert.Positive(t, oneQueries)
	assert.Equal(t, oneQueries, manyQueries)
}
