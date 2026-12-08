package apitokens

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrAgentConnectionNotFound refuses an Agent connection that is not in the Workspace, is already revoked or
// is another User's while the caller may not see it.
var ErrAgentConnectionNotFound = validation.NotFound("apitokens: agent connection not found", i18n.ErrorsAgentConnectionNotFound)

// AgentConnections lists the active Agent connections of the Workspace s that caller (the User's Membership
// of it) may see, oldest first, each with its Membership and that Membership's User: the User's
// own, or every member's when the Role holds members:manage (ADR 0061). That rule is the Policy of
// an Agent connection, so every surface that lists them gets it.
func (m *Module) AgentConnections(ctx context.Context, s *ent.Scoped, caller *ent.Membership) ([]*ent.ApiToken, error) {
	return s.ApiToken().Query().
		Where(isAgentConnection(), visibleTo(caller), apitoken.RevokedAtIsNil()).
		WithMembership(func(q *ent.MembershipQuery) { q.WithUser() }).
		Order(ent.Asc(apitoken.FieldID)).
		All(ctx)
}

// RevokeAgentConnection retires the active Agent connection id of the Workspace s now on behalf of caller, under
// the Policy of Agent connections: the caller's own, or anyone's when the Role holds members:manage. An
// Agent connection the caller may not see is ErrAgentConnectionNotFound, as an unknown one is.
func (m *Module) RevokeAgentConnection(ctx context.Context, s *ent.Scoped, caller *ent.Membership, id int64) error {
	err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := s.ApiToken().Update().
			Where(apitoken.ID(id), isAgentConnection(), visibleTo(caller), apitoken.RevokedAtIsNil()).
			SetRevokedAt(m.now()).
			Save(ctx)
		return n > 0, err
	})
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return ErrAgentConnectionNotFound
	}
	return err
}
