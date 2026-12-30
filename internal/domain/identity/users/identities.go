package users

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/useridentity"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/signinjoin"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// ProviderLogin is a provider's answer, ready for the sign-in decision (ADR 0048).
type ProviderLogin struct {
	// Provider is the registry name; Subject the provider's immutable id of the account.
	Provider string
	Subject  string
	// Email and Name are the Profile's; Email is used only when TrustFailure is empty.
	Email emailaddress.Address
	Name  string
	// TrustFailure is why the provider's proof of Email is not accepted ("" when it is).
	TrustFailure signinreason.Reason
	// MailboxProven: the person holds Email now: the provider runs the mailbox, or the link mailed
	// to it was followed (ADR 0048). Unset, the address grants nothing that was not the person's
	// before (ErrMailboxProofDue).
	MailboxProven bool
	// Invitation is the pending Invitation the sign-in is to accept, nil for a plain sign-in.
	// It needs the provider's trusted email to be the invited address.
	Invitation *ent.Invitation
	// JoinLink is the Join link the sign-in began from, nil for none (ADR 0317). It opens a closed
	// sign-up, and a User the sign-in creates or takes over joins its Workspace with the proof.
	JoinLink *ent.JoinLink
	// SurveyDue: the Instance asks the Sign-up survey, so a User this sign-in creates owes it,
	// unless an Invitation or a Join link admits them.
	SurveyDue bool
	// SignupItemsInEffect: the Instance asks Sign-up items, so a sign-in that would create a User
	// keeps a pending sign-up instead (ADR 0062).
	SignupItemsInEffect bool
}

// SigninRefusedError is a sign-in the decision refused; Reason is what the person is told.
type SigninRefusedError struct{ Reason signinreason.Reason }

func (e *SigninRefusedError) Error() string {
	return "users: provider sign-in refused: " + string(e.Reason)
}

// ProviderSignin is the User a provider sign-in is for, or the pending sign-up it kept.
type ProviderSignin struct {
	// User is the account as it stands after the sign-in (its session epoch included); nil when
	// the sign-in is Pending.
	User *ent.User
	// Pending is the pending sign-up the sign-in kept instead of creating a User, until the
	// person answers the Sign-up items (ADR 0062) or follows the mailed link; nil otherwise.
	Pending *ent.PendingSignup
	// ConfirmationDue: nothing was done, and the sign-in waits for the link mailed to the address
	// (ADR 0048). Pending is what it waits on, nil when the address's mail budget was spent and no
	// link was mailed.
	ConfirmationDue bool
	// InvitationAccepted: the transaction that created the User accepted the Invitation the
	// sign-in began from.
	InvitationAccepted bool
}

// DecidedSignin is the one decision on a provider's answer and the Users it rests on.
type DecidedSignin struct {
	Decision signinjoin.SigninDecision
	// Known is the User of the Linked identity, nil for none.
	Known *ent.User
	// Holder is the User that holds the provider's trusted email, nil for none.
	Holder *ent.User
}

// DecideSigninFor reads the facts of the provider's answer in and takes the one decision
// (DecideSignin): the User of the Linked identity (Known) and the User that holds the
// provider's trusted email (Holder), with the decision on them. The provider sign-in
// (signup.ProviderSignIn.SignInWithProvider) applies it.
func (a *Module) DecideSigninFor(ctx context.Context, in ProviderLogin) (DecidedSignin, error) {
	known, holder, facts, err := a.signinFacts(ctx, a.ent, in)
	if err != nil {
		return DecidedSignin{}, err
	}
	return DecidedSignin{Decision: signinjoin.DecideSignin(facts), Known: known, Holder: holder}, nil
}

