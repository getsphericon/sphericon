package signup

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/joinlinks"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/signinjoin"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// ProviderSignIn applies a Sign-in provider's answer and completes the sign-in.
type ProviderSignIn struct {
	users      *users.Module
	enrollment *Enrollment
	proof      *FirstProof
	factors    *secondfactors.Module
	entry      *ProviderEntry
	requests   *users.Requests
	links      *users.Links
	now        func() time.Time
}

// ProviderSignInDeps are what the provider sign-in works with. Requests and Links are the mailed
// confirmation's: holding the sign-in and reading its link. Now is the Instance clock.
type ProviderSignInDeps struct {
	Users      *users.Module
	Enrollment *Enrollment
	Proof      *FirstProof
	Factors    *secondfactors.Module
	Entry      *ProviderEntry
	Requests   *users.Requests
	Links      *users.Links
	Now        func() time.Time
}

// NewProviderSignIn builds the provider callback.
func NewProviderSignIn(deps ProviderSignInDeps) *ProviderSignIn {
	return &ProviderSignIn{users: deps.Users, enrollment: deps.Enrollment, proof: deps.Proof, factors: deps.Factors,
		entry: deps.Entry, requests: deps.Requests, links: deps.Links, now: deps.Now}
}

// ProviderEntry authenticates the provider and resolves how a browser entered the sign-in.
type ProviderEntry struct {
	profile         *users.Profile
	invitedAccounts *users.InvitedAccounts
	providers       *signinprovider.Providers
	invitations     *invitations.Module
	joinLinks       *joinlinks.Module
	signupItems     *signupitems.Module
}

// NewProviderEntry builds the provider flow and its invitation, Join link and sign-up checks.
func NewProviderEntry(profile *users.Profile, invitedAccounts *users.InvitedAccounts, providers *signinprovider.Providers,
	workspaceInvites *invitations.Module, joinLinks *joinlinks.Module, items *signupitems.Module,
) *ProviderEntry {
	return &ProviderEntry{profile: profile, invitedAccounts: invitedAccounts, providers: providers,
		invitations: workspaceInvites, joinLinks: joinLinks, signupItems: items}
}

// ProviderSignInInput is a Sign-in provider's answer to a flow this browser began: the flow its
// driver opened and checked, the code the provider sent back and, for a link flow, the session
// the browser holds.
type ProviderSignInInput struct {
	Flow signinprovider.Flow
	Code string
	// Session is the User and the session epoch of the session the browser presented; zero when
	// it presented none that verifies. Only a link flow reads it.
	Session users.SessionHolder
}

// ProviderSignInOutcome is what a sign-in through a Sign-in provider did.
type ProviderSignInOutcome int

const (
	// SignedIn: the User is signed in; `user.login` is recorded and a session is due.
	SignedIn ProviderSignInOutcome = iota + 1
	// SecondFactorDue: the User has a Second factor, which the second login step asks for before
	// any session (ADR 0020).
	SecondFactorDue
	// PendingSignupKept: a Pending sign-up was kept for the Sign-up items to be answered (ADR 0062).
	PendingSignupKept
	// IdentityLinked: a link flow added the provider's subject to the User it names as a Linked
	// identity (or found it there); that User's session is reissued.
	IdentityLinked
	// ConfirmationDue: nothing was done until the link mailed to the address is followed in this
	// browser (ADR 0048).
	ConfirmationDue
)

// ProviderSignInResult is what happened, with what the driver needs to answer it.
type ProviderSignInResult struct {
	Outcome ProviderSignInOutcome
	// User is the User signed in, due a Second factor or linked; nil for a Pending sign-up.
	User *ent.User
	// Pending is the Pending sign-up of PendingSignupKept, and of ConfirmationDue the one that waits
	// for the link; there it is nil when no link was mailed (the address's mail budget is spent).
	Pending *ent.PendingSignup
	// ChallengeBinding is what the login challenge of SecondFactorDue is keyed to
	// (secondfactors.Module.ChallengeBinding).
	ChallengeBinding string
	// At is the time of the provider answer, by the Instance clock.
	At time.Time
	// LoginAt is the provider login time the session keeps, nil when the session keeps the one it
	// had: At for a sign-in, and for a link of a provider account the User already had (a fresh
	// provider login); nil for a link that added a new provider account, which proves nothing
	// about the person (a stolen session could add its own).
	LoginAt *time.Time
}

