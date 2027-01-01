package holds

import (
	"context"
	"errors"
	"time"

	"github.com/getsphericon/sphericon/ent"
	enthold "github.com/getsphericon/sphericon/ent/hold"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/holdbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// The unique constraints of the Holds and the Organizations' holds (ADR 0106): no client can break
// them.
var _ = db.Declare(
	db.Fault("holds_workspace_key_setter", "a hold is written with ON CONFLICT DO NOTHING, and a first set that finds one renews it"),
	db.Fault("organization_holds_key_setter", "a hold is written with ON CONFLICT DO NOTHING, and a first set that finds one renews it"),
)

// Input is what a setter states about a hold.
type Input struct {
	ReasonCode string
	Message    string
	// ActionURL is where the Workspace's Owners and Admins can resolve the hold; nil for none.
	ActionURL *string
	ExpiresAt time.Time
}

// MaxExpiry is how far ahead a hold's expiry may be set: a service that stops renewing frees the
// Workspace by then. It is longer than any month, for a hold that lasts to the end of one.
const MaxExpiry = 32 * 24 * time.Hour

// SetInput is a hold a setter sets: its key, who sets it and what it states.
type SetInput struct {
	Key           string
	SetBy         string
	StaffMemberID *int64
	Hold          Input
}

var (
	// ErrExpiryInPast refuses a hold that would already have lapsed.
	ErrExpiryInPast = validation.RefuseField(fieldname.ExpiresAt, "holds: a hold's expiry must be in the future",
		i18n.ErrorsHoldExpiryInPast)
	// ErrTooLong refuses a hold whose expiry is beyond MaxExpiry; the refusal names
	// the maximum.
	ErrTooLong = validation.RefuseField(fieldname.ExpiresAt, "holds: a hold's expiry is too far ahead", i18n.ErrorsHoldTooLong)
	// ErrActionURL refuses an action URL that is not an absolute https URL: it is shown to the
	// Workspace's Owners as a link, so no other scheme and no credentials in it.
	ErrActionURL = validation.RefuseField(fieldname.ActionURL, "holds: a hold's action URL must be an absolute https URL",
		i18n.ErrorsHoldActionUrlInvalid)
)

// check refuses an input the rules of a hold refuse: the contract's bounds of the reason code, the
// message and the action URL (package bounds), an action URL that is no absolute https URL without
// credentials, and an expiry that is not ahead of now or further than MaxExpiry from it.
func (in Input) check(now time.Time) error {
	if err := validation.Length(fieldname.ReasonCode, in.ReasonCode,
		holdbounds.ReasonCodeMinLength, holdbounds.ReasonCodeMaxLength); err != nil {
		return err
	}
	if err := validation.Pattern(fieldname.ReasonCode, in.ReasonCode, holdbounds.ReasonCodePattern); err != nil {
		return err
	}
	if err := validation.Length(fieldname.Message, in.Message, holdbounds.MessageMinLength, holdbounds.MessageMaxLength); err != nil {
		return err
	}
	if in.ActionURL != nil {
		if err := validation.MaxLength(fieldname.ActionURL, *in.ActionURL, holdbounds.ActionURLMaxLength); err != nil {
			return err
		}
		if err := validation.Pattern(fieldname.ActionURL, *in.ActionURL, holdbounds.ActionURLPattern); err != nil {
			return err
		}
		if !validation.AbsoluteHTTPS(*in.ActionURL) {
			return ErrActionURL
		}
	}
	if !in.ExpiresAt.After(now) {
		return ErrExpiryInPast
	}
	if in.ExpiresAt.After(now.Add(MaxExpiry)) {
		return ErrTooLong.With(i18n.Msg(i18n.ReasonsAtMostFromNow, map[string]any{"Max": MaxExpiry.String()}))
	}
	return nil
}

// Change is the outcome of setting or clearing a hold: the hold concerned (nil when a clear
// found none) and whether the call changed anything.
type Change struct {
	Hold    *ent.Hold
	Changed bool
}

// Set sets the hold under in.Key on the scope's Workspace, or renews it when it exists: one call
// does both and repeating it is harmless (Changed is false when the stored hold already says
// what in.Hold says). in.SetBy names who set it. The hold is refused when the rules of a hold
// refuse it (its bounds, its action URL, its expiry against the clock and the module's maximum);
// nothing is set then.
func (h *Holds) Set(ctx context.Context, s *scoped.Scoped, in SetInput) (Change, error) {
	now := h.now()
	if err := in.Hold.check(now); err != nil {
		return Change{}, err
	}
	start := now.UTC().Truncate(time.Microsecond)
	key, setBy, hold := in.Key, in.SetBy, in.Hold
	after, before, changed, err := set(holdWrite[*ent.Hold]{
		find: func() (*ent.Hold, error) {
			return s.Hold().Query().Where(enthold.Key(key), ownedBy(in.StaffMemberID)).Only(ctx)
		},
		create: func() (*ent.Hold, bool, error) {
			id, err := s.Hold().Create().
				SetCreatedAt(start).SetKey(key).SetReasonCode(hold.ReasonCode).SetMessage(hold.Message).SetNillableActionURL(hold.ActionURL).
				SetExpiresAt(hold.ExpiresAt).SetSetBy(setBy).SetNillableStaffMemberID(in.StaffMemberID).
				OnConflictColumns(enthold.FieldWorkspaceID, enthold.FieldKey, enthold.FieldStaffMemberID).DoNothing().
				ID(ctx)
			inserted, err := db.Inserted(err)
			if err != nil || !inserted {
				return nil, false, err
			}
			created, err := s.Hold().Get(ctx, id)
			return created, true, err
		},
		same: func(existing *ent.Hold) bool { return same(termsOf(existing), hold) },
		renew: func(existing *ent.Hold) (*ent.Hold, error) {
			// Recheck the expiry in the update: a concurrent setter may already have reactivated it.
			update := s.Hold().UpdateOneID(existing.ID).Where(enthold.ExpiresAtEQ(existing.ExpiresAt), ownedBy(in.StaffMemberID)).
				SetReasonCode(hold.ReasonCode).SetMessage(hold.Message).
				SetExpiresAt(hold.ExpiresAt).SetSetBy(setBy)
			if !existing.ExpiresAt.After(now) {
				update.SetReactivatedAt(start)
			}
			if hold.ActionURL != nil {
				update.SetActionURL(*hold.ActionURL)
			} else {
				update.ClearActionURL()
			}
			return update.Save(ctx)
		},
	})
	if err != nil {
		return Change{}, err
	}
	if !changed {
		return Change{Hold: before}, nil
	}
	return Change{Hold: after, Changed: true}, nil
}

// holdWrite is how set reads and writes one hold, a Workspace's or an Organization's.
type holdWrite[H comparable] struct {
	// find is the setter's hold under the key.
	find func() (H, error)
	// create makes it; false when a concurrent first set took the key.
	create func() (H, bool, error)
	// same reports whether the stored hold says what is set.
	same func(H) bool
	// renew restates the stored hold; an ent NotFound error when it changed meanwhile.
	renew func(H) (H, error)
}

// set creates the hold or renews the one there is: after is what stands, before what stood, zero
// for a new one, and changed whether anything was written.
func set[H comparable](w holdWrite[H]) (after, before H, changed bool, err error) {
	var none H
	// A concurrent first set of the same key inserts nothing; the retry then finds the row
	// and renews it.
	for range 2 {
		existing, err := w.find()
		switch {
		case ent.IsNotFound(err):
			created, inserted, err := w.create()
			if err != nil {
				return none, none, false, err
			}
			if !inserted {
				continue
			}
			return created, none, true, nil
		case err != nil:
			return none, none, false, err
		}
		if w.same(existing) {
			return existing, existing, false, nil
		}
		updated, err := w.renew(existing)
		if ent.IsNotFound(err) {
			continue
		}
		if err != nil {
			return none, none, false, err
		}
		return updated, existing, true, nil
	}
	return none, none, false, errors.New("holds: could not set the hold: it kept changing under us")
}

// ClearInput identifies the hold's key and owner. A nil Staff member ID selects Service holds.
type ClearInput struct {
	Key           string
	StaffMemberID *int64
}

// Clear removes a hold owned by the setter. Clearing a missing hold succeeds and changes nothing.
func (h *Holds) Clear(ctx context.Context, s *scoped.Scoped, in ClearInput) (Change, error) {
	owner := ownedBy(in.StaffMemberID)
	existing, err := s.Hold().Query().Where(enthold.Key(in.Key), owner).Only(ctx)
	if ent.IsNotFound(err) {
		return Change{}, nil
	}
	if err != nil {
		return Change{}, err
	}
	err = s.Hold().DeleteOneID(existing.ID).Where(owner).Exec(ctx)
	if ent.IsNotFound(err) {
		return Change{}, nil
	}
	return Change{Hold: existing, Changed: err == nil}, err
}

func ownedBy(staffMemberID *int64) predicate.Hold {
	if staffMemberID == nil {
		return enthold.StaffMemberIDIsNil()
	}
	return enthold.StaffMemberIDEQ(*staffMemberID)
}

// same reports whether the stored hold already says what in says. Timestamps are compared at
// the database's microsecond precision.
func same(stored, in Input) bool {
	return stored.ReasonCode == in.ReasonCode && stored.Message == in.Message && optional.Equal(stored.ActionURL, in.ActionURL) &&
		stored.ExpiresAt.Truncate(time.Microsecond).Equal(in.ExpiresAt.Truncate(time.Microsecond))
}

// termsOf is what the stored hold of a Workspace states.
func termsOf(h *ent.Hold) Input {
	return Input{ReasonCode: h.ReasonCode, Message: h.Message, ActionURL: h.ActionURL, ExpiresAt: h.ExpiresAt}
}