// signinFacts loads, through c, the User whose Linked identity is the provider's subject, and the
// User that holds the provider's email (both in Email case, so a different spelling of a held
// address finds its holder).
// The email is read only when the provider's proof of it is accepted. The sign-up switch is read only
// when the address is nobody's; the Join domain then too (admitsNewUser), and for an Unverified
// holder whose mailbox is not proven.
func (a *Module) signinFacts(ctx context.Context, c *ent.Client, in ProviderLogin) (known, holder *ent.User, facts signinjoin.SigninFacts, err error) {
	facts = signinjoin.SigninFacts{TrustFailure: in.TrustFailure, MailboxProven: in.MailboxProven, SignupItemsInEffect: in.SignupItemsInEffect}
	identity, err := c.UserIdentity.Query().
		Where(useridentity.Provider(in.Provider), useridentity.Subject(in.Subject)).
		WithUser().
		Only(ctx)
	switch {
	case err == nil:
		facts.KnownIdentity = true
		return identity.Edges.User, nil, facts, nil
	case !ent.IsNotFound(err):
		return nil, nil, facts, err
	}
	if in.TrustFailure != "" || in.Email == "" {
		return nil, nil, facts, nil
	}
	holder, err = c.User.Query().Where(user.Email(in.Email)).Only(ctx)
	switch {
	case err == nil:
		facts.EmailHolder = &signinjoin.EmailHolder{Verified: holder.EmailVerifiedAt != nil, Proven: holder.EmailProvenAt != nil}
		if !facts.EmailHolder.Verified && !in.MailboxProven {
			facts.JoinDomainAdmits, err = a.Joining.joinDomainAdmits(ctx, c, in.Email)
		}
		return nil, holder, facts, err
	case !ent.IsNotFound(err):
		return nil, nil, facts, err
	}
	facts.SignupOpen, facts.JoinDomainAdmits, err = a.Joining.admitsNewUser(ctx, c, in)
	return nil, nil, facts, err
}

// admitsNewUser is what lets a sign-in create a User for an address nobody holds, read on c (the
// transaction a decision or a creation runs in, ADR 0237). An Invitation never reads the switch:
// it admits its User whatever the switch says, which is the one place that states the rule.
// Otherwise the switch decides. The Join domain is read where it weighs: while sign-up is closed,
// and for a person whose mailbox is not proven, whatever the switch or the admission say, since a
// domain that would take them in asks for the mailed link first.
func (a *Joining) admitsNewUser(ctx context.Context, c *ent.Client, in ProviderLogin) (open, joinDomainAdmits bool, err error) {
	open = in.Invitation != nil || in.JoinLink != nil
	if !open {
		if open, err = a.signup.OpenIn(ctx, c); err != nil {
			return false, false, err
		}
	}
	if open && in.MailboxProven {
		return true, false, nil
	}
	joinDomainAdmits, err = a.joinDomainAdmits(ctx, c, in.Email)
	return open, joinDomainAdmits, err
}

// joinDomainAdmits reports whether a User of the address, which nobody holds, would join a
// Workspace by Domain join the moment its address is proven (ApplyDomainJoinIn): the domain is a
// verified Join domain and the Workspace's switch is on and it is neither suspended nor in its
// deletion window (DecideJoin). It reads the stored verification only, never DNS.
func (a *Joining) joinDomainAdmits(ctx context.Context, c *ent.Client, email emailaddress.Address) (bool, error) {
	domain := email.Domain()
	if domain == "" {
		return false, nil
	}
	// In a bus transaction the holder is read in it; on the pool (a decision made before any
	// transaction) the Join domains module reads it with its own access.
	var holder *ent.JoinDomain
	u, err := a.bus.UnscopedIn(c)
	switch {
	case err == nil:
		holder, err = a.domains.HolderIn(ctx, u, domain)
	case errors.Is(err, events.ErrNotInBusTx):
		holder, err = a.domains.Holder(ctx, domain)
	}
	if err != nil || holder == nil {
		return false, err
	}
	ws, err := c.Workspace.Get(ctx, holder.WorkspaceID)
	if err != nil {
		return false, err
	}
	// A new User has no Membership yet.
	joins := signinjoin.DecideJoin(signinjoin.JoinFacts{SwitchOn: ws.DomainJoinEnabled, AdmitsNobody: suspension.AdmitsNobody(ws)})
	return joins.Outcome == signinjoin.JoinAsMember, nil
}

