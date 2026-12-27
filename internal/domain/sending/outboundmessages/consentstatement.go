package outboundmessages

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// ErrConsentStatementRequired refuses to arm marketing email (Schedule or Send of an email
// Broadcast, Publish of an Automation with an email send step) while the Workspace must state that
// its list consented and has not (workspaces.ConsentAsked.Required, ADR 0268). It is checked where
// ErrPostalAddressRequired is, never at send time; a Transactional send and a Test send need no
// statement.
var ErrConsentStatementRequired = validation.Conflict("outbound: the workspace has not stated that its list consented", i18n.ErrorsConsentStatementRequired).Coded(validation.CodeConsentStatementRequired)

// ConsentStatementRequired reports whether the Workspace ws must state that its list consented
// before its marketing email is armed: the one rule (workspaces.ConsentAsked.Required) every caller
// that arms or reports marketing email asks.
func (m *WorkspacePolicy) ConsentStatementRequired(ws *ent.Workspace) bool {
	return m.consentAsked.Required(ws)
}

// ConsentStatementRequiredWithoutConfirmedOptIn reports whether turning confirmed opt-in off makes
// the Consent statement required of ws (workspaces.ConsentAsked.RequiredWithoutConfirmedOptIn):
// the switch asks for it in the same request.
func (m *WorkspacePolicy) ConsentStatementRequiredWithoutConfirmedOptIn(ws *ent.Workspace) bool {
	return m.consentAsked.RequiredWithoutConfirmedOptIn(ws)
}

// StatesConsentOnSwitchOff decides the Consent statement of a request that turns confirmed opt-in
// off on ws (ADR 0268): whether the request must write it (turning the policy off makes it
// required), and ErrConsentStatementRequired when it must and the request (stated) does not give
// it. A request that states it where nothing is asked states nothing.
func (m *WorkspacePolicy) StatesConsentOnSwitchOff(ws *ent.Workspace, stated bool) (states bool, err error) {
	if !m.ConsentStatementRequiredWithoutConfirmedOptIn(ws) {
		return false, nil
	}
	if !stated {
		return false, ErrConsentStatementRequired
	}
	return true, nil
}

// ConsentStatementMissing reports whether the Workspace ws, whose scope s is, has an email
// Integration and must still state that its list consented (ConsentStatementRequired): its
// marketing email cannot be armed until a person states it (ADR 0268). A Workspace that sends no
// email is asked for nothing, as for the postal address.
func (m *WorkspacePolicy) ConsentStatementMissing(ctx context.Context, s *ent.Scoped, ws *ent.Workspace) (bool, error) {
	if !m.ConsentStatementRequired(ws) {
		return false, nil
	}
	return integrations.NewRoutes().HasOn(ctx, s, channels.Email)
}

// RequireConsentStatement refuses to arm marketing email on ch while the Workspace of s must state
// that its list consented and has not (ErrConsentStatementRequired). Only email is asked: the other
// Channels are never refused.
func (m *WorkspacePolicy) RequireConsentStatement(ctx context.Context, s *ent.Scoped, ch channels.Channel) error {
	switch ch {
	case channels.Email:
		ws, err := s.Workspace(ctx)
		if err != nil {
			return err
		}
		if m.ConsentStatementRequired(ws) {
			return ErrConsentStatementRequired
		}
	case channels.SMS, channels.WhatsApp, channels.Telegram: // The statement is about marketing email.
	}
	return nil
}

// RecordMarketingArmedIn applies the SaaS policy (ADR 0281) after the caller successfully arms
// marketing on ch. The consent check runs separately, including when opt-in waives the statement.
func (m *WorkspacePolicy) RecordMarketingArmedIn(ctx context.Context, l *ent.WorkspaceLocked, ch channels.Channel) error {
	if !m.lockTwoFactorOnMarketingArming {
		return nil
	}
	switch ch {
	case channels.Email:
		return m.workspaces.ArmMarketingEmailIn(ctx, l)
	case channels.SMS, channels.WhatsApp, channels.Telegram:
	}
	return nil
}
