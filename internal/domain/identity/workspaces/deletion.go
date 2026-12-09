package workspaces

import (
	"context"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// The deletion cycle of a Workspace (ADR 0043) is a lifecycle table (ADR 0046): active,
// pending_deletion, erased. Deleting is this module's operation, checked by the typed name (Delete);
// restoring needs a Membership that holds the delete Permission and erasing every owner's rows, so
// those two moves are unchecked operations of internal/domain/identity/workspaces/workspacesunchecked
// (RestoreIn and TombstoneIn, ADR 0110): the Workspace view (internal/usecase/workspaceview)
// restores, the deletion cycle (internal/usecase/workspacedeletion) erases.
// The table of legal moves is declared here once (DeletionCycle), and each package writes only its
// own moves: a storage's Write is the compare-and-swap of its moves, and the Workspace table is
// written only in this module and its subpackage.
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
// late (a signed unsubscribe or confirmation link followed long after, workspaces.Module.LinkScope):
// an erased Workspace's row is a tombstone with nothing to record into or show, while one in its
// deletion window still records (a restore brings it back with what was recorded).
type Erasures struct{}

// NewErasures builds the read; it holds nothing.
func NewErasures() *Erasures { return &Erasures{} }

// Erased reports whether the Workspace of s is erased, read through s: inside the transaction s
// is bound to, so the answer holds for what the caller records in it. A Workspace that does not
// exist is the read's not-found error.
func (*Erasures) Erased(ctx context.Context, s *ent.Scoped) (bool, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return false, err
	}
	return DeletionStateOf(ws) == StateErased, nil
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
	sm, _ := lifecycle.Loaded(DeletionStateOf(ws), storage.Write)
	refuse := lifecycle.Refusing(sm)
	sm.Configure(StateActive).Permit(TriggerDelete, StatePendingDeletion)
	sm.Configure(StatePendingDeletion).
		Permit(TriggerRestore, StateActive, refuse.Unless(pastDeletionWindow(ws, now), ErrNotRestorable)).
		Permit(TriggerErase, StateErased).
		Ignore(TriggerDelete)
	sm.Configure(StateErased).
		Ignore(TriggerRestore, refuse.Refuse(ErrNotRestorable)).
		Ignore(TriggerDelete)
	return sm
}

// deleteStorage is the cycle's storage of this module's one move, the delete, over c for Workspace
// id: one conditional UPDATE whose WHERE is the state read. It reports the move through deleted.
func deleteStorage(c *ent.Client, id int64, now time.Time, deleted *bool) lifecycle.Storage[DeletionState] {
	return lifecycle.Storage[DeletionState]{
		Write: func(ctx context.Context, was, to DeletionState) (bool, error) {
			if was != StateActive || to != StatePendingDeletion {
				return false, fmt.Errorf("workspaces: no move from %s to %s", was, to)
			}
			n, err := c.Workspace.Update().Where(workspace.ID(id), InDeletionState(was)).SetDiscardedAt(now).Save(ctx)
			*deleted = n == 1
			return *deleted, err
		},
	}
}

// ErrNameMismatch refuses deleting a Workspace whose typed name differs from the stored one.
var ErrNameMismatch = validation.RefuseField(fieldname.Name, "workspaces: the typed name does not match the workspace name", i18n.ErrorsWorkspaceNameMismatch)

// ErrActivityDestination asks the Owner to have Staff move or clear the selected destination.
var ErrActivityDestination = validation.Conflict("workspaces: ask Staff to clear or change the Instance activity destination before deleting this Workspace", i18n.ErrorsWorkspaceActivityDestination)

// Delete deletes the scoped Workspace (ADR 0043): it moves it from active to pending deletion,
// setting discarded_at, which the send path reads as the pending-deletion Hold and the lookups
// read as "not found". The typed name must equal the stored name (ErrNameMismatch otherwise).
// Deleting an already deleted Workspace keeps its first discarded_at, so its window does not
// restart. The caller has checked the Owner role. Recorded as `workspace.delete` in the same
// transaction. It returns the deleted Workspace.
func (m *Module) Delete(ctx context.Context, s *ent.Scoped, actor events.Actor, typedName string) (*ent.Workspace, error) {
	now := m.now()
	var deleted *ent.Workspace
	err := m.bus.WithinTx(ctx, func(tx *ent.Client, pub events.Publisher) error {
		// Lock the Workspace against selection as the activity destination. Non-key updates
		// such as discard remain compatible with foreign-key checks for Event writes.
		ws, err := tx.Workspace.Query().Where(workspace.ID(s.WorkspaceID())).
			ForUpdate(func(o *sql.LockOptions) { o.Strength = sql.LockNoKeyUpdate }).Only(ctx)
		if err != nil {
			return err
		}
		if typedName != ws.Name {
			return ErrNameMismatch
		}
		destination, err := m.bus.ActivityDestinationIn(ctx, tx)
		if err != nil {
			return err
		}
		if destination != nil && *destination == ws.ID {
			return ErrActivityDestination
		}
		moved := false
		if err := DeletionCycle(ws, now, deleteStorage(tx, ws.ID, now, &moved)).FireCtx(ctx, TriggerDelete); err != nil {
			return err
		}
		if !moved {
			deleted = ws
			return nil
		}
		if deleted, err = tx.Workspace.Get(ctx, ws.ID); err != nil {
			return err
		}
		diff := map[string]any{DiffDeleted: events.Change(false, true)}
		return events.RecordAudit(ctx, pub, events.WorkspaceAudit(ws, actor, events.ActionWorkspaceDelete, diff))
	})
	return deleted, err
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
