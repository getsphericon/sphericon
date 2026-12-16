// Package registry assembles the default provider catalog. It is the single
// place that imports every provider impl, so the core messaging package stays
// free of provider dependencies (avoiding an import cycle). Register a new
// provider by adding its Descriptor() here.
package registry

import (
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/inbox"
	"github.com/getsphericon/sphericon/internal/infra/messaging/ses"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smshttp"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smtp"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
)

// New returns a catalog with all built-in providers registered. allowPrivateSMTP lets an
// SMTP config name a private or loopback host and any port; Workspace Integrations are
// customer input, so production passes false (see smtp.NewDescriptor). telegramAPIURL is the
// Bot API base URL every Telegram bot is reached at (SPHERICON_TELEGRAM_BOT_API_URL), and
// twilioAPIURL the REST API base URL every Twilio account is (SPHERICON_TWILIO_API_URL).
// allow is the Instance operator's allowlist for private SMS translator endpoints.
func New(allowPrivateSMTP bool, telegramAPIURL, twilioAPIURL string, allow webhook.Allowlist) *messaging.Catalog {
	return messaging.NewCatalog(
		smtp.NewDescriptor(allowPrivateSMTP),
		ses.Descriptor(),
		inbox.Descriptor(),
		telegram.Descriptor(telegramAPIURL),
		twilio.Descriptor(twilioAPIURL),
		smshttp.Descriptor(webhook.NewClientAllowing(webhook.DeliveryTimeout, allow)),
	)
}

// Default is the catalog for destinations the self-hoster configured (the platform's own
// mail) and for tests: SMTP may reach private hosts, and Telegram and Twilio are their own servers.
func Default() *messaging.Catalog {
	return New(true, telegram.DefaultAPIURL, twilio.DefaultAPIURL, webhook.Allowlist{})
}
