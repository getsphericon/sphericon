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
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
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
	// Invitation is the pending Invitation the sign-in is to accept, nil for a plain sign-in.
	// It needs the provider's trusted email to be the invited address.
	Invitation *ent.Invitation
	// JoinLink is the Join link the sign-in began from, nil for none (ADR 0317). It opens a closed
	// sign-up, and a User the sign-in creates or takes over joins its Workspace with the proof.
	JoinLink *ent.JoinLink
	// SurveyDue marks a User this sign-in creates as owing the Sign-up survey (the Instance asks
	// it). An Invitation sign-in never marks it, nor does a sign-in that creates nobody.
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

// ProviderSignin is the User a provider sign-in is for, and what the sign-in did to the
// account.
type ProviderSignin struct {
	// User is the account as it stands after the sign-in (its session epoch included); nil when
	// the sign-in is Pending.
	User *ent.User
	// Pending is the pending sign-up the sign-in kept instead of creating a User, until the
	// person answers the Sign-up items (ADR 0062); nil otherwise.
	Pending *ent.PendingSignup
	// Created: the User was made by this sign-in.
	Created bool
	// LinkedIdentityID is the new Linked identity when the sign-in linked the provider
	// silently to an existing User holding the address (0 otherwise): the owner is to be
	// told, and may undo it with UnlinkIdentity.
	LinkedIdentityID int64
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
// The email is read only when the provider's proof of it is accepted, and the sign-up switch and the
// Join domain only when the address is nobody's, the one case they weigh in (admitsNewUser).
func (a *Module) signinFacts(ctx context.Context, c *ent.Client, in ProviderLogin) (known, holder *ent.User, facts signinjoin.SigninFacts, err error) {
	facts = signinjoin.SigninFacts{TrustFailure: in.TrustFailure, SignupItemsInEffect: in.SignupItemsInEffect}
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
		return nil, holder, facts, nil
	case !ent.IsNotFound(err):
		return nil, nil, facts, err
	}
	facts.SignupOpen, facts.JoinDomainAdmits, err = a.Joining.admitsNewUser(ctx, c, in)
	return nil, nil, facts, err
}

