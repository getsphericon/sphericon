package integrations

import (
	"time"

	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
)

// EmailProvider reads quota, standing and envelope settings from an email Integration's provider.
type EmailProvider struct {
	cipher          *secrets.Cipher
	resolver        *messaging.Resolver
	connections     *connections.Module
	providerCatalog *providercatalog.Module
	senders         *Module
	now             func() time.Time
}

// NewEmailProvider builds the provider reads. Quota observations are dated by now.
func NewEmailProvider(cipher *secrets.Cipher, resolver *messaging.Resolver, accounts *connections.Module, providerCatalog *providercatalog.Module, senders *Module, now func() time.Time) *EmailProvider {
	return &EmailProvider{cipher: cipher, resolver: resolver, connections: accounts, providerCatalog: providerCatalog, senders: senders, now: now}
}
