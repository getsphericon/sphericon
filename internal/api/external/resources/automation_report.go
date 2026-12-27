package resources

import (
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// automationChannelFigure wraps the converted figures in the union arm for the recorded Channel.
func automationChannelFigure(c Converter, figures automations.ChannelFigures) externalapi.AutomationChannelFigures {
	var sum externalapi.AutomationChannelFiguresSum
	switch figures.Channel {
	case channels.Email:
		sum = externalapi.NewAutomationEmailFiguresAutomationChannelFiguresSum(c.AutomationEmailFiguresToResource(figures))
	case channels.SMS:
		sum = externalapi.NewAutomationSMSFiguresAutomationChannelFiguresSum(c.AutomationSmsFiguresToResource(figures))
	case channels.Telegram:
		sum = externalapi.NewAutomationTelegramFiguresAutomationChannelFiguresSum(c.AutomationTelegramFiguresToResource(figures))
	case channels.WhatsApp:
		sum = externalapi.NewAutomationWhatsAppFiguresAutomationChannelFiguresSum(c.AutomationWhatsAppFiguresToResource(figures))
	}
	return externalapi.AutomationChannelFigures{OneOf: sum}
}

func automationEmailFiguresChannel(channels.Channel) externalapi.AutomationEmailFiguresChannel {
	return externalapi.AutomationEmailFiguresChannelEmail
}

func automationSmsFiguresChannel(channels.Channel) externalapi.AutomationSMSFiguresChannel {
	return externalapi.AutomationSMSFiguresChannelSMS
}

func automationTelegramFiguresChannel(channels.Channel) externalapi.AutomationTelegramFiguresChannel {
	return externalapi.AutomationTelegramFiguresChannelTelegram
}

func automationWhatsAppFiguresChannel(channels.Channel) externalapi.AutomationWhatsAppFiguresChannel {
	return externalapi.AutomationWhatsAppFiguresChannelWhatsapp
}
