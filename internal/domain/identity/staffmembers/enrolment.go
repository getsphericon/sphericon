package staffmembers

import (
	"context"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	entstaffmember "github.com/getsphericon/sphericon/ent/staffmember"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// enrolment is a Staff member's TOTP enrolment, kept as totp_confirmed_at: a machine (ADR 0109).
// The first accepted code confirms it; a reset (`sphericon staff reset-totp`) returns it to pending
// from either state, and the Staff member enrols again at the next login.
type enrolment string

const (
	enrolmentPending   enrolment = "pending"
	enrolmentConfirmed enrolment = "confirmed"
)

type enrolmentTrigger string

const (
	// triggerAccept is a code accepted at login: the first confirms the enrolment, a later one only
	// records its step.
	triggerAccept enrolmentTrigger = "accept"
	triggerReset  enrolmentTrigger = "reset"
)

func enrolmentOf(op *ent.StaffMember) enrolment {
	if op.TotpConfirmedAt != nil {
		return enrolmentConfirmed
	}
	return enrolmentPending
}

// enrolledAs is the condition that the Staff member's enrolment is still e: the compare-and-swap of
// a move from e.
func enrolledAs(e enrolment) predicate.StaffMember {
	if e == enrolmentConfirmed {
		return entstaffmember.TotpConfirmedAtNotNil()
	}
	return entstaffmember.TotpConfirmedAtIsNil()
}

// enrolmentMachine is the enrolment of op as read, over the write of storage (its Read is not
// called). A code accepted for a confirmed enrolment stays in it and still writes, through
// lifecycle.Loaded's action, to record the step. A reset of a pending enrolment re-enters it, so
// its Write still runs: it drops the pending key and ends the sessions. Fire it once.
func enrolmentMachine(op *ent.StaffMember, storage lifecycle.Storage[enrolment]) *stateless.StateMachine {
	m, rewrite := lifecycle.Loaded(enrolmentOf(op), storage.Write)
	m.Configure(enrolmentPending).
		Permit(triggerAccept, enrolmentConfirmed).
		PermitReentry(triggerReset)
	m.Configure(enrolmentConfirmed).
		InternalTransition(triggerAccept, rewrite).
		Permit(triggerReset, enrolmentPending)
	return m
}

// accept records the accepted step of op on tx. The first one confirms the pending enrolment: it
// also stamps totp_confirmed_at and bumps the session epoch.
func (m *Module) accept(ctx context.Context, tx *ent.Tx, op *ent.StaffMember, step int64) error {
	machine := enrolmentMachine(op, lifecycle.Storage[enrolment]{
		Write: func(ctx context.Context, from, to enrolment) (bool, error) {
			upd := tx.StaffMember.Update().
				Where(entstaffmember.ID(op.ID), enrolledAs(from)).
				SetTotpLastStep(step)
			if from != to {
				upd.SetTotpConfirmedAt(m.now()).AddSessionEpoch(1)
			}
			n, err := upd.Save(ctx)
			return n == 1, err
		},
	})
	return machine.FireCtx(ctx, triggerAccept)
}
