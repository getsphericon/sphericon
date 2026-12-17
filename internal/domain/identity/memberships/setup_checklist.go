package memberships

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
)

// DismissSetup records the Member's own dismissal (ADR 0298).
func (m *Module) DismissSetup(ctx context.Context, s *ent.Scoped, member *ent.Membership) error {
	_, err := s.Membership().Update().
		Where(membership.ID(member.ID), membership.SetupDismissedAtIsNil()).
		SetSetupDismissedAt(m.now()).
		Save(ctx)
	return err
}
