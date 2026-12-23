package staffmembers

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/ent"
	entstaffmember "github.com/getsphericon/sphericon/ent/staffmember"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/kernel/authtoken"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/totp"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var (
	errReplacementExpired = validation.Conflict("staff: authenticator replacement expired", i18n.ErrorsStaffReplacementExpired)
	errCredentialsChanged = validation.Conflict("staff: credentials or verification step changed", i18n.ErrorsStaffCredentialsChanged)
	errCurrentPassword    = validation.Refuse("staff: current password incorrect", i18n.ErrorsCurrentPasswordIncorrect)
	errInvalidCode        = validation.Refuse("staff: invalid authenticator code", i18n.ErrorsSecondFactorCodeInvalid)
)

type ChangePasswordInput struct {
	CurrentPassword string
	NewPassword     string
	Code            string
}

// ChangePassword proves the current credentials, then stores the password and ends every session.
func (m *Module) ChangePassword(ctx context.Context, op *ent.StaffMember, in ChangePasswordInput) error {
	if err := validation.Fields(validation.Password(fieldname.NewPassword, in.NewPassword)); err != nil {
		return err
	}
	step, err := m.proveCredentials(ctx, op, in.CurrentPassword, in.Code)
	if err != nil {
		return err
	}
	hash, err := m.passwords.Hash(in.NewPassword)
	if err != nil {
		return err
	}
	return saveCredentials(ctx, m.credentialUpdate(op).SetPasswordHash(hash).SetTotpLastStep(step))
}

// StartAuthenticatorReplacement prepares a candidate key without changing the stored factor.
func (m *Module) StartAuthenticatorReplacement(op *ent.StaffMember) (*totp.Key, string, error) {
	if !Enrolled(op) {
		return nil, "", ErrUnauthorized
	}
	key, sealed, err := m.newKey(op.Email.String())
	if err != nil {
		return nil, "", err
	}
	challenge, err := m.challenges.Mint(authtoken.PurposeStaffAuthenticatorReplacement, op.ID,
		strconv.FormatInt(op.SessionEpoch, 10), ChallengeLifetime, map[string]string{"key": sealed})
	return key, challenge, err
}

type ReplaceAuthenticatorInput struct {
	Challenge       string
	CurrentPassword string
	Code            string
	NewCode         string
}

// ReplaceAuthenticator proves both factors before switching the key and ending every session.
func (m *Module) ReplaceAuthenticator(ctx context.Context, op *ent.StaffMember, in ReplaceAuthenticatorInput) error {
	_, extra, err := m.challenges.Parse(in.Challenge, authtoken.PurposeStaffAuthenticatorReplacement, func(id int64) (string, error) {
		if id != op.ID {
			return "", errReplacementExpired
		}
		return strconv.FormatInt(op.SessionEpoch, 10), nil
	})
	if err != nil {
		return errReplacementExpired
	}
	if _, err := m.proveCredentials(ctx, op, in.CurrentPassword, in.Code); err != nil {
		return err
	}
	sealed := extra["key"]
	_, step, ok, err := m.matchCode(sealed, in.NewCode, m.now(), 0)
	if err != nil {
		return err
	}
	if !ok {
		return m.rejectCode(ctx, op.Email.String(), fieldname.NewCode)
	}
	return saveCredentials(ctx, m.credentialUpdate(op).SetTotpSecretEncrypted(sealed).SetTotpLastStep(step))
}

func (m *Module) proveCredentials(ctx context.Context, op *ent.StaffMember, password, code string) (int64, error) {
	if !Enrolled(op) {
		return 0, ErrUnauthorized
	}
	if err := m.login.ProvePassword(ctx, login.ProvePasswordInput{
		Address: op.Email.String(), PasswordHash: op.PasswordHash, Password: password,
	}); err != nil {
		if errors.Is(err, login.ErrPasswordIncorrect) {
			return 0, validation.Fields(errCurrentPassword.On(fieldname.CurrentPassword))
		}
		return 0, err
	}
	_, step, ok, err := m.matchCode(op.TotpSecretEncrypted, code, m.now(), op.TotpLastStep)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, m.rejectCode(ctx, op.Email.String(), fieldname.Code)
	}
	return step, nil
}

func (m *Module) rejectCode(ctx context.Context, email, field string) error {
	if err := m.login.CountFailure(ctx, email); err != nil {
		return err
	}
	return validation.Fields(errInvalidCode.On(field))
}

// newKey is a new authenticator key of account and its secret sealed for storage.
func (m *Module) newKey(account string) (*totp.Key, string, error) {
	key, err := totp.New(Issuer, account)
	if err != nil {
		return nil, "", err
	}
	sealed, err := m.cipher.Encrypt([]byte(key.Secret))
	return key, sealed, err
}

// matchCode opens the sealed secret and matches code against it at now, past the step after
// (totp.Match). It returns the opened secret too.
func (m *Module) matchCode(sealed, code string, now time.Time, after int64) (raw []byte, step int64, ok bool, err error) {
	raw, err = m.cipher.Decrypt(sealed)
	if err != nil {
		return nil, 0, false, err
	}
	step, ok, err = totp.Match(string(raw), code, now, after)
	return raw, step, ok, err
}

// A credential change can only commit against the authenticated session and the TOTP step it
// verified. In particular, a login that uses the same code first invalidates the proof.
func (m *Module) credentialUpdate(op *ent.StaffMember) *ent.StaffMemberUpdate {
	return m.ent.StaffMember.Update().
		Where(entstaffmember.ID(op.ID), entstaffmember.SessionEpoch(op.SessionEpoch),
			entstaffmember.TotpLastStep(op.TotpLastStep)).
		AddSessionEpoch(1)
}

func saveCredentials(ctx context.Context, update *ent.StaffMemberUpdate) error {
	n, err := update.Save(ctx)
	if err != nil {
		return err
	}
	if n == 0 {
		return errCredentialsChanged
	}
	return nil
}
