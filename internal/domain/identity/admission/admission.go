// Package admission admits a request made on a User's own credential to the operation it
// addresses (ADR 0061), in one call a surface makes before the operation runs. For an operation of
// a Workspace it resolves the User's Membership of the Workspace the request names
// (memberships.Module.Scope), then applies the Workspace's Two-factor requirement
// (secondfactors.Module.CheckRequirement); an operation of no Workspace is admitted as it is. So
// the refusals come in one order on every surface: a Workspace that does not exist or of which the
// User is no member, then the Second factor required. A token of the User's own (an Agent connection, a
// Personal token) is admitted the same way to the Membership it names (AdmitMembership). What the
// User's Role allows is the Permissions' to say (memberships.Require), not the admission's.
//
// It holds no client: it composes the identity modules that own the rules.
package admission

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Module admits the requests made on a User's own credential.
type Module struct {
	memberships *memberships.Module
	factors     *secondfactors.Module
}

// New builds the module: memberships resolves the Workspace a request names and factors says
// whether the Workspace's Two-factor requirement withholds the User.
func New(ms *memberships.Module, factors *secondfactors.Module) *Module {
	return &Module{memberships: ms, factors: factors}
}

// Request is a request made on a User's session, as Admit decides it.
type Request struct {
	// User is the User the session is of, as the session loaded it.
	User *ent.User
	// WorkspaceID is the Workspace the operation addresses; 0 for an operation of no Workspace.
	WorkspaceID int64
	// StrongSession is a session that passed a Second factor step or began with a Passkey (ADR
	// 0052): it meets the Two-factor requirement by itself.
	StrongSession bool
	// WhileWithheld is what the operation's contract lets through: the Two-factor requirement
	// withholding the User.
	WhileWithheld bool
	// Actor is who acts, as the surface names them in the Audit entries of the request's acts.
	Actor events.Actor
	// At is when the request is made, the time the Two-factor grace is checked against.
	At time.Time
}

// Admitted is what an admitted request of a Workspace acts through; zero for an operation of no
// Workspace.
type Admitted struct {
	// Scoped is the Workspace's scoped client, acting as the User (memberships.Module.ScopeOf).
	Scoped *ent.Scoped
	// Caller is who acts in the Workspace: the request's actor, the User's Membership of the
	// Workspace (its User and Workspace loaded) and whether the session is strong. The one place a
	// Caller is built (ADR 0052).
	Caller memberships.Caller
}

// Admit admits the request, or refuses it: workspaces.ErrNotFound for a Workspace that does not
// exist or of which the User is no member, then secondfactors.ErrSecondFactorRequired unless the
// request lets it through.
func (m *Module) Admit(ctx context.Context, r Request) (Admitted, error) {
	var admitted Admitted
	if r.WorkspaceID != 0 {
		member, err := m.memberships.Scope(ctx, r.User, r.WorkspaceID)
		if err != nil {
			return Admitted{}, err
		}
		admitted = Admitted{Scoped: member.Scope, Caller: memberships.Caller{Actor: r.Actor, Membership: member.Membership, StrongSession: r.StrongSession}}
	}
	if err := m.admit(ctx, r, admitted.Caller.Membership); err != nil {
		return Admitted{}, err
	}
	return admitted, nil
}

// AdmitMembership admits a request made at the time at on a token of a User's own (an Agent connection,
// or a Personal token) to the Workspace of ms, the Membership the token names, its Workspace
// loaded: refused with secondfactors.ErrSecondFactorRequired, as the User's own session would be.
// A token is never a strong session, and no operation lets it through.
func (m *Module) AdmitMembership(ctx context.Context, ms *ent.Membership, at time.Time) error {
	return m.admit(ctx, Request{At: at}, ms)
}

// admit applies, in the Workspace of ms (nil for an operation of no Workspace), its Two-factor
// requirement, unless r lets it through.
func (m *Module) admit(ctx context.Context, r Request, ms *ent.Membership) error {
	if ms == nil || r.WhileWithheld || r.StrongSession {
		return nil
	}
	return m.factors.CheckRequirement(ctx, ms, r.At)
}
