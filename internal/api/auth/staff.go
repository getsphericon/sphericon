package auth

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
)

var staffSessionKey = struct{ name string }{"staffSession"}

// AuthenticateStaff verifies a raw Staff member session token (staffmembers.Sessions.Verify)
// and returns ctx carrying its Staff member, read back with StaffMember: what the security
// handler of every /ui-staff surface does.
func AuthenticateStaff(ctx context.Context, sessions *staffmembers.Sessions, raw string) (context.Context, error) {
	session, err := sessions.Verify(ctx, raw)
	if err != nil {
		return ctx, err
	}
	return context.WithValue(ctx, staffSessionKey, session), nil
}

// StaffMember is the Staff member an authenticated /ui-staff request belongs to: the actor, read
// from the context (ADR 0111).
func StaffMember(ctx context.Context) *ent.StaffMember {
	if session := StaffSession(ctx); session != nil {
		return session.Member
	}
	return nil
}

// StaffSession is the authenticated session of the request, including its TOTP confirmation.
func StaffSession(ctx context.Context) *staffmembers.AuthenticatedSession {
	session, _ := ctx.Value(staffSessionKey).(*staffmembers.AuthenticatedSession)
	return session
}
