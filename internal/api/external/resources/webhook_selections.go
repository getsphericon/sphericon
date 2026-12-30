package resources

import (
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

// errUnreadableSelection marks a stored selection no contract member names.
var errUnreadableSelection = errors.New("the selection is unreadable")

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

func webhookSelections(c Converter, endpoint *ent.WebhookEndpoint) ([]externalapi.WebhookEventSelection, error) {
	selections := make([]externalapi.WebhookEventSelection, len(endpoint.EventTypes))
	for i, name := range endpoint.EventTypes {
		sel, err := webhookSelection(c, webhookendpoints.SelectionOf(name))
		if err != nil {
			return nil, fmt.Errorf("stored webhook event type %q: %w", name, err)
		}
		selections[i].OneOf = sel
	}
	return selections, nil
}

// webhookSelection is a stored selection by its kind. One that cannot be read, a Channel that does
// not exist or an action outside its contract enum, is refused: reading it as another kind would
// have a client that saves it back subscribe to an event it never chose.
func webhookSelection(c Converter, s webhookendpoints.Selection) (externalapi.WebhookEventSelectionSum, error) {
	if s.Unreadable() {
		return externalapi.WebhookEventSelectionSum{}, errUnreadableSelection
	}
	switch s.Kind {
	case eventmatcher.SelectionSystem:
		action, ok := convert.ParseEnum[externalapi.SystemEventAction](s.Action)
		if !ok {
			return externalapi.WebhookEventSelectionSum{}, errUnreadableSelection
		}
		var selected []externalapi.ChannelStateChannel
		for _, channel := range s.Channels {
			selected = append(selected, c.ChannelStateChannelToResource(channel))
		}
		return externalapi.NewSystemEventSelectionWebhookEventSelectionSum(externalapi.SystemEventSelection{
			Kind: externalapi.SystemEventSelectionKindSystem, Action: action, Channels: selected,
		}), nil
	case eventmatcher.SelectionOperational:
		action, ok := convert.ParseEnum[externalapi.WebhookOperationalAction](s.Action)
		if !ok {
			return externalapi.WebhookEventSelectionSum{}, errUnreadableSelection
		}
		return externalapi.NewOperationalWebhookSelectionWebhookEventSelectionSum(externalapi.OperationalWebhookSelection{
			Kind: externalapi.OperationalWebhookSelectionKindOperational, Action: action,
		}), nil
	case eventmatcher.SelectionInstanceActivity:
		action, ok := convert.ParseEnum[externalapi.InstanceActivityAction](s.Action)
		if !ok {
			return externalapi.WebhookEventSelectionSum{}, errUnreadableSelection
		}
		return externalapi.NewInstanceActivityWebhookSelectionWebhookEventSelectionSum(externalapi.InstanceActivityWebhookSelection{
			Kind: externalapi.InstanceActivityWebhookSelectionKindInstanceActivity, Action: action,
		}), nil
	case eventmatcher.SelectionCustomer:
		return externalapi.NewCustomerEventSelectionWebhookEventSelectionSum(externalapi.CustomerEventSelection{
			Kind: externalapi.CustomerEventSelectionKindCustomer, Action: s.Action,
		}), nil
	}
	return externalapi.WebhookEventSelectionSum{}, errUnreadableSelection
}
