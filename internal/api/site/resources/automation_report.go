package resources

import (
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// automationChannelFigure wraps the converted figures in the union arm for the recorded Channel.
func automationChannelFigure(c Converter, figures automations.ChannelFigures) siteapi.AutomationChannelFigures {
	var sum siteapi.AutomationChannelFiguresSum
	switch figures.Channel {
	case channels.Email:
		sum = siteapi.NewAutomationEmailFiguresAutomationChannelFiguresSum(c.AutomationEmailFiguresToResource(figures))
	case channels.SMS:
		sum = siteapi.NewAutomationSMSFiguresAutomationChannelFiguresSum(c.AutomationSmsFiguresToResource(figures))
	case channels.Telegram:
		sum = siteapi.NewAutomationTelegramFiguresAutomationChannelFiguresSum(c.AutomationTelegramFiguresToResource(figures))
	case channels.WhatsApp:
		sum = siteapi.NewAutomationWhatsAppFiguresAutomationChannelFiguresSum(c.AutomationWhatsAppFiguresToResource(figures))
	}
	return siteapi.AutomationChannelFigures{OneOf: sum}
}

func automationEmailFiguresChannel(channels.Channel) siteapi.AutomationEmailFiguresChannel {
	return siteapi.AutomationEmailFiguresChannelEmail
}

func automationSmsFiguresChannel(channels.Channel) siteapi.AutomationSMSFiguresChannel {
	return siteapi.AutomationSMSFiguresChannelSMS
}

func automationTelegramFiguresChannel(channels.Channel) siteapi.AutomationTelegramFiguresChannel {
	return siteapi.AutomationTelegramFiguresChannelTelegram
}

func automationWhatsAppFiguresChannel(channels.Channel) siteapi.AutomationWhatsAppFiguresChannel {
	return siteapi.AutomationWhatsAppFiguresChannelWhatsapp
}
