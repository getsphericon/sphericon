package resources

import (
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// analyticsChannel wraps a Channel's row in the union arm for the Channel.
func analyticsChannel(c Converter, row *analyticsreport.ChannelResults) externalapi.AnalyticsChannel {
	var sum externalapi.AnalyticsChannelSum
	switch row.Channel {
	case channels.Email:
		sum = externalapi.NewAnalyticsEmailRowAnalyticsChannelSum(c.AnalyticsEmailRowToResource(*row))
	case channels.SMS:
		sum = externalapi.NewAnalyticsSMSRowAnalyticsChannelSum(c.AnalyticsSMSRowToResource(*row))
	case channels.Telegram:
		sum = externalapi.NewAnalyticsTelegramRowAnalyticsChannelSum(c.AnalyticsTelegramRowToResource(*row))
	case channels.WhatsApp:
		sum = externalapi.NewAnalyticsWhatsAppRowAnalyticsChannelSum(c.AnalyticsWhatsAppRowToResource(*row))
	}
	return externalapi.AnalyticsChannel{OneOf: sum}
}

func analyticsEmailChannel(channels.Channel) externalapi.AnalyticsEmailRowChannel {
	return externalapi.AnalyticsEmailRowChannelEmail
}

func analyticsSMSChannel(channels.Channel) externalapi.AnalyticsSMSRowChannel {
	return externalapi.AnalyticsSMSRowChannelSMS
}

func analyticsTelegramChannel(channels.Channel) externalapi.AnalyticsTelegramRowChannel {
	return externalapi.AnalyticsTelegramRowChannelTelegram
}

func analyticsWhatsAppChannel(channels.Channel) externalapi.AnalyticsWhatsAppRowChannel {
	return externalapi.AnalyticsWhatsAppRowChannelWhatsapp
}
