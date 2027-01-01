package auditlog

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Forwarder wraps the webhook dispatcher so `audit.entry` reaches Webhook endpoints only where the
// Audit log is licensed (ADR 0022): elsewhere nothing is delivered, whatever an endpoint's
// free-form event types list. Customer events pass through untouched.
func Forwarder(next events.WebhookDispatcher, log *Log) events.WebhookDispatcher {
	return forwarder{next: next, log: log}
}

type forwarder struct {
	next events.WebhookDispatcher
	log  *Log
}

func (f forwarder) Dispatch(ctx context.Context, s *scoped.Scoped, d events.WebhookDelivery) error {
	if d.Name == events.NameAuditEntry && !f.log.Licensed() {
		return nil
	}
	return f.next.Dispatch(ctx, s, d)
}
