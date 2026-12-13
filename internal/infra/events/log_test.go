package events_test

import (
	"sort"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"entgo.io/ent/dialect/sql"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

var firstPage = pagination.Params{Page: 1, PageSize: 100}

func logIDs(rows []*ent.Event) []int64 {
	return lo.Map(rows, func(row *ent.Event, _ int) int64 { return row.ID })
}

func TestListLogFiltersByActionAndOrdersNewestFirst(t *testing.T) {
	env := testhelper.Setup(t)

	p, err := events.ListLog(t.Context(), env.DB.Scoped(fixtures.AcmeID), events.LogFilter{Action: "purchase"}, firstPage)
	require.NoError(t, err)
	expected := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.AcmeID), event.Action("purchase")).Order(event.ByCreatedAt(sql.OrderDesc()), event.ByID(sql.OrderDesc())).IDsX(t.Context())
	ids := logIDs(p.Items)
	require.NotEmpty(t, expected)
	assert.Equal(t, expected, ids)
	assert.Equal(t, 4, p.TotalItems, "purchases by Bob, Liam, Sophia and Matthew")
	for _, e := range p.Items {
		assert.Equal(t, "purchase", e.Action)
	}
	created := lo.Map(p.Items, func(e *ent.Event, _ int) time.Time { return e.CreatedAt })
	assert.True(t, sort.SliceIsSorted(created, func(i, j int) bool { return created[i].After(created[j]) }), "newest first")
}

func TestListLogBreaksCreatedAtTiesByIDDescending(t *testing.T) {
	env := testhelper.Setup(t)

	p, err := events.ListLog(t.Context(), env.DB.Scoped(fixtures.AcmeID), events.LogFilter{Action: "tie_probe"}, firstPage)
	require.NoError(t, err)
	ids := logIDs(p.Items)
	assert.Equal(t, []int64{fixtures.EventTieSecondID, fixtures.EventTieFirstID}, ids)
}

func TestListLogFiltersByContactID(t *testing.T) {
	env := testhelper.Setup(t)
	cid := int64(fixtures.ContactAliceID)

	p, err := events.ListLog(t.Context(), env.DB.Scoped(fixtures.AcmeID), events.LogFilter{ContactID: &cid}, firstPage)
	require.NoError(t, err)
	require.NotEmpty(t, p.Items)
	for _, e := range p.Items {
		assert.Equal(t, &cid, e.ContactID)
	}
}

func TestListLogFiltersByEmailCaseInsensitively(t *testing.T) {
	env := testhelper.Setup(t)

	p, err := events.ListLog(t.Context(), env.DB.Scoped(fixtures.AcmeID), events.LogFilter{Email: "ALICE@Example.com"}, firstPage)
	require.NoError(t, err)
	require.NotEmpty(t, p.Items)
	for _, e := range p.Items {
		require.NotNil(t, e.Email)
		assert.Equal(t, fixtures.ContactAliceEmail, *e.Email)
	}
}

func TestListLogPagesAndStaysInTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	all, err := events.ListLog(ctx, env.DB.Scoped(fixtures.AcmeID), events.LogFilter{}, firstPage)
	require.NoError(t, err)
	for _, e := range all.Items {
		assert.Equal(t, int64(fixtures.AcmeID), e.WorkspaceID)
	}

	p, err := events.ListLog(ctx, env.DB.Scoped(fixtures.AcmeID), events.LogFilter{}, pagination.Params{Page: 2, PageSize: 2})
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
	got, err := events.DistinctActions(ctx, env.DB.Scoped(fixtures.AcmeID))
	require.NoError(t, err)
	assert.True(t, sort.StringsAreSorted(got))
	assert.Contains(t, got, "purchase")
	assert.NotContains(t, got, fixtures.EventGlobexAction)
	pageViews := lo.Filter(got, func(a string, _ int) bool { return a == "page_view" })
	assert.Equal(t, []string{"page_view"}, pageViews)

	other, err := events.DistinctActions(ctx, env.DB.Scoped(fixtures.GlobexID))
	require.NoError(t, err)
	assert.Equal(t, []string{fixtures.EventGlobexAction}, other)
}
