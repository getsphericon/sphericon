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
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/consentanswers"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/signinjoin"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// SignInConfig is what a sign-in through a Sign-in provider needs besides the users module.
type SignInConfig struct {
	// Providers completes a flow with the provider and judges its proof of the email.
	Providers *signinprovider.Providers
	// Invitations finds the pending Invitation a flow began from.
	Invitations *invitations.Module
	// JoinLinks finds the Join link a flow began from (ADR 0317).
	JoinLinks *joinlinks.Module
	// SignupItems says whether the Instance asks Sign-up items (ADR 0062).
	SignupItems *signupitems.Module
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
)

// ProviderSignInResult is what happened, with what the driver needs to answer it.
type ProviderSignInResult struct {
	Outcome ProviderSignInOutcome
	// User is the User signed in, due a Second factor or linked; nil for a Pending sign-up.
	User *ent.User
	// Pending is the Pending sign-up of PendingSignupKept.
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
// (signInWithIdentity), and a User with a Second factor is due it; a User signed in has
// `user.login` recorded, whose failure only logs, since the sign-in already holds.
//
// A refusal is a *users.SigninRefusedError naming the Reason the person is shown: the provider's
// answer is not usable, the Invitation is no longer pending, the link flow's session is not live,
// or the decision refused.
func (m *Module) SignInWithProvider(ctx context.Context, in ProviderSignInInput) (*ProviderSignInResult, error) {
	cfg := m.providers
	flow := in.Flow
	profile, err := cfg.Providers.Complete(ctx, flow, in.Code)
	if err != nil {
		// The error names the provider's failure, never a token or the subject.
		slog.WarnContext(ctx, "signin: the provider's answer was not usable", "provider", flow.Provider, "error", err)
		return nil, &users.SigninRefusedError{Reason: signinreason.ProviderError}
	}
	at := m.now()
	if flow.LinkUserID != 0 {
		return m.linkIdentity(ctx, flow, in.Session, profile.Subject, at)
	}

	var invite *ent.Invitation
	if flow.Invitation != "" {
		invite, err = cfg.Invitations.PendingInvitation(ctx, flow.Invitation)
		if errors.Is(err, invitations.ErrInvitationLinkNotFound) {
			return nil, &users.SigninRefusedError{Reason: signinreason.InvitationInvalid}
		}
		if err != nil {
			return nil, err
		}
	}
	var link *ent.JoinLink
	if flow.JoinLink != "" {
		link, err = cfg.JoinLinks.Standing(ctx, flow.JoinLink)
		if errors.Is(err, joinlinks.ErrJoinLinkNotFound) {
			return nil, &users.SigninRefusedError{Reason: signinreason.JoinLinkInvalid}
		}
		if err != nil {
			return nil, err
		}
	}
	asked, err := cfg.SignupItems.Asked(ctx)
	if err != nil {
		return nil, err
	}
	signedIn, err := m.signInWithIdentity(ctx, users.ProviderLogin{
		Provider:            flow.Provider,
		Subject:             profile.Subject,
		Email:               profile.Email,
		Name:                profile.Name,
		TrustFailure:        cfg.Providers.Trust(flow.Provider, profile),
		Invitation:          invite,
		JoinLink:            link,
		SurveyDue:           m.surveyDue(),
		SignupItemsInEffect: asked,
	})
	if err != nil {
		return nil, err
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
	m.users.RecordLogin(ctx, usr, flow.Provider)
	return &ProviderSignInResult{Outcome: SignedIn, User: usr, At: at, LoginAt: &at}, nil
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
// asks the same fresh proof of identity as adding a Passkey (users.Module.ProveIdentity: the
// password, or a provider login or Passkey check of the last few minutes for a User without one),
// then draws a flow that names u, which the callback completes (linkIdentity). A proof that does
// not hold is the users module's refusal, before any flow; signinprovider.ErrProviderUnknown for a
// provider the Instance does not offer. The callback lands on the account's settings.
func (m *Module) StartLink(ctx context.Context, u *ent.User, in LinkStartInput) (*LinkStarted, error) {
	if err := m.users.ProveIdentity(ctx, u, in.Proof); err != nil {
		return nil, err
	}
	authURL, flow, err := m.providers.Providers.Start(in.Provider, "")
	if err != nil {
		return nil, err
	}
	flow.LinkUserID = u.ID
	return &LinkStarted{AuthURL: authURL, Flow: flow}, nil
}

// linkIdentity finishes a link flow: only the browser whose live session is the User's the flow
// names adds the provider's subject to that User (ADR 0048). A session of another User, or one a
// later session epoch ended, is ReasonInvalidState; a subject of another User ReasonIdentityInUse.
func (m *Module) linkIdentity(ctx context.Context, flow signinprovider.Flow, session users.SessionHolder, subject string, at time.Time) (*ProviderSignInResult, error) {
	if session.UserID != flow.LinkUserID {
		return nil, &users.SigninRefusedError{Reason: signinreason.InvalidState}
	}
	holder, err := m.users.User(ctx, session.UserID)
	if err != nil {
		return nil, err
	}
	if holder.SessionEpoch != session.Epoch {
		return nil, &users.SigninRefusedError{Reason: signinreason.InvalidState}
	}
	link, err := m.users.LinkIdentity(ctx, users.LinkIdentityInput{UserID: flow.LinkUserID, Provider: flow.Provider, Subject: subject})
	if errors.Is(err, users.ErrIdentityInUse) {
		return nil, &users.SigninRefusedError{Reason: signinreason.IdentityInUse}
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
// back; a refusal is a *users.SigninRefusedError. It writes no login Audit entry:
// SignInWithProvider does, once the Second factor is accounted for.
//
// An unknown subject whose trusted email a Verified User holds is linked to that User;
// when that User's address was never proven (an install with verification off) the link
// also clears the password and ends its sessions, so whoever proves the address is the
// one who controls it. An Unverified User's address is taken over: the provider's proof
// wins, the User becomes Verified, the pending password goes, a pending Invitation stays.
func (m *Module) signInWithIdentity(ctx context.Context, in users.ProviderLogin) (*users.ProviderSignin, error) {
	if in.JoinLink != nil {
		return m.signInByJoinLink(ctx, in)
	}
	if in.Invitation == nil {
		return m.signIn(ctx, in)
	}
	// An Invitation is for one address: a provider that vouches for another one creates and
	// links nothing, before the decision can. A provider whose proof of the email is not
	// accepted is left to the decision (a Linked identity may still sign in, then is held to
	// the address below).
	if in.TrustFailure == "" && in.Email != lo.FromPtr(in.Invitation.Email) {
		return nil, &users.SigninRefusedError{Reason: signinreason.InvitationEmailMismatch}
	}
	in.SurveyDue = false
	signedIn, err := m.signIn(ctx, in)
	if err != nil {
		return nil, err
	}
	if signedIn.Pending != nil {
		// The pending sign-up keeps the Invitation, which its completion accepts.
		return signedIn, nil
	}
	if signedIn.User.Email != lo.FromPtr(in.Invitation.Email) {
		// A Linked identity of an account with another address: nothing was created.
		return nil, &users.SigninRefusedError{Reason: signinreason.InvitationEmailMismatch}
	}
	// The provider's proof of the address is the session proof AcceptInvitation asks of a
	// Verified User.
	if err := m.users.AcceptInvitation(ctx, in.Invitation, users.InvitationAcceptance{SessionEmail: signedIn.User.Email}); err != nil {
		return nil, err
	}
	return signedIn, nil
}

// signInByJoinLink is a sign-in that began from a Join link (ADR 0317): the link opens a closed
// sign-up, a User the sign-in creates or takes over joins the Workspace in the transaction that
// proves their address (the link is carried to it as the User's pending Join link), and a User it
// signs in joins it now, the provider's proof of the address being the session proof a Verified
// User's follow needs. A Deactivated member is not admitted (users.ErrAccessRemoved), and a link
// that admits nobody by now refuses the sign-in.
func (m *Module) signInByJoinLink(ctx context.Context, in users.ProviderLogin) (*users.ProviderSignin, error) {
	in.SurveyDue = false
	signedIn, err := m.signIn(ctx, in)
	if err != nil {
		return nil, err
	}
	if signedIn.Pending != nil {
		// The pending sign-up keeps the Join link, which its completion joins by.
		return signedIn, nil
	}
	_, err = m.users.JoinByLinkID(ctx, signedIn.User, in.JoinLink.ID)
	switch {
	case errors.Is(err, joinlinks.ErrJoinLinkNotFound):
		return nil, &users.SigninRefusedError{Reason: signinreason.JoinLinkInvalid}
	case errors.Is(err, users.ErrAccessRemoved):
		return nil, &users.SigninRefusedError{Reason: signinreason.AccessRemoved}
	case err != nil:
		return nil, err
	}
	return signedIn, nil
}

// signIn is signInWithIdentity without an Invitation.
func (m *Module) signIn(ctx context.Context, in users.ProviderLogin) (*users.ProviderSignin, error) {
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
			if lostRace(err) && attempt == 0 {
				// Two sign-ins of one person raced: read the facts again, where the winner's
				// User and identity are now visible.
				continue
			}
			if err != nil {
				return nil, err
			}
			return &users.ProviderSignin{User: created, Created: true}, nil
		case signinjoin.SigninPending:
			held, err := m.users.HoldPending(ctx, in)
			if err != nil {
				return nil, err
			}
			return &users.ProviderSignin{Pending: held}, nil
		case signinjoin.SigninLink:
			linked, identityID, err := m.linkToHolder(ctx, holder.ID, in)
			if lostRace(err) && attempt == 0 {
				continue // the same sign-in raced itself: read the facts again
			}
			if err != nil {
				return nil, err
			}
			return &users.ProviderSignin{User: linked, LinkedIdentityID: identityID}, nil
		case signinjoin.SigninTakeOver:
			taken, err := m.takeOver(ctx, holder.ID, in)
			if (errors.Is(err, users.ErrAlreadyVerified) || lostRace(err)) && attempt == 0 {
				// The person who signed up verified the address first (it is a Verified User now), or
				// the sign-in raced itself: read the facts again.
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

// linkToHolder links the provider's identity to the Verified User holderID who holds its email
// (users.Module.LinkToHolderIn). When that proof is the address's first, what was set up before it
// goes in the same transaction (afterProofIn).
func (m *Module) linkToHolder(ctx context.Context, holderID int64, in users.ProviderLogin) (*ent.User, int64, error) {
	var linked *ent.User
	var identityID int64
	err := m.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		link, err := m.users.LinkToHolderIn(ctx, tx, holderID, in)
		if err != nil {
			return err
		}
		identityID = link.IdentityID
		linked, err = m.afterProofIn(ctx, tx, link.User, link.FirstProof)
		return err
	})
	return linked, identityID, err
}

// afterProofIn is the end of a step that proved u's address, on its transaction tx. When
// that proof was the address's first, it drops the ways into the account that were set up before
// it: whoever set them was not shown to control the address, so whoever proves it is the one who
// controls the account (ADR 0170). The Personal tokens and Agent connections go in every Workspace of the
// User, then the Second factor, its Recovery codes and the Passkeys. It returns the User as it
// stands afterwards, its session epoch the last one.
func (m *Module) afterProofIn(ctx context.Context, tx *ent.Client, u *ent.User, firstProof bool) (*ent.User, error) {
	if !firstProof {
		return u, nil
	}
	unscoped, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return nil, err
	}
	held, err := m.memberships.OfUserIn(ctx, unscoped, u.ID)
	if err != nil {
		return nil, err
	}
	for _, ms := range held {
		if err := m.tokens.RevokeOfUser(ctx, tx.Scoped(ms.WorkspaceID), u.ID); err != nil {
			return nil, err
		}
	}
	return m.factors.ClearFactorAndPasskeysIn(ctx, tx, u.ID)
}

// lostRace reports whether err is a write of a provider sign-in that another sign-in of the same
// person won: the address or the provider account is taken now.
func lostRace(err error) bool {
	return errors.Is(err, users.ErrEmailTaken) || errors.Is(err, users.ErrIdentityInUse)
}

// createFromProvider creates a Verified User for a trusted provider email, with the Linked
// identity, its first Workspace and `user.email_verify`, in one transaction, as a
// Sign-up does when its link is followed (ADR 0030). The User has no password: the
// provider proved the address, so no mail is sent. Its email is proven now.
func (m *Module) createFromProvider(ctx context.Context, in users.ProviderLogin) (*ent.User, error) {
	created, _, err := m.verified(ctx, func(tx *ent.Client, _ events.Publisher) (*ent.User, *Joined, error) {
		usr, err := m.users.CreateProviderUserIn(ctx, tx, in)
		return m.provedIn(ctx, tx, usr, err)
	})
	return created, err
}

// takeOver is the provider's proof winning over a Sign-up nobody proved: the Unverified
// User becomes Verified with the provider's name, its pending password is cleared, earlier
// sessions end, and it gets the identity and its first Workspace, as a verify link would
// give it. A pending Invitation to the address is not touched. users.ErrAlreadyVerified when the
// User is no longer Unverified.
func (m *Module) takeOver(ctx context.Context, holderID int64, in users.ProviderLogin) (*ent.User, error) {
	taken, _, err := m.verified(ctx, func(tx *ent.Client, _ events.Publisher) (*ent.User, *Joined, error) {
		usr, err := m.users.TakeOverIn(ctx, tx, holderID, in)
		return m.provedIn(ctx, tx, usr, err)
	})
	return taken, err
}

// CompletePendingSignup is the person's answers to the Sign-up items completing the pending
// sign-up a signed reference names (ADR 0062, users.Links.PendingSignup). A reference that names
// nothing open is users.ErrPendingSignupGone. The answers are checked next, as the provider screen's
// (consentrecords.Module.Check), and a refused one is the *validation.FieldsError that names it, with
// nothing written and the pending sign-up still open. Then, in one transaction, it takes the
// pending sign-up (open at now), creates the Verified User with the provider's address and name, or
// takes over the Unverified User that holds the address, as a provider sign-in without items does,
// its Linked identity, the Consent records of the answers, the Membership of the Invitation the
// flow began from (users.Module.CompletePendingSignupIn), and the first Workspace, as a provider
// sign-up without items does. The User owes the Sign-up survey when the Instance asks for it
// (SignUpConfig.SurveyDue), unless the sign-up accepts an Invitation. The sign-in it ends is
// recorded as `user.login` by the provider, as SignInWithProvider records one; an entry that fails
// is logged and does not undo the sign-up. It returns the User and the pending sign-up it came
// from. users.ErrPendingSignupGone when the pending sign-up is no longer open, its Invitation no
// longer pending, or its address or provider account was taken meanwhile; nothing is written then.
func (m *Module) CompletePendingSignup(ctx context.Context, reference string, answers []consentanswers.Answer) (*SignupCompleted, error) {
	pending, err := m.links.PendingSignup(ctx, reference)
	if err != nil {
		return nil, err
	}
	id := pending.ID
	consents, err := m.consents.Check(ctx, answers, consentdecision.ProviderScreen)
	if err != nil {
		return nil, err
	}
	in := users.CompletePendingSignupInput{ID: id, Consents: consents, SurveyDue: m.surveyDue()}
	var taken *ent.PendingSignup
	completed, _, err := m.verified(ctx, func(tx *ent.Client, _ events.Publisher) (*ent.User, *Joined, error) {
		// The decision, the switch included, is taken again in the transaction that creates the
		// User: a sign-up closed while the person answered the items is respected (ADR 0237).
		done, err := m.users.CompletePendingSignupIn(ctx, tx, in)
		taken = done.Pending
		return m.provedIn(ctx, tx, done.User, err)
	})
	if refused, ok := errors.AsType[*users.SigninRefusedError](err); ok && refused.Reason == signinreason.SignupClosed {
		return nil, ErrSignupClosed
	}
	if err != nil {
		return nil, err
	}
	m.users.RecordLogin(ctx, completed, taken.Provider)
	return &SignupCompleted{User: completed, PendingSignup: taken, Session: sessions.Provider(taken.CreatedAt)}, nil
}

// SignupCompleted is a completed pending sign-up: the User it made Verified and the pending
// sign-up it came from.
type SignupCompleted struct {
	User          *ent.User
	PendingSignup *ent.PendingSignup
	// Session is the session the completed sign-up starts: a provider login at the time of the
	// sign-in that began it.
	Session sessions.Session
}
