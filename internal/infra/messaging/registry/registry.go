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

// New builds the sender catalog over the executor.
func New(executor providerexec.Executor) *messaging.Catalog {
	return messaging.NewCatalog(
		messaging.GenericEmailDescriptor(executor),
		inbox.Descriptor(),
		telegram.Descriptor(executor),
		smsroute.Descriptor(),
		whatsapproute.Descriptor(),
	)
}
