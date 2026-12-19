package resources

import (
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
)

// editableSenderSettings uses only the sender fields shared with the save operation.
//
// goverter:context canManage
func editableSenderSettings(view integrations.View, canManage bool) siteapi.OptEditableSenderSettings {
	if !canManage || view.Row.DiscardedAt != nil {
		return siteapi.OptEditableSenderSettings{}
	}
	config := view.Config
	if config.Generic != nil {
		// A Built-in provider's sender has no Connection and is edited all the same.
		generic := genericConfigResource(*config.Generic)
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
	case config.SMTP != nil:
		c := config.SMTP
		settings = siteapi.NewEditableSmtpSenderSettingsEditableSenderConfigSum(siteapi.EditableSmtpSenderSettings{
			Kind: siteapi.EditableSmtpSenderSettingsKindConnectedSmtp, ConnectionId: connectionID,
			From: siteapi.EmailAddress(c.From), FromName: c.FromName,
		})
	case config.SES != nil:
		c := config.SES
		settings = siteapi.NewEditableSesSenderSettingsEditableSenderConfigSum(siteapi.EditableSesSenderSettings{
			Kind: siteapi.EditableSesSenderSettingsKindConnectedSes, ConnectionId: connectionID,
			From: siteapi.EmailAddress(c.From), FromName: c.FromName, ConfigurationSet: siteapi.SiteSesConfigurationSet(c.ConfigurationSet),
		})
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
func senderAttachmentSettings(view integrations.View, canManage bool) siteapi.OptSenderAttachmentSettings {
	if !canManage || view.Row.DiscardedAt != nil || view.Row.ConnectionID != nil {
		return siteapi.OptSenderAttachmentSettings{}
	}

	config := view.Config
	var settings siteapi.SenderAttachmentSettingsSum
	switch {
	case config.SMTP != nil:
		c := config.SMTP
		settings = siteapi.NewSmtpAttachmentSettingsSenderAttachmentSettingsSum(siteapi.SmtpAttachmentSettings{
			Kind: siteapi.SmtpAttachmentSettingsKindConnectedSmtp, From: siteapi.EmailAddress(c.From), FromName: c.FromName,
		})
	case config.SES != nil:
		c := config.SES
		settings = siteapi.NewSesAttachmentSettingsSenderAttachmentSettingsSum(siteapi.SesAttachmentSettings{
			Kind: siteapi.SesAttachmentSettingsKindConnectedSes, From: siteapi.EmailAddress(c.From), FromName: c.FromName,
			ConfigurationSet: siteapi.SiteSesConfigurationSet(c.ConfigurationSet),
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

// genericConfigResource is a generic sender as the console reads it.
func genericConfigResource(cfg integrations.RedactedGeneric) siteapi.SiteGenericConfig {
	out := siteapi.SiteGenericConfig{
		Kind: siteapi.SiteGenericConfigKindGeneric, ProviderId: string(cfg.ProviderID),
		Channel: siteapi.IntegrationChannel(cfg.Channel), Values: siteapi.SiteSenderValues(cfg.Values), Address: cfg.Address,
	}
	if cfg.ConnectionID != nil {
		out.ConnectionId = siteapi.NewOptEntityId(EntityID(*cfg.ConnectionID))
	}
	return out
}
