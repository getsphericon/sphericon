package eventlogpage_test

import (
	"sort"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/eventlogpage"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

var firstPage = pagination.Params{Page: 1, PageSize: 100}

func logIDs(rows []*ent.Event) []int64 {
	return lo.Map(rows, func(row *ent.Event, _ int) int64 { return row.ID })
}

func TestListLogFiltersByActionAndOrdersNewestFirstByID(t *testing.T) {
	env := testhelper.Setup(t)

	p, err := eventlogpage.ListLog(t.Context(), env.DB.Scoped(fixtures.AcmeID), eventlogpage.LogFilter{Action: "purchase"}, firstPage)
	require.NoError(t, err)
	ids := logIDs(p.Items)
	assert.Equal(t, []int64{fixtures.EventPurchaseMatthewID, fixtures.EventPurchaseSophiaID, fixtures.EventPurchaseLiamID, fixtures.EventPurchaseBobID}, ids,
		"Acme's four purchases, the highest id first")
	for _, e := range p.Items {
		assert.Equal(t, "purchase", e.Action)
	}
}

func TestListLogOrdersByIDWhereCreatedAtDisagrees(t *testing.T) {
	env := testhelper.Setup(t)

	p, err := eventlogpage.ListLog(t.Context(), env.DB.Scoped(fixtures.AcmeID), eventlogpage.LogFilter{Action: fixtures.EventOrderLowerIDAction}, firstPage)
	require.NoError(t, err)
	require.Equal(t, []int64{fixtures.EventOrderHigherIDID, fixtures.EventOrderLowerIDID}, logIDs(p.Items))
	assert.True(t, p.Items[0].CreatedAt.Before(p.Items[1].CreatedAt), "the higher id was created earlier")
}

func TestListLogFiltersByContactID(t *testing.T) {
	env := testhelper.Setup(t)
	cid := int64(fixtures.ContactAliceID)

	p, err := eventlogpage.ListLog(t.Context(), env.DB.Scoped(fixtures.AcmeID), eventlogpage.LogFilter{ContactID: &cid}, firstPage)
	require.NoError(t, err)
	require.NotEmpty(t, p.Items)
	for _, e := range p.Items {
		assert.Equal(t, &cid, e.ContactID)
	}
}

func TestListLogPagesAndStaysInTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	all, err := eventlogpage.ListLog(ctx, env.DB.Scoped(fixtures.AcmeID), eventlogpage.LogFilter{}, firstPage)
	require.NoError(t, err)
	for _, e := range all.Items {
		assert.Equal(t, int64(fixtures.AcmeID), e.WorkspaceID)
	}

	p, err := eventlogpage.ListLog(ctx, env.DB.Scoped(fixtures.AcmeID), eventlogpage.LogFilter{}, pagination.Params{Page: 2, PageSize: 2})
	require.NoError(t, err)
	expected := logIDs(all.Items[2:4])
	actual := logIDs(p.Items)
	assert.Equal(t, expected, actual)
	assert.Equal(t, all.TotalItems, p.TotalItems)
}

func TestDistinctActionsAreDistinctSortedAndWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// The fixtures hold many page_view Events: the action is listed once.
	got, err := eventlogpage.DistinctActions(ctx, env.DB.Scoped(fixtures.AcmeID))
	require.NoError(t, err)
	assert.True(t, sort.StringsAreSorted(got))
	assert.Contains(t, got, "purchase")
	assert.NotContains(t, got, fixtures.EventGlobexAction)
	pageViews := lo.Filter(got, func(a string, _ int) bool { return a == "page_view" })
	assert.Equal(t, []string{"page_view"}, pageViews)

	other, err := eventlogpage.DistinctActions(ctx, env.DB.Scoped(fixtures.GlobexID))
	require.NoError(t, err)
	assert.Equal(t, []string{fixtures.EventGlobexAction}, other)
}
