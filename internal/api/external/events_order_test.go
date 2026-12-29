package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Events are listed by when they happened, the newest first, and by id among those of one
// moment, on the external API, in the Event log and in a Contact's activity (ADR 0342).
func TestEventsAreListedByWhenTheyHappened(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	want := []int64{fixtures.EventOrderNewestID, fixtures.EventOrderNoonSecondID, fixtures.EventOrderNoonFirstID, fixtures.EventOrderOldestID}
	wantExternal := lo.Map(want, func(id int64, _ int) externalapi.EntityID { return entityIDString(id) })
	wantSite := lo.Map(want, func(id int64, _ int) siteapi.EntityID { return testhelper.EID[siteapi.EntityID](id) })
	action := externalapi.NewOptString(fixtures.EventOrderNewestAction)

	reader := env.ExternalScoped(t, apitokens.ScopeEventsRead)
	whole, err := reader.EventsList(ctx, externalapi.EventsListParams{Action: action})
	require.NoError(t, err)
	assert.Equal(t, wantExternal, eventIDs(whole))

	// The same order, page by page.
	paged := lo.Map([]int32{1, 2, 3, 4}, func(number int32, _ int) externalapi.EntityID {
		page, err := reader.EventsList(ctx, externalapi.EventsListParams{
			Action: action, Page: externalapi.NewOptInt32(number), PageSize: externalapi.NewOptInt32(1),
		})
		require.NoError(t, err)
		return eventIDs(page)[0]
	})
	assert.Equal(t, wantExternal, paged)

	console := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	for name, params := range map[string]siteapi.SiteEventsListParams{
		"the Event log":        {WorkspaceID: workspace, Action: siteapi.NewOptString(fixtures.EventOrderNewestAction)},
		"a Contact's activity": {WorkspaceID: workspace, ContactID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.ContactCarolID))},
	} {
		page, err := console.SiteEventsList(ctx, params)
		require.NoError(t, err, name)
		listed := lo.Map(page.Items, func(e siteapi.SiteEventResource, _ int) siteapi.EntityID { return e.ID })
		assert.Equal(t, wantSite, listed, name)
	}
}
