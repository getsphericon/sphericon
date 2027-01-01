package users

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/joindomain"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/joindomains"
	"github.com/getsphericon/sphericon/internal/domain/identity/joinlinks"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupswitch"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/signinjoin"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// Joining admits Users to Workspaces by verified domain or by link and checks whether a
// provider Sign-in may create a User. It also holds the owners a Pending sign-up asks whether the
// Join link or the Invitation it began from still admits.
type Joining struct {
	bus         *events.Bus
	members     *memberships.Module
	domains     *joindomains.Module
	links       *joinlinks.Module
	invitations *invitations.Module
	signup      *signupswitch.Module
}

// NewJoining builds the Workspace joins and the provider Sign-in admission they can enable.
func NewJoining(bus *events.Bus, members *memberships.Module, domains *joindomains.Module, links *joinlinks.Module, invites *invitations.Module, signup *signupswitch.Module) *Joining {
	return &Joining{bus: bus, members: members, domains: domains, links: links, invitations: invites, signup: signup}
}

// ApplyDomainJoinIn is the one place a Membership is created because an address was proven
// (ADR 0051). It runs on the transaction of the step that stamps email_proven_at from empty,
// so the Membership and the proof are atomic; it is called explicitly by each such step and
// is not an ent hook, because a hook would hide a Membership insert inside a User update.
//
// It reads the verified Join domain equal to the address's domain (never DNS: a domain whose
// record was lost has already been un-verified by the periodic re-check), builds the scope
// of the Workspace that row names, decides on the facts with DecideJoin and, on a join,
// creates a `member` Membership with source `domain` and records `membership.domain_join`
// with the system as the actor and the joiner as target, in the bus transaction tx is bound to.
// It returns the joined Workspace, nil when nothing was joined. The joiner is not mailed; the
// member who turned Domain join on may be, by a Notice of the Audit entry (ADR 0317).
func (a *Joining) ApplyDomainJoinIn(ctx context.Context, tx *ent.Client, u *ent.User) (*ent.Workspace, error) {
	domain := u.Email.Domain()
	if domain == "" {
		return nil, nil
	}
	unscoped, err := a.bus.UnscopedIn(tx)
	if err != nil {
		return nil, err
	}
	holder, err := a.domains.HolderIn(ctx, unscoped, domain)
	if err != nil || holder == nil {
		return nil, err
	}
	ws, err := tx.Workspace.Get(ctx, holder.WorkspaceID)
	if err != nil {
		return nil, err
	}

	// The scope of a Workspace the User has no session in: the closed list of docs/architecture/workspace-scoping.md names
	// this step, right after the Join domain row named the Workspace. It carries no actor, so
	// the Membership insert is not audited on its own; the entry below is the one record.
	ts := scoped.New(tx, ws.ID)
	decision, err := decideJoinIn(ctx, ts, ws, u.ID, ws.DomainJoinEnabled)
	if err != nil || decision.Outcome != signinjoin.JoinAsMember {
		return nil, err
	}

	joined, err := a.members.AddByDomainIn(ctx, ts, u.ID)
	if err != nil {
		return nil, err
	}
	// A colleague admitted by their address is not a public sign-up: the Sign-up survey is never
	// asked of them, whichever path set the marker before the address was proven.
	if err := clearSurveyDue(ctx, tx, u.ID); err != nil {
		return nil, err
	}
	diff := map[string]any{
		joindomain.FieldDomain: events.Became(domain),
		membership.FieldRole:   events.Became(string(joined.Role)),
	}
	system := events.Actor{Kind: events.ActorSystem}
	if err := recordActionOnUserIn(ctx, a.bus, tx, ActionOnUser{Actor: system, User: u, Action: auditaction.MembershipDomainJoin, Diff: diff}, ws.ID); err != nil {
		return nil, err
	}
	return ws, nil
}

// decideJoinIn reads the Membership of the User userID in ws through its scoped client ts and
// takes the join decision (DecideJoin); switchOn says whether this way in is switched on.
func decideJoinIn(ctx context.Context, ts *scoped.Scoped, ws *ent.Workspace, userID int64, switchOn bool) (signinjoin.JoinDecision, error) {
	existing, err := ts.Membership().Query().Where(membership.UserID(userID)).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return signinjoin.JoinDecision{}, err
	}
	return signinjoin.DecideJoin(signinjoin.JoinFacts{
		SwitchOn:      switchOn,
		AdmitsNobody:  suspension.AdmitsNobody(ws),
		HasMembership: existing != nil,
		Deactivated:   access.IsDeactivated(existing),
	}), nil
}
