package workspaces

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// ErrSecondFactorRequirementLocked refuses lifting the requirement after the Workspace armed
// marketing email (ADR 0281).
var ErrSecondFactorRequirementLocked = validation.Conflict("workspaces: arming marketing email locked the two-factor requirement", i18n.ErrorsSecondFactorRequirementLocked)

// DiffPriorMarketingArming marks whether arming preceded the upgrade that applied the policy.
const DiffPriorMarketingArming = "prior_arming"

// ArmMarketingEmailIn locks the Two-factor requirement after a successful marketing email arming
// on a SaaS Instance. The caller holds the Workspace lock inside the arming transaction.
func (m *Module) ArmMarketingEmailIn(ctx context.Context, l *scoped.WorkspaceLocked) error {
	return m.lockSecondFactorRequirementIn(ctx, l, false)
}

// RestoreMarketingEmailArmingIn applies the same lock on a SaaS upgrade after the caller finds
// persisted evidence of prior arming under the Workspace lock.
func (m *Module) RestoreMarketingEmailArmingIn(ctx context.Context, l *scoped.WorkspaceLocked) error {
	return m.lockSecondFactorRequirementIn(ctx, l, true)
}

func (m *Module) lockSecondFactorRequirementIn(ctx context.Context, l *scoped.WorkspaceLocked, priorArming bool) error {
	s := l.Scope()
	before, err := s.Workspace(ctx)
	if err != nil || before.MarketingEmailArmedAt != nil {
		return err
	}

	at := m.now()
	diff := map[string]any{
		workspace.FieldMarketingEmailArmedAt: events.Became(at),
		DiffPriorMarketingArming:             events.Became(priorArming),
	}
	var after *ent.Workspace
	err = lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		u := events.Unaudited(s).UpdateWorkspace().
			Where(workspace.MarketingEmailArmedAtIsNil()).
			SetMarketingEmailArmedAt(at)
		if before.SecondFactorRequiredAt == nil {
			u.SetSecondFactorRequiredAt(at)
			diff[workspace.FieldSecondFactorRequiredAt] = events.Became(at)
		}
		after, err = u.Save(ctx)
		if ent.IsNotFound(err) {
			return false, nil
		}
		return err == nil, err
	})
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil
	}
	if err != nil {
		return err
	}

	// Capture the Memberships present at arming so a later join does not receive this Notice.
	memberIDs, err := s.Membership().Query().Where(access.Active()).IDs(ctx)
	if err != nil {
		return err
	}
	actor := s.Actor()
	if priorArming || actor.Kind == "" {
		actor = events.Actor{Kind: events.ActorSystem}
	}
	if err := m.bus.RecordAuditIn(ctx, s, events.WorkspaceAudit(after, actor, auditaction.WorkspaceMarketingEmailArmed, diff)); err != nil {
		return err
	}
	return m.bus.PublishIn(ctx, s, &identityevents.MarketingEmailArmed{
		WorkspaceID: s.WorkspaceID(), MembershipIDs: memberIDs, PriorArming: priorArming,
	})
}