// providerName is the provider's trimmed name, or empty when it gives none or one a User
// may not have. A third party's name never refuses a sign-in.
func providerName(in ProviderLogin) string {
	name, err := validation.UserName(in.Name)
	if err != nil {
		return ""
	}
	return name
}

// CreateProviderUserIn writes the Verified User of a trusted provider email and its Linked
// identity in tx: the provider's name, or the address's local part when it gave none, and no
// password. Its email is proven now, by the module's clock; the caller records
// `user.email_verify` on the same transaction (internal/domain/identity/signup). The
// switch and the Join domain are read again in tx, the transaction that creates the User, so a
// sign-up closed since the decision is refused with a *SigninRefusedError of
// signinreason.SignupClosed (ADR 0237), and a Join domain that started admitting the address
// since is ErrMailboxProofDue for a person whose mailbox is not proven.
func (a *Module) CreateProviderUserIn(ctx context.Context, tx *ent.Client, in ProviderLogin) (*ent.User, error) {
	open, joins, err := a.Joining.admitsNewUser(ctx, tx, in)
	if err != nil {
		return nil, err
	}
	if !open && !joins {
		return nil, &SigninRefusedError{Reason: signinreason.SignupClosed}
	}
	if !in.MailboxProven && joins {
		return nil, ErrMailboxProofDue
	}
	return createProviderUserIn(ctx, tx, in, a.now())
}

// linkID is the id of the Join link the sign-in began from, nil for none.
func linkID(in ProviderLogin) *int64 {
	if in.JoinLink == nil {
		return nil
	}
	return &in.JoinLink.ID
}

// createProviderUserIn is CreateProviderUserIn at now.
func createProviderUserIn(ctx context.Context, tx *ent.Client, in ProviderLogin, now time.Time) (*ent.User, error) {
	email, err := emailaddress.Parse(in.Email.String())
	if err != nil {
		return nil, err
	}
	name := providerName(in)
	if name == "" {
		name = email.Local()
	}
	var u *ent.User
	err = constraints.Write(ctx, tx, func() error {
		var err error
		u, err = tx.User.Create().
			SetName(name).
			SetEmail(email).
			SetEmailVerifiedAt(now).
			SetEmailProvenAt(now).
			SetNillablePendingJoinLinkID(linkID(in)).
			SetNillableSignupSurveyDueAt(surveyDueAt(in.SurveyDue && in.Invitation == nil && in.JoinLink == nil, now)).
			Save(ctx)
		if err != nil {
			return err
		}
		return tx.UserIdentity.Create().SetUserID(u.ID).SetProvider(in.Provider).SetSubject(in.Subject).Exec(ctx)
	})
	if err != nil {
		return nil, err
	}
	return u, nil
}

// ErrMailboxProofDue is a write that would give a person what their address grants before they
// are shown to hold it: the facts changed since the sign-in decision, which is then taken again.
var ErrMailboxProofDue = errors.New("users: the address needs a mailed link first")

// ErrHolderMoved is a link to a User whose address changed since the sign-in decision read it.
var ErrHolderMoved = errors.New("users: the holder of the address changed")

var (
	// ErrIdentityInUse is a provider account that is already linked to another User.
	ErrIdentityInUse = validation.Conflict("users: the provider account is linked to another user", i18n.ErrorsIdentityInUse)
	// ErrIdentityNotFound is an identity that is not the User's.
	ErrIdentityNotFound = validation.NotFound("users: no such linked identity", i18n.ErrorsLinkedIdentityNotFound)
	// ErrSessionEnded is a link asked for by a session that has ended since.
	ErrSessionEnded = validation.Unauthorized("users: the session ended", i18n.ErrorsUnauthorized)
	// ErrLastSignIn is an unlink that would leave the User with no way to sign in.
	ErrLastSignIn = validation.Conflict("users: the identity is the user's last way to sign in", i18n.ErrorsLinkedIdentityLastSignIn)
)

