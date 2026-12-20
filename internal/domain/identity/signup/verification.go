package signup

import (
	"context"
	"crypto/rand"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/joinlinks"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Joined is the Workspace a step that made a User Verified put them in without an Invitation: by
// the domain of the address they proved, or by the Join link they signed up from.
type Joined struct {
	Workspace *ent.Workspace
	// ByLink: the Join link admitted them, so no first Workspace of their own is made (ADR 0317).
	ByLink bool
}

// verified is what makes a User Verified, shared by VerifyEmail, SignUpVerified and the
// provider sign-in: write stores the User's verified state (and whatever else its step writes,
// on the same publisher, the domain join of a step that proved the address among it, ADR 0051)
// and returns the Workspace it joined, nil for none; then the User's first Workspace is created with the Send cap read from the
// default Send cap in the same transaction (ADR 0146) and `workspace.create`
// (memberships.Module.CreateWorkspaceIn), and `user.email_verify` recorded in its Audit log, all in one
// transaction. landing is the Workspace the User goes to next: the one joined by domain, else the
// first.
func (m *Module) verified(ctx context.Context, write func(tx *ent.Client, pub events.Publisher) (usr *ent.User, joined *Joined, err error)) (*ent.User, *ent.Workspace, error) {
	var verified *ent.User
	var landing *ent.Workspace
	err := m.bus.WithinTx(ctx, func(tx *ent.Client, pub events.Publisher) error {
		usr, joined, err := write(tx, pub)
		if err != nil {
			return err
		}
		verified = usr
		if joined != nil {
			landing = joined.Workspace
		}
		// A person who came in by a Join link lands in its Workspace and makes none of their own, as
		// after an Invitation (ADR 0317).
		if joined == nil || !joined.ByLink {
			sendCap, err := m.defaultSendCap.StartingIn(ctx, tx)
			if err != nil {
				return err
			}
			first, err := m.memberships.CreateWorkspaceIn(ctx, tx, memberships.CreateWorkspaceInput{
				Creator: usr, Name: users.FirstWorkspaceName, SendCap: sendCap,
			})
			if err != nil {
				return err
			}
			if landing == nil {
				landing = first
			}
		}
		if err := m.users.RecordUserAction(ctx, tx, users.UserAction{User: usr, Action: events.ActionUserEmailVerify}); err != nil {
			return err
		}
		if usr.EmailProvenAt != nil {
			return pub.Publish(ctx, &identityevents.UserEmailConfirmed{UserID: usr.ID, OccurredAt: *usr.EmailProvenAt})
		}
		return nil
	})
	return verified, landing, err
}

// provedIn follows a write of tx that made usr Verified and proved their address now, failing
// with err when err is not nil: the proof is a domain-join step (ADR 0051), and the Workspace
// joined is returned, nil for none.
func (m *Module) provedIn(ctx context.Context, tx *ent.Client, usr *ent.User, err error) (*ent.User, *Joined, error) {
	if err != nil {
		return nil, nil, err
	}
	// The link the person signed up from joins first: it lands them in its Workspace and makes no
	// first one. It proves no address, so the Domain join below is no consequence of it (ADR 0158).
	byLink, err := m.applyPendingLink(ctx, tx, usr)
	if err != nil {
		return nil, nil, err
	}
	byDomain, err := m.users.ApplyDomainJoinIn(ctx, tx, usr)
	switch {
	case err != nil:
		return nil, nil, err
	case byLink != nil:
		return usr, &Joined{Workspace: byLink, ByLink: true}, nil
	case byDomain != nil:
		return usr, &Joined{Workspace: byDomain}, nil
	}
	return usr, nil, nil
}

// applyPendingLink joins the Workspace of the Join link usr signed up from, in tx, nil when they
// signed up from none. A link that ended before the address was verified (ADR 0317) admits nobody,
// and what is left of the Sign-up is what the Instance's switch says of a Sign-up without a link: on
// an open Instance the person is an ordinary new User, with a Workspace of their own; on a closed
// one the link was the only thing that let them in, so the step is refused with ErrSignupClosed, and
// its transaction leaves the User Unverified, with no Membership, for the prune of stale Unverified
// Users.
func (m *Module) applyPendingLink(ctx context.Context, tx *ent.Client, usr *ent.User) (*ent.Workspace, error) {
	ws, err := m.users.ApplyPendingLinkIn(ctx, tx, usr)
	if errors.Is(err, joinlinks.ErrJoinLinkNotFound) {
		return nil, m.requireOpen(ctx, tx)
	}
	return ws, err
}

// Verified is a User a step made Verified, and the Workspace they land in next: the one joined by
// domain, else their first.
type Verified struct {
	User    *ent.User
	Landing *ent.Workspace
	// Session is the session the verification starts: it proves the mailbox only.
	Session sessions.Session
}

// VerifyEmailInput is the completion of a User's Sign-up: the User, and the password hash that
// replaces the one stored at Sign-up (nil keeps it).
type VerifyEmailInput struct {
	UserID       int64
	PasswordHash *string
}

// VerifyEmailLinkInput is a followed verification link: its token, the hash of the Sign-up
// browser the request carries, and the password a request from another browser must send.
type VerifyEmailLinkInput struct {
	Token    string
	Browser  string
	Password string
}

// PasswordReset is a password set from a reset link: the User, and whether it completed their
// Sign-up.
type PasswordReset struct {
	User            *ent.User
	CompletedSignUp bool
}

// VerifyEmail completes a Sign-up (ADR 0030), in one transaction: it stamps the Verified email,
// sets the password hash to *in.PasswordHash (nil keeps the one stored at Sign-up), bumps the
// session epoch (ending every session issued before, as a password change does) and creates the
// User's first Workspace, named users.FirstWorkspaceName, with the User as owner. It records
// `workspace.create` and `user.email_verify` in that Workspace's Audit log and returns the User. The address was just
// proven, so it is a domain-join step (ADR 0051): a verified Join domain equal to its domain,
// with the switch on, makes the User a `member` of that Workspace before the first Workspace is
// created. The Sign-up is complete, so it publishes identityevents.UserSignedUp, which welcomes the
// User. Landing is where the User goes next: the joined Workspace, else the first one.
// users.ErrAlreadyVerified when the User is no longer Unverified (a used link).
func (m *Module) VerifyEmail(ctx context.Context, in VerifyEmailInput) (*Verified, error) {
	verified, landing, err := m.verified(ctx, func(tx *ent.Client, pub events.Publisher) (*ent.User, *Joined, error) {
		usr, err := m.users.MarkVerifiedIn(ctx, tx, users.MarkVerifiedInput{UserID: in.UserID, PasswordHash: in.PasswordHash, Proven: true})
		if err != nil {
			return nil, nil, err
		}
		return m.provedIn(ctx, tx, usr, pub.Publish(ctx, signUpCompleted(usr)))
	})
	if err != nil {
		return nil, err
	}
	return &Verified{User: verified, Landing: landing, Session: sessions.Email()}, nil
}

// VerifyEmailLink completes a Sign-up from its verification link: the link is read first
// (users.Links.Verification, with its refusals), then VerifyEmail, whose User and landing it
// returns. A link that loses the race to another one is users.ErrVerifyLinkUsed.
func (m *Module) VerifyEmailLink(ctx context.Context, in VerifyEmailLinkInput) (*Verified, error) {
	read, err := m.links.Verification(ctx, users.VerificationInput{Token: in.Token, Browser: in.Browser, Password: in.Password})
	if err != nil {
		return nil, err
	}
	verified, err := m.VerifyEmail(ctx, VerifyEmailInput{UserID: read.UserID, PasswordHash: read.PasswordHash})
	return verified, users.LinkUsed(err)
}

// ResetPasswordLink sets the User's password from a reset link (ADR 0030): the password rule and
// the link first (users.Links.PasswordReset), then the reset. The link was mailed to the login
// address, so following it proves the address as much as the verification link does: for an
// Unverified User it completes the Sign-up exactly as VerifyEmail (Verified email, first
// Workspace, `user.email_verify`, the welcome) and reports CompletedSignUp with the User. For a
// Verified User it is only a password change, recorded like
// users.Module.ChangeProfile. Either way every earlier session ends.
func (m *Module) ResetPasswordLink(ctx context.Context, token, password string) (*PasswordReset, error) {
	link, err := m.links.PasswordReset(ctx, token, password)
	if err != nil {
		return nil, err
	}
	id, passwordHash := link.UserID, link.PasswordHash
	if link.Unverified {
		verified, err := m.VerifyEmail(ctx, VerifyEmailInput{UserID: id, PasswordHash: &passwordHash})
		if err == nil {
			return &PasswordReset{User: verified.User, CompletedSignUp: true}, nil
		}
		if !errors.Is(err, users.ErrAlreadyVerified) {
			return nil, err
		}
		// A concurrent link verified the User first: this is now a plain password change.
	}
	var reset *ent.User
	err = m.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		done, err := m.users.ResetVerifiedPasswordIn(ctx, tx, link)
		if err != nil {
			return err
		}
		reset, err = m.afterProofIn(ctx, tx, done.User, done.FirstProof)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &PasswordReset{User: reset}, nil
}

// SignUpVerified is a Sign-up on an install that does not require email verification (ADR
// 0030): in one transaction it creates a User that is Verified at once with its password and the
// Consent records of its answers (ADR 0062), and the first Workspace (users.FirstWorkspaceName),
// exactly as VerifyEmail does. A taken address is users.ErrEmailTaken. SurveyDue marks the User as
// owing the Sign-up survey. A closed sign-up is ErrSignupClosed, nothing created. The Sign-up is complete, so it publishes identityevents.UserSignedUp, which
// welcomes the User (ADR 0105).
func (m *Module) SignUpVerified(ctx context.Context, n users.NewUser) (*ent.User, error) {
	// Verification is off: the address is recorded as verified, never proven, so nothing joins.
	created, _, err := m.verified(ctx, func(tx *ent.Client, pub events.Publisher) (*ent.User, *Joined, error) {
		// A Sign-up asks the switch in the transaction that creates the User (ADR 0237).
		if err := m.requireOpenOrLink(ctx, tx, n); err != nil {
			return nil, nil, err
		}
		usr, err := m.users.CreateVerifiedIn(ctx, tx, n)
		if err != nil {
			return nil, nil, err
		}
		// A Sign-up from a Join link joins its Workspace at once with verification off (ADR 0317).
		byLink, err := m.applyPendingLink(ctx, tx, usr)
		if err != nil {
			return nil, nil, err
		}
		var joined *Joined
		if byLink != nil {
			joined = &Joined{Workspace: byLink, ByLink: true}
		}
		return usr, joined, pub.Publish(ctx, signUpCompleted(usr))
	})
	return created, err
}

// signUpCompleted is the event of usr's completed Sign-up.
func signUpCompleted(usr *ent.User) *identityevents.UserSignedUp {
	return &identityevents.UserSignedUp{UserID: usr.ID, Email: usr.Email.String(), Name: usr.Name}
}

// CreateOwner is the Instance operator's way to make an Owner from a shell (ADR 0042): a
// Verified User with a generated password and its first Workspace, named
// users.FirstWorkspaceName, exactly as SignUpVerified makes them. The password is returned once.
// The name and the address are checked by the rules of a User's (users.Module.CreateVerifiedIn), and a
// taken address is users.ErrEmailTaken.
func (m *Module) CreateOwner(ctx context.Context, email, name string) (string, error) {
	address, err := validation.AccountEmail(fieldname.Email, email)
	if err != nil {
		return "", err
	}
	password := rand.Text()
	hash, err := m.passwords.Hash(password)
	if err != nil {
		return "", err
	}
	// The operator hands the User their password themself: no Sign-up was completed, so no welcome.
	_, _, err = m.verified(ctx, func(tx *ent.Client, _ events.Publisher) (*ent.User, *Joined, error) {
		usr, err := m.users.CreateVerifiedIn(ctx, tx, users.NewUser{Name: name, Email: address, PasswordHash: hash})
		return usr, nil, err
	})
	if err != nil {
		return "", err
	}
	return password, nil
}
