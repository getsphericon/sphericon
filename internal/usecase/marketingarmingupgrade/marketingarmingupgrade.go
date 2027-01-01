// Package marketingarmingupgrade applies the Two-factor requirement to Workspaces that armed
// marketing email before the policy was introduced (ADR 0281).
package marketingarmingupgrade

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// BroadcastHistory reads retained scheduling evidence for Broadcasts returned to draft.
type BroadcastHistory interface {
	PreviouslyScheduledBroadcasts(ctx context.Context, s *scoped.Scoped) ([]int64, error)
}

// ArmingEvidence checks whether a Workspace previously armed marketing email.
type ArmingEvidence struct {
	automations *automations.Module
	broadcasts  *broadcasts.Module
	history     BroadcastHistory
}

// NewArmingEvidence builds the reader of current and retained scheduling evidence; a nil history is
// an Instance that retains none.
func NewArmingEvidence(au *automations.Module, bc *broadcasts.Module, history BroadcastHistory) *ArmingEvidence {
	return &ArmingEvidence{automations: au, broadcasts: bc, history: history}
}

// UseCase applies the arming policy during startup, after migrations and before serving.
type UseCase struct {
	mode       config.Mode
	unscoped   *scoped.Unscoped
	bus        *events.Bus
	workspaces *workspaces.Module
	evidence   *ArmingEvidence
}

// New builds the upgrade pass with the Instance mode and access to scope each Workspace.
func New(mode config.Mode, unscoped *scoped.Unscoped, bus *events.Bus, ws *workspaces.Module, evidence *ArmingEvidence) *UseCase {
	return &UseCase{mode: mode, unscoped: unscoped, bus: bus, workspaces: ws, evidence: evidence}
}

// Apply restores the arming policy on SaaS. Each Workspace commits independently so the
// arming latch preserves deadlines and prevents duplicate Notices and Audit entries on retry.
func (u *UseCase) Apply(ctx context.Context) error {
	if !u.mode.SaaS() {
		return nil
	}
	const batchSize = 100
	var after int64
	for {
		ids, err := u.unscoped.Workspace.Query().
			Where(workspace.IDGT(after), workspace.MarketingEmailArmedAtIsNil()).
			Order(ent.Asc(workspace.FieldID)).Limit(batchSize).IDs(ctx)
		if err != nil {
			return fmt.Errorf("list workspaces for the marketing email arming upgrade: %w", err)
		}
		for _, id := range ids {
			s := u.unscoped.Scoped(id)
			// Check before taking the lock so ordinary restarts need no write transaction for
			// Workspaces that have never armed email. The transaction checks again.
			armed, err := u.evidence.hasPriorArming(ctx, s)
			if err == nil && armed {
				err = u.applyWorkspace(ctx, s)
			}
			if err != nil {
				return fmt.Errorf("restore marketing email arming for workspace %d: %w", id, err)
			}
			after = id
		}
		if len(ids) < batchSize {
			return nil
		}
	}
}

func (u *UseCase) applyWorkspace(ctx context.Context, s *scoped.Scoped) error {
	return u.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		s := l.Scope()
		ws, err := s.Workspace(ctx)
		if ent.IsNotFound(err) {
			return nil // a Workspace was purged between enumeration and taking its lock
		}
		if err != nil || ws.MarketingEmailArmedAt != nil {
			return err
		}
		armed, err := u.evidence.hasPriorArming(ctx, s)
		if err != nil || !armed {
			return err
		}
		return u.workspaces.RestoreMarketingEmailArmingIn(ctx, l)
	})
}

// hasPriorArming checks live scheduling evidence before reading retained history for Broadcasts
// that may have been returned to draft.
func (u *ArmingEvidence) hasPriorArming(ctx context.Context, s *scoped.Scoped) (bool, error) {
	armed, err := u.broadcasts.HasPriorMarketingEmailArming(ctx, s, nil)
	if err != nil || armed {
		return armed, err
	}
	armed, err = u.automations.HasPriorMarketingEmailArming(ctx, s)
	if err != nil || armed {
		return armed, err
	}
	if u.history == nil {
		return false, nil
	}
	scheduledIDs, err := u.history.PreviouslyScheduledBroadcasts(ctx, s)
	if err != nil || len(scheduledIDs) == 0 {
		return false, err
	}
	return u.broadcasts.HasPriorMarketingEmailArming(ctx, s, scheduledIDs)
}
