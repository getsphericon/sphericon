package outboundmessages

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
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
	return hasEmailIntegration(ctx, s)
}

// hasEmailIntegration reports whether the Workspace of s has an email Integration: the Workspaces
// whose marketing email Needs attention reports for what arming it still lacks.
func hasEmailIntegration(ctx context.Context, s *ent.Scoped) (bool, error) {
	return s.Integration().Query().Where(integration.ChannelEQ(channels.Email)).Exist(ctx)
}

// Armable refuses to arm marketing sends on the Channel ch through the Integration integrationID
// (nil: the Channel's default) that could not go out: email while the Workspace has no postal
// address for its footer (RequirePostalAddress, ADR 0156) or no Consent statement where one is
// required (RequireConsentStatement, ADR 0268), or a Send route that cannot send
// (Route.Armable). What each message says is its content's to check (Content.CheckWritten).
func (m *Module) Armable(ctx context.Context, s *ent.Scoped, ch channels.Channel, integrationID *int64) error {
	if err := m.RequirePostalAddress(ctx, s, ch); err != nil {
		return err
	}
	if err := m.RequireConsentStatement(ctx, s, ch); err != nil {
		return err
	}
	return m.RequireSendableRoute(ctx, s, ch, integrationID)
}

// RequireSendableRoute refuses a Send route on ch through the Integration integrationID (nil: the
// Channel's default) that cannot send (Route.Armable), the half of Armable that is neither the
// postal address nor the Consent statement.
func (m *Module) RequireSendableRoute(ctx context.Context, s *ent.Scoped, ch channels.Channel, integrationID *int64) error {
	route, err := m.Route(ctx, s, ch, integrationID)
	if err != nil {
		return err
	}
	return route.Armable()
}
