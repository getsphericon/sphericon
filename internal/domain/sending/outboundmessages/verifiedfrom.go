package outboundmessages

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains/domaincheck"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// ArmingChecks checks a write under the same lock as a removal (ADR 0140).
func (m *Module) ArmingChecks(ctx context.Context, l *scoped.WorkspaceLocked, in ArmingChecksInput) []func() error {
	return m.checks(ctx, l.Scope(), in, func(from emailaddress.Address, name string) error {
		return domaincheck.New().RequireFrom(ctx, l, from, name)
	})
}

// ReviewChecks previews the same refusals without taking a write lock.
func (m *Module) ReviewChecks(ctx context.Context, s *scoped.Scoped, in ArmingChecksInput) []func() error {
	return m.checks(ctx, s, in, func(from emailaddress.Address, name string) error {
		return domaincheck.New().ReviewFrom(ctx, s, from, name)
	})
}

// checkFrom uses the same effective address as emailAdapter.prepare. A held
// route has no sender, and a Test inbox never delivers outside.
func (r Route) checkFrom(content Content, check func(emailaddress.Address, string) error) error {
	adapter, ok := r.Sender.(emailAdapter)
	if !ok || !adapter.DeliversOutside() {
		return nil
	}
	email, err := emailContentOf(content)
	if err != nil {
		return err
	}
	from, _ := messaging.EffectiveFrom(adapter.sender, email.FromEmail, email.FromName)
	return check(from, r.Integration.Name)
}
