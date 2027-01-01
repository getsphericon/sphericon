package memberships

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// DismissSetup records the Member's own dismissal (ADR 0298).
func (ms *Module) DismissSetup(ctx context.Context, s *scoped.Scoped, member *ent.Membership) error {
	err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := s.Membership().Update().
			Where(membership.ID(member.ID), membership.SetupDismissedAtIsNil()).
			SetSetupDismissedAt(ms.now()).
			Save(ctx)
		return n > 0, err
	})
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil // This Member already dismissed the checklist.
	}
	return err
}