// Session is the session a landed result (SignedIn or IdentityLinked) continues under:
// current is the session the request already held. A sign-in is a provider login at LoginAt; a
// link keeps current, with the login time LoginAt names when it names one.
func (r *ProviderSignInResult) Session(current sessions.Session) sessions.Session {
	if r.Outcome == SignedIn {
		return sessions.Provider(*r.LoginAt)
	}
	if r.LoginAt != nil {
		return current.WithProviderLogin(*r.LoginAt)
	}
	return current
}

// SignInWithProvider is the sign-in through a Sign-in provider (ADR 0048, ADR 0111): it completes
// the flow with the provider's code and applies the answer. A link flow adds the provider's subject
// to the User whose live session the browser holds. Any other flow is a sign-in: the Invitation it
// began from, the Sign-up items in effect and the provider's proof of the email decide on the User
// (signInWithIdentity). A User with a Second factor is due it and is admitted nowhere: no
// Invitation is accepted and no Join link joins before the session the second step starts. Any
// other User is admitted by the flow's Invitation or Join link (admit), signed in and has
// `user.login` recorded, whose failure only logs, since the sign-in already holds.
//
// A refusal is a *users.SigninRefusedError naming the Reason the person is shown: the provider's
// answer is not usable, the Invitation is no longer pending, the link flow's session is not live,
// or the decision refused.
func (m *ProviderSignIn) SignInWithProvider(ctx context.Context, in ProviderSignInInput) (*ProviderSignInResult, error) {
	flow := in.Flow
	profile, err := m.entry.complete(ctx, in)
	if err != nil {
		return nil, err
	}
	at := m.now()
	if flow.LinkUserID != 0 {
		return m.linkIdentity(ctx, flow, in.Session, profile.Subject, at)
	}

	login, err := m.entry.login(ctx, flow, profile)
	if err != nil {
		return nil, err
	}
	return m.land(ctx, login, at)
}

// land applies the sign-in of login, answered by the provider at at, and ends it: the decision, the
// Second factor, the flow's Invitation or Join link and the `user.login` entry.
func (m *ProviderSignIn) land(ctx context.Context, login users.ProviderLogin, at time.Time) (*ProviderSignInResult, error) {
	login.SurveyDue = m.enrollment.surveyDue()
	signedIn, err := m.signInWithIdentity(ctx, login)
	if err != nil {
		return nil, err
	}
	if signedIn.ConfirmationDue {
		return &ProviderSignInResult{Outcome: ConfirmationDue, Pending: signedIn.Pending, At: at}, nil
	}
	if signedIn.Pending != nil {
		return &ProviderSignInResult{Outcome: PendingSignupKept, Pending: signedIn.Pending, At: at}, nil
	}
	usr := signedIn.User
	// A provider replaces only the password step: an enrolled Second factor still gets the
	// challenge of ADR 0020, finished through the same second step (and the same Login throttle)
	// as after a password.
	binding, err := m.factors.ChallengeBinding(ctx, usr)
	switch {
	case err == nil:
		return &ProviderSignInResult{Outcome: SecondFactorDue, User: usr, ChallengeBinding: binding, At: at}, nil
	case !errors.Is(err, secondfactors.ErrNotActive):
		return nil, err
	}
	if !signedIn.InvitationAccepted {
		if err := m.admit(ctx, login, usr); err != nil {
			return nil, err
		}
	}
	m.users.RecordLogin(ctx, usr, login.Provider)
	return &ProviderSignInResult{Outcome: SignedIn, User: usr, At: at, LoginAt: &at}, nil
}

