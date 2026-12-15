// Package builtin is the registry of the Inbound adapters built into the binary (ADR 0254): the one
// list a new provider's adapter is added to, beside its constant in
// internal/vocabulary/inboundadapter.
package builtin

import (
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/generic"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/mailgun"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/postmark"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/ses"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/telegram"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/twilio"
)

// Registry is every built-in adapter, over the certificates an SNS signature is checked against.
func Registry(certs inbound.Certificates) *inbound.Registry {
	return inbound.NewRegistry(
		inbound.Bind(ses.New(certs)),
		inbound.Bind(postmark.New()),
		inbound.Bind(mailgun.New()),
		inbound.Bind(twilio.New()),
		inbound.Bind(generic.New()),
		inbound.Bind(telegram.New()),
	)
}
