package workspaces

import (
	"context"
	"fmt"
	"time"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// The deletion cycle of a Workspace (ADR 0043) is a lifecycle table (ADR 0046): active,
// pending_deletion, erased. The table of legal moves is declared here (DeletionCycle);
// workspacesunchecked implements the moves and their row-level checks. The Workspace view checks
// that deletion leaves the Instance activity destination intact and authorizes restoration.
// The deletion cycle use case removes all Workspace-owned rows before writing its tombstone.
//
// The state is derived from two columns, so no column is added: active is a Workspace with no
// discarded_at, pending_deletion has discarded_at and no erased_at, erased has erased_at. The
// window is not a state: restoring is legal only while discarded_at is inside it and erasing only
// once it is past it (InsideDeletionWindow, PastDeletionWindow). That is part of each update's
// condition, so the database decides a race between the restore and the erase job, and the
// cycle's guard of the restore, which names a late one (ErrNotRestorable).

// DeletionState is where a Workspace is in the deletion cycle.
type DeletionState string

// The states of the deletion cycle.
const (
	StateActive          DeletionState = "active"
	StatePendingDeletion DeletionState = "pending_deletion"
	StateErased          DeletionState = "erased"
)

// DeletionTrigger is a move of the cycle.
type DeletionTrigger string

// The moves of the deletion cycle.
const (
	TriggerDelete  DeletionTrigger = "delete"
	TriggerRestore DeletionTrigger = "restore"
	TriggerErase   DeletionTrigger = "erase"
	// TriggerEndWindow leaves a deleted Workspace deleted and ends its window now, for the deletion
	// of its Organization (ADR 0411).
	TriggerEndWindow DeletionTrigger = "end_window"
)

// DiffDeleted is the Diff key of a Workspace's deletion and restore in its Audit log: whether it is
// deleted, which no one column holds (the deletion cycle's state).
const DiffDeleted = "deleted"

// pendingDeletion is a Workspace deleted and not yet erased, whatever the window says.
func pendingDeletion() predicate.Workspace {
	return workspace.And(workspace.DiscardedAtNotNil(), workspace.ErasedAtIsNil())
}

// InsideDeletionWindow is a Workspace in its deletion window at now: pending and not past it.
func InsideDeletionWindow(now time.Time) predicate.Workspace {
	return workspace.And(workspace.DiscardedAtGT(now.Add(-deletionWindow)), workspace.ErasedAtIsNil())
}

// PastDeletionWindow is a Workspace past its deletion window at now: pending and due for erase.
func PastDeletionWindow(now time.Time) predicate.Workspace {
	return workspace.And(workspace.DiscardedAtLTE(now.Add(-deletionWindow)), workspace.ErasedAtIsNil())
}

// EndedWindow is the discarded_at of a Workspace whose deletion window ends at now: one deleted
// that long ago is past it.
func EndedWindow(now time.Time) time.Time { return now.Add(-deletionWindow) }

// DueForErase lists the Workspaces past their deletion window now, the ones the erase removes, by
// id. The erase tombstones them later on the same clock (workspacesunchecked.Module.TombstoneIn),
// and a Workspace past its window stays past it, so a Workspace it lists is never refused by the
// window.
func (m *Module) DueForErase(ctx context.Context) ([]int64, error) {
	return m.client.Workspace.Query().Where(PastDeletionWindow(m.now())).Order(workspace.ByID()).IDs(ctx)
}

// DeletionStateOf is the cycle state a Workspace row is in. A row in StateErased is a tombstone: a
// write on its behalf that arrives late (a signed link clicked long after) has nothing to record
// into, while one in its deletion window has (a restore brings it back with what was recorded).
func DeletionStateOf(ws *ent.Workspace) DeletionState {
	switch {
	case ws.ErasedAt != nil:
		return StateErased
	case ws.DiscardedAt != nil:
		return StatePendingDeletion
	default:
		return StateActive
	}
}

// Erasures reads whether a Workspace is erased, the one rule of a write on its behalf that arrives
// late (a sealed unsubscribe or confirmation link followed long after, workspaces.Module.LinkScope):
// an erased Workspace's row is a tombstone with nothing to record into or show, while one in its
// deletion window still records (a restore brings it back with what was recorded).
type Erasures struct{}

// NewErasures builds the read; it holds nothing.
func NewErasures() *Erasures { return &Erasures{} }

// Erased reports whether the Workspace of s is erased, read through s: inside the transaction s
// is bound to, so the answer holds for what the caller records in it. A Workspace that does not
// exist is the read's not-found error.
func (*Erasures) Erased(ctx context.Context, s *scoped.Scoped) (bool, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return false, err
	}
	return DeletionStateOf(ws) == StateErased, nil
}