// Identities lists the User's Linked identities, oldest first.
func (a *Module) Identities(ctx context.Context, userID int64) ([]*ent.UserIdentity, error) {
	return a.ent.UserIdentity.Query().
		Where(useridentity.UserID(userID)).
		Order(ent.Asc(useridentity.FieldCreatedAt), ent.Asc(useridentity.FieldID)).
		All(ctx)
}

// LinkIdentityInput is a provider account to attach to the User UserID: the registry name of the
// provider and its immutable id of the account.
type LinkIdentityInput struct {
	UserID   int64
	Provider string
	Subject  string
	// SessionEpoch is the epoch of the session that asks: the link lands only while the User
	// still has it.
	SessionEpoch int64
}

// IdentityLink is the User a provider account was linked to, as it stands afterwards, and whether
// the link added the Linked identity (false when the User already had it).
type IdentityLink struct {
	User  *ent.User
	Added bool
}

// LinkIdentity attaches a provider account to the User, whatever email the provider
// reports (the subject is the key, ADR 0048). The session epoch stays: a new way to sign in
// takes nothing from the sessions already open. Every link tells the owner, as a link at sign-in
// does: it publishes identityevents.IdentityLinked in its transaction, whose notice carries the "this was
// not me" link that undoes it (ADR 0176). A subject that already belongs to another User is
// ErrIdentityInUse; one that already belongs to this User changes nothing and tells nobody
// (Added is false). A session ended since it asked (in.SessionEpoch) is ErrSessionEnded.
func (a *Module) LinkIdentity(ctx context.Context, in LinkIdentityInput) (IdentityLink, error) {
	userID, provider, subject := in.UserID, in.Provider, in.Subject
	var saved *ent.User
	added := false
	err := a.bus.WithinTx(ctx, func(tx *ent.Client) error {
		u, err := a.LockIn(ctx, tx, userID)
		if err != nil {
			return err
		}
		if u.SessionEpoch != in.SessionEpoch {
			return ErrSessionEnded
		}
		saved = u
		// A provider account linked already inserts nothing; whose it is decides the answer.
		identityID, err := tx.UserIdentity.Create().SetUserID(userID).SetProvider(provider).SetSubject(subject).
			OnConflictColumns(useridentity.FieldProvider, useridentity.FieldSubject).DoNothing().
			ID(ctx)
		added, err = db.Inserted(err)
		if err != nil || !added {
			return identityHeldBy(ctx, tx, provider, subject, userID, err)
		}
		return a.identityLinkedIn(ctx, tx, saved, provider, identityID)
	})
	if err != nil {
		return IdentityLink{}, err
	}
	return IdentityLink{User: saved, Added: added}, nil
}

// identityLinkedIn records the link of the provider's identity identityID to u on the
// transaction tx and publishes identityevents.IdentityLinked in it.
func (a *Module) identityLinkedIn(ctx context.Context, tx *ent.Client, u *ent.User, provider string, identityID int64) error {
	if err := a.RecordUserAction(ctx, tx, UserAction{User: u, Action: auditaction.UserIdentityLink, Diff: map[string]any{"provider": provider}}); err != nil {
		return err
	}
	return a.bus.PublishIn(ctx, tx, &identityevents.IdentityLinked{UserID: u.ID, Email: u.Email.String(), Provider: provider, IdentityID: identityID})
}

