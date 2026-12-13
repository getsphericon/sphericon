package staffmembers

import (
	"context"
	"net/http"

	"github.com/golang-jwt/jwt/v5"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
)

// ReconfirmTOTP spends a code against the same replay and attempt limits as sign-in. Only
// the authenticated session receives the new confirmation; its original expiry stays in force.
func (m *Module) ReconfirmTOTP(ctx context.Context, session *AuthenticatedSession, code string) (*http.Cookie, error) {
	if session == nil || !Enrolled(session.Member) || !m.now().Before(session.claims.ExpiresAt.Time) {
		return nil, ErrUnauthorized
	}
	op := session.Member
	pending := login.Pending[*ent.StaffMember]{
		Principal: op, Address: op.Email.String(), Binding: binding(op),
	}
	if _, err := m.login.ConfirmSecondFactor(ctx, pending, code); err != nil {
		return nil, err
	}
	now := m.now()
	claims := session.claims
	claims.TOTPConfirmedAt = jwt.NewNumericDate(now)
	return m.sessions.sign(claims, now)
}