// ErrConfirmationElsewhere is a confirmation link followed in another browser than the one the
// sign-in began in: nothing changes and the link stays good.
var ErrConfirmationElsewhere = validation.Conflict("signup: the sign-in began in another browser", i18n.ErrorsSigninConfirmationElsewhere)

// ConfirmInput is the link of a mail followed: its token, and the pending sign-up the confirmation
// cookie of the browser names, 0 when it presented none that opens.
type ConfirmInput struct {
	Token            string
	BrowserPendingID int64
}

// ConfirmSignIn finishes the provider sign-in whose mailed link was followed (ADR 0048). Only the
// browser the sign-in began in does: without that, whoever began it would have the address's holder
// link a stranger's provider account by opening the mail. The link works once. Everything is decided
// anew on what holds now, with the mailbox proven: the holder, the Join domain, the sign-up switch,
// the Invitation or Join link, the Second factor and the Sign-up items, as in SignInWithProvider.
//
// users.ErrPendingSignupGone for a link that is forged, expired or spent, ErrConfirmationElsewhere
// for another browser, and a *users.SigninRefusedError for a sign-in refused now.
func (m *ProviderSignIn) ConfirmSignIn(ctx context.Context, in ConfirmInput) (*ProviderSignInResult, error) {
	pending, err := m.links.SigninConfirmation(ctx, in.Token)
	if err != nil {
		return nil, err
	}
	if in.BrowserPendingID != pending.ID {
		return nil, ErrConfirmationElsewhere
	}
	if !m.entry.providers.Has(pending.Provider) {
		return nil, &users.SigninRefusedError{Reason: signinreason.ProviderUnavailable}
	}
	claimed, err := m.users.ClaimSigninConfirmation(ctx, pending.ID)
	if err != nil {
		return nil, err
	}
	login := claimed.Login
	if login.SignupItemsInEffect, err = m.entry.signupItems.Asked(ctx); err != nil {
		return nil, err
	}
	return m.land(ctx, login, claimed.AnsweredAt)
}

// complete verifies the provider's answer before either a sign-in or a link.
func (m *ProviderEntry) complete(ctx context.Context, in ProviderSignInInput) (signinprovider.Profile, error) {
	profile, err := m.providers.Complete(ctx, in.Flow, in.Code)
	if err != nil {
		// The error names the provider's failure, never a token or the subject.
		slog.WarnContext(ctx, "signin: the provider's answer was not usable", "provider", in.Flow.Provider, "error", err)
		return signinprovider.Profile{}, &users.SigninRefusedError{Reason: signinreason.ProviderError}
	}
	return profile, nil
}

// login reads the admissions a provider flow names and gathers the facts for the sign-in decision.
func (m *ProviderEntry) login(ctx context.Context, flow signinprovider.Flow, profile signinprovider.Profile) (users.ProviderLogin, error) {
	var err error
	var invite *ent.Invitation
	if flow.Invitation != "" {
		invite, err = m.invitations.PendingInvitation(ctx, flow.Invitation)
		if errors.Is(err, invitations.ErrInvitationLinkNotFound) {
			return users.ProviderLogin{}, &users.SigninRefusedError{Reason: signinreason.InvitationInvalid}
		}
		if err != nil {
			return users.ProviderLogin{}, err
		}
	}
	var link *ent.JoinLink
	if flow.JoinLink != "" {
		link, err = m.joinLinks.Standing(ctx, flow.JoinLink)
		if errors.Is(err, joinlinks.ErrJoinLinkNotFound) {
			return users.ProviderLogin{}, &users.SigninRefusedError{Reason: signinreason.JoinLinkInvalid}
		}
		if err != nil {
			return users.ProviderLogin{}, err
		}
	}
	asked, err := m.signupItems.Asked(ctx)
	if err != nil {
		return users.ProviderLogin{}, err
	}
	return users.ProviderLogin{
		Provider: flow.Provider, Subject: profile.Subject, Email: profile.Email, Name: profile.Name,
		TrustFailure:  m.providers.Trust(flow.Provider, profile),
		MailboxProven: m.providers.ProvesMailbox(flow.Provider), Invitation: invite, JoinLink: link, SignupItemsInEffect: asked,
	}, nil
}

