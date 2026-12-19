// Package builtin is the registry of the Inbound adapters built into the binary (ADR 0254): the one
// list a new provider's adapter is added to, beside its constant in
// internal/vocabulary/inboundadapter.
package builtin

import (
	providerexec "github.com/getsphericon/integrations"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/mailgun"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/postmark"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/ses"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/telegram"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/twilio"
)

// Registry is every built-in adapter, over the certificates an SNS signature is checked against.
func Registry(certs inbound.Certificates, callbacks providerexec.CallbackExecutor) *inbound.Registry {
	sesAdapter := ses.Routed(callbacks)
	if certs != nil {
		sesAdapter = ses.New(certs)
	}
	return inbound.NewRegistry(
		inbound.Bind(sesAdapter),
		inbound.Bind(postmark.Routed(callbacks)),
		inbound.Bind(mailgun.Routed(callbacks)),
		inbound.Bind(telegram.New(callbacks)),
		inbound.Bind(twilio.New(callbacks)),
	)
}
