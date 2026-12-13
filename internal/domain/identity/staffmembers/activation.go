package staffmembers

import (
	"context"
	"crypto/rand"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/staffinvitation"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/totp"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ActivationInput is the invitation token and the password chosen by its recipient.
type ActivationInput struct {
	Token    string
	Password string
}

// ActivationStart is the challenge and authenticator key for the current attempt.
type ActivationStart struct {
	Challenge string
	Enrolment *totp.Key
}

// InvitationRecipient identifies the address fixed by a valid invitation.
func (m *Module) InvitationRecipient(ctx context.Context, token string) (string, error) {
	row, err := m.ent.StaffInvitation.Query().Where(
		staffinvitation.TokenHash(invitationTokenHash(token)),
		staffinvitation.ExpiresAtGT(m.now()),
	).Only(ctx)
	if err != nil {
		return "", db.NotFoundAs(err, errInvitationInvalid)
	}
	return row.Email.String(), nil
}

// StartActivation stores a new attempt and returns its key. Starting again replaces
// the password, secret and challenge together, so only the newest attempt can finish.
func (m *Module) StartActivation(ctx context.Context, in ActivationInput) (ActivationStart, error) {
	if err := validation.Password(fieldname.Password, in.Password); err != nil {
		return ActivationStart{}, err
	}
	email, err := m.InvitationRecipient(ctx, in.Token)
	if err != nil {
		return ActivationStart{}, err
	}
	passwordHash, err := m.passwords.Hash(in.Password)
	if err != nil {
		return ActivationStart{}, err
	}
	key, err := totp.New(Issuer, email)
	if err != nil {
		return ActivationStart{}, err
	}
	sealed, err := m.cipher.Encrypt([]byte(key.Secret))
	if err != nil {
		return ActivationStart{}, err
	}
	challenge := rand.Text()
	err = m.withAccessTx(ctx, func(tx *ent.Client) error {
		now := m.now()
		row, err := tx.StaffInvitation.Query().Where(
			staffinvitation.TokenHash(invitationTokenHash(in.Token)),
			staffinvitation.ExpiresAtGT(now),
		).Only(ctx)
		if err != nil {
			return db.NotFoundAs(err, errInvitationInvalid)
		}
		return tx.StaffInvitation.UpdateOneID(row.ID).
			SetPasswordHash(passwordHash).
			SetTotpSecretEncrypted(sealed).
			SetChallengeHash(invitationTokenHash(challenge)).
			SetChallengeExpiresAt(now.Add(ChallengeLifetime)).
			Exec(ctx)
	})
	if err != nil {
		return ActivationStart{}, err
	}
	return ActivationStart{Challenge: challenge, Enrolment: key}, nil
}

// activationAttempt carries the pending invitation's identity. After commit it holds
// the activated member, as the login adapter holds the principal after TOTP is spent.
type activationAttempt struct {
	id     int64
	member *ent.StaffMember
}

func (m *Module) newActivation(counter login.Throttle) *login.Module[*activationAttempt] {
	return login.New(login.Config[*activationAttempt]{
		Throttle: counter,
		Parse:    m.parseActivation,
		Verify:   m.verifyActivation,
	})
}

// ConfirmActivation creates the Staff identity only after proving possession of
// its authenticator. The returned member is ready for a Staff session.
func (m *Module) ConfirmActivation(ctx context.Context, challenge, code string) (*ent.StaffMember, error) {
	res, err := m.activation.SecondFactor(ctx, challenge, code)
	if err != nil {
		return nil, err
	}
	return res.Principal.member, nil
}

func (m *Module) activationQuery(client *ent.Client, hash string) *ent.StaffInvitationQuery {
	now := m.now()
	return client.StaffInvitation.Query().Where(
		staffinvitation.ChallengeHash(hash),
		staffinvitation.ChallengeExpiresAtGT(now),
		staffinvitation.ExpiresAtGT(now),
	)
}

func (m *Module) parseActivation(ctx context.Context, challenge string) (login.Pending[*activationAttempt], error) {
	hash := invitationTokenHash(challenge)
	row, err := m.activationQuery(m.ent, hash).Only(ctx)
	if err != nil {
		return login.Pending[*activationAttempt]{}, db.NotFoundAs(err, login.ErrNoChallenge)
	}
	return login.Pending[*activationAttempt]{
		Principal: &activationAttempt{id: row.ID},
		Address:   row.Email.String(),
		Binding:   hash,
	}, nil
}

func (m *Module) verifyActivation(ctx context.Context, pending login.Pending[*activationAttempt], code string) (login.Verdict, error) {
	var member *ent.StaffMember
	verdict := login.ChallengeGone
	err := m.withAccessTx(ctx, func(tx *ent.Client) error {
		row, err := m.activationQuery(tx, pending.Binding).
			Where(staffinvitation.ID(pending.Principal.id)).Only(ctx)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		raw, err := m.cipher.Decrypt(row.TotpSecretEncrypted)
		if err != nil {
			return err
		}
		now := m.now()
		step, valid, err := totp.Match(string(raw), code, now, 0)
		if err != nil {
			return err
		}
		if !valid {
			verdict = login.CodeWrong
			return nil
		}
		// Seal for the current primary key in case the pending attempt was encrypted before
		// a key rotation.
		sealed, err := m.cipher.Encrypt(raw)
		if err != nil {
			return err
		}
		member, err = tx.StaffMember.Create().
			SetEmail(row.Email).
			SetPermissions(row.Permissions).
			SetPasswordHash(row.PasswordHash).
			SetTotpSecretEncrypted(sealed).
			SetTotpConfirmedAt(now).
			SetTotpLastStep(step).
			Save(ctx)
		if err != nil {
			return err
		}
		if err := tx.StaffInvitation.DeleteOneID(row.ID).Exec(ctx); err != nil {
			return err
		}
		if err := m.recordInvitation(ctx, tx, member.ID, row, ActionInvitationActivate); err != nil {
			return err
		}
		verdict = login.CodeAccepted
		return nil
	})
	if err != nil {
		return 0, err
	}
	pending.Principal.member = member
	return verdict, nil
}