// LinkStartInput is a link of the Sign-in provider Provider (its registry name) the signed-in
// User asks to start, with the proof of identity they give: the password typed, and the times of
// their session's provider login and Passkey check.
type LinkStartInput struct {
	Provider string
	Proof    users.IdentityProof
}

// LinkStarted is a link flow begun: the provider's authorization URL to send the browser to, and
// the flow the driver seals into the flow cookie until the callback.
type LinkStarted struct {
	AuthURL string
	Flow    signinprovider.Flow
}

// StartLink begins linking a provider account to the signed-in User u (ADR 0048, ADR 0176): it
// asks the same fresh proof of identity as adding a Passkey (users.Profile.WithinProvenTx: the
// password, or a provider login or Passkey check of the last few minutes for a User without one),
// then draws a flow that names u, which the callback completes (linkIdentity). A proof that does
// not hold is the users module's refusal, before any flow. The step stores nothing: it runs there
// because the proof is given there, and a session that ended meanwhile starts no flow.
// signinprovider.ErrProviderUnknown for a provider the Instance does not offer. The callback lands on
// the account's settings.
func (m *ProviderEntry) StartLink(ctx context.Context, u *ent.User, in LinkStartInput) (*LinkStarted, error) {
	var started *LinkStarted
	err := m.profile.WithinProvenTx(ctx, u, users.ProvenStep{Proof: in.Proof, Run: func(_ *ent.Client, held *ent.User) error {
		authURL, flow, err := m.providers.Start(in.Provider, "")
		if err != nil {
			return err
		}
		flow.LinkUserID = held.ID
		started = &LinkStarted{AuthURL: authURL, Flow: flow}
		return nil
	}})
	if err != nil {
		return nil, err
	}
	return started, nil
}

// linkIdentity finishes a link flow: only the browser whose live session is the User's the flow
// names adds the provider's subject to that User (ADR 0048). A session of another User, or one a
// later session epoch ended, is ReasonInvalidState; a subject of another User ReasonIdentityInUse.
func (m *ProviderSignIn) linkIdentity(ctx context.Context, flow signinprovider.Flow, session users.SessionHolder, subject string, at time.Time) (*ProviderSignInResult, error) {
	if session.UserID != flow.LinkUserID {
		return nil, &users.SigninRefusedError{Reason: signinreason.InvalidState}
	}
	holder, err := m.users.User(ctx, session.UserID)
	if err != nil {
		return nil, err
	}
	if !sessions.Current(holder, session.Epoch) {
		return nil, &users.SigninRefusedError{Reason: signinreason.InvalidState}
	}
	link, err := m.users.LinkIdentity(ctx, users.LinkIdentityInput{UserID: flow.LinkUserID, Provider: flow.Provider, Subject: subject, SessionEpoch: session.Epoch})
	if errors.Is(err, users.ErrIdentityInUse) {
		return nil, &users.SigninRefusedError{Reason: signinreason.IdentityInUse}
	}
	if errors.Is(err, users.ErrSessionEnded) {
		return nil, &users.SigninRefusedError{Reason: signinreason.InvalidState}
	}
	if err != nil {
		return nil, err
	}
	res := &ProviderSignInResult{Outcome: IdentityLinked, User: link.User, At: at}
	if !link.Added {
		res.LoginAt = &at
	}
	return res, nil
}

