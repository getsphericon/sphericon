package users

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/pendingsignup"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/joinlinks"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/signinjoin"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// PendingSignupTTL is how long a Sign-in provider's sign-up waits for the Sign-up items to be
// answered (ADR 0062): as long as the flow that led to it.
const PendingSignupTTL = 10 * time.Minute

// ErrPendingSignupGone is a pending sign-up that can no longer be completed: expired, completed,
// declined, or overtaken (its address or provider account taken, its Invitation no longer pending).
var ErrPendingSignupGone = validation.InvalidReference("users: the pending sign-up is gone", i18n.ErrorsSigninPendingGone)

// HoldPending keeps what the provider proved as a pending sign-up instead of creating the User
// (ADR 0062), open until PendingSignupTTL after now by the module's clock. A pending sign-up of the same provider account
// is replaced, so only the latest flow's reference works; of two holds of the account that race,
// both answer with the one that was written.
func (a *Module) HoldPending(ctx context.Context, in ProviderLogin) (*ent.PendingSignup, error) {
	now := a.now()
	var held *ent.PendingSignup
	err := a.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		if _, err := tx.PendingSignup.Delete().
			Where(pendingsignup.Provider(in.Provider), pendingsignup.Subject(in.Subject)).
			Exec(ctx); err != nil {
			return err
		}
		create := tx.PendingSignup.Create().
			SetProvider(in.Provider).
			SetSubject(in.Subject).
			SetEmail(in.Email).
			SetName(strings.TrimSpace(in.Name)).
			SetExpiresAt(now.Add(PendingSignupTTL)).
			SetCreatedAt(now)
		if in.Invitation != nil {
			create = create.SetInvitationID(in.Invitation.ID)
		}
		if in.JoinLink != nil {
			create = create.SetJoinLinkID(in.JoinLink.ID)
		}
		err := create.OnConflictColumns(pendingsignup.FieldProvider, pendingsignup.FieldSubject).DoNothing().Exec(ctx)
		_, err = db.Inserted(err)
		if err != nil {
			return err
		}
		held, err = tx.PendingSignup.Query().
			Where(pendingsignup.Provider(in.Provider), pendingsignup.Subject(in.Subject)).
			Only(ctx)
		return err
	})
	return held, err
}

// openAt is the one definition of a pending sign-up still open at now: it has not expired.
func openAt(now time.Time) predicate.PendingSignup { return pendingsignup.ExpiresAtGT(now) }

// pendingSignup is the pending sign-up with id while it is still open at now, or
// ErrPendingSignupGone.
func (a *Module) pendingSignup(ctx context.Context, id int64, now time.Time) (*ent.PendingSignup, error) {
	p, err := a.ent.PendingSignup.Query().
		Where(pendingsignup.ID(id), openAt(now)).
		Only(ctx)
	return p, db.NotFoundAs(err, ErrPendingSignupGone)
}

// CompletePendingSignupInput is the person's answers to the Sign-up items of the pending sign-up
// ID: the Consent records they make, and whether the User it creates owes the Sign-up survey.
type CompletePendingSignupInput struct {
	ID        int64
	Consents  consentrecords.Consents
	SurveyDue bool
}

// CompletedSignup is the User a completed pending sign-up made, and the pending sign-up it came
// from.
type CompletedSignup struct {
	User    *ent.User
	Pending *ent.PendingSignup
}

