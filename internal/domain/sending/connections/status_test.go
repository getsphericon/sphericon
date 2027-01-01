package connections_test

import (
	"fmt"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The facts of a status are read once for the whole list: it costs the same number of queries for
// one Connection and for twenty.
func TestAccountsRunsTheSameQueriesForOneConnectionAndTwenty(t *testing.T) {
	env := testhelper.Setup(t)
	accounts := testhelper.Module[*connections.Module](env)
	s := scoped.New(env.DB, fixtures.UnheldID)
	queries := testhelper.CountQueries(env)

	one, err := accounts.Accounts(t.Context(), s)
	require.NoError(t, err)
	require.Equal(t, []string{"Unheld store"}, accountNames(one))
	oneQueries := queries.Load()

	names := append(make([]string, 0, 20), "Unheld store")
	for i := range 19 {
		names = append(names, fmt.Sprintf("Account %d", i))
		// test writes: the number of Connections is what is under test.
		_, err := accounts.Create(t.Context(), s, connections.CreateInput{
			Name: names[len(names)-1], ProviderID: "vonage",
			Authorization: providercatalog.Fields{Secrets: map[string]string{"apiKey": fmt.Sprintf("key-%d", i), "apiSecret": "example-secret"}},
		})
		require.NoError(t, err)
	}
	queries.Store(0)
	twenty, err := accounts.Accounts(t.Context(), s)
	require.NoError(t, err)
	require.ElementsMatch(t, names, accountNames(twenty))

	assert.Positive(t, oneQueries)
	assert.Equal(t, oneQueries, queries.Load())
}

func accountNames(accounts []connections.Account) []string {
	return lo.Map(accounts, func(a connections.Account, _ int) string { return a.Connection.Name })
}
