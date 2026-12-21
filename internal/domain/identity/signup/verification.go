package signup

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Verification finishes a Sign-up from email and resets passwords from a recovery link.
type Verification struct {
	bus        *events.Bus
	users      *users.Module
	links      *users.Links
	enrollment *Enrollment
	proof      *FirstProof
}

// NewVerification builds verification and recovery from email links.
func NewVerification(bus *events.Bus, accounts *users.Module, links *users.Links, enrollment *Enrollment, proof *FirstProof) *Verification {
	return &Verification{bus: bus, users: accounts, links: links, enrollment: enrollment, proof: proof}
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
func (m *Verification) VerifyEmail(ctx context.Context, in VerifyEmailInput) (*Verified, error) {
	verified, landing, err := m.enrollment.verified(ctx, func(tx *ent.Client, pub events.Publisher) (*ent.User, *Joined, error) {
		usr, err := m.users.MarkVerifiedIn(ctx, tx, users.MarkVerifiedInput{UserID: in.UserID, PasswordHash: in.PasswordHash, Proven: true})
		if err != nil {
			return nil, nil, err
		}
		return m.enrollment.provedIn(ctx, tx, usr, pub.Publish(ctx, signUpCompleted(usr)))
	})
	if err != nil {
		return nil, err
	}
	return &Verified{User: verified, Landing: landing, Session: sessions.Email()}, nil
}

// VerifyEmailLink completes a Sign-up from its verification link: the link is read first
// (users.Links.Verification, with its refusals), then VerifyEmail, whose User and landing it
// returns. A link that loses the race to another one is users.ErrVerifyLinkUsed.
func (m *Verification) VerifyEmailLink(ctx context.Context, in VerifyEmailLinkInput) (*Verified, error) {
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
func (m *Verification) ResetPasswordLink(ctx context.Context, token, password string) (*PasswordReset, error) {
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
		reset, err = m.proof.afterProofIn(ctx, tx, done.User, done.FirstProof)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &PasswordReset{User: reset}, nil
}
