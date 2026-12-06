package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// acmeEventActions is how many distinct actions Acme's fixture Events log.
const acmeEventActions int32 = 46

// A page of the distinct actions holds the ones at its place in the ascending order.
func TestExternalEventActionsListPagesTheActionsAscending(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEventsRead)
	ctx := t.Context()

	all, err := c.EventActionsList(ctx, externalapi.EventActionsListParams{PageSize: externalapi.NewOptInt32(100)})
	require.NoError(t, err)
	want, err := env.DB.Scoped(fixtures.AcmeID).Event().Query().Order(ent.Asc(event.FieldAction)).GroupBy(event.FieldAction).Strings(ctx)
	require.NoError(t, err)
	allActions := lo.Map(all.Items, func(a externalapi.EventActionResource, _ int) string { return a.Action })
	require.Equal(t, want, allActions)
	require.Equal(t, acmeEventActions, all.TotalItems, "the total counts every action of the fixtures")

	second, err := c.EventActionsList(ctx, externalapi.EventActionsListParams{
		Page: externalapi.NewOptInt32(2), PageSize: externalapi.NewOptInt32(1),
	})
	require.NoError(t, err)
	secondActions := lo.Map(second.Items, func(a externalapi.EventActionResource, _ int) string { return a.Action })
	assert.Equal(t, []string{want[1]}, secondActions)
	assert.Equal(t, acmeEventActions, second.TotalItems)
	assert.Equal(t, acmeEventActions, second.TotalPages)

	last, err := c.EventActionsList(ctx, externalapi.EventActionsListParams{
		Page: externalapi.NewOptInt32(acmeEventActions), PageSize: externalapi.NewOptInt32(1),
	})
	require.NoError(t, err)
	lastActions := lo.Map(last.Items, func(a externalapi.EventActionResource, _ int) string { return a.Action })
	assert.Equal(t, []string{lo.LastOrEmpty(want)}, lastActions, "the total counts every action: its page of one holds the last")
}

// A page past the end is an empty page that still reports the true totals.
func TestExternalEventActionsListPageBeyondTheTotal(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEventsRead)
	ctx := t.Context()

	res, err := c.EventActionsList(ctx, externalapi.EventActionsListParams{Page: externalapi.NewOptInt32(500)})
	require.NoError(t, err)
	beyond := res
	assert.Empty(t, beyond.Items)
	assert.Equal(t, acmeEventActions, beyond.TotalItems)
	assert.EqualValues(t, 500, beyond.Page)
}
