package suspension

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/suspensionbounds"
)

// Suspender suspends a Workspace (ADR 0007), the one operation the command line, the Staff console
// and the abuse detector run, lifts a suspension, and sets the platform's other levers over the
// Workspace's sending: the abuse exemption and the Send cap. The suspension publishes
// identityevents.WorkspaceSuspended in its transaction, and the Notices tell the owners (ADR 0105).
type Suspender struct {
	bus        *events.Bus
	workspaces *workspaces.Module
}

// NewSuspender is the Suspender that suspends through bus and writes the Workspace's standing
// through the workspaces module, which dates it.
func NewSuspender(bus *events.Bus, ws *workspaces.Module) *Suspender {
	return &Suspender{bus: bus, workspaces: ws}
}

// Suspend freezes all outbound sending for a Workspace (ADR 0007): it sets suspended_at together
// with who did it and why (in); a blank reason is ErrReasonRequired. The send path reads it as a
// reversible Hold (ADR 0015); login, reads and /collect are unaffected. It reports whether
// anything changed: suspending an already-suspended Workspace is a no-op and publishes nothing, so
// the first actor and reason, the ones the owners were told about, are never overwritten and the
// owners are not told twice. A change is recorded as `workspace.suspend` in the Workspace's Audit
// log and published as identityevents.WorkspaceSuspended, which tells its owners (ADR 0105), in the same
// transaction. An unknown Workspace is an ent NotFound error.
func (s *Suspender) Suspend(ctx context.Context, workspaceID int64, in SuspendInput) (bool, error) {
	by := in.By
	reason := strings.TrimSpace(in.Reason)
	if err := by.validate(); err != nil {
		return false, fmt.Errorf("suspend workspace %d: %w", workspaceID, err)
	}
	if utf8.RuneCountInString(reason) < suspensionbounds.ReasonMinLength {
		return false, fmt.Errorf("suspend workspace %d: %w", workspaceID, ErrReasonRequired)
	}
	changed := false
	err := s.bus.WithinTx(ctx, func(tx *ent.Client, pub events.Publisher) error {
		ws, err := s.workspaces.ByIDIn(ctx, tx, workspaceID)
		if err != nil {
			return err
		}
		moved, err := s.workspaces.SuspendIn(ctx, tx, workspaceID, workspaces.SuspendInput{Kind: by.Kind, ByID: lo.EmptyableToPtr(by.ID), Reason: reason})
		if err != nil || !moved {
			return err
		}
		changed = true
		if err := recordWorkspaceAudit(ctx, pub, ws, by, events.ActionWorkspaceSuspend,
			map[string]any{diffSuspended: events.Change(false, true), workspace.FieldSuspensionReason: events.Became(reason)}); err != nil {
			return err
		}
		return pub.Publish(ctx, &identityevents.WorkspaceSuspended{WorkspaceID: workspaceID})
	})
	if err != nil {
		return false, fmt.Errorf("suspend workspace %d: %w", workspaceID, err)
	}
	return changed, nil
}

// Unsuspend lifts a suspension, clearing its attribution, and records `workspace.unsuspend` for
// the actor by. It stamps cleared_at, so the abuse detector (ADR 0026) counts only Events after
// the clearance. It reports whether the Workspace was suspended. Held sends resume on their own:
// the jobs that were snoozed ask Outbound send again. An unknown Workspace is an ent NotFound
// error.
func (s *Suspender) Unsuspend(ctx context.Context, workspaceID int64, by Actor) (bool, error) {
	if err := by.validate(); err != nil {
		return false, fmt.Errorf("unsuspend workspace %d: %w", workspaceID, err)
	}
	changed := false
	err := s.bus.WithinTx(ctx, func(tx *ent.Client, pub events.Publisher) error {
		ws, err := s.workspaces.ByIDIn(ctx, tx, workspaceID)
		if err != nil {
			return err
		}
		moved, err := s.workspaces.UnsuspendIn(ctx, tx, workspaceID)
		if err != nil || !moved {
			return err
		}
		changed = true
		return recordWorkspaceAudit(ctx, pub, ws, by, events.ActionWorkspaceUnsuspend,
			map[string]any{diffSuspended: events.Change(true, false)})
	})
	if err != nil {
		return false, fmt.Errorf("unsuspend workspace %d: %w", workspaceID, err)
	}
	return changed, nil
}
