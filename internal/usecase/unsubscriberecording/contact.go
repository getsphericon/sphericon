package unsubscriberecording

import (
	"cmp"
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// A member records from a Contact's page an opt-out the person made by another route (ADR 0213):
// the same hand opt-out as the API's (OptOut), of the Contact's own Destination on the Channel, and
// of a source the page offers. It never lifts one: only the person does (ADR 0121).

var (
	// ErrNoDestination refuses an opt-out on a Channel the Contact has no Destination on.
	ErrNoDestination = validation.RefuseField(fieldname.Channel, "consent: the contact has no destination on the channel", i18n.ErrorsContactDestinationMissing)
	// ErrAutomationSendsNoEmail refuses, on the Contact's page, an Automation of the Workspace that
	// is archived or whose live version has no email step: the page offers only the others.
	ErrAutomationSendsNoEmail = validation.RefuseField(fieldname.SendingSource, "consent: the automation is archived or sends no email", i18n.ErrorsSendingSourceAutomationSendsNoEmail)
)

// ContactOptOutInput is an opt-out a member records for a Contact: the Channel of its Destination
// and the Sending source left.
type ContactOptOutInput struct {
	ContactID int64
	Channel   channels.Channel
	Source    sendingsource.Source
}

// OptOutContact records by hand, now, the opt-out of the Contact's Destination on the Channel from
// the source, as OptOut does: its email address, its phone on SMS, or the Telegram user of each of
// its own chats. On email an Automation must be kept and
// send email (automations.KeptEmailSender); sms and telegram take `everything` alone, which their
// Channel stops hold to before they write. Idempotent.
func (u *Hand) OptOutContact(ctx context.Context, s *scoped.Scoped, in ContactOptOutInput) error {
	destinations, err := u.consent.Destinations(ctx, s, in.ContactID, in.Channel)
	if err != nil {
		return err
	}
	if len(destinations) == 0 {
		return ErrNoDestination
	}
	if err := u.checkOffered(ctx, s, in.Channel, in.Source); err != nil {
		return err
	}
	// Each opt-out is its own transaction and idempotent, so a retry after a failure part way
	// through a Contact's Telegram users records the rest.
	for _, d := range destinations {
		if err := u.optOutOffered(ctx, s, OptOutInput{Channel: in.Channel, Destination: d, Source: in.Source}); err != nil {
			return err
		}
	}
	return nil
}

// optOutOffered records OptOut's opt-out of a source its caller has checked (checkOffered,
// checkActionSource): an email one is not checked again, nor read back.
func (u *Hand) optOutOffered(ctx context.Context, s *scoped.Scoped, in OptOutInput) error {
	switch in.Channel {
	case channels.SMS, channels.WhatsApp, channels.Telegram:
		_, err := u.OptOut(ctx, s, in)
		return err
	case channels.Email:
	}
	dest, err := unsubscribes.Destination(channels.Email, in.Destination)
	if err != nil {
		return err
	}
	return u.unsubscribeChecked(ctx, s, dest, in.Source, cmp.Or(in.Via, events.UnsubscribedByManual))
}

// checkOffered holds a source to what the Contact's page offers: never the zero Source, and on email
// an Automation of the Workspace, kept and sending email, looked up once, or a Topic of the
// Workspace, archived or not (checkSource). On sms and telegram the Channel stops refuse any source
// but `everything` before they write (channelstop.AcceptsHand).
func (u *Hand) checkOffered(ctx context.Context, s *scoped.Scoped, ch channels.Channel, source sendingsource.Source) error {
	if err := validation.RequireSendingSource(source); err != nil {
		return err
	}
	automationID, isAutomation := source.AutomationID()
	switch ch {
	case channels.SMS, channels.WhatsApp, channels.Telegram:
		return nil
	case channels.Email:
	}
	if !isAutomation {
		return nil // Channel stops hold a Topic to the Workspace when recording the email opt-out.
	}
	sends, err := u.automations.KeptEmailSender(ctx, s, automationID)
	if err != nil || sends {
		return err
	}
	// Refused: an Automation the Workspace does not have says so, an archived one or one that sends
	// no email the page's own words.
	if err := u.checkSource(ctx, s, source); err != nil {
		return err
	}
	return ErrAutomationSendsNoEmail
}