// CompletePendingSignupIn writes, in tx, the person's answers to the Sign-up items completing
// the pending sign-up in.ID (ADR 0062): it takes the pending sign-up (open now by the module's
// clock), creates the Verified User with the provider's address and name, or takes over the
// Unverified User that holds the address, as a provider sign-in without items does, its Linked
// identity, the Consent records of the answers and the Membership of the Invitation the flow began
// from, publishing in the bus transaction tx is bound to. The caller creates the first Workspace on
// the same transaction (internal/domain/identity/signup). in.SurveyDue marks the User as owing the
// Sign-up survey, unless the sign-up accepts an Invitation. ErrPendingSignupGone when the pending
// sign-up is no longer open, its Invitation no longer pending, or its address or provider
// account was taken meanwhile.
func (a *InvitedAccounts) CompletePendingSignupIn(ctx context.Context, tx *ent.Client, in CompletePendingSignupInput) (CompletedSignup, error) {
	id, consents, surveyDue, now := in.ID, in.Consents, in.SurveyDue, a.users.now()
	p, err := tx.PendingSignup.Query().
		Where(pendingsignup.ID(id), openAt(now)).
		ForUpdate().
		Only(ctx)
	if err != nil {
		return CompletedSignup{}, db.NotFoundAs(err, ErrPendingSignupGone)
	}
	if err := tx.PendingSignup.DeleteOneID(p.ID).Exec(ctx); err != nil {
		return CompletedSignup{}, err
	}
	var inv *ent.Invitation
	if p.InvitationID != nil {
		u, err := a.users.bus.UnscopedIn(tx)
		if err != nil {
			return CompletedSignup{}, err
		}
		inv, err = u.Invitation.Query().
			Where(invitation.ID(*p.InvitationID), invitations.PendingAt(now)).
			Only(ctx)
		if err != nil {
			return CompletedSignup{}, db.NotFoundAs(err, ErrPendingSignupGone)
		}
	}
	var link *ent.JoinLink
	if p.JoinLinkID != nil {
		// A link revoked, replaced or ended while the person answered admits nobody.
		unscoped, err := a.users.bus.UnscopedIn(tx)
		if err != nil {
			return CompletedSignup{}, err
		}
		link, err = a.users.Joining.links.StandingByID(ctx, unscoped, *p.JoinLinkID)
		if errors.Is(err, joinlinks.ErrJoinLinkNotFound) {
			return CompletedSignup{}, ErrPendingSignupGone
		}
		if err != nil {
			return CompletedSignup{}, err
		}
	}
	u, err := a.users.completeProviderSignup(ctx, tx, ProviderLogin{
		Provider: p.Provider, Subject: p.Subject, Email: p.Email, Name: p.Name,
		SurveyDue:  surveyDue && inv == nil && link == nil,
		Invitation: inv,
		JoinLink:   link,
	}, now)
	if errors.Is(err, ErrEmailTaken) || errors.Is(err, ErrIdentityInUse) {
		// Another sign-up took the address or the provider account first.
		return CompletedSignup{}, ErrPendingSignupGone
	}
	if err != nil {
		return CompletedSignup{}, err
	}
	if err := a.users.consents.Write(ctx, tx, u.ID, consents); err != nil {
		return CompletedSignup{}, err
	}
	if inv != nil {
		// The provider's proof of the address is the session proof the acceptance asks of a
		// Verified User, as on a provider sign-up without items.
		if err := a.acceptInvitationIn(ctx, tx, inv, newAccount{}, u.Email); err != nil {
			return CompletedSignup{}, err
		}
	}
	return CompletedSignup{User: u, Pending: p}, nil
}

// completeProviderSignup is the sign-in decision of a pending sign-up, taken again in tx on what
// it then finds, with the Sign-up items answered: the provider's address nobody holds creates the
// Verified User, one an Unverified User holds takes that User over. Anything else (the provider
// account linked meanwhile, the address verified by the person who signed up with it) is
// ErrPendingSignupGone. A sign-up closed meanwhile, whose address no Join domain admits, is
// refused with a *SigninRefusedError of signinreason.SignupClosed (ADR 0237).
func (a *Module) completeProviderSignup(ctx context.Context, tx *ent.Client, in ProviderLogin, now time.Time) (*ent.User, error) {
	_, holder, facts, err := a.signinFacts(ctx, tx, in)
	if err != nil {
		return nil, err
	}
	switch decided := signinjoin.DecideSignin(facts); decided.Outcome {
	case signinjoin.SigninRefuse:
		if decided.Reason == signinreason.SignupClosed {
			return nil, &SigninRefusedError{Reason: decided.Reason}
		}
		return nil, ErrPendingSignupGone
	case signinjoin.SigninCreate:
		return createProviderUserIn(ctx, tx, in, now)
	case signinjoin.SigninTakeOver:
		u, err := takeOverIn(ctx, tx, holder.ID, in, now)
		if errors.Is(err, ErrAlreadyVerified) {
			return nil, ErrPendingSignupGone
		}
		return u, err
	default:
		return nil, ErrPendingSignupGone
	}
}

// declinePendingSignup deletes the pending sign-up with id: the person declined the Sign-up items
// and nothing is created. A pending sign-up already gone changes nothing.
func (a *Module) declinePendingSignup(ctx context.Context, id int64) error {
	_, err := a.ent.PendingSignup.Delete().Where(pendingsignup.ID(id)).Exec(ctx)
	return err
}

// PruneExpiredPendingSignups deletes the pending sign-ups no longer open now, by the module's
// clock, so what an abandoned provider sign-up proved is not kept, drain.Size rows per DELETE, and
// returns how many went.
func (a *Module) PruneExpiredPendingSignups(ctx context.Context) (int, error) {
	expired := db.Batch(drain.Size, pendingsignup.ExpiresAtLTE(a.now()))
	return drain.Batches(drain.Size, func() (int, error) {
		return a.ent.PendingSignup.Delete().Where(expired).Exec(ctx)
	})
}