// identityHeldBy is the answer to linking a provider account that inserted nothing: err when the
// insert failed, nothing when the account is already userID's, ErrIdentityInUse when it is another
// User's.
func identityHeldBy(ctx context.Context, tx *ent.Client, provider, subject string, userID int64, err error) error {
	if err != nil {
		return err
	}
	holder, err := tx.UserIdentity.Query().
		Where(useridentity.Provider(provider), useridentity.Subject(subject)).
		Only(ctx)
	switch {
	case err != nil:
		return err
	case holder.UserID != userID:
		return ErrIdentityInUse
	}
	return nil
}

// unlinkIdentity removes one of the Linked identities of the User u and bumps the session epoch.
// It is ErrIdentityProofRequired when the session epoch or the password moved off u, the ones the
// session and the proof were checked against (RequireStillProven), ErrIdentityNotFound for an
// identity that is not the User's and ErrLastSignIn when the User would be left with no password and
// no other identity. The User row is locked, so of two unlinks racing for the last two identities
// one is refused.
func (a *Module) unlinkIdentity(ctx context.Context, u *ent.User, identityID int64) (*ent.User, error) {
	var saved *ent.User
	err := a.bus.WithinTx(ctx, func(tx *ent.Client) error {
		held, err := a.LockIn(ctx, tx, u.ID)
		if err != nil {
			return err
		}
		if err := RequireStillProven(held, u); err != nil {
			return err
		}
		own, err := tx.UserIdentity.Query().Where(useridentity.UserID(u.ID)).All(ctx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(own, func(id *ent.UserIdentity) bool { return id.ID == identityID })
		if i < 0 {
			return ErrIdentityNotFound
		}
		if held.PasswordHash == "" && len(own) == 1 {
			return ErrLastSignIn
		}
		saved, err = a.unlinkIn(ctx, tx, own[i])
		return err
	})
	return saved, err
}

// HolderLink is what LinkToHolderIn made: the User as it stands afterwards, and whether the
// provider's proof was the first of its address.
type HolderLink struct {
	User       *ent.User
	FirstProof bool
}

// LinkToHolderIn attaches the identity to the Verified User holding the provider's email, on the
// transaction tx, publishing in it. The provider's proof makes the address proven; every link ends
// the User's other sessions, and a User whose address was not proven before also loses its password
// and the identities linked before, in the same transaction. It returns the User as it stands
// afterwards; FirstProof reports that case: the caller drops the rest of what was set up before the
// proof (ADR 0170).
func (a *Module) LinkToHolderIn(ctx context.Context, tx *ent.Client, holderID int64, in ProviderLogin) (HolderLink, error) {
	// Every link ends the other sessions (ADR 0048); the caller starts the new one from
	// the User returned here, so it holds the new epoch.
	// The provider's proof proves the address. A password set before its first proof is not
	// the owner's for sure, so that proof drops it.
	// The holder was read before this transaction: the proof is of the address, so the User must
	// still have it.
	holder, err := a.LockIn(ctx, tx, holderID)
	if err != nil {
		return HolderLink{}, err
	}
	if holder.Email != in.Email {
		return HolderLink{}, ErrHolderMoved
	}
	stamped, err := firstProofIn(ctx, tx, holderID, a.now())
	if err != nil {
		return HolderLink{}, err
	}
	upd := tx.User.UpdateOneID(holderID).AddSessionEpoch(1)
	if stamped {
		upd.ClearPasswordHash()
	}
	linked, err := upd.Save(ctx)
	if err != nil {
		return HolderLink{}, err
	}
	if stamped {
		if _, err := a.Joining.ApplyDomainJoinIn(ctx, tx, linked); err != nil {
			return HolderLink{}, err
		}
	}
	var identityID int64
	if err := constraints.Write(ctx, tx, func() error {
		identity, err := tx.UserIdentity.Create().SetUserID(holderID).SetProvider(in.Provider).SetSubject(in.Subject).Save(ctx)
		if err == nil {
			identityID = identity.ID
		}
		return err
	}); err != nil {
		return HolderLink{}, err
	}
	// The owner is told, with the link that undoes it (ADR 0048, ADR 0176).
	if err := a.identityLinkedIn(ctx, tx, linked, in.Provider, identityID); err != nil {
		return HolderLink{}, err
	}
	return HolderLink{User: linked, FirstProof: stamped}, nil
}

// dropIdentitiesIn removes every Linked identity of the User on tx: at the first proof of their
// address, the identities linked before it are not the owner's for sure (ADR 0170).
func dropIdentitiesIn(ctx context.Context, tx *ent.Client, userID int64) error {
	_, err := tx.UserIdentity.Delete().Where(useridentity.UserID(userID)).Exec(ctx)
	return err
}

// TakeOverIn writes the take-over of the Unverified User holderID in tx, the provider's proof
// winning over a Sign-up nobody proved: Verified with the provider's name, no password, earlier
// sessions ended, the Join link the sign-in began from in place of the Sign-up's (MarkVerifiedIn),
// and the Linked identity; a pending Invitation to the address is not touched.
// It is Verified and proven by the module's clock.
// ErrAlreadyVerified when the User is no longer Unverified, ErrMailboxProofDue when a Join domain
// admits the address and the person's mailbox is not proven.
func (a *Module) TakeOverIn(ctx context.Context, tx *ent.Client, holderID int64, in ProviderLogin) (*ent.User, error) {
	return a.takeOverIn(ctx, tx, holderID, in, a.now())
}

// takeOverIn is TakeOverIn at now.
func (a *Module) takeOverIn(ctx context.Context, tx *ent.Client, holderID int64, in ProviderLogin, now time.Time) (*ent.User, error) {
	if !in.MailboxProven {
		joins, err := a.Joining.joinDomainAdmits(ctx, tx, in.Email)
		if err != nil {
			return nil, err
		}
		if joins {
			return nil, ErrMailboxProofDue
		}
	}
	u, err := a.markVerifiedIn(ctx, tx, MarkVerifiedInput{
		UserID:        holderID,
		Name:          providerName(in),
		ClearPassword: true,
		JoinLinkID:    linkID(in),
		Proven:        true,
		Invited:       in.Invitation != nil,
	}, now)
	if err != nil {
		return nil, err
	}
	if err := constraints.Write(ctx, tx, func() error {
		return tx.UserIdentity.Create().SetUserID(holderID).SetProvider(in.Provider).SetSubject(in.Subject).Exec(ctx)
	}); err != nil {
		return nil, err
	}
	return u, nil
}

// UndoLink removes one Linked identity of a User and ends every session of the User: the
// "this was not me" answer to a link (ADR 0048, ADR 0176). Unlike unlinkIdentity it is not
// refused when the identity is the User's last way in (a never-proven address lost its
// password at a link at sign-in; the reset flow gives it back). It reports false, and changes
// nothing, when the identity is already gone (a link followed twice).
func (a *Module) UndoLink(ctx context.Context, userID, identityID int64) (bool, error) {
	removed := false
	err := a.bus.WithinTx(ctx, func(tx *ent.Client) error {
		identity, err := tx.UserIdentity.Query().Where(useridentity.ID(identityID), useridentity.UserID(userID)).Only(ctx)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		_, err = a.unlinkIn(ctx, tx, identity)
		removed = err == nil
		return err
	})
	return removed, err
}

// unlinkIn removes the Linked identity on the transaction tx, ends every session of its User and
// records the unlink. It returns the User as it stands afterwards.
func (a *Module) unlinkIn(ctx context.Context, tx *ent.Client, identity *ent.UserIdentity) (*ent.User, error) {
	if err := tx.UserIdentity.DeleteOneID(identity.ID).Exec(ctx); err != nil {
		return nil, err
	}
	saved, err := a.BumpSessionEpochIn(ctx, tx, identity.UserID)
	if err != nil {
		return nil, err
	}
	return saved, a.RecordUserAction(ctx, tx, UserAction{User: saved, Action: auditaction.UserIdentityUnlink, Diff: map[string]any{"provider": identity.Provider}})
}
