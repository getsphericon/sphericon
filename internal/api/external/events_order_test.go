package external_test

import (
	"testing"
	"time"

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

	frontend := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	for name, params := range map[string]siteapi.SiteEventsListParams{
		"the Event log":        {WorkspaceID: workspace, Action: siteapi.NewOptString(fixtures.EventOrderNewestAction)},
		"a Contact's activity": {WorkspaceID: workspace, ContactID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.ContactCarolID))},
	} {
		page, err := frontend.SiteEventsList(ctx, params)
		require.NoError(t, err, name)
		listed := lo.Map(page.Items, func(e siteapi.SiteEventResource, _ int) siteapi.EntityID { return e.ID })
		assert.Equal(t, wantSite, listed, name)
	}
}

// The period of the list is of when an Event happened, its start in and its end out, and the total
// counts what the pages hold (ADR 0374): Carol's Events happened on the first three days of 2026 and
// were recorded on the tenth.
func TestEventsAreKeptInAPeriodByWhenTheyHappened(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	at := func(day, hour int) time.Time { return time.Date(2026, time.January, day, hour, 0, 0, 0, time.UTC) }
	// From the moment of the two noon Events up to that of the newest one.
	happenedFrom, happenedTo := at(2, 12), at(3, 12)
	recordedFrom, recordedTo := at(10, 0), at(11, 0)
	kept := []int64{fixtures.EventOrderNoonSecondID, fixtures.EventOrderNoonFirstID}

	reader := env.ExternalScoped(t, apitokens.ScopeEventsRead)
	listed := func(from, to time.Time, number int32) *externalapi.EventPage {
		page, err := reader.EventsList(ctx, externalapi.EventsListParams{
			Action:         externalapi.NewOptString(fixtures.EventOrderNewestAction),
			OccurredAfter:  externalapi.NewOptTimestamp(externalapi.Timestamp(from)),
			OccurredBefore: externalapi.NewOptTimestamp(externalapi.Timestamp(to)),
			Page:           externalapi.NewOptInt32(number), PageSize: externalapi.NewOptInt32(1),
		})
		require.NoError(t, err)
		return page
	}
	wantExternal := lo.Map(kept, func(id int64, _ int) externalapi.EntityID { return entityIDString(id) })
	wantSite := lo.Map(kept, func(id int64, _ int) siteapi.EntityID { return testhelper.EID[siteapi.EntityID](id) })
	first, second := listed(happenedFrom, happenedTo, 1), listed(happenedFrom, happenedTo, 2)
	paged := append(eventIDs(first), eventIDs(second)...)
	assert.Equal(t, wantExternal, paged)
	assert.EqualValues(t, 2, first.TotalItems)
	assert.EqualValues(t, 2, first.TotalPages)
	recorded := listed(recordedFrom, recordedTo, 1)
	assert.Empty(t, recorded.Items)
	assert.Zero(t, recorded.TotalItems)

	frontend := env.SiteActor(t, fixtures.OwnerJohnEmail)
	inFrontend := func(from, to time.Time) *siteapi.SiteEventsListOK {
		page, err := frontend.SiteEventsList(ctx, siteapi.SiteEventsListParams{
			WorkspaceID:    testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
			Action:         siteapi.NewOptString(fixtures.EventOrderNewestAction),
			OccurredAfter:  siteapi.NewOptTimestamp(siteapi.Timestamp(from)),
			OccurredBefore: siteapi.NewOptTimestamp(siteapi.Timestamp(to)),
		})
		require.NoError(t, err)
		return page
	}
	page := inFrontend(happenedFrom, happenedTo)
	inPage := lo.Map(page.Items, func(e siteapi.SiteEventResource, _ int) siteapi.EntityID { return e.ID })
	assert.Equal(t, wantSite, inPage)
	assert.EqualValues(t, 2, page.TotalItems)
	onRecordingDay := inFrontend(recordedFrom, recordedTo)
	assert.Empty(t, onRecordingDay.Items)
}
