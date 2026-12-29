package signup

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/joinlinks"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupswitch"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// Enrollment completes a verification, with the joins it earns.
type Enrollment struct {
	bus          *events.Bus
	users        *users.Module
	signUpSwitch *signupswitch.Module
	owesSurvey   func() bool
}

// EnrollmentModules are the modules a verification works through.
type EnrollmentModules struct {
	Users        *users.Module
	SignUpSwitch *signupswitch.Module
}

// NewEnrollment builds the verified enrollment shared by password and provider Sign-ups.
func NewEnrollment(bus *events.Bus, mods EnrollmentModules, owesSurvey func() bool) *Enrollment {
	return &Enrollment{bus: bus, users: mods.Users, signUpSwitch: mods.SignUpSwitch, owesSurvey: owesSurvey}
}

// Joined is the Workspace a step that made a User Verified put them in without an Invitation: by
// the domain of the address they proved, or by the Join link they signed up from.
type Joined struct {
	Workspace *ent.Workspace
	// ByLink: the Join link admitted them, which wins over the domain join as where they land.
	ByLink bool
}

// verified is what makes a User Verified, shared by VerifyEmail, SignUpVerified and the
// provider sign-in: write stores the User's verified state (and whatever else its step writes,
// on the same transaction, the domain join of a step that proved the address among it, ADR 0051)
// and returns the Workspace it joined, nil for none; then `user.email_verify` is recorded in the
// Audit log of each of the User's Workspaces, all in one transaction. No Workspace is made: a
// person who joined none names their Organization next, which makes their first one (Naming,
// ADR 0411). landing is the joined Workspace, nil for none.
func (m *Enrollment) verified(ctx context.Context, write func(tx *ent.Client) (usr *ent.User, joined *Joined, err error)) (*ent.User, *ent.Workspace, error) {
	var verified *ent.User
	var landing *ent.Workspace
	err := m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		usr, joined, err := write(tx)
		if err != nil {
			return err
		}
		verified = usr
		if joined != nil {
			landing = joined.Workspace
		}
		if err := m.users.RecordUserAction(ctx, tx, users.UserAction{User: usr, Action: auditaction.UserEmailVerify}); err != nil {
			return err
		}
		if usr.EmailProvenAt != nil {
			return m.bus.PublishIn(ctx, tx, &identityevents.UserEmailConfirmed{UserID: usr.ID, OccurredAt: *usr.EmailProvenAt})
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
	// The link the person signed up from joins first: it lands them in its Workspace. It proves no address, so the Domain join below is no consequence of it (ADR 0158).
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
// an open Instance the person is an ordinary new User, who names an Organization next; on a closed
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