// admitsNewUser is what lets a sign-in create a User for an address nobody holds, read on c (the
// transaction a decision or a creation runs in, ADR 0237). An Invitation never reads the switch:
// it admits its User whatever the switch says, which is the one place that states the rule.
// Otherwise the switch decides, and the Join domain is read only while sign-up is closed, the one
// case it weighs in.
func (a *Joining) admitsNewUser(ctx context.Context, c *ent.Client, in ProviderLogin) (open, joinDomainAdmits bool, err error) {
	if in.Invitation != nil || in.JoinLink != nil {
		return true, false, nil
	}
	open, err = a.signup.OpenIn(ctx, c)
	if err != nil || open {
		return open, false, err
	}
	joinDomainAdmits, err = a.joinDomainAdmits(ctx, c, in.Email)
	return false, joinDomainAdmits, err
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
	joins := signinjoin.DecideJoin(signinjoin.JoinFacts{SwitchOn: ws.DomainJoinEnabled, Suspended: suspension.Is(ws), InDeletion: ws.DiscardedAt != nil})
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
// password. Its email is proven now, by the module's clock; the caller creates its first Workspace
// and records `user.email_verify` on the same transaction (internal/domain/identity/signup). The
// switch and the Join domain are read again in tx, the transaction that creates the User, so a
// sign-up closed since the decision is refused with a *SigninRefusedError of
// signinreason.SignupClosed (ADR 0237).
func (a *Module) CreateProviderUserIn(ctx context.Context, tx *ent.Client, in ProviderLogin) (*ent.User, error) {
	open, joins, err := a.Joining.admitsNewUser(ctx, tx, in)
	if err != nil {
		return nil, err
	}
	if !open && !joins {
		return nil, &SigninRefusedError{Reason: signinreason.SignupClosed}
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
			SetNillableSignupSurveyDueAt(surveyDueAt(in.SurveyDue, now)).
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

var (
	// ErrIdentityInUse is a provider account that is already linked to another User.
	ErrIdentityInUse = validation.Conflict("users: the provider account is linked to another user", i18n.ErrorsIdentityInUse)
	// ErrIdentityNotFound is an identity that is not the User's.
	ErrIdentityNotFound = validation.NotFound("users: no such linked identity", i18n.ErrorsLinkedIdentityNotFound)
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
// (Added is false).
func (a *Module) LinkIdentity(ctx context.Context, in LinkIdentityInput) (IdentityLink, error) {
	userID, provider, subject := in.UserID, in.Provider, in.Subject
	var saved *ent.User
	added := false
	err := a.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		u, err := tx.User.Query().Where(user.ID(userID)).ForUpdate().Only(ctx)
		if err != nil {
			return err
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
		if err := a.RecordUserAction(ctx, tx, UserAction{User: saved, Action: events.ActionUserIdentityLink, Diff: map[string]any{"provider": provider}}); err != nil {
			return err
		}
		return a.bus.PublishIn(ctx, tx, &identityevents.IdentityLinked{UserID: saved.ID, Email: saved.Email.String(), Provider: provider, IdentityID: identityID})
	})
	if err != nil {
		return IdentityLink{}, err
	}
	return IdentityLink{User: saved, Added: added}, nil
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

// UnlinkIdentity removes one of the User's Linked identities and bumps the session epoch.
// It is ErrIdentityNotFound for an identity that is not the User's and ErrLastSignIn when
// the User would be left with no password and no other identity. The User row is locked, so
// of two unlinks racing for the last two identities one is refused.
func (a *Module) UnlinkIdentity(ctx context.Context, userID, identityID int64) (*ent.User, error) {
	var saved *ent.User
	err := a.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		u, err := tx.User.Query().Where(user.ID(userID)).ForUpdate().Only(ctx)
		if err != nil {
			return err
		}
		own, err := tx.UserIdentity.Query().Where(useridentity.UserID(userID)).All(ctx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(own, func(id *ent.UserIdentity) bool { return id.ID == identityID })
		if i < 0 {
			return ErrIdentityNotFound
		}
		if u.PasswordHash == "" && len(own) == 1 {
			return ErrLastSignIn
		}
		if err := tx.UserIdentity.DeleteOneID(identityID).Exec(ctx); err != nil {
			return err
		}
		saved, err = tx.User.UpdateOneID(userID).AddSessionEpoch(1).Save(ctx)
		if err != nil {
			return err
		}
		return a.RecordUserAction(ctx, tx, UserAction{User: saved, Action: events.ActionUserIdentityUnlink, Diff: map[string]any{"provider": own[i].Provider}})
	})
	return saved, err
}

// HolderLink is a provider account linked to the Verified User holding its email: the User as it
// stands afterwards, the new identity's id, and whether the provider's proof was the address's
// first (ADR 0170).
type HolderLink struct {
	User       *ent.User
	IdentityID int64
	FirstProof bool
}

// LinkToHolderIn attaches the identity to the Verified User holding the provider's email, on the
// transaction tx, publishing in it. The provider's proof makes the address proven; every link ends
// the User's other sessions, and a User whose address was not proven before also loses its password
// and the identities linked before, in the same transaction. FirstProof reports that case: the
// caller drops the rest of what was set up before the proof (ADR 0170).
func (a *Module) LinkToHolderIn(ctx context.Context, tx *ent.Client, holderID int64, in ProviderLogin) (HolderLink, error) {
	// Every link ends the other sessions (ADR 0048); the caller starts the new one from
	// the User returned here, so it holds the new epoch.
	// The provider's proof proves the address. A password set before its first proof is not
	// the owner's for sure, so that proof drops it.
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
	if err := a.RecordUserAction(ctx, tx, UserAction{User: linked, Action: events.ActionUserIdentityLink, Diff: map[string]any{"provider": in.Provider}}); err != nil {
		return HolderLink{}, err
	}
	// The owner is told, with the link that undoes it (ADR 0048, ADR 0176).
	if err := a.bus.PublishIn(ctx, tx, &identityevents.IdentityLinked{UserID: linked.ID, Email: linked.Email.String(), Provider: in.Provider, IdentityID: identityID}); err != nil {
		return HolderLink{}, err
	}
	return HolderLink{User: linked, IdentityID: identityID, FirstProof: stamped}, nil
}

// dropIdentitiesIn removes every Linked identity of the User on tx: at the first proof of their
// address, the identities linked before it are not the owner's for sure (ADR 0170).
func dropIdentitiesIn(ctx context.Context, tx *ent.Client, userID int64) error {
	_, err := tx.UserIdentity.Delete().Where(useridentity.UserID(userID)).Exec(ctx)
	return err
}

// TakeOverIn writes the take-over of the Unverified User holderID in tx, the provider's proof
// winning over a Sign-up nobody proved: Verified with the provider's name, no password, earlier
// sessions ended, and the Linked identity; a pending Invitation to the address is not touched.
// The caller gives it its first Workspace on the same transaction, as a verify link would
// (internal/domain/identity/signup). It is Verified and proven by the module's clock.
// ErrAlreadyVerified when the User is no longer Unverified.
func (a *Module) TakeOverIn(ctx context.Context, tx *ent.Client, holderID int64, in ProviderLogin) (*ent.User, error) {
	return takeOverIn(ctx, tx, holderID, in, a.now())
}

// takeOverIn is TakeOverIn at now.
func takeOverIn(ctx context.Context, tx *ent.Client, holderID int64, in ProviderLogin, now time.Time) (*ent.User, error) {
	err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		upd := tx.User.Update().
			Where(user.ID(holderID), user.EmailVerifiedAtIsNil()).
			SetEmailVerifiedAt(now).
			ClearPasswordHash().
			AddSessionEpoch(1)
		if name := providerName(in); name != "" {
			upd = upd.SetName(name)
		}
		if id := linkID(in); id != nil {
			upd = upd.SetPendingJoinLinkID(*id)
		}
		n, err := upd.Save(ctx)
		return n > 0, err
	})
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil, ErrAlreadyVerified
	}
	if err != nil {
		return nil, err
	}
	if _, err := proveEmailIn(ctx, tx, holderID, now); err != nil {
		return nil, err
	}
	if err := constraints.Write(ctx, tx, func() error {
		return tx.UserIdentity.Create().SetUserID(holderID).SetProvider(in.Provider).SetSubject(in.Subject).Exec(ctx)
	}); err != nil {
		return nil, err
	}
	return tx.User.Get(ctx, holderID)
}

// UndoLink removes one Linked identity of a User and ends every session of the User: the
// "this was not me" answer to a link (ADR 0048, ADR 0176). Unlike UnlinkIdentity it is not
// refused when the identity is the User's last way in (a never-proven address lost its
// password at a link at sign-in; the reset flow gives it back). It reports false, and changes
// nothing, when the identity is already gone (a link followed twice).
func (a *Module) UndoLink(ctx context.Context, userID, identityID int64) (bool, error) {
	removed := false
	err := a.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		identity, err := tx.UserIdentity.Query().Where(useridentity.ID(identityID), useridentity.UserID(userID)).Only(ctx)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := tx.UserIdentity.DeleteOneID(identity.ID).Exec(ctx); err != nil {
			return err
		}
		removed = true
		saved, err := tx.User.UpdateOneID(userID).AddSessionEpoch(1).Save(ctx)
		if err != nil {
			return err
		}
		return a.RecordUserAction(ctx, tx, UserAction{User: saved, Action: events.ActionUserIdentityUnlink, Diff: map[string]any{"provider": identity.Provider}})
	})
	return removed, err
}
