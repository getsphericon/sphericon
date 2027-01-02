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

// The list filters as the frontend's does. A click made by software is out of the page until it is
// asked for, and says what it is.
func TestExternalEventsListFiltersAndLeavesOutMachineEngagementByDefault(t *testing.T) {
	purchase := externalapi.NewOptString("purchase")
	clicks := externalapi.NewOptString(fixtures.EventRuleClickMachineAction)
	for name, tc := range map[string]struct {
		params  externalapi.EventsListParams
		listed  []int64
		machine []int64
	}{
		"by action": {
			params: externalapi.EventsListParams{Action: purchase},
			listed: []int64{fixtures.EventPurchaseLiamID, fixtures.EventPurchaseSophiaID, fixtures.EventPurchaseMatthewID, fixtures.EventPurchaseBobID},
		},
		"by action and Contact": {
			params: externalapi.EventsListParams{Action: purchase, ContactID: externalapi.NewOptEntityID(entityIDString(fixtures.ContactBobID))},
			listed: []int64{fixtures.EventPurchaseBobID},
		},
		"without the machine's click": {
			params: externalapi.EventsListParams{Action: clicks},
			listed: []int64{fixtures.EventRuleClickBackfillID, fixtures.EventRuleClickAnonymousID, fixtures.EventRuleClickLiamID},
		},
		"with the machine's click": {
			params: externalapi.EventsListParams{Action: clicks, IncludeMachine: externalapi.NewOptBool(true)},
			listed: []int64{
				fixtures.EventRuleClickBackfillID, fixtures.EventRuleClickMachineID, fixtures.EventRuleClickAnonymousID, fixtures.EventRuleClickLiamID,
			},
			machine: []int64{fixtures.EventRuleClickMachineID},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			reader := env.ExternalScoped(t, apitokens.ScopeEventsRead)

			page, err := reader.EventsList(t.Context(), tc.params)

			require.NoError(t, err)
			want := lo.Map(tc.listed, func(id int64, _ int) externalapi.EntityID { return entityIDString(id) })
			assert.Equal(t, want, eventIDs(page))
			machine := lo.FilterMap(page.Items, func(e externalapi.EventSummary, _ int) (externalapi.EntityID, bool) { return e.ID, e.Machine })
			wantMachine := lo.Map(tc.machine, func(id int64, _ int) externalapi.EntityID { return entityIDString(id) })
			assert.Equal(t, wantMachine, machine)
		})
	}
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
	spent := testhelper.JSONValue[int64](t, amount)
	assert.Equal(t, int64(49), spent)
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
