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
	"github.com/getsphericon/sphericon/internal/kernel/emailcase"
	"github.com/getsphericon/sphericon/internal/kernel/totp"
)

// loginKind is the Kind under which a Staff member's failed logins are counted: its own,
// so a User of the same address never shares a counter.
const loginKind = throttle.KindStaffLogin

// staffStore is the Staff member's side of the login module's seam.
type staffStore struct{ m *Module }

// Lookup finds a Staff member by email, whatever its case. A second factor always follows a
// right password: the TOTP is mandatory, enrolled at the first sign-in.
func (s staffStore) Lookup(ctx context.Context, address string) (login.Account[*ent.StaffMember], bool, error) {
	op, err := s.m.ent.StaffMember.Query().Where(entstaffmember.Email(emailcase.Of(address))).Only(ctx)
	if ent.IsNotFound(err) {
		return login.Account[*ent.StaffMember]{}, false, nil
	}
	if err != nil {
		return login.Account[*ent.StaffMember]{}, false, err
	}
	return login.Account[*ent.StaffMember]{Principal: op, PasswordHash: op.PasswordHash, SecondFactor: true}, true, nil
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
	key, err := m.enrolment(ctx, res.Principal)
	if err != nil {
		return PasswordStep{}, err
	}
	return PasswordStep{Result: res, Enrolment: key}, nil
}

// Complete is the second login step, run by the login module. The session carries the epoch
// proved by the code check, including the increment when that step confirms an enrolment.
func (m *Module) Complete(ctx context.Context, challenge, code string) (login.SecondResult[*ent.StaffMember], error) {
	res, err := m.login.SecondFactor(ctx, challenge, code)
	if err != nil {
		return res, err
	}
	// Reloading here could issue a valid session for credentials changed after the proof.
	if !Enrolled(res.Principal) {
		res.Principal.SessionEpoch++
	}
	return res, nil
}

// Enrolled reports whether the Staff member has a confirmed TOTP.
func Enrolled(op *ent.StaffMember) bool {
	return op.TotpConfirmedAt != nil && op.TotpSecretEncrypted != ""
}

// enrolment is the pending TOTP key of a Staff member that has no confirmed one, nil
// for one that has. It is minted once and shown unchanged by every password step until
// confirmed, so a repeated password login can neither swap it nor invalidate the one
// being enrolled.
func (m *Module) enrolment(ctx context.Context, op *ent.StaffMember) (*totp.Key, error) {
	if Enrolled(op) {
		return nil, nil
	}
	// The password step's challenge stored the pending key (mintChallenge): read it back rather
	// than mint one more from op, which predates it.
	stored, err := m.ent.StaffMember.Get(ctx, op.ID)
	if err != nil {
		return nil, err
	}
	key, _, err := m.pendingEnrolment(ctx, stored)
	return key, err
}

// mintChallenge is the login module's Challenge: a Staff member without a confirmed
// TOTP gets a pending secret first (the one already pending when there is one), so there
// is never a path from the password alone to a session.
func (m *Module) mintChallenge(ctx context.Context, op *ent.StaffMember) (string, error) {
	if !Enrolled(op) {
		var err error
		if _, op, err = m.pendingEnrolment(ctx, op); err != nil {
			return "", err
		}
	}
	return m.challenges.Mint(authtoken.PurposeStaffLoginChallenge, op.ID, binding(op), ChallengeLifetime, nil)
}

// pendingEnrolment is the Staff member's unconfirmed TOTP key, minted on first use. The
// write is conditional on no secret being stored, so two password steps racing on a
// fresh Staff member agree on the winner's secret; the Staff member is returned as stored.
func (m *Module) pendingEnrolment(ctx context.Context, op *ent.StaffMember) (*totp.Key, *ent.StaffMember, error) {
	if Enrolled(op) {
		return nil, op, nil
	}
	if op.TotpSecretEncrypted == "" {
		key, err := totp.New(Issuer, op.Email)
		if err != nil {
			return nil, nil, err
		}
		sealed, err := m.cipher.Encrypt([]byte(key.Secret))
		if err != nil {
			return nil, nil, err
		}
		n, err := m.ent.StaffMember.Update().
			Where(entstaffmember.ID(op.ID), entstaffmember.TotpSecretEncryptedIsNil()).
			SetTotpSecretEncrypted(sealed).
			SetTotpLastStep(0).
			Save(ctx)
		if err != nil {
			return nil, nil, err
		}
		if op, err = m.ent.StaffMember.Get(ctx, op.ID); err != nil {
			return nil, nil, err
		}
		if Enrolled(op) {
			return nil, op, nil
		}
		if n == 1 {
			return key, op, nil
		}
	}
	raw, err := m.cipher.Decrypt(op.TotpSecretEncrypted)
	if err != nil {
		return nil, nil, err
	}
	key, err := totp.FromSecret(Issuer, op.Email, string(raw))
	return key, op, err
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
		if op, loadErr = m.ent.StaffMember.Get(ctx, id); loadErr != nil {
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
	return login.Pending[*ent.StaffMember]{Principal: op, Address: op.Email, Method: users.LoginPassword, Binding: held}, nil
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
	return verdict, tx.Commit()
}

func (m *Module) verify(ctx context.Context, tx *ent.Tx, id int64, held, code string) (login.Verdict, error) {
	op, err := tx.StaffMember.Query().Where(entstaffmember.ID(id)).ForUpdate().Only(ctx)
	if err != nil {
		return 0, err
	}
	if op.TotpSecretEncrypted == "" || binding(op) != held {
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