// signInWithIdentity applies a provider's answer to a sign-in: it reads the facts, takes the one
// decision (signinjoin.DecideSignin) and applies it. Only the User of the identity, or a new User, comes
// back; a refusal is a *users.SigninRefusedError. It admits nobody to a Workspace by the flow's
// Invitation or Join link (admit does) and writes no login Audit entry: SignInWithProvider does
// both, once the Second factor is accounted for. A User it creates, who has none, is the exception:
// they accept the Invitation as they are created (createFromProvider).
//
// Where the provider does not prove the mailbox and the address grants something (a Verified
// holder, a Join domain), none of this happens until the mailed link is followed.
//
// An unknown subject whose trusted email a Verified User holds is linked to that User;
// when that User's address was never proven (an install with verification off) the link
// also clears the password and ends its sessions, so whoever proves the address is the
// one who controls it. An Unverified User's address is taken over: the provider's proof
// wins, the User becomes Verified, the pending password goes, a pending Invitation stays.
func (m *ProviderSignIn) signInWithIdentity(ctx context.Context, in users.ProviderLogin) (*users.ProviderSignin, error) {
	if in.JoinLink != nil || in.Invitation == nil {
		return m.signIn(ctx, in)
	}
	// An Invitation is for one address: a provider that vouches for another one creates and
	// links nothing, before the decision can. A provider whose proof of the email is not
	// accepted is left to the decision (a Linked identity may still sign in, then is held to
	// the address below).
	invited := lo.FromPtr(in.Invitation.Email)
	if in.TrustFailure == "" && in.Email != invited {
		return nil, &users.SigninRefusedError{Reason: signinreason.InvitationEmailMismatch}
	}
	signedIn, err := m.signIn(ctx, in)
	if err != nil {
		return nil, err
	}
	// A Linked identity of an account with another address: nothing was created.
	if signedIn.User != nil && signedIn.User.Email != invited {
		return nil, &users.SigninRefusedError{Reason: signinreason.InvitationEmailMismatch}
	}
	return signedIn, nil
}

// admit is what the Join link or the Invitation the flow began from does for usr, who is about to
// be signed in; a flow with both joins by the link. A Pending sign-up keeps it, for its completion
// to apply.
//
// A Join link (ADR 0317) opens a closed sign-up, and a User the sign-in creates or takes over joins
// the Workspace in the transaction that proves their address (the link is carried to it as the
// User's pending Join link). A User it signs in joins it here, the provider's proof of the address
// being the session proof a Verified User's follow needs, as it is for an Invitation's acceptance.
// A Deactivated member is not admitted (users.ErrAccessRemoved), and a link that admits nobody by
// now refuses the sign-in.
func (m *ProviderSignIn) admit(ctx context.Context, in users.ProviderLogin, usr *ent.User) error {
	switch {
	case in.JoinLink != nil:
		_, err := m.users.Joining.JoinByLinkID(ctx, usr, in.JoinLink.ID)
		switch {
		case errors.Is(err, joinlinks.ErrJoinLinkNotFound):
			return &users.SigninRefusedError{Reason: signinreason.JoinLinkInvalid}
		case errors.Is(err, users.ErrAccessRemoved):
			return &users.SigninRefusedError{Reason: signinreason.AccessRemoved}
		}
		return err
	case in.Invitation != nil:
		err := m.entry.invitedAccounts.AcceptInvitation(ctx, in.Invitation, users.InvitationAcceptance{SessionEmail: usr.Email})
		if errors.Is(err, invitations.ErrInvitationLinkNotFound) {
			return &users.SigninRefusedError{Reason: signinreason.InvitationInvalid}
		}
		return err
	}
	return nil
}

// acceptsAsCreated is whether a User created for in accepts its Invitation in the same transaction:
// a flow with a Join link too joins by the link.
func acceptsAsCreated(in users.ProviderLogin) bool { return in.JoinLink == nil && in.Invitation != nil }

