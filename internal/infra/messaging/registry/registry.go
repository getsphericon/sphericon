// Package registry assembles the app's generic senders and its local Test inbox.
package registry

import (
	providerexec "github.com/getsphericon/integrations"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/inbox"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smsroute"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram"
	"github.com/getsphericon/sphericon/internal/infra/messaging/whatsapproute"
)

// New builds the sender catalog over the selected executors.
func New(telegramExecutor providerexec.TelegramExecutor, emailExecutor providerexec.EmailExecutor) *messaging.Catalog {
	return messaging.NewCatalog(
		messaging.GenericEmailDescriptor(emailExecutor),
		inbox.Descriptor(),
		telegram.Descriptor(telegramExecutor),
		smsroute.Descriptor(),
		whatsapproute.Descriptor(),
	)
}
