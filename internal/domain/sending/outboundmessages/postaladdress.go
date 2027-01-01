package outboundmessages

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// ErrPostalAddressRequired refuses to arm marketing email (Schedule or Send of an email Broadcast,
// Publish of an Automation with an email send step) while the Workspace has no postal address,
// which the footer of every marketing email carries (ADR 0156). It is checked where the send is
// armed, never at send time, so nothing stops halfway through a send; a Transactional send and a
// Test send need no address.
var ErrPostalAddressRequired = validation.Conflict("outbound: the workspace has no postal address", i18n.ErrorsPostalAddressRequired).Coded(validation.CodePostalAddressRequired)

// RequirePostalAddress refuses to arm marketing email on ch while the Workspace of s has no postal
// address (ErrPostalAddressRequired). Only email carries the address: the other Channels are never
// refused.
func (m *Module) RequirePostalAddress(ctx context.Context, s *scoped.Scoped, ch channels.Channel) error {
	switch ch {
	case channels.Email:
		ws, err := s.Workspace(ctx)
		if err != nil {
			return err
		}
		if !workspaces.HasPostalAddress(ws) {
			return ErrPostalAddressRequired
		}
	case channels.SMS, channels.WhatsApp, channels.Telegram: // These messages have no postal address footer.
	}
	return nil
}

// PostalAddressMissing reports whether the Workspace ws, whose scope s is, has an email Integration
// and no postal address: its marketing email cannot be armed until a person sets one (ADR 0156). A
// Workspace that sends no email needs none.
func (m *Module) PostalAddressMissing(ctx context.Context, s *scoped.Scoped, ws *ent.Workspace) (bool, error) {
	if workspaces.HasPostalAddress(ws) {
		return false, nil
	}
	return integrations.NewRoutes().HasOn(ctx, s, channels.Email)
}

// Armable refuses to arm marketing sends of content through the Integration integrationID (nil: the
// Channel's default) that could not go out, with the first refusal of ArmingChecks.
func (m *Module) Armable(ctx context.Context, l *scoped.WorkspaceLocked, content Content, integrationID *int64) error {
	for _, check := range m.ArmingChecks(ctx, l, ArmingChecksInput{Content: content, IntegrationID: integrationID}) {
		if err := check(); err != nil {
			return err
		}
	}
	return nil
}

// ArmingChecksInput is what ArmingChecks checks: the Content, the Integration it is sent through
// (nil: the Channel's default) and Between, the checks of a caller's own rule that sit between the
// route and the From.
type ArmingChecksInput struct {
	Content       Content
	IntegrationID *int64
	Between       []func() error
}

// checks are what refuses to arm marketing sends of content through the Integration
// integrationID (nil: the Channel's default) that could not go out, in the order Armable meets
// them: email while the Workspace has no postal address for its footer (RequirePostalAddress, ADR
// 0156) or no Consent statement where one is required (RequireConsentStatement, ADR 0268), a Send
// route that cannot send (Route.Armable), and a From on no verified Sending domain
// (domaincheck.RequireFrom, *domaincheck.UnverifiedFromError, ADR 0233). Which checks arm a send is sending's rule,
// written once here; a caller that gathers every refusal (a Broadcast's review) runs them one by
// one, and one that stops at the first calls Armable. What each message says is its content's to
// check (Content.CheckWritten). A caller whose own rule sits between the route and the From passes
// it as in.Between, and it runs there.
func (m *Module) checks(ctx context.Context, s *scoped.Scoped, in ArmingChecksInput, check func(emailaddress.Address, string) error) []func() error {
	var route Route
	ch := in.Content.Channel()
	checks := make([]func() error, 0, 4+len(in.Between))
	checks = append(checks,
		func() error { return m.RequirePostalAddress(ctx, s, ch) },
		func() error { return m.RequireConsentStatement(ctx, s, ch) },
		func() error {
			var err error
			route, err = m.Route(ctx, s, ch, in.IntegrationID)
			if err != nil {
				return err
			}
			return route.Armable()
		},
	)
	checks = append(checks, in.Between...)
	return append(checks, func() error { return route.checkFrom(in.Content, check) })
}
