package login

import (
	"context"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ProvePasswordInput is the account a password is proven against and the password as typed.
type ProvePasswordInput struct {
	// Address is the account's throttle key.
	Address string
	// PasswordHash is the account's stored hash, empty for an account without a password.
	PasswordHash string
	Password     string
}

// errPasswordRequired is ProvePassword's refusal of a blank password, under the request's
// currentPassword field. A blank password is never an account's, so the refusal costs nothing:
// the throttle is neither consulted nor counted, and the client need not stop a blank one itself.
var errPasswordRequired = validation.RefuseField(fieldname.CurrentPassword, "login: the current password is required",
	i18n.ErrorsCurrentPasswordRequired)

// ProvePassword is the one path every password-gated action takes (second-factor enrol, disable
// and regenerate, a profile password or email change, User deletion): the same throttle as the
// first step (consulted first, so a right password is refused while the delay runs, with the
// *ratelimit.WaitError every surface answers as the password step's 429), the same decoy for an
// account without a password, and a failure counted on the same budget as a login failure. The
// caller holds the account (users.Module), so it passes its address and hash. It is nil when
// the password is the account's, errPasswordRequired (under its field) when it is blank, and
// ErrPasswordIncorrect when it is not the account's.
func (m *Module[P]) ProvePassword(ctx context.Context, in ProvePasswordInput) error {
	if in.Password == "" {
		return validation.Fields(errPasswordRequired)
	}
	if err := m.cfg.Throttle.Check(ctx, in.Address); err != nil {
		return err
	}
	if m.verify(in.PasswordHash, in.Password) {
		return nil
	}
	if err := m.cfg.Throttle.RecordFailure(ctx, in.Address); err != nil {
		return err
	}
	return ErrPasswordIncorrect
}

// CheckThrottle consults the address's delay without proving anything, for a profile action
// whose proof is not the password (a mailed link) but which then takes a second-step code the
// caller counts with CountFailure: while the delay runs it is the *ratelimit.WaitError of the
// per-account login policy and a code is not even checked, so the code cannot be guessed past the
// budget. It is the same throttle ProvePassword consults first.
func (m *Module[P]) CheckThrottle(ctx context.Context, address string) error {
	return m.cfg.Throttle.Check(ctx, address)
}

// CountFailure counts one wrong second-step code of an already proven password on the
// address's budget, the same budget a wrong password feeds (a profile action that asks for
// the password and then a code, such as User deletion).
func (m *Module[P]) CountFailure(ctx context.Context, address string) error {
	return m.cfg.Throttle.RecordFailure(ctx, address)
}
