package secondfactors

import (
	"cmp"
	"context"
	"time"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/secondfactor"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// state projects the secret and confirmation moment, without a status column of its own.
type state string

const (
	factorNone    state = "none"
	factorPending state = "pending"
	factorActive  state = "active"
)

// trigger is one operation on the User's factor.
type trigger string

const (
	factorStart      trigger = "start"
	factorConfirm    trigger = "confirm"
	factorVerify     trigger = "verify"
	factorRegenerate trigger = "regenerate"
	factorDisable    trigger = "disable"
	factorReset      trigger = "reset"
)

// change carries the new secret on Start, or the matched TOTP step on Confirm and Verify. A
// zero step on Verify fences recovery-code consumption in the same transaction. stale marks a
// Confirm of an enrollment other than the pending one; held marks a Reset of a User who holds
// Passkeys.
type change struct {
	trigger      trigger
	sealedSecret string
	step         int64
	stale        bool
	held         bool
	at           time.Time
}

// stateOf is the state of the factor row f; nil is a User who never enrolled.
func stateOf(f *ent.SecondFactor) state {
	if f == nil || f.SecretEncrypted == "" {
		return factorNone
	}
	if f.ConfirmedAt == nil {
		return factorPending
	}
	return factorActive
}

// active reports whether f is a confirmed Second factor. A pending enrollment is not one.
func active(f *ent.SecondFactor) bool { return stateOf(f) == factorActive }

// activePredicate is active as the condition of a query.
func activePredicate() predicate.SecondFactor {
	return secondfactor.And(secondfactor.ConfirmedAtNotNil(), secondfactor.SecretEncryptedNEQ(""))
}

// newMachine declares the entire lifecycle of the factor row before (nil for a User who never
// enrolled). Fire c.trigger once in the transaction of storage. storage.Write is the
// compare-and-swap of the factor row (ADR 0109); its Read is not called, since the machine reads
// the state of before. Internal transitions write through lifecycle.Loaded's action. A reset from
// none (a User who holds only Passkeys) still bumps the session epoch, which fences the removal of
// the Passkeys, and is refused when the User holds none either. The table names the refusals
// (ADR 0208): no pending enrollment to confirm, a stale one, a factor already active, none active
// to act on, nothing to reset. A code's TOTP step is no move's condition: the code is
// matched past the factor's last accepted step (totpStep), and the write's compare-and-swap on that
// step fences a race.
func newMachine(before *ent.SecondFactor, c change, storage lifecycle.Storage[state]) *stateless.StateMachine {
	machine, internal := lifecycle.Loaded(stateOf(before), storage.Write)
	refuse := lifecycle.Refusing(machine)
	hasSecret := func(context.Context, ...any) bool { return c.sealedSecret != "" }
	machine.Configure(factorNone).
		Permit(factorStart, factorPending, hasSecret).
		InternalTransition(factorReset, internal, refuse.Unless(!c.held, ErrNothingToReset)).
		Ignore(factorConfirm, refuse.Refuse(ErrNoPending))
	machine.Configure(factorPending).
		InternalTransition(factorStart, internal, hasSecret).
		Permit(factorConfirm, factorActive, refuse.Unless(c.stale, ErrEnrollmentChanged)).
		Permit(factorReset, factorNone)
	for _, inactive := range []state{factorNone, factorPending} {
		machine.Configure(inactive).
			Ignore(factorVerify, refuse.Refuse(ErrNotActive)).
			Ignore(factorRegenerate, refuse.Refuse(ErrNotActive)).
			Ignore(factorDisable, refuse.Refuse(ErrNotActive))
	}
	machine.Configure(factorActive).
		InternalTransition(factorVerify, internal).
		InternalTransition(factorRegenerate, internal).
		Permit(factorDisable, factorNone).
		Permit(factorReset, factorNone).
		Ignore(factorStart, refuse.Refuse(ErrAlreadyActive)).
		Ignore(factorConfirm, refuse.Refuse(ErrAlreadyActive))
	return machine
}

// decide fires c on the table of before over a write that stores nothing (ADR 0208): the refusal
// the table names, before the work a change runs between the decision and its write (matching a
// code against the factor's secret).
func decide(ctx context.Context, before *ent.SecondFactor, c change) error {
	_, err := lifecycle.Decide(ctx, func(write lifecycle.Write[state]) *stateless.StateMachine {
		return newMachine(before, c, lifecycle.Storage[state]{Write: write})
	}, c.trigger)
	return err
}

// endsSessions is whether a change ends every session of the User: confirming, regenerating the
// Recovery codes, disabling and resetting bump the session epoch, opening a QR code and a second
// step do not.
func endsSessions(t trigger) bool {
	switch t {
	case factorConfirm, factorRegenerate, factorDisable, factorReset:
		return true
	case factorStart, factorVerify:
		return false
	}
	return false
}

// snapshot is the User (its session epoch and password) and its factor row (nil when it never
// enrolled): what a change checked, and what it leaves stored (the epoch moved when the change
// ends sessions).
type snapshot struct {
	User   *ent.User
	Factor *ent.SecondFactor
}

// move atomically consumes the snapshot that was checked: the User's session epoch and password
// and the factor's secret, enrollment identity, confirmation and accepted step. A stale operation
// never acts on a newer factor or on a User whose password or sessions moved meanwhile. The User
// row is written before the factor row, the order every change and the second step lock them in.
// The caller writes Recovery codes and audit/outbox entries on tx after this move.
func (m *Module) move(ctx context.Context, tx *ent.Client, before snapshot, c change) (snapshot, error) {
	out := before
	machine := newMachine(before.Factor, c, lifecycle.Storage[state]{Write: func(ctx context.Context, _, _ state) (bool, error) {
		if endsSessions(c.trigger) {
			saved, err := m.users.BumpSessionEpochFromIn(ctx, tx, before.User)
			if err != nil || saved == nil {
				return false, err
			}
			out.User = saved
		}
		if before.Factor == nil {
			return writeFirst(ctx, tx, before.User.ID, c, &out)
		}
		update := tx.SecondFactor.UpdateOneID(before.Factor.ID).Where(unchanged(before.Factor)...)
		switch c.trigger {
		case factorStart:
			update.SetGeneration(before.Factor.Generation + 1).SetSecretEncrypted(c.sealedSecret).
				ClearConfirmedAt().SetLastStep(0)
		case factorConfirm:
			update.SetConfirmedAt(c.at).SetLastStep(c.step)
		case factorVerify, factorRegenerate:
			// Without a TOTP step (a Recovery code, a regeneration) the accepted one stays.
			update.SetLastStep(cmp.Or(c.step, before.Factor.LastStep))
		case factorDisable, factorReset:
			update.ClearSecretEncrypted().ClearConfirmedAt().SetLastStep(0)
		}
		saved, err := update.Save(ctx)
		if ent.IsNotFound(err) {
			return false, nil
		}
		out.Factor = saved
		return err == nil, err
	}})
	if err := machine.FireCtx(ctx, c.trigger); err != nil {
		return snapshot{}, err
	}
	return out, nil
}

// writeFirst is the change of a User who never enrolled: Start creates the factor row with the
// first enrollment identity (a concurrent first Start waits for the User row, so it finds the factor
// this one stored; false, a stale change, if a row is there all the same), and a Reset
// (of a User who holds only Passkeys) has no factor row to write.
func writeFirst(ctx context.Context, tx *ent.Client, userID int64, c change, out *snapshot) (bool, error) {
	if c.trigger != factorStart {
		return true, nil
	}
	id, err := tx.SecondFactor.Create().
		SetUserID(userID).
		SetGeneration(1).
		SetSecretEncrypted(c.sealedSecret).
		OnConflictColumns(secondfactor.FieldUserID).
		DoNothing().
		ID(ctx)
	created, err := db.Inserted(err)
	if err != nil || !created {
		return false, err
	}
	out.Factor, err = tx.SecondFactor.Get(ctx, id)
	return err == nil, err
}

// unchanged is the condition the factor row is still before: its enrollment identity, secret,
// confirmation and accepted step. Every change of the row is a compare-and-swap on it, so a stale
// operation never acts on a newer factor.
func unchanged(before *ent.SecondFactor) []predicate.SecondFactor {
	predicates := []predicate.SecondFactor{
		secondfactor.GenerationEQ(before.Generation),
		secondfactor.LastStepEQ(before.LastStep),
	}
	if before.SecretEncrypted == "" {
		predicates = append(predicates, secondfactor.Or(secondfactor.SecretEncryptedIsNil(), secondfactor.SecretEncryptedEQ("")))
	} else {
		predicates = append(predicates, secondfactor.SecretEncryptedEQ(before.SecretEncrypted))
	}
	if before.ConfirmedAt == nil {
		predicates = append(predicates, secondfactor.ConfirmedAtIsNil())
	} else {
		predicates = append(predicates, secondfactor.ConfirmedAtEQ(*before.ConfirmedAt))
	}
	return predicates
}
