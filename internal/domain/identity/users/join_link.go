package users

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/joinlink"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/signinjoin"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrAccessRemoved is a Join link followed by a Deactivated member of its Workspace: only a
// Reactivation brings them back (ADR 0318).
var ErrAccessRemoved = validation.Denied("users: access to the workspace was removed", i18n.ErrorsJoinAccessRemoved)

// JoinByLink makes the Verified User u a member of the Workspace of the Join link whose token is
// raw, as an explicit act of u who follows it (ADR 0317), and returns that Workspace.
// joinlinks.ErrJoinLinkNotFound when the link admits nobody (unknown, revoked, replaced, expired, or
// of a Workspace suspended or in its deletion window), ErrAccessRemoved for a Deactivated member;
// an existing member is a no-op.
func (a *Module) JoinByLink(ctx context.Context, token string, u *ent.User) (*ent.Workspace, error) {
	link, err := a.mods.JoinLinks.Standing(ctx, token)
	if err != nil {
		return nil, err
	}
	return a.JoinByLinkID(ctx, u, link.ID)
}

// JoinByLinkID is JoinByLink for the Join link with id, found already, in a transaction of its own.
func (a *Module) JoinByLinkID(ctx context.Context, u *ent.User, linkID int64) (*ent.Workspace, error) {
	var ws *ent.Workspace
	err := a.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		var err error
		ws, err = a.JoinByLinkIn(ctx, tx, u, linkID)
		return err
	})
	return ws, err
}

// JoinByLinkIn is the one place a Membership is created because a Join link was followed (ADR
// 0317), on the transaction of the step that makes the User verified or follows the link for a
// Verified one. The link is read again in tx: one revoked, replaced or expired since is
// joinlinks.ErrJoinLinkNotFound, and so is one of a Workspace that admits nobody (DecideJoin's
// frozen). The Membership is a `member` of source `link`, recorded as `membership.link_join` with
// the User as the actor and the link's creator in the diff. It proves no address and is no Domain
// join step (ADR 0158). It returns the Workspace; an existing member joins nothing and nothing is
// recorded.
func (a *Module) JoinByLinkIn(ctx context.Context, tx *ent.Client, u *ent.User, linkID int64) (*ent.Workspace, error) {
	unscoped, err := a.bus.UnscopedIn(tx)
	if err != nil {
		return nil, err
	}
	// The owner refuses a link that has ended or whose Workspace admits nobody.
	link, err := a.mods.JoinLinks.StandingByID(ctx, unscoped, linkID)
	if err != nil {
		return nil, err
	}
	ws := link.Edges.Workspace
	ts := tx.Scoped(ws.ID)
	existing, err := ts.Membership().Query().Where(membership.UserID(u.ID)).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return nil, err
	}
	// The link has no switch: it stands while the row does.
	decision := signinjoin.DecideJoin(signinjoin.JoinFacts{
		SwitchOn:      true,
		Suspended:     suspension.Is(ws),
		InDeletion:    ws.DiscardedAt != nil,
		HasMembership: existing != nil,
		Deactivated:   access.IsDeactivated(existing),
	})
	switch decision.Reason {
	case signinjoin.JoinReasonWorkspaceFrozen, signinjoin.JoinReasonSwitchOff:
		// StandingByID refused a frozen Workspace and a link has no switch: neither is reachable.
		return nil, fmt.Errorf("users: a standing Join link was decided %v", decision.Reason)
	case signinjoin.JoinReasonDeactivated:
		return nil, ErrAccessRemoved
	case signinjoin.JoinReasonAlreadyMember:
		return ws, nil
	}

	inserted, err := a.mods.Memberships.AddByLinkIn(ctx, ts, u.ID)
	if err != nil {
		return nil, err
	}
	if !inserted {
		// A concurrent join of the same person made the Membership first: it is the one that
		// recorded the join, so this one joins nothing, as for a member found above.
		return ws, nil
	}
	// Someone admitted by a link is not a public sign-up: the Sign-up survey is never asked of them.
	if err := clearSurveyDue(ctx, tx, u.ID); err != nil {
		return nil, err
	}
	diff := map[string]any{
		membership.FieldRole:    events.Became(string(memberships.LinkRole)),
		joinlink.FieldCreatedBy: events.Became(link.CreatedBy),
		// The creator's choice as of this link: the Notice reads it from the entry, not from the
		// Workspace's current link, which may have replaced this one by then.
		joinlink.FieldNotifyCreator: events.Became(link.NotifyCreator),
	}
	actor := events.SessionActor(u.ID, u.Name)
	if err := a.recordActionOnUserIn(ctx, tx, ActionOnUser{Actor: actor, User: u, Action: events.ActionMembershipLinkJoin, Diff: diff}, ws.ID); err != nil {
		return nil, err
	}
	return ws, nil
}

// ApplyPendingLinkIn joins the Workspace of the Join link the User signed up from, now that their
// address is verified (ADR 0317), on the transaction of that step. It returns the Workspace joined,
// or nil when the User signed up from no link. A link revoked, replaced or ended since the sign-up
// admits nobody and is joinlinks.ErrJoinLinkNotFound: whether the verification then stands is the
// caller's to decide by the Instance's sign-up switch (a link is what opened a closed one). The
// marker is cleared.
func (a *Module) ApplyPendingLinkIn(ctx context.Context, tx *ent.Client, u *ent.User) (*ent.Workspace, error) {
	held, err := tx.User.Query().Where(user.ID(u.ID)).Only(ctx)
	if err != nil {
		return nil, err
	}
	if held.PendingJoinLinkID == nil {
		return nil, nil
	}
	if err := tx.User.UpdateOneID(u.ID).ClearPendingJoinLinkID().Exec(ctx); err != nil {
		return nil, err
	}
	return a.JoinByLinkIn(ctx, tx, u, *held.PendingJoinLinkID)
}