// signIn is signInWithIdentity without an Invitation.
func (m *ProviderSignIn) signIn(ctx context.Context, in users.ProviderLogin) (*users.ProviderSignin, error) {
	for attempt := 0; ; attempt++ {
		decided, err := m.users.DecideSigninFor(ctx, in)
		if err != nil {
			return nil, err
		}
		known, holder := decided.Known, decided.Holder
		switch decided.Decision.Outcome {
		case signinjoin.SigninKnown:
			return &users.ProviderSignin{User: known}, nil
		case signinjoin.SigninCreate:
			created, err := m.createFromProvider(ctx, in)
			if (lostRace(err) || errors.Is(err, users.ErrMailboxProofDue)) && attempt == 0 {
				// A Join domain that started admitting the address, or two sign-ins of one person raced: read the facts again, where the winner's
				// User and identity are now visible.
				continue
			}
			if err != nil {
				return nil, err
			}
			return &users.ProviderSignin{User: created, InvitationAccepted: acceptsAsCreated(in)}, nil
		case signinjoin.SigninConfirm:
			held, err := m.requests.SigninConfirmation(ctx, in)
			if err != nil {
				return nil, err
			}
			return &users.ProviderSignin{Pending: held, ConfirmationDue: true}, nil
		case signinjoin.SigninPending:
			held, err := m.users.HoldPending(ctx, in)
			if err != nil {
				return nil, err
			}
			return &users.ProviderSignin{Pending: held}, nil
		case signinjoin.SigninLink:
			linked, err := m.proof.linkToHolder(ctx, holder.ID, in)
			if (lostRace(err) || errors.Is(err, users.ErrHolderMoved)) && attempt == 0 {
				continue // the same sign-in raced itself, or the holder's address moved: read the facts again
			}
			if err != nil {
				return nil, err
			}
			return &users.ProviderSignin{User: linked}, nil
		case signinjoin.SigninTakeOver:
			taken, err := m.takeOver(ctx, holder.ID, in)
			if (errors.Is(err, users.ErrAlreadyVerified) || errors.Is(err, users.ErrMailboxProofDue) || lostRace(err)) && attempt == 0 {
				// The person who signed up verified the address first (it is a Verified User now), a
				// Join domain started admitting it, or the sign-in raced itself: read the facts again.
				continue
			}
			if err != nil {
				return nil, err
			}
			return &users.ProviderSignin{User: taken}, nil
		default:
			return nil, &users.SigninRefusedError{Reason: decided.Decision.Reason}
		}
	}
}

// lostRace reports whether err is a write of a provider sign-in that another sign-in of the same
// person won: the address or the provider account is taken now.
func lostRace(err error) bool {
	return errors.Is(err, users.ErrEmailTaken) || errors.Is(err, users.ErrIdentityInUse)
}

// createFromProvider creates a Verified User for a trusted provider email, with the Linked
// identity and `user.email_verify`, in one transaction, as a
// Sign-up does when its link is followed (ADR 0030). The User has no password: the
// provider proved the address, so no mail is sent. Its email is proven now. An Invitation the
// sign-in began from is accepted in the same transaction, so one that ended since it was read
// creates nobody.
func (m *ProviderSignIn) createFromProvider(ctx context.Context, in users.ProviderLogin) (*ent.User, error) {
	created, _, err := m.enrollment.verified(ctx, func(tx *ent.Client) (*ent.User, *Joined, error) {
		usr, err := m.users.CreateProviderUserIn(ctx, tx, in)
		if err == nil && acceptsAsCreated(in) {
			err = m.entry.invitedAccounts.AcceptInvitationByProofIn(ctx, tx, in.Invitation, usr.Email)
		}
		return m.enrollment.provedByProviderIn(ctx, tx, usr, in.MailboxProven, err)
	})
	if errors.Is(err, invitations.ErrInvitationLinkNotFound) {
		return nil, &users.SigninRefusedError{Reason: signinreason.InvitationInvalid}
	}
	return created, err
}

// takeOver is the provider's proof winning over a Sign-up nobody proved: the Unverified
// User becomes Verified with the provider's name, its pending password is cleared, earlier
// sessions end, and it gets the identity, as after a verify link. A pending Invitation to the address is not touched. users.ErrAlreadyVerified when the
// User is no longer Unverified.
func (m *ProviderSignIn) takeOver(ctx context.Context, holderID int64, in users.ProviderLogin) (*ent.User, error) {
	taken, _, err := m.enrollment.verified(ctx, func(tx *ent.Client) (*ent.User, *Joined, error) {
		usr, err := m.users.TakeOverIn(ctx, tx, holderID, in)
		return m.enrollment.provedByProviderIn(ctx, tx, usr, in.MailboxProven, err)
	})
	return taken, err
}
