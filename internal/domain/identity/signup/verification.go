package signup

import (
	"context"
	"crypto/rand"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// provenNow and noJoin say whether a step that makes a User Verified also proved the address
// (stamped email_proven_at from empty), which makes it a domain-join step (ADR 0051). An
// Instance with verification off stamps only verified_at, which proves nothing.
const (
	provenNow = true
	noJoin    = false
)

// signedUp and madeByOperator say whether a User made Verified with their first Workspace
// completed a Sign-up, which publishes events.UserSignedUp (the welcome, ADR 0105), or was made
// from a shell by the Instance operator, who hands the User their password themself.
const (
	signedUp       = true
	madeByOperator = false
)

// verified is what makes a User Verified, shared by VerifyEmail, SignUpVerified and the
// provider sign-in: write stores the User's verified state (and whatever else its step writes,
// on the same publisher); then, when proven (the step stamped email_proven_at from empty), the
// domain-join step runs; then the User's first Workspace is created with the Send cap read from the
// default Send cap in the same transaction (ADR 0146) and `workspace.create`
// (memberships.Module.CreateWorkspaceIn), and `user.email_verify` recorded in its Audit log, all in one
// transaction. landing is the Workspace the User goes to next: the one joined by domain, else the
// first.
func (m *Module) verified(ctx context.Context, proven bool, write func(tx *ent.Client, pub events.Publisher) (*ent.User, error)) (*ent.User, *ent.Workspace, error) {
	var verified *ent.User
	var landing *ent.Workspace
	err := m.bus.WithinTx(ctx, func(tx *ent.Client, pub events.Publisher) error {
		usr, err := write(tx, pub)
		if err != nil {
			return err
		}
		var joined *ent.Workspace
		if proven {
			if joined, err = m.users.ApplyDomainJoinIn(ctx, tx, usr); err != nil {
				return err
			}
		}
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
		verified, landing = usr, first
		if joined != nil {
			landing = joined
		}
		return m.users.RecordUserAction(ctx, tx, users.UserAction{User: usr, Action: events.ActionUserEmailVerify})
	})
	return verified, landing, err
}

// Verified is a User a step made Verified, and the Workspace they land in next: the one joined by
// domain, else their first.
type Verified struct {
	User    *ent.User
	Landing *ent.Workspace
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
// created. The Sign-up is complete, so it publishes events.UserSignedUp, which welcomes the
// User. Landing is where the User goes next: the joined Workspace, else the first one.
// users.ErrAlreadyVerified when the User is no longer Unverified (a used link).
func (m *Module) VerifyEmail(ctx context.Context, in VerifyEmailInput) (*Verified, error) {
	verified, landing, err := m.verified(ctx, provenNow, func(tx *ent.Client, pub events.Publisher) (*ent.User, error) {
		usr, err := m.users.MarkVerifiedIn(ctx, tx, users.MarkVerifiedInput{UserID: in.UserID, PasswordHash: in.PasswordHash, Proven: true})
		if err != nil {
			return nil, err
		}
		return usr, pub.Publish(ctx, signUpCompleted(usr))
	})
	if err != nil {
		return nil, err
	}
	return &Verified{User: verified, Landing: landing}, nil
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
	stored, err := m.users.User(ctx, id)
	if err != nil {
		return nil, err
	}
	if stored.EmailVerifiedAt == nil {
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
		done, err := m.users.ResetVerifiedPasswordIn(ctx, tx, id, passwordHash)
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
// owing the Sign-up survey.
func (m *Module) SignUpVerified(ctx context.Context, n users.NewUser) (*ent.User, error) {
	return m.createVerified(ctx, n, signedUp)
}

// createVerified is SignUpVerified; welcome says whether the User completed a Sign-up (signedUp,
// which publishes events.UserSignedUp) or was made by the operator (madeByOperator).
func (m *Module) createVerified(ctx context.Context, n users.NewUser, welcome bool) (*ent.User, error) {
	created, _, err := m.verified(ctx, noJoin, func(tx *ent.Client, pub events.Publisher) (*ent.User, error) {
		usr, err := m.users.CreateVerifiedIn(ctx, tx, n)
		if err != nil || !welcome {
			return usr, err
		}
		return usr, pub.Publish(ctx, signUpCompleted(usr))
	})
	return created, err
}

// signUpCompleted is the event of usr's completed Sign-up.
func signUpCompleted(usr *ent.User) *events.UserSignedUp {
	return &events.UserSignedUp{UserID: usr.ID, Email: usr.Email, Name: usr.Name}
}

// CreateOwner is the Instance operator's way to make an Owner from a shell (ADR 0042): a
// Verified User with a generated password and its first Workspace, named
// users.FirstWorkspaceName, exactly as SignUpVerified makes them. The password is returned once.
// The name and the address are checked by the rules of a User's (users.Module.CreateVerifiedIn), and a
// taken address is users.ErrEmailTaken.
func (m *Module) CreateOwner(ctx context.Context, email, name string) (string, error) {
	password := rand.Text()
	hash, err := m.passwords.Hash(password)
	if err != nil {
		return "", err
	}
	if _, err := m.createVerified(ctx, users.NewUser{Name: name, Email: email, PasswordHash: hash}, madeByOperator); err != nil {
		return "", err
	}
	return password, nil
}
