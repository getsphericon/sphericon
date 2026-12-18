// Package registry assembles the default provider catalog. It is the single
// place that imports every provider impl, so the core messaging package stays
// free of provider dependencies (avoiding an import cycle). Register a new
// provider by adding its Descriptor() here.
package registry

import (
	providerexec "github.com/getsphericon/integrations"
	sharedses "github.com/getsphericon/integrations/providers/ses"
	transport "github.com/getsphericon/integrations/providers/smtp"
	sharedtwilio "github.com/getsphericon/integrations/providers/twilio"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/inbox"
	"github.com/getsphericon/sphericon/internal/infra/messaging/ses"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smtp"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio"
	"github.com/getsphericon/sphericon/internal/infra/messaging/vonagesms"
)

// New returns a catalog with all built-in providers registered. allowPrivateSMTP lets an
// SMTP config name a private or loopback host and any port; Workspace Integrations are
// customer input, so production requires the operator to opt in.
func New(allowPrivateSMTP bool, smsExecutor providerexec.Executor, telegramExecutor providerexec.TelegramExecutor, emailExecutor providerexec.EmailExecutor) *messaging.Catalog {
	return messaging.NewCatalog(
		smtp.RoutedDescriptor(allowPrivateSMTP, emailExecutor),
		ses.RoutedDescriptor(emailExecutor),
		inbox.Descriptor(),
		telegram.Descriptor(telegramExecutor),
		twilio.Descriptor(smsExecutor),
		vonagesms.Descriptor(),
	)
}

// Default is the catalog for destinations the self-hoster configured (the platform's own
// mail) and for tests: SMTP may reach private hosts, and Telegram and Twilio are their own servers.
func Default() *messaging.Catalog {
	embedded := providerexec.NewRegistry()
	if err := embedded.Register(transport.New(transport.Connection{}, true)); err != nil {
		panic(err)
	}
	if err := embedded.Register(sharedses.New(nil)); err != nil {
		panic(err)
	}
	if err := embedded.Register(sharedtwilio.New(nil, "")); err != nil {
		panic(err)
	}
	return New(true, embedded, telegram.Embedded("", nil), embedded)
}
