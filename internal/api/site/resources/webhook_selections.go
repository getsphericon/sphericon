package resources

import (
	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

// WebhookEventType converts a wire selection to its stored form. An invalid
// selection is passed as empty so the endpoint reports the refusal on its field.
func WebhookEventType(c Inputs, input siteapi.WebhookEventSelectionInput) string {
	if system, ok := input.OneOf.GetSystemWebhookSelectionInput(); ok {
		selected := make([]channels.Channel, 0, len(system.Channels))
		for _, channel := range system.Channels {
			selected = append(selected, c.ChannelStateChannelIn(channel))
		}
		return (webhookendpoints.Selection{Kind: eventmatcher.SelectionSystem, Action: string(system.Action), Channels: selected}).EventType()
	}
	if customer, ok := input.OneOf.GetCustomerWebhookSelectionInput(); ok {
		return (webhookendpoints.Selection{Kind: eventmatcher.SelectionCustomer, Action: customer.Action}).EventType()
	}
	if operational, ok := input.OneOf.GetOperationalWebhookSelectionInput(); ok {
		return (webhookendpoints.Selection{Kind: eventmatcher.SelectionOperational, Action: string(operational.Action)}).EventType()
	}
	if activity, ok := input.OneOf.GetInstanceActivityWebhookSelectionInput(); ok {
		return (webhookendpoints.Selection{Kind: eventmatcher.SelectionInstanceActivity, Action: string(activity.Action)}).EventType()
	}
	return ""
}

func webhookEventTypesIn(c Inputs, inputs []siteapi.WebhookEventSelectionInput) []string {
	if inputs == nil {
		return nil
	}
	names := make([]string, len(inputs))
	for i := range inputs {
		names[i] = WebhookEventType(c, inputs[i])
	}
	return names
}

func webhookEventTypesPatch(c Inputs, inputs []siteapi.WebhookEventSelectionInput) patch.Field[[]string] {
	return convert.ListPatch(webhookEventTypesIn(c, inputs))
}

func webhookSelections(c Converter, endpoint *ent.WebhookEndpoint) []siteapi.WebhookEventSelection {
	selections := make([]siteapi.WebhookEventSelection, len(endpoint.EventTypes))
	for i, name := range endpoint.EventTypes {
		s := webhookendpoints.SelectionOf(name)
		switch s.Kind {
		case eventmatcher.SelectionSystem:
			var selected []siteapi.ChannelStateChannel
			for _, channel := range s.Channels {
				selected = append(selected, c.ChannelStateChannelToResource(channel))
			}
			selections[i].OneOf = siteapi.NewSystemEventSelectionWebhookEventSelectionSum(siteapi.SystemEventSelection{
				Kind: siteapi.SystemEventSelectionKindSystem, Action: siteapi.SystemEventAction(s.Action), Channels: selected,
			})
		case eventmatcher.SelectionOperational:
			selections[i].OneOf = siteapi.NewOperationalWebhookSelectionWebhookEventSelectionSum(siteapi.OperationalWebhookSelection{
				Kind: siteapi.OperationalWebhookSelectionKindOperational, Action: siteapi.WebhookOperationalAction(s.Action),
			})
		case eventmatcher.SelectionInstanceActivity:
			selections[i].OneOf = siteapi.NewInstanceActivityWebhookSelectionWebhookEventSelectionSum(siteapi.InstanceActivityWebhookSelection{
				Kind: siteapi.InstanceActivityWebhookSelectionKindInstanceActivity, Action: siteapi.InstanceActivityAction(s.Action),
			})
		default:
			selections[i].OneOf = siteapi.NewCustomerEventSelectionWebhookEventSelectionSum(siteapi.CustomerEventSelection{
				Kind: siteapi.CustomerEventSelectionKindCustomer, Action: s.Action,
			})
		}
	}
	return selections
}
