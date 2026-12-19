package memberships

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// Caller is the member who acts in a Workspace, as the Admission decides it (ADR 0052): the actor
// the Audit entries of their acts name, their Membership of the Workspace with its User and
// Workspace loaded, and whether their session is strong. It lives here, the lowest identity module
// that holds a Membership, so every module that asks who acts takes this one type; only the
// Admission builds it (the ast-grep rule caller-is-built-by-the-admission).
type Caller struct {
	Actor events.Actor
	// Membership is the caller's Membership of the Workspace, its User and Workspace loaded.
	Membership *ent.Membership
	// StrongSession is a session that passed a Second factor step or began with a Passkey (ADR
	// 0052): it meets the Two-factor requirement by itself, so it has no grace to count down.
	StrongSession bool
}

// Role is the caller's Role in the Workspace.
func (c Caller) Role() memberrole.Role { return c.Membership.Role }

// User is the caller's User, loaded with their Membership.
func (c Caller) User() *ent.User { return c.Membership.Edges.User }
