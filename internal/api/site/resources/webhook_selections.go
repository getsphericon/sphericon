package resources

import (
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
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
func WebhookEventType(input siteapi.WebhookEventSelectionInput) string {
	if system, ok := input.OneOf.GetSystemWebhookSelectionInput(); ok {
		selected := make([]channels.Channel, 0, len(system.Channels))
		for _, channel := range system.Channels {
			selected = append(selected, channelIn(channel))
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

func webhookEventTypesIn(inputs []siteapi.WebhookEventSelectionInput) []string {
	if inputs == nil {
		return nil
	}
	names := make([]string, len(inputs))
	for i := range inputs {
		names[i] = WebhookEventType(inputs[i])
	}
	return names
}

func webhookEventTypesPatch(inputs []siteapi.WebhookEventSelectionInput) patch.Field[[]string] {
	return convert.ListPatch(webhookEventTypesIn(inputs))
}

func webhookSelections(endpoint *ent.WebhookEndpoint) ([]siteapi.WebhookEventSelection, error) {
	selections := make([]siteapi.WebhookEventSelection, len(endpoint.EventTypes))
	for i, name := range endpoint.EventTypes {
		sel, err := webhookSelection(webhookendpoints.SelectionOf(name))
		if err != nil {
			return nil, fmt.Errorf("stored webhook event type %q: %w", name, err)
		}
		selections[i].OneOf = sel
	}
	return selections, nil
}

// channelStateChannelOut names a Channel by its contract's enum. It is hand-written because the
// callers sit outside the converters, and a plain conversion between the enums is refused
// (internal/goverterenum); a Channel with no member of the contract's enum gives "".
func channelStateChannelOut(channel channels.Channel) siteapi.ChannelStateChannel {
	switch channel {
	case channels.Email:
		return siteapi.ChannelStateChannelEmail
	case channels.SMS:
		return siteapi.ChannelStateChannelSMS
	case channels.Telegram:
		return siteapi.ChannelStateChannelTelegram
	}
	return ""
}

// channelIn is the Channel a contract's enum member names, for the same reason; a member the
// Channels do not have gives "".
func channelIn(channel siteapi.ChannelStateChannel) channels.Channel {
	switch channel {
	case siteapi.ChannelStateChannelEmail:
		return channels.Email
	case siteapi.ChannelStateChannelSMS:
		return channels.SMS
	case siteapi.ChannelStateChannelTelegram:
		return channels.Telegram
	}
	return ""
}

// webhookSelection is a stored selection by its kind. One that cannot be read, a Channel that does
// not exist or an action outside its contract enum, is refused: reading it as another kind would
// have a client that saves it back subscribe to an event it never chose.
func webhookSelection(s webhookendpoints.Selection) (siteapi.WebhookEventSelectionSum, error) {
	if s.Unreadable() {
		return siteapi.WebhookEventSelectionSum{}, errUnreadableSelection
	}
	switch s.Kind {
	case eventmatcher.SelectionSystem:
		action, ok := convert.ParseEnum[siteapi.SystemEventAction](s.Action)
		if !ok {
			return siteapi.WebhookEventSelectionSum{}, errUnreadableSelection
		}
		var selected []siteapi.ChannelStateChannel
		for _, channel := range s.Channels {
			selected = append(selected, channelStateChannelOut(channel))
		}
		return siteapi.NewSystemEventSelectionWebhookEventSelectionSum(siteapi.SystemEventSelection{
			Kind: siteapi.SystemEventSelectionKindSystem, Action: action, Channels: selected,
		}), nil
	case eventmatcher.SelectionOperational:
		action, ok := convert.ParseEnum[siteapi.WebhookOperationalAction](s.Action)
		if !ok {
			return siteapi.WebhookEventSelectionSum{}, errUnreadableSelection
		}
		return siteapi.NewOperationalWebhookSelectionWebhookEventSelectionSum(siteapi.OperationalWebhookSelection{
			Kind: siteapi.OperationalWebhookSelectionKindOperational, Action: action,
		}), nil
	case eventmatcher.SelectionInstanceActivity:
		action, ok := convert.ParseEnum[siteapi.InstanceActivityAction](s.Action)
		if !ok {
			return siteapi.WebhookEventSelectionSum{}, errUnreadableSelection
		}
		return siteapi.NewInstanceActivityWebhookSelectionWebhookEventSelectionSum(siteapi.InstanceActivityWebhookSelection{
			Kind: siteapi.InstanceActivityWebhookSelectionKindInstanceActivity, Action: action,
		}), nil
	case eventmatcher.SelectionCustomer:
		return siteapi.NewCustomerEventSelectionWebhookEventSelectionSum(siteapi.CustomerEventSelection{
			Kind: siteapi.CustomerEventSelectionKindCustomer, Action: s.Action,
		}), nil
	}
	return siteapi.WebhookEventSelectionSum{}, errUnreadableSelection
}
