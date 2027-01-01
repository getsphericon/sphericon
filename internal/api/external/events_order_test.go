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

// orderedEvents are the fixture Events of Carol, the newest first and by id among those of one moment.
var orderedEvents = []int64{fixtures.EventOrderNewestID, fixtures.EventOrderNoonSecondID, fixtures.EventOrderNoonFirstID, fixtures.EventOrderOldestID}

// The Events are listed by when they happened, the newest first, and by id among those of one
// moment, on the external API, in the Event log and in a Contact's activity (ADR 0342).
func TestEventsAreListedByWhenTheyHappened(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeEventsRead)
	params := externalapi.EventsListParams{Action: externalapi.NewOptString(fixtures.EventOrderNewestAction)}

	page, err := reader.EventsList(t.Context(), params)

	require.NoError(t, err)
	want := lo.Map(orderedEvents, func(id int64, _ int) externalapi.EntityID { return entityIDString(id) })
	assert.Equal(t, want, eventIDs(page))
}

// The same order, page by page.
func TestEventsAreListedByWhenTheyHappenedAPageAtATime(t *testing.T) {
	for name, tc := range map[string]struct {
		page int32
		id   int64
	}{
		"first":  {1, fixtures.EventOrderNewestID},
		"second": {2, fixtures.EventOrderNoonSecondID},
		"third":  {3, fixtures.EventOrderNoonFirstID},
		"fourth": {4, fixtures.EventOrderOldestID},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			reader := env.ExternalScoped(t, apitokens.ScopeEventsRead)
			params := externalapi.EventsListParams{
				Action: externalapi.NewOptString(fixtures.EventOrderNewestAction),
				Page:   externalapi.NewOptInt32(tc.page), PageSize: externalapi.NewOptInt32(1),
			}

			page, err := reader.EventsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, []externalapi.EntityID{entityIDString(tc.id)}, eventIDs(page))
		})
	}
}

func TestEventsOfTheFrontendAreListedByWhenTheyHappened(t *testing.T) {
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	for name, params := range map[string]siteapi.SiteEventsListParams{
		"the Event log":        {WorkspaceID: workspace, Action: siteapi.NewOptString(fixtures.EventOrderNewestAction)},
		"a Contact's activity": {WorkspaceID: workspace, ContactID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.ContactCarolID))},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)

			page, err := john.SiteEventsList(t.Context(), params)

			require.NoError(t, err)
			listed := lo.Map(page.Items, func(e siteapi.SiteEventResource, _ int) siteapi.EntityID { return e.ID })
			want := lo.Map(orderedEvents, func(id int64, _ int) siteapi.EntityID { return testhelper.EID[siteapi.EntityID](id) })
			assert.Equal(t, want, listed)
		})
	}
}

// The periods of the test below: Carol's Events happened on the first three days of 2026 and were
// recorded on the tenth. The happened one runs from the moment of the two noon Events up to that of the
// newest.
var (
	happenedFrom = time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC)
	happenedTo   = time.Date(2026, time.January, 3, 12, 0, 0, 0, time.UTC)
	recordedFrom = time.Date(2026, time.January, 10, 0, 0, 0, 0, time.UTC)
	recordedTo   = time.Date(2026, time.January, 11, 0, 0, 0, 0, time.UTC)
)

// The period of the list is of when an Event happened, its start in and its end out, and the total
// counts what the pages hold (ADR 0374).
func TestEventsAreKeptInAPeriodByWhenTheyHappened(t *testing.T) {
	for name, tc := range map[string]struct {
		from, to     time.Time
		page         int32
		kept         []int64
		total, pages int32
	}{
		"first page":        {happenedFrom, happenedTo, 1, []int64{fixtures.EventOrderNoonSecondID}, 2, 2},
		"second page":       {happenedFrom, happenedTo, 2, []int64{fixtures.EventOrderNoonFirstID}, 2, 2},
		"the recording day": {recordedFrom, recordedTo, 1, []int64{}, 0, 0},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			reader := env.ExternalScoped(t, apitokens.ScopeEventsRead)
			params := externalapi.EventsListParams{
				Action:         externalapi.NewOptString(fixtures.EventOrderNewestAction),
				OccurredAfter:  externalapi.NewOptTimestamp(externalapi.Timestamp(tc.from)),
				OccurredBefore: externalapi.NewOptTimestamp(externalapi.Timestamp(tc.to)),
				Page:           externalapi.NewOptInt32(tc.page), PageSize: externalapi.NewOptInt32(1),
			}

			page, err := reader.EventsList(t.Context(), params)

			require.NoError(t, err)
			want := lo.Map(tc.kept, func(id int64, _ int) externalapi.EntityID { return entityIDString(id) })
			assert.Equal(t, want, eventIDs(page))
			assert.Equal(t, tc.total, page.TotalItems)
			assert.Equal(t, tc.pages, page.TotalPages)
		})
	}
}

func TestEventsOfTheFrontendAreKeptInAPeriodByWhenTheyHappened(t *testing.T) {
	for name, tc := range map[string]struct {
		from, to time.Time
		kept     []int64
		total    int32
	}{
		"when they happened": {happenedFrom, happenedTo, []int64{fixtures.EventOrderNoonSecondID, fixtures.EventOrderNoonFirstID}, 2},
		"the recording day":  {recordedFrom, recordedTo, []int64{}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteEventsListParams{
				WorkspaceID:    testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
				Action:         siteapi.NewOptString(fixtures.EventOrderNewestAction),
				OccurredAfter:  siteapi.NewOptTimestamp(siteapi.Timestamp(tc.from)),
				OccurredBefore: siteapi.NewOptTimestamp(siteapi.Timestamp(tc.to)),
			}

			page, err := john.SiteEventsList(t.Context(), params)

			require.NoError(t, err)
			listed := lo.Map(page.Items, func(e siteapi.SiteEventResource, _ int) siteapi.EntityID { return e.ID })
			want := lo.Map(tc.kept, func(id int64, _ int) siteapi.EntityID { return testhelper.EID[siteapi.EntityID](id) })
			assert.Equal(t, want, listed)
			assert.Equal(t, tc.total, page.TotalItems)
		})
	}
}
