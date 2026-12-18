package resources

import (
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

// WebhookEventType converts a wire selection to its stored form. An invalid
// selection is passed as empty so the endpoint reports the refusal on its field.
func WebhookEventType(c Inputs, input externalapi.WebhookEventSelectionInput) string {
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

func webhookEventTypesIn(c Inputs, inputs []externalapi.WebhookEventSelectionInput) []string {
	if inputs == nil {
		return nil
	}
	names := make([]string, len(inputs))
	for i := range inputs {
		names[i] = WebhookEventType(c, inputs[i])
	}
	return names
}

func webhookEventTypesPatch(c Inputs, inputs []externalapi.WebhookEventSelectionInput) patch.Field[[]string] {
	return convert.ListPatch(webhookEventTypesIn(c, inputs))
}

func webhookSelections(c Converter, names []string) []externalapi.WebhookEventSelection {
	selections := make([]externalapi.WebhookEventSelection, len(names))
	for i, name := range names {
		s := webhookendpoints.SelectionOf(name)
		switch s.Kind {
		case eventmatcher.SelectionSystem:
			var selected []externalapi.ChannelStateChannel
			for _, channel := range s.Channels {
				selected = append(selected, c.ChannelStateChannelToResource(channel))
			}
			selections[i].OneOf = externalapi.NewSystemEventSelectionWebhookEventSelectionSum(externalapi.SystemEventSelection{
				Kind: externalapi.SystemEventSelectionKindSystem, Action: externalapi.SystemEventAction(s.Action), Channels: selected,
			})
		case eventmatcher.SelectionOperational:
			selections[i].OneOf = externalapi.NewOperationalWebhookSelectionWebhookEventSelectionSum(externalapi.OperationalWebhookSelection{
				Kind: externalapi.OperationalWebhookSelectionKindOperational, Action: externalapi.WebhookOperationalAction(s.Action),
			})
		case eventmatcher.SelectionInstanceActivity:
			selections[i].OneOf = externalapi.NewInstanceActivityWebhookSelectionWebhookEventSelectionSum(externalapi.InstanceActivityWebhookSelection{
				Kind: externalapi.InstanceActivityWebhookSelectionKindInstanceActivity, Action: externalapi.InstanceActivityAction(s.Action),
			})
		default:
			selections[i].OneOf = externalapi.NewCustomerEventSelectionWebhookEventSelectionSum(externalapi.CustomerEventSelection{
				Kind: externalapi.CustomerEventSelectionKindCustomer, Action: s.Action,
			})
		}
	}
	return selections
}
