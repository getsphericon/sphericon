package memberships

import (
	"context"
	"time"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// accessState is whether a Membership gives its User access, kept as deactivated_at (ADR 0109,
// ADR 0318). It is a machine: a Reactivation clears the moment, so it is no latch. The states are
// the module's own types, for the state is derived from the moment (ADR 0046).
type accessState string

const (
	hasAccess   accessState = "active"
	deactivated accessState = "deactivated"
)

// accessTrigger is what an Owner or Admin does to a member's access.
type accessTrigger string

const (
	deactivate accessTrigger = "deactivate"
	reactivate accessTrigger = "reactivate"
	// remove is deleting a member for good: it moves nothing, and only a Deactivated member allows it.
	remove accessTrigger = "remove"
)

// accessTable is the legal moves of the Membership row as read, over the write of storage (its Read is not called): the one place that says
// that a member with access is deactivated, a Deactivated one reactivated or deleted for good, and why any other move is
// refused (ADR 0208). The Owner rules that decide whether a move may be made at all are checked
// first, under the lock of the Workspace's Owner rows, by the operation that fires it. Fire it once.
func accessTable(row *ent.Membership, storage lifecycle.Storage[accessState]) *stateless.StateMachine {
	m, _ := lifecycle.Loaded(accessStateOf(row), storage.Write)
	refuse := lifecycle.Refusing(m)
	m.Configure(hasAccess).
		Permit(deactivate, deactivated).
		Ignore(reactivate, refuse.Refuse(ErrMemberNotDeactivated)).
		Ignore(remove, refuse.Refuse(ErrMemberNotDeactivated))
	m.Configure(deactivated).
		Permit(reactivate, hasAccess).
		InternalTransition(remove, func(context.Context, ...any) error { return nil }).
		Ignore(deactivate, refuse.Refuse(ErrMemberDeactivated))
	return m
}

func accessStateOf(row *ent.Membership) accessState {
	if access.IsDeactivated(row) {
		return deactivated
	}
	return hasAccess
}

// accessMove is a trigger with the data its write stamps: a Deactivation the moment at and who (by), a
// Reactivation and a removal none.
type accessMove struct {
	trigger accessTrigger
	at      time.Time
	by      int64
}

// deactivation is the move that stamps the moment at and who (by) in one compare-and-swap.
func deactivation(at time.Time, by int64) accessMove {
	return accessMove{trigger: deactivate, at: at, by: by}
}

// reactivation is the move that clears both. removal is the move that writes nothing: only a
// Deactivated member allows it, so a member with access is refused ErrMemberNotDeactivated.
var (
	reactivation = accessMove{trigger: reactivate}
	removal      = accessMove{trigger: remove}
)

// moveAccess fires m on the access of row in the transaction ts is bound to. A refused move is the
// refusal the table names, a lost race lifecycle.ErrInvalidTransition.
func moveAccess(ctx context.Context, ts *scoped.Scoped, row *ent.Membership, m accessMove) error {
	return accessTable(row, lifecycle.Storage[accessState]{Write: func(ctx context.Context, _, to accessState) (bool, error) {
		upd := ts.Membership().Update()
		if to == deactivated {
			upd.Where(membership.ID(row.ID), access.Active()).SetDeactivatedAt(m.at)
			// An Organization token deactivates with no User (ADR 0412).
			if m.by != 0 {
				upd.SetDeactivatedBy(m.by)
			}
		} else {
			upd.Where(membership.ID(row.ID), access.Deactivated()).ClearDeactivatedAt().ClearDeactivatedBy()
		}
		n, err := upd.Save(ctx)
		return n == 1, err
	}}).FireCtx(ctx, m.trigger)
}
