package warehousefeeds

import (
	"slices"
	"strings"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitstart"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// viewColumns are the columns of the table of Events that every view shows as they are. `machine` is not
// among them: a view of opens or clicks has none left, and no other action has the mark in the column.
var viewColumns = []string{"id", "occurred_at", "contact_id", "broadcast_id", "automation_id", "channel"}

// viewsOf are the views the database has over the table: for the table of Events one for each System event,
// with its properties as columns, and for that of ad spend the one that names the campaigns. Every load names them,
// so that an adapter changes a view whose action has gained a property.
func viewsOf(table warehousefeedstate.Table) []*v1.WarehouseView {
	switch table {
	case warehousefeedstate.Events:
		return lo.Map(systemevent.Actions, func(action string, _ int) *v1.WarehouseView { return viewOf(action) })
	case warehousefeedstate.AdSpend:
		return []*v1.WarehouseView{campaignSpend()}
	case warehousefeedstate.Contacts, warehousefeedstate.Tags, warehousefeedstate.Orders, warehousefeedstate.OrderMovements,
		warehousefeedstate.Broadcasts, warehousefeedstate.Automations:
	}
	return nil
}

// campaignSpend is the ad spend with the campaign that the app's report counts each row for (adcampaign.Campaigns.Of):
// that of its id, or of the one id that the Workspace's spend gives with its name, or else the name. The id of one
// campaign may read as the name of another, and campaign_has_id tells the two apart.
func campaignSpend() *v1.WarehouseView {
	return &v1.WarehouseView{
		Name:    "campaign_spend",
		Columns: []string{"id", "day", "origin", "account_id", "campaign_id", "campaign_name", "currency", "spend", "impressions", "clicks"},
		Subject: &v1.WarehouseViewSubject{
			Name: "campaign", KnownById: "campaign_has_id", IdColumn: "campaign_id", NameColumn: "campaign_name",
		},
	}
}

// viewOf is the view of one action, `message_clicked` for message.clicked. A view of opens or clicks leaves
// out Machine engagement, as the app's own figures do (events.HumanOnly).
func viewOf(action string) *v1.WarehouseView {
	view := &v1.WarehouseView{
		Name: strings.ReplaceAll(action, ".", "_"), Action: action,
		WithoutMachine: events.IsEngagement(action), Columns: viewColumns,
	}
	for _, property := range systemevent.PropertiesOf(action) {
		name := lo.SnakeCase(property.Key)
		// What sent the message and the Channel are typed columns already. The mark of a machine says
		// nothing in a view that leaves such rows out, and that of a captured message in none: no table has
		// such an Event (eventRows).
		if slices.Contains(viewColumns, name) || property.ContactAddress || property.Key == events.CapturedProperty ||
			(view.GetWithoutMachine() && property.Key == events.MachineProperty) {
			continue
		}
		view.Properties = append(view.Properties, &v1.WarehouseViewProperty{
			Name: name, Type: viewType(property.Type), Path: []string{property.Key},
			// The Event keeps the value as it came, and the app reads it so (visitstart.Entry.Filled).
			WithoutPlaceholder: action == systemevent.VisitStarted && visitstart.IsCampaign(property.Key),
		})
	}
	return view
}

func viewType(property systemevent.PropertyType) v1.WarehouseType {
	switch property {
	case systemevent.PropertyInteger:
		return v1.WarehouseType_WAREHOUSE_TYPE_INTEGER
	case systemevent.PropertyNumber:
		return v1.WarehouseType_WAREHOUSE_TYPE_NUMBER
	case systemevent.PropertyBoolean:
		return v1.WarehouseType_WAREHOUSE_TYPE_BOOLEAN
	case systemevent.PropertyObjects:
		return v1.WarehouseType_WAREHOUSE_TYPE_JSON_LIST
	case systemevent.PropertyText:
	}
	return v1.WarehouseType_WAREHOUSE_TYPE_TEXT
}
