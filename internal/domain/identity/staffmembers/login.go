package staffmembers

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	entstaffmember "github.com/getsphericon/sphericon/ent/staffmember"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/kernel/authtoken"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/totp"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// loginKind is the Kind under which a Staff member's failed logins are counted: its own,
// so a User of the same address never shares a counter.
const loginKind = throttle.KindStaffLogin

var errLoginSuperseded = validation.Unauthorized("staff: login superseded", i18n.ErrorsInvalidCredentials)

// staffStore is the Staff member's side of the login module's seam.
type staffStore struct{ m *Module }

// Lookup finds a Staff member by email, whatever its case. A second factor always follows a
// right password: the TOTP is mandatory, enrolled at the first sign-in.
func (s staffStore) Lookup(ctx context.Context, address string) (login.Account[*ent.StaffMember], bool, error) {
	email := typedAddress(address)
	if email == "" {
		return login.Account[*ent.StaffMember]{}, false, nil
	}
	op, err := s.m.ent.StaffMember.Query().Where(entstaffmember.Email(email), entstaffmember.DisabledAtIsNil()).Only(ctx)
	if ent.IsNotFound(err) {
		return login.Account[*ent.StaffMember]{}, false, nil
	}
	if err != nil {
		return login.Account[*ent.StaffMember]{}, false, err
	}
	return login.Account[*ent.StaffMember]{Principal: op, PasswordHash: op.PasswordHash, SecondFactor: true}, true, nil
}

// typedAddress is a typed address in its Email case, empty when it is none: no Staff member holds it.
func typedAddress(raw string) emailaddress.Address {
	address, err := emailaddress.Parse(raw)
	if err != nil {
		return ""
	}
	return address
}

// newLogin builds the login module over the Staff member's adapter (ADR 0020, 0026).
func (m *Module) newLogin(counter login.Throttle) *login.Module[*ent.StaffMember] {
	return login.New(login.Config[*ent.StaffMember]{
		Throttle:  counter,
		Passwords: m.passwords,
		Store:     staffStore{m},
		Challenge: m.mintChallenge,
		Parse:     m.parseChallenge,
		Verify:    m.verifyCode,
	})
}

// PasswordStep is the answer of the password step: the login module's result and, while the
// Staff member has no confirmed TOTP, the pending key to enrol.
type PasswordStep struct {
	login.Result[*ent.StaffMember]

	// Enrolment is the pending TOTP key of a Staff member that has no confirmed one, nil for
	// one that has and for every outcome but login.SecondFactor.
	Enrolment *totp.Key
}

// CheckPassword is the first login step, run by the login module: the answer is a
// challenge (a Staff member always has a second step), never a session, with the key to enrol
// at first login. The sign-in must be on (Sessions is not nil): the surface is served only then.
func (m *Module) CheckPassword(ctx context.Context, email, password string) (PasswordStep, error) {
	res, err := m.login.Password(ctx, email, password)
	if err != nil || res.Outcome != login.SecondFactor {
		return PasswordStep{Result: res}, err
	}
	key, err := m.enrolment(res.Principal)
	if err != nil {
		return PasswordStep{}, err
	}
	return PasswordStep{Result: res, Enrolment: key}, nil
}

// Complete is the second login step. Its principal carries the session epoch at the moment the
// code was accepted.
func (m *Module) Complete(ctx context.Context, challenge, code string) (login.SecondResult[*ent.StaffMember], error) {
	return m.login.SecondFactor(ctx, challenge, code)
}

// Enrolled reports whether the Staff member has a confirmed TOTP.
func Enrolled(op *ent.StaffMember) bool {
	return op.TotpConfirmedAt != nil && op.TotpSecretEncrypted != ""
}

// enrolment reports the pending key bound to the challenge, using the same Staff member
// snapshot that mintChallenge signed.
func (m *Module) enrolment(op *ent.StaffMember) (*totp.Key, error) {
	if Enrolled(op) {
		return nil, nil
	}
	raw, err := m.cipher.Decrypt(op.TotpSecretEncrypted)
	if err != nil {
		return nil, err
	}
	return totp.FromSecret(Issuer, op.Email.String(), string(raw))
}

// mintChallenge is the login module's Challenge: a Staff member without a confirmed
// TOTP gets a pending secret first (the one already pending when there is one), so there
// is never a path from the password alone to a session.
func (m *Module) mintChallenge(ctx context.Context, op *ent.StaffMember) (string, error) {
	if !Enrolled(op) && op.TotpSecretEncrypted == "" {
		if err := m.prepareEnrolment(ctx, op); err != nil {
			return "", err
		}
	}
	return m.challenges.Mint(authtoken.PurposeStaffLoginChallenge, op.ID, binding(op), ChallengeLifetime, nil)
}