// RequirePreferenceWorkspace refuses to use a Preference link if its Workspace is gone.
func (m *Erasures) RequirePreferenceWorkspace(ctx context.Context, s *scoped.Scoped) error {
	erased, err := m.Erased(ctx, s)
	if ent.IsNotFound(err) {
		return fmt.Errorf("%w: %w", linktarget.ErrInvalidPreference, err)
	}
	if erased {
		return fmt.Errorf("%w: workspace was erased", linktarget.ErrInvalidPreference)
	}
	if err != nil {
		return fmt.Errorf("read the preference link's workspace: %w", err)
	}
	return nil
}

// InDeletionState is the condition a row is in the state: the WHERE of a move's compare-and-swap.
func InDeletionState(state DeletionState) predicate.Workspace {
	switch state {
	case StateActive:
		return Live()
	case StatePendingDeletion:
		return pendingDeletion()
	default:
		return workspace.ErasedAtNotNil()
	}
}

// RefuseRestore is the refusal of a restore that something outside the cycle rules out, as the
// deletion of the Workspace's Organization does: ErrNotRestorable.
func RefuseRestore() error { return ErrNotRestorable }

// ErrNotRestorable refuses restoring a Workspace past its deletion window or already erased.
var ErrNotRestorable = validation.Conflict("workspaces: the workspace can no longer be restored", i18n.ErrorsWorkspaceNotRestorable)

// pastDeletionWindow is PastDeletionWindow of the row ws at now: the same boundary, so the guard
// that names a late restore and the write's condition that fences it never disagree.
func pastDeletionWindow(ws *ent.Workspace, now time.Time) bool {
	return ws.DiscardedAt != nil && !ws.DiscardedAt.After(now.Add(-deletionWindow))
}

// DeletionCycle is the table of legal moves of the Workspace ws as read, at now, over the write of
// storage (its Read is not called). It names the refusal of a restore (ADR 0208): one past the
// window, or of an erased Workspace, is ErrNotRestorable. A delete of a Workspace already deleted
// moves nothing, so its first discarded_at stays. A restore of an active Workspace, which only a
// concurrent restore leaves, and an erase out of the window are bare lifecycle.ErrInvalidTransition.
// Fire it once.
func DeletionCycle(ws *ent.Workspace, now time.Time, storage lifecycle.Storage[DeletionState]) *stateless.StateMachine {
	sm, rewrite := lifecycle.Loaded(DeletionStateOf(ws), storage.Write)
	refuse := lifecycle.Refusing(sm)
	sm.Configure(StateActive).Permit(TriggerDelete, StatePendingDeletion)
	sm.Configure(StatePendingDeletion).
		Permit(TriggerRestore, StateActive, refuse.Unless(pastDeletionWindow(ws, now), ErrNotRestorable)).
		Permit(TriggerErase, StateErased).
		Ignore(TriggerDelete).
		InternalTransition(TriggerEndWindow, rewrite)
	sm.Configure(StateErased).
		Ignore(TriggerRestore, refuse.Refuse(ErrNotRestorable)).
		Ignore(TriggerDelete)
	return sm
}

// Erased reports whether the Workspace id is erased: its row is a tombstone, or there is none. A
// job of such a Workspace has nothing left to work on and must write nothing into it.
func (m *Module) Erased(ctx context.Context, id int64) (bool, error) {
	live, err := m.client.Workspace.Query().Where(workspace.ID(id), workspace.ErasedAtIsNil()).Exist(ctx)
	if err != nil {
		return false, err
	}
	return !live, nil
}
