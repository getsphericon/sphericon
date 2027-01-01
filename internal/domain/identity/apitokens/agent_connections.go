package apitokens

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrAgentConnectionNotFound refuses an Agent connection that is not in the Workspace, is already revoked or
// is another User's while the caller may not see it.
var ErrAgentConnectionNotFound = validation.NotFound("apitokens: agent connection not found", i18n.ErrorsAgentConnectionNotFound)

// AgentConnectionNotFound is ErrAgentConnectionNotFound, for the module that holds the agent
// connections of Organizations (ADR 0412), which refuses an unknown one as this one does.
func AgentConnectionNotFound() error { return ErrAgentConnectionNotFound }

// AgentConnections lists the active Agent connections of the Workspace s that caller (the User's Membership
// of it) may see, oldest first, each with its Membership and that Membership's User: the User's
// own, or every member's when the Role holds members:manage (ADR 0061). That rule is the Policy of
// an Agent connection, so every surface that lists them gets it.
func (m *Module) AgentConnections(ctx context.Context, s *scoped.Scoped, caller *ent.Membership) ([]*ent.APIToken, error) {
	return s.APIToken().Query().
		Where(isAgentConnection(), visibleTo(caller), apitoken.RevokedAtIsNil()).
		WithMembership(func(q *ent.MembershipQuery) { q.WithUser() }).
		Order(ent.Asc(apitoken.FieldID)).
		All(ctx)
}

// RevokeAgentConnection retires the active Agent connection id of the Workspace s now on behalf of caller, under
// the Policy of Agent connections: the caller's own, or anyone's when the Role holds members:manage. An
// Agent connection the caller may not see is ErrAgentConnectionNotFound, as an unknown one is.
func (m *Module) RevokeAgentConnection(ctx context.Context, s *scoped.Scoped, caller *ent.Membership, id int64) error {
	err := m.revoke(ctx, s, apitoken.ID(id), isAgentConnection(), visibleTo(caller))
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return ErrAgentConnectionNotFound
	}
	return err
}
