package secondfactors

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/recoverycode"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// ErrNothingToReset refuses a reset of a member who has neither an active or pending Second factor
// nor a Passkey, so it has nothing to clear: a refusal of the member's state (409), listed under the
// `member` the reset names.
var ErrNothingToReset = validation.ConflictField(memberships.FieldMember, "secondfactor: the member has no second factor or passkey", i18n.ErrorsSecondFactorResetNothing)

// ErrNoSuchUser is what ResetByStaff fails with for text that is no address, which no User holds.
var ErrNoSuchUser = errors.New("secondfactor: no user holds the address")

// WorkspaceFactors administers the Second-factor requirement for Workspace Members.
type WorkspaceFactors struct {
	factors *Module
	members *memberships.Module
}

// NewWorkspaceFactors builds Workspace resets and deadline reminders.
func NewWorkspaceFactors(factors *Module, members *memberships.Module) *WorkspaceFactors {
	return &WorkspaceFactors{factors: factors, members: members}
}

// Reset is the Second factor reset (GLOSSARY, ADR 0020, ADR 0177): it clears the Second factor,
// Recovery codes and Passkeys of the member whose Membership is membershipID in the Workspace
// behind s, so they can enroll again after losing both their authenticator and their codes, and
// bumps their session epoch, ending every session of theirs. These are the User's, not the
// Workspace's, so the caller may reset them only where they may reset the member in every Workspace
// of theirs, read in the reset's transaction: in this one as
// memberships.Module.SecondFactorResetTarget decides (owners:manage for an Owner's, never their
// own), in the others as memberships.Module.SecondFactorResetElsewhereIn decides
// (memberships.ErrSecondFactorResetElsewhere). The reset is then told as resetAndTellIn tells it.
// ErrNothingToReset without an active or pending factor or a Passkey (nothing changes).
func (m *WorkspaceFactors) Reset(ctx context.Context, s *scoped.Scoped, membershipID int64, caller memberships.Caller) error {
	return m.factors.bus.WithinTx(ctx, func(tx *ent.Client) error {
		ts := scoped.New(tx, s.WorkspaceID())
		// The member's User row comes before the caller's Membership, which the check below locks: the
		// order of the member's own deletion. A member who is gone is that check's to refuse.
		member, err := ts.Membership().Get(ctx, membershipID)
		if err == nil {
			_, err = m.factors.users.LockForChangeIn(ctx, tx, member.UserID)
		}
		if err != nil && !ent.IsNotFound(err) {
			return err
		}
		target, err := m.members.SecondFactorResetTarget(ctx, ts, memberships.SecondFactorResetTargetInput{
			CallerID: caller.User().ID, TargetID: membershipID,
		})
		if err != nil {
			return err
		}
		unscoped, err := m.factors.bus.UnscopedIn(tx)
		if err != nil {
			return err
		}
		err = m.members.SecondFactorResetElsewhereIn(ctx, unscoped, memberships.SecondFactorResetElsewhereInput{CallerID: caller.User().ID, Target: target})
		if err != nil {
			return err
		}
		return m.factors.resetAndTellIn(ctx, tx, target.UserID, caller.Actor)
	})
}

// ResetByStaff is Reset from the staff member command, of the User with this login email
// (whatever its case; an unknown one fails as `user "<email>"`, ErrNoSuchUser for text that is no
// address), by platform staff at the command
// line (events.CLIStaff, shown to customers as "Sphericon staff"), told as resetAndTellIn tells it.
func (m *Module) ResetByStaff(ctx context.Context, email string) error {
	address, err := emailaddress.Parse(email)
	if err != nil {
		return fmt.Errorf("user %q: %w", email, ErrNoSuchUser)
	}
	actor := events.CLIStaff()
	return m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		target, err := m.users.UserByEmailIn(ctx, tx, address)
		if err != nil {
			return fmt.Errorf("user %q: %w", email, err)
		}
		return m.resetAndTellIn(ctx, tx, target.ID, actor)
	})
}

// resetAndTellIn resets the User's Second factor on the transaction tx (resetIn) and tells of it:
// `user.second_factor_reset` by actor in the log of every Workspace the User holds a Membership in,
// and identityevents.SecondFactorReset, whose Notice mails the User (ADR 0177).
func (m *Module) resetAndTellIn(ctx context.Context, tx *ent.Client, userID int64, actor events.Actor) error {
	u, err := m.resetIn(ctx, tx, userID)
	if err != nil {
		return err
	}
	if err := m.users.RecordActionOnUser(ctx, tx, users.ActionOnUser{Actor: actor, User: u, Action: auditaction.UserSecondFactorReset}); err != nil {
		return err
	}
	return m.bus.PublishIn(ctx, tx, &identityevents.SecondFactorReset{UserID: u.ID, Email: u.Email.String()})
}

// ClearFactorAndPasskeysIn clears whatever Second factor, Recovery codes and Passkeys the User holds on the
// transaction tx, as a reset does, without asking that there be any: the first proof of an address
// drops what was set up before it (ADR 0170). It returns the User as it stands afterwards.
func (m *Module) ClearFactorAndPasskeysIn(ctx context.Context, tx *ent.Client, userID int64) (*ent.User, error) {
	u, err := m.resetIn(ctx, tx, userID)
	if errors.Is(err, ErrNothingToReset) {
		return tx.User.Get(ctx, userID)
	}
	return u, err
}

// ClearAddedSinceIn drops, on the transaction tx, what the User's second step and Passkeys gained
// at or after since, the confirmation of an email change being undone (ADR 0198): a Second factor
// confirmed since with its Recovery codes, else the Recovery codes generated since, and the
// Passkeys registered since. The caller ends the User's sessions.
func (m *Module) ClearAddedSinceIn(ctx context.Context, tx *ent.Client, userID int64, since time.Time) error {
	before, err := m.lockedIn(ctx, tx, userID)
	if err != nil {
		return err
	}
	if f := before.Factor; f != nil && f.ConfirmedAt != nil && !f.ConfirmedAt.Before(since) {
		held, err := m.passkeys.HeldIn(ctx, tx, userID)
		if err != nil {
			return err
		}
		if _, err := m.remove(ctx, tx, before, change{trigger: factorReset, held: held}); err != nil {
			return err
		}
	} else if _, err := tx.RecoveryCode.Delete().Where(recoverycode.UserID(userID), recoverycode.CreatedAtGTE(since)).Exec(ctx); err != nil {
		return err
	}
	return m.passkeys.RemoveAddedSinceIn(ctx, tx, userID, since)
}

// resetIn clears the User's factor (a pending enrollment included), Recovery codes and Passkeys on
// the transaction tx and returns the User with its session epoch bumped. A User without a factor
// row (one who holds only Passkeys) still has the epoch bumped; one who holds neither is
// ErrNothingToReset, which the factor's table names. The User row is locked before the factor is
// read, so a change of the factor in flight is waited for and what it stored is cleared too. The
// factor's move comes first, the lock order of every change of the factor: the User row, the factor
// row, then the codes.
func (m *Module) resetIn(ctx context.Context, tx *ent.Client, userID int64) (*ent.User, error) {
	before, err := m.lockedIn(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	held, err := m.passkeys.HeldIn(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	removed, err := m.remove(ctx, tx, before, change{trigger: factorReset, held: held})
	if err != nil {
		return nil, err
	}
	if err := m.passkeys.RemoveAllIn(ctx, tx, userID); err != nil {
		return nil, err
	}
	return removed.User, nil
}