// prepareEnrolment supplies one pending key to concurrent password steps for the same
// session epoch. A concurrent credential reset ends the authority of the password check.
func (m *Module) prepareEnrolment(ctx context.Context, op *ent.StaffMember) error {
	key, err := totp.New(Issuer, op.Email.String())
	if err != nil {
		return err
	}
	sealed, err := m.cipher.Encrypt([]byte(key.Secret))
	if err != nil {
		return err
	}
	n, err := m.ent.StaffMember.Update().
		Where(entstaffmember.ID(op.ID), entstaffmember.SessionEpoch(op.SessionEpoch), entstaffmember.TotpSecretEncryptedIsNil(), entstaffmember.DisabledAtIsNil()).
		SetTotpSecretEncrypted(sealed).
		SetTotpLastStep(0).
		Save(ctx)
	if err != nil {
		return err
	}
	if n == 1 {
		op.TotpSecretEncrypted = sealed
		return nil
	}
	stored, err := m.ent.StaffMember.Get(ctx, op.ID)
	if err != nil {
		return err
	}
	if stored.DisabledAt != nil || stored.SessionEpoch != op.SessionEpoch {
		return errLoginSuperseded
	}
	op.TotpSecretEncrypted = stored.TotpSecretEncrypted
	return nil
}

// binding is the value a login challenge is keyed to: it changes on every accepted
// code, session epoch bump, password change and TOTP enrolment or reset, which makes
// the challenge single-use with no store of spent ones.
func binding(op *ent.StaffMember) string {
	return fmt.Sprintf("%d|%d|%t|%s|%s", op.SessionEpoch, op.TotpLastStep, Enrolled(op), op.PasswordHash, op.TotpSecretEncrypted)
}

// parseChallenge is the login module's Parse: the Staff member a still-valid challenge
// was minted for and the binding it verifies under.
func (m *Module) parseChallenge(ctx context.Context, challenge string) (login.Pending[*ent.StaffMember], error) {
	var (
		op      *ent.StaffMember
		held    string
		loadErr error
	)
	_, _, err := m.challenges.Parse(challenge, authtoken.PurposeStaffLoginChallenge, func(id int64) (string, error) {
		if op, loadErr = m.ent.StaffMember.Query().Where(entstaffmember.ID(id), entstaffmember.DisabledAtIsNil()).Only(ctx); loadErr != nil {
			return "", loadErr
		}
		held = binding(op)
		return held, nil
	})
	if loadErr != nil && !ent.IsNotFound(loadErr) {
		return login.Pending[*ent.StaffMember]{}, loadErr
	}
	if err != nil {
		return login.Pending[*ent.StaffMember]{}, fmt.Errorf("%w: %w", login.ErrNoChallenge, err)
	}
	return login.Pending[*ent.StaffMember]{Principal: op, Address: op.Email.String(), Method: users.LoginPassword, Binding: held}, nil
}

// verifyCode is the login module's Verify: the code check in a transaction with the
// Staff member row locked and the binding re-checked, so two steps racing on one
// challenge cannot both succeed. At first login the code also confirms the enrolment
// (and bumps the session epoch). A wrong code changes nothing, so rolling back loses
// nothing.
func (m *Module) verifyCode(ctx context.Context, p login.Pending[*ent.StaffMember], code string) (login.Verdict, error) {
	tx, err := m.ent.Tx(ctx)
	if err != nil {
		return 0, err
	}
	verdict, err := m.verify(ctx, tx, p.Principal.ID, p.Binding, code)
	if err != nil || verdict != login.CodeAccepted {
		_ = tx.Rollback()
		return verdict, err
	}
	stored, err := tx.StaffMember.Get(ctx, p.Principal.ID)
	if err != nil {
		_ = tx.Rollback()
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	*p.Principal = *stored
	return verdict, nil
}

func (m *Module) verify(ctx context.Context, tx *ent.Tx, id int64, held, code string) (login.Verdict, error) {
	op, err := tx.StaffMember.Query().Where(entstaffmember.ID(id)).ForUpdate().Only(ctx)
	if err != nil {
		return 0, err
	}
	if op.DisabledAt != nil || op.TotpSecretEncrypted == "" || binding(op) != held {
		return login.ChallengeGone, nil
	}
	raw, err := m.cipher.Decrypt(op.TotpSecretEncrypted)
	if err != nil {
		return 0, err
	}
	step, ok, err := totp.Match(string(raw), code, m.now(), op.TotpLastStep)
	if err != nil {
		return 0, err
	}
	if !ok {
		return login.CodeWrong, nil
	}
	return login.CodeAccepted, m.accept(ctx, tx, op, step)
}
