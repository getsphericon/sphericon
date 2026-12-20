package resources

import (
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
)

// editableSenderSettings uses only the sender fields shared with the save operation.
//
// goverter:context canManage
func editableSenderSettings(c Converter, view integrations.View, canManage bool) siteapi.OptEditableSenderSettings {
	if !canManage || view.Row.DiscardedAt != nil {
		return siteapi.OptEditableSenderSettings{}
	}
	config := view.Config
	if config.Generic != nil {
		// A Built-in provider's sender has no Connection and is edited all the same.
		generic := c.GenericConfigToResource(*config.Generic)
		return siteapi.NewOptEditableSenderSettings(siteapi.EditableSenderSettings{Config: siteapi.EditableSenderConfig{
			OneOf: siteapi.NewEditableGenericSenderSettingsEditableSenderConfigSum(siteapi.EditableGenericSenderSettings{
				Kind: siteapi.EditableGenericSenderSettingsKindGeneric, ProviderId: generic.ProviderId,
				ConnectionId: generic.ConnectionId, Channel: generic.Channel, Values: generic.Values,
			}),
		}})
	}
	if view.Row.ConnectionID == nil {
		return siteapi.OptEditableSenderSettings{}
	}
	connectionID := EntityID(*view.Row.ConnectionID)
	var settings siteapi.EditableSenderConfigSum
	switch {
	case config.SMS != nil:
		c := config.SMS
		settings = siteapi.NewEditableSmsSenderSettingsEditableSenderConfigSum(siteapi.EditableSmsSenderSettings{
			Kind: siteapi.EditableSmsSenderSettingsKindConnectedSms, ConnectionId: connectionID,
			Settings: siteapi.SmsSenderSettings(c.Settings),
		})
	case config.Telegram != nil:
		settings = siteapi.NewEditableTelegramSenderSettingsEditableSenderConfigSum(siteapi.EditableTelegramSenderSettings{
			Kind: siteapi.EditableTelegramSenderSettingsKindConnectedTelegram, ConnectionId: connectionID,
		})
	default:
		return siteapi.OptEditableSenderSettings{}
	}
	return siteapi.NewOptEditableSenderSettings(siteapi.EditableSenderSettings{Config: siteapi.EditableSenderConfig{OneOf: settings}})
}

// senderAttachmentSettings provides initial settings with no implicit choice of Connection.
//
// goverter:context canManage
func senderAttachmentSettings(c Converter, view integrations.View, canManage bool) siteapi.OptSenderAttachmentSettings {
	if !canManage || view.Row.DiscardedAt != nil || view.Row.ConnectionID != nil {
		return siteapi.OptSenderAttachmentSettings{}
	}

	config := view.Config
	var settings siteapi.SenderAttachmentSettingsSum
	switch {
	case config.Generic != nil:
		generic := config.Generic
		settings = siteapi.NewGenericAttachmentSettingsSenderAttachmentSettingsSum(siteapi.GenericAttachmentSettings{
			Kind: siteapi.GenericAttachmentSettingsKindGeneric, ProviderId: string(generic.ProviderID), Channel: c.IntegrationChannelToResource(generic.Channel),
			Values: siteapi.SiteSenderValues(generic.Values),
		})
	case config.Telegram != nil:
		settings = siteapi.NewTelegramAttachmentSettingsSenderAttachmentSettingsSum(siteapi.TelegramAttachmentSettings{
			Kind: siteapi.TelegramAttachmentSettingsKindConnectedTelegram,
		})
	default:
		return siteapi.OptSenderAttachmentSettings{}
	}
	return siteapi.NewOptSenderAttachmentSettings(siteapi.SenderAttachmentSettings{OneOf: settings})
}
