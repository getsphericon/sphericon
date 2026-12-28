package apitokens

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
)

// created is the event of a Personal token or an Agent connection, token, made for the User u.
func created(action string, u *ent.User, token *ent.APIToken) *identityevents.CredentialCreated {
	return &identityevents.CredentialCreated{
		Action: action, UserID: u.ID, Email: u.Email.String(), Name: token.Name,
		WorkspaceID: token.WorkspaceID, CreatedAt: token.CreatedAt,
	}
}

// RevokeAllOfUser ends every Personal token and Agent connection of the User u, in every Workspace,
// and the authorization codes that would still become one, in one transaction (ADR 0382). It is the
// User's own act, so each revocation is recorded as theirs, as a single one is, and it takes no
// proof of identity: it only takes access away. also run in the same transaction: what else of the
// User's ends with them, which this module does not hold.
func (m *Module) RevokeAllOfUser(ctx context.Context, u *ent.User, also ...func(ctx context.Context, tx *ent.Client, u *ent.User) error) error {
	actor := events.SessionActor(u.ID, u.Name)
	return m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		unscoped, err := m.bus.UnscopedIn(tx)
		if err != nil {
			return err
		}
		held, err := unscoped.Membership.Query().Where(membership.UserID(u.ID)).Order(ent.Asc(membership.FieldWorkspaceID)).All(ctx)
		if err != nil {
			return err
		}
		for _, ms := range held {
			s, err := m.bus.JoinIn(tx, m.bus.Act(unscoped.Scoped(ms.WorkspaceID), actor))
			if err != nil {
				return err
			}
			if err := m.RevokeOfUser(ctx, s, u.ID); err != nil {
				return err
			}
		}
		for _, end := range also {
			if err := end(ctx, tx, u); err != nil {
				return err
			}
		}
		return nil
	})
}

// Held is what a User holds in one Workspace that signs requests in as them.
type Held struct {
	WorkspaceID      int64
	Workspace        string
	PersonalTokens   bool
	AgentConnections bool
}

// HeldByUser lists, for each Workspace in which the User holds a Personal token or an Agent
// connection that is not revoked, which of the two they hold, in the order of the Workspaces.
func (m *Module) HeldByUser(ctx context.Context, userID int64) ([]Held, error) {
	tokens, err := m.ent.APIToken.Query().
		Where(apitoken.HasMembershipWith(membership.UserID(userID)), apitoken.RevokedAtIsNil()).
		WithMembership(func(q *ent.MembershipQuery) { q.WithWorkspace() }).
		Order(ent.Asc(apitoken.FieldWorkspaceID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	var held []Held
	for _, t := range tokens {
		if len(held) == 0 || held[len(held)-1].WorkspaceID != t.WorkspaceID {
			held = append(held, Held{WorkspaceID: t.WorkspaceID, Workspace: t.Edges.Membership.Edges.Workspace.Name})
		}
		last := &held[len(held)-1]
		if agentConnection(t) {
			last.AgentConnections = true
		} else {
			last.PersonalTokens = true
		}
	}
	return held, nil
}
