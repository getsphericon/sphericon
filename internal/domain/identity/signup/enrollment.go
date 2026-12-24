package signup

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/joinlinks"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupswitch"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
)

// Enrollment completes verification in the same transaction as the User's first Workspace.
type Enrollment struct {
	bus            *events.Bus
	users          *users.Module
	memberships    *memberships.Module
	defaultSendCap *suspension.DefaultSendCap
	signUpSwitch   *signupswitch.Module
	owesSurvey     func() bool
}

// NewEnrollment builds the verified enrollment shared by password and provider Sign-ups.
func NewEnrollment(bus *events.Bus, accounts *users.Module, members *memberships.Module,
	defaultSendCap *suspension.DefaultSendCap, signUpSwitch *signupswitch.Module, owesSurvey func() bool,
) *Enrollment {
	return &Enrollment{bus: bus, users: accounts, memberships: members, defaultSendCap: defaultSendCap,
		signUpSwitch: signUpSwitch, owesSurvey: owesSurvey}
}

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
func (m *Enrollment) verified(ctx context.Context, write func(tx *ent.Client, pub events.Publisher) (usr *ent.User, joined *Joined, err error)) (*ent.User, *ent.Workspace, error) {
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
func (m *Enrollment) provedIn(ctx context.Context, tx *ent.Client, usr *ent.User, err error) (*ent.User, *Joined, error) {
	if err != nil {
		return nil, nil, err
	}
	joined, _, err := m.joinsIn(ctx, tx, usr)
	if err != nil {
		return nil, nil, err
	}
	return usr, joined, nil
}

// provedByProviderIn is provedIn for a User a Sign-in provider's answer just proved. The Join domain
// is read again by the join itself, so one that started admitting the address since the decision
// shows only here: for a person whose mailbox is not proven it is users.ErrMailboxProofDue, which
// rolls the whole write back.
func (m *Enrollment) provedByProviderIn(ctx context.Context, tx *ent.Client, usr *ent.User, mailboxProven bool, err error) (*ent.User, *Joined, error) {
	if err != nil {
		return nil, nil, err
	}
	joined, byDomain, err := m.joinsIn(ctx, tx, usr)
	if err == nil && byDomain && !mailboxProven {
		err = users.ErrMailboxProofDue
	}
	if err != nil {
		return nil, nil, err
	}
	return usr, joined, nil
}

// joinsIn applies the joins of a proof of usr's address in tx: the Workspace to land in, nil for
// none, and whether a Domain join made a Membership.
func (m *Enrollment) joinsIn(ctx context.Context, tx *ent.Client, usr *ent.User) (*Joined, bool, error) {
	// The link the person signed up from joins first: it lands them in its Workspace and makes no
	// first one. It proves no address, so the Domain join below is no consequence of it (ADR 0158).
	byLink, err := m.applyPendingLink(ctx, tx, usr)
	if err != nil {
		return nil, false, err
	}
	byDomain, err := m.users.Joining.ApplyDomainJoinIn(ctx, tx, usr)
	switch {
	case err != nil:
		return nil, false, err
	case byLink != nil:
		return &Joined{Workspace: byLink, ByLink: true}, byDomain != nil, nil
	case byDomain != nil:
		return &Joined{Workspace: byDomain}, true, nil
	}
	return nil, false, nil
}

// applyPendingLink joins the Workspace of the Join link usr signed up from, in tx, nil when they
// signed up from none. A link that ended before the address was verified (ADR 0317) admits nobody,
// and what is left of the Sign-up is what the Instance's switch says of a Sign-up without a link: on
// an open Instance the person is an ordinary new User, with a Workspace of their own; on a closed
// one the link was the only thing that let them in, so the step is refused with ErrSignupClosed, and
// its transaction leaves the User Unverified, with no Membership, for the prune of stale Unverified
// Users.
func (m *Enrollment) applyPendingLink(ctx context.Context, tx *ent.Client, usr *ent.User) (*ent.Workspace, error) {
	ws, err := m.users.Joining.ApplyPendingLinkIn(ctx, tx, usr)
	if errors.Is(err, joinlinks.ErrJoinLinkNotFound) {
		return nil, m.requireOpen(ctx, tx)
	}
	return ws, err
}

// requireOpen is ErrSignupClosed unless sign-up is open (signupswitch.Module.OpenIn), read on tx.
// The password Sign-up asks it twice: first before the form and the address are read, so every
// address gets the same answer, then in the transaction that creates the User (ADR 0237).
func (m *Enrollment) requireOpen(ctx context.Context, tx *ent.Client) error {
	open, err := m.signUpSwitch.OpenIn(ctx, tx)
	if err != nil {
		return err
	}
	if !open {
		return ErrSignupClosed
	}
	return nil
}

// surveyDue reports whether a new User owes the Sign-up survey (ADR 0055); a
// config without the check owes none.
func (m *Enrollment) surveyDue() bool {
	return m.owesSurvey != nil && m.owesSurvey()
}

// signUpCompleted is the event of usr's completed Sign-up.
func signUpCompleted(usr *ent.User) *identityevents.UserSignedUp {
	return &identityevents.UserSignedUp{UserID: usr.ID, Email: usr.Email.String(), Name: usr.Name}
}
