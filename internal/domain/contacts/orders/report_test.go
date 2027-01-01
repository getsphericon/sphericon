package orders_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

// reportedLine is a line as a service without SKUs reports it, its numbers in the form a report keeps
// them in (money.Canonical).
func reportedLine(productID, variant, name string) map[string]string {
	return map[string]string{
		string(conditiontree.LineKeyProductID): productID, string(conditiontree.LineKeyVariant): variant,
		string(conditiontree.LineKeyName): name, string(conditiontree.LineKeySku): "",
		string(conditiontree.LineKeyQuantity): "1e0", string(conditiontree.LineKeyPrice): "5e0",
	}
}

// A line that moved up takes no name from the line that stood at its place before.
func TestAReportedLineTakesNamesOnlyFromTheSameProduct(t *testing.T) {
	env := testhelper.Setup(t)
	module := testhelper.Module[*orders.Module](env)
	origin := orderorigin.Origin{System: "woocommerce", Store: "store.example.com"}
	reported, err := module.Reported(t.Context(), scoped.New(env.DB, fixtures.CappedID), origin, "lines-1")
	require.NoError(t, err)
	at := time.Date(2026, time.January, 1, 10, 0, 0, 0, time.UTC)
	removed, staying := reportedLine("product-a", "variant-1", "Stapler"), reportedLine("product-c", "", "Folder")
	require.NoError(t, reported.Keep(t.Context(), orders.Purchase{Currency: "USD", Total: "10", Lines: []map[string]string{removed, staying}}, orders.KeepInput{UpdatedAt: at, CompletedAt: at}))

	correction, err := reported.Correct(t.Context(), orders.Purchase{
		Currency: "USD", Total: "5", Lines: []map[string]string{reportedLine("product-c", "", "Folder")},
	}, at.Add(time.Hour))

	require.NoError(t, err)
	assert.Equal(t, []map[string]string{staying}, correction.Purchase.Lines)
}
