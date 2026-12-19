package outboundmessages

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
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
func (m *Module) RequirePostalAddress(ctx context.Context, s *ent.Scoped, ch channels.Channel) error {
	switch ch {
	case channels.Email:
		ws, err := s.Workspace(ctx)
		if err != nil {
			return err
		}
		if !workspaces.HasPostalAddress(ws) {
			return ErrPostalAddressRequired
		}
	case channels.SMS, channels.Telegram: // These messages have no postal address footer.
	}
	return nil
}

// PostalAddressMissing reports whether the Workspace ws, whose scope s is, has an email Integration
// and no postal address: its marketing email cannot be armed until a person sets one (ADR 0156). A
// Workspace that sends no email needs none.
func (m *Module) PostalAddressMissing(ctx context.Context, s *ent.Scoped, ws *ent.Workspace) (bool, error) {
	if workspaces.HasPostalAddress(ws) {
		return false, nil
	}
	return integrations.NewRoutes().HasOn(ctx, s, channels.Email)
}

// Armable refuses to arm marketing sends of content through the Integration integrationID (nil: the
// Channel's default) that could not go out, with the first refusal of ArmingChecks.
func (m *Module) Armable(ctx context.Context, s *ent.Scoped, content Content, integrationID *int64) error {
	for _, check := range m.ArmingChecks(ctx, s, ArmingChecksInput{Content: content, IntegrationID: integrationID}) {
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

// ChannelArmingChecksInput is what ChannelArmingChecks checks: the Channel, the Integration and the
// caller's own checks, as ArmingChecksInput.
type ChannelArmingChecksInput struct {
	Channel       channels.Channel
	IntegrationID *int64
	Between       []func() error
}

// ArmingChecks are what refuses to arm marketing sends of content through the Integration
// integrationID (nil: the Channel's default) that could not go out, in the order Armable meets
// them: email while the Workspace has no postal address for its footer (RequirePostalAddress, ADR
// 0156) or no Consent statement where one is required (RequireConsentStatement, ADR 0268), a Send
// route that cannot send (Route.Armable), and a From on no verified Sending domain
// (RequireVerifiedFrom, *UnverifiedFromError, ADR 0233). Which checks arm a send is sending's rule,
// written once here; a caller that gathers every refusal (a Broadcast's review) runs them one by
// one, and one that stops at the first calls Armable. What each message says is its content's to
// check (Content.CheckWritten). A caller whose own rule sits between the route and the From passes
// it as in.Between, and it runs there.
func (m *Module) ArmingChecks(ctx context.Context, s *ent.Scoped, in ArmingChecksInput) []func() error {
	checks := m.ChannelArmingChecks(ctx, s, ChannelArmingChecksInput{Channel: in.Content.Channel(), IntegrationID: in.IntegrationID, Between: in.Between})
	return append(checks, func() error { return m.RequireVerifiedFrom(ctx, s, in.Content, in.IntegrationID) })
}

// ChannelArmingChecks are the checks of ArmingChecks that need the Channel and the Integration
// alone, before the From's: for a caller whose content cannot be read, so that its refusal comes
// where the From's check would have been.
func (m *Module) ChannelArmingChecks(ctx context.Context, s *ent.Scoped, in ChannelArmingChecksInput) []func() error {
	ch, integrationID := in.Channel, in.IntegrationID
	checks := make([]func() error, 0, 3+len(in.Between))
	checks = append(checks,
		func() error { return m.RequirePostalAddress(ctx, s, ch) },
		func() error { return m.RequireConsentStatement(ctx, s, ch) },
		func() error {
			route, err := m.Route(ctx, s, ch, integrationID)
			if err != nil {
				return err
			}
			return route.Armable()
		},
	)
	return append(checks, in.Between...)
}
