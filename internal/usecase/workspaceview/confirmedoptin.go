package workspaceview

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces/workspacesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// SetConfirmedOptInInput turns confirmed opt-in On or off, made on Revision (ADR 0119).
type SetConfirmedOptInInput struct {
	Revision *int64
	On       bool
	// StatesConsent states the Consent statement in the same request, when turning it off asks for
	// it (ADR 0268).
	StatesConsent bool
	// ConfirmationEmail is the confirmation email saved first, in the same call, when the request
	// names it (nil names none): the switch then reads the Workspace it saved.
	ConfirmationEmail *workspaces.SetConfirmationEmailInput
}

// SetConfirmedOptIn turns confirmed opt-in of the Workspace of s on or off (ADR 0013) and answers
// its View for the caller. Only a person does it, in the console: turning it on asserts that the
// Workspace's current mailable list consented, so it records a grandfathered Confirmation for every
// address mailable now (confirmations.Module.Grandfather) before the policy turns on. The bulk of
// them goes in pages, each in a transaction of its own; then one transaction sweeps the list again
// from its first Contact, which finds what became mailable behind the pages (an import committed
// out of id order, a lifted opt-out), and switches the policy with its one Audit entry carrying
// their number. A Contact committed after that sweep reads the list and before it commits is the
// one left unconfirmed. It is refused (workspaces.ConfirmedOptInSwitch) on a revision the
// Workspace has moved past and, turning it on, while the confirmation email is not set up, before
// anything is recorded. A switch to the state the Workspace is in changes nothing: it does not
// grandfather the addresses that came since. Turning it off keeps every Confirmation. Once
// recording has begun, a change of another setting no longer refuses the switch, so no
// Confirmation is left recorded without its Audit entry. Of two switches to the same state at
// once, the one that commits second writes nothing and records no entry. Turning it off can make
// the Consent statement required (outboundmessages.Module.StatesConsentOnSwitchOff):
// the request is then refused with 409 consent_statement_required unless it states it
// (in.StatesConsent), and the statement is written in the transaction of the switch, with its Audit
// entry and the caller as who stated it, so a refused request changes neither. A request that states
// it where nothing is asked states nothing.
func (u *UseCase) SetConfirmedOptIn(ctx context.Context, s *ent.Scoped, c memberships.Caller, in SetConfirmedOptInInput) (View, error) {
	if in.ConfirmationEmail != nil {
		if err := u.saveConfirmationEmail(ctx, s, *in.ConfirmationEmail); err != nil {
			return View{}, err
		}
	}
	ws, err := u.workspaces.Get(ctx, s)
	if err != nil {
		return View{}, err
	}
	changes, err := workspaces.ConfirmedOptInSwitch(ws, in.Revision, in.On)
	switch {
	case err != nil:
		return View{}, err
	case !changes:
		return u.view(ctx, s, c.Membership, c.StrongSession, ws)
	}
	states := false
	if !in.On {
		if states, err = u.outbound.StatesConsentOnSwitchOff(ws, in.StatesConsent); err != nil {
			return View{}, err
		}
	}
	recorded := 0
	if in.On {
		if recorded, err = u.grandfatherInPages(ctx, s); err != nil {
			return View{}, err
		}
	}
	err = u.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		if in.On {
			swept, err := u.grandfather(ctx, ts)
			if err != nil {
				return err
			}
			recorded += swept
		}
		if states {
			if _, err := u.workspaces.StateConsent(ctx, ts, c.Membership.UserID); err != nil {
				return err
			}
		}
		switched, err := u.unchecked.SwitchConfirmedOptInIn(ctx, ts, workspacesunchecked.SwitchConfirmedOptInInput{
			On: in.On, Recorded: recorded,
		})
		if err != nil {
			return err
		}
		ws = switched.Workspace
		if switched.Audit == nil {
			return nil
		}
		return u.bus.RecordAuditIn(ctx, ts, switched.Audit)
	})
	if err != nil {
		return View{}, err
	}
	return u.view(ctx, s, c.Membership, c.StrongSession, ws)
}

// grandfatherInPages grandfathers the Workspace's mailable list a page at a time, each page in a
// transaction of its own, and returns how many Confirmations it recorded.
func (u *UseCase) grandfatherInPages(ctx context.Context, s *ent.Scoped) (int, error) {
	recorded := 0
	for page := (confirmations.Grandfathered{More: true}); page.More; {
		err := u.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
			var err error
			page, err = u.confirmations.Grandfather(ctx, ts, page.Last, confirmations.GrandfatherPage)
			return err
		})
		if err != nil {
			return 0, err
		}
		recorded += page.Recorded
	}
	return recorded, nil
}

// grandfather grandfathers the whole mailable list in the transaction ts is bound to, from its
// first Contact, and returns how many Confirmations it recorded.
func (u *UseCase) grandfather(ctx context.Context, ts *ent.Scoped) (int, error) {
	recorded := 0
	for page := (confirmations.Grandfathered{More: true}); page.More; {
		var err error
		if page, err = u.confirmations.Grandfather(ctx, ts, page.Last, confirmations.GrandfatherPage); err != nil {
			return 0, err
		}
		recorded += page.Recorded
	}
	return recorded, nil
}

// saveConfirmationEmail opens the save of the settings, whose From the Workspace module holds to the
// rule of an address, checks that the From belongs to a verified Sending domain of the Workspace,
// then saves them.
func (u *UseCase) saveConfirmationEmail(ctx context.Context, s *ent.Scoped, in workspaces.SetConfirmationEmailInput) error {
	save, err := workspacesunchecked.OpenConfirmationEmail(in)
	if err != nil {
		return err
	}
	verified, err := sendingdomains.NewVerification().HasFrom(ctx, s, save.From())
	if err != nil {
		return err
	}
	if !verified {
		return workspaces.UnverifiedConfirmationFrom(save.From().Domain())
	}
	_, err = u.unchecked.SetConfirmationEmail(ctx, s, save)
	return err
}
