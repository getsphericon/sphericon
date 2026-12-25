package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func eventIDs(page *externalapi.EventPage) []externalapi.EntityID {
	return lo.Map(page.Items, func(e externalapi.EventSummary, _ int) externalapi.EntityID { return e.ID })
}

// The list filters as the console's does. A click made by software is out of the page until it is
// asked for, and says what it is.
func TestExternalEventsListFiltersAndLeavesOutMachineEngagementByDefault(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEventsRead)
	ctx := t.Context()

	purchases, err := c.EventsList(ctx, externalapi.EventsListParams{Action: externalapi.NewOptString("purchase")})
	require.NoError(t, err)
	assert.Equal(t, []externalapi.EntityID{
		entityIDString(fixtures.EventPurchaseMatthewID), entityIDString(fixtures.EventPurchaseSophiaID),
		entityIDString(fixtures.EventPurchaseLiamID), entityIDString(fixtures.EventPurchaseBobID),
	}, eventIDs(purchases))

	bobs, err := c.EventsList(ctx, externalapi.EventsListParams{
		Action: externalapi.NewOptString("purchase"), ContactID: externalapi.NewOptEntityID(entityIDString(fixtures.ContactBobID)),
	})
	require.NoError(t, err)
	assert.Equal(t, []externalapi.EntityID{entityIDString(fixtures.EventPurchaseBobID)}, eventIDs(bobs))

	clicks := externalapi.EventsListParams{Action: externalapi.NewOptString(fixtures.EventRuleClickMachineAction)}
	people, err := c.EventsList(ctx, clicks)
	require.NoError(t, err)
	assert.NotContains(t, eventIDs(people), entityIDString(fixtures.EventRuleClickMachineID))
	clicks.IncludeMachine = externalapi.NewOptBool(true)
	all, err := c.EventsList(ctx, clicks)
	require.NoError(t, err)
	machine := lo.FilterMap(all.Items, func(e externalapi.EventSummary, _ int) (externalapi.EntityID, bool) { return e.ID, e.Machine })
	assert.Equal(t, []externalapi.EntityID{entityIDString(fixtures.EventRuleClickMachineID)}, machine)
}

func TestExternalEventsGetReadsTheProperties(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEventsRead)

	got, err := c.EventsGet(t.Context(), externalapi.EventsGetParams{EventID: entityIDString(fixtures.EventPurchaseLiamID)})
	require.NoError(t, err)

	assert.Equal(t, "purchase", got.Action)
	assert.Equal(t, externalapi.NewNilString("liam.python@codebasics.dev"), got.Email)
	assert.True(t, got.Channel.Null, "a customer's own Event has no Channel")
	amount := got.Properties.Value["amount"]
	assert.JSONEq(t, "49", string(amount))
}

func TestExternalEventsGetHidesAnEventOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEventsRead)

	_, err := c.EventsGet(t.Context(), externalapi.EventsGetParams{EventID: entityIDString(fixtures.EventGlobexID)})

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalEventPropertiesListSaysTypesAndCommonValues(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEventsRead)

	got, err := c.EventPropertiesList(t.Context(), externalapi.EventPropertiesListParams{Action: "purchase"})
	require.NoError(t, err)

	assert.Equal(t, &externalapi.EventPropertyList{SampledEvents: 4, Items: []externalapi.EventPropertyResource{
		{
			Key: "amount", Types: []externalapi.EventPropertyType{externalapi.EventPropertyTypeNumber}, Events: 3,
			Examples: []externalapi.EventPropertyResourceExamplesItem{externalapi.NewFloat64EventPropertyResourceExamplesItem(49)},
		},
		{
			Key: "currency", Types: []externalapi.EventPropertyType{externalapi.EventPropertyTypeText}, Events: 3,
			Examples: []externalapi.EventPropertyResourceExamplesItem{externalapi.NewStringEventPropertyResourceExamplesItem("USD")},
		},
	}}, got)
}

// The window is of the time an Event was recorded, its start in and its end out: SxCursor's Event A was
// recorded a day before its Event B.
func TestExternalEventsListKeepsTheEventsRecordedInAWindow(t *testing.T) {
	env := testhelper.Setup(t)
	c := sxCursor(t, env, apitokens.ScopeEventsRead)
	b, err := c.EventsGet(t.Context(), externalapi.EventsGetParams{EventID: entityIDString(fixtures.SxCursorEventBID)})
	require.NoError(t, err)
	recorded := externalapi.NewOptTimestamp(b.CreatedAt)

	from, err := c.EventsList(t.Context(), externalapi.EventsListParams{CreatedAfter: recorded})
	require.NoError(t, err)
	before, err := c.EventsList(t.Context(), externalapi.EventsListParams{CreatedBefore: recorded})
	require.NoError(t, err)

	assert.Equal(t, []externalapi.EntityID{entityIDString(fixtures.SxCursorEventBID)}, eventIDs(from))
	assert.Equal(t, []externalapi.EntityID{entityIDString(fixtures.SxCursorEventAID)}, eventIDs(before))
}
