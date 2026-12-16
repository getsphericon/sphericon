package outboundmessages

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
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
func (m *Module) ConsentStatementRequired(ws *ent.Workspace) bool {
	return m.consentAsked.Required(ws)
}

// RequireConsentStatement refuses to arm marketing email on ch while the Workspace of s must state
// that its list consented and has not (ErrConsentStatementRequired). Only email is asked: the other
// Channels are never refused.
func (m *Module) RequireConsentStatement(ctx context.Context, s *ent.Scoped, ch channels.Channel) error {
	switch ch {
	case channels.Email:
		ws, err := s.Workspace(ctx)
		if err != nil {
			return err
		}
		if m.ConsentStatementRequired(ws) {
			return ErrConsentStatementRequired
		}
	case channels.SMS, channels.Telegram: // The statement is about marketing email.
	}
	return nil
}
