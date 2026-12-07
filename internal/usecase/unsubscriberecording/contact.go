package unsubscriberecording

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactconsent"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// A member records from a Contact's page an opt-out the person made by another route (ADR 0213):
// the same hand opt-out as the API's (OptOut), of the Contact's own Destination on the Channel, and
// of a source the page offers. It never lifts one: only the person does (ADR 0121).

var (
	// ErrContactNotFound is the refusal of a Contact the Workspace does not have.
	ErrContactNotFound = validation.NotFound("consent: contact not found", i18n.ErrorsContactNotFound)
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
// the source, as OptOut does: on email its address, where an opt-out of an Automation ends the
// Contact's Enrollment in it; on sms its phone; on telegram the Telegram user of each of its own
// chats, so that no chat of the Contact is left reachable. On email an Automation must be kept and
// send email (automations.KeptEmailSender); sms and telegram take `everything` alone, which their
// Channel stops hold to before they write. Idempotent. It answers the Contact's consent after it.
func (u *UseCase) OptOutContact(ctx context.Context, s *ent.Scoped, in ContactOptOutInput) (contactconsent.Consent, error) {
	destinations, err := contactDestinations(ctx, s, in.ContactID, in.Channel)
	if err != nil {
		return contactconsent.Consent{}, err
	}
	if err := u.checkOffered(ctx, s, in.Channel, in.Source); err != nil {
		return contactconsent.Consent{}, err
	}
	// Each opt-out is its own transaction (OptOut opens it) and idempotent, so a retry after a
	// failure part way through a Contact's Telegram users records the rest.
	for _, d := range destinations {
		if _, err := u.OptOut(ctx, s, OptOutInput{Channel: in.Channel, Destination: d, Source: in.Source}); err != nil {
			return contactconsent.Consent{}, err
		}
	}
	return u.consent.Read(ctx, s, in.ContactID)
}

// contactDestinations are the Contact's Destinations on the Channel; ErrNoDestination when it has
// none, ErrContactNotFound for a Contact the Workspace does not have.
func contactDestinations(ctx context.Context, s *ent.Scoped, contactID int64, ch channels.Channel) ([]string, error) {
	c, err := s.Contact().Get(ctx, contactID)
	if ent.IsNotFound(err) {
		return nil, ErrContactNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read contact: %w", err)
	}
	var out []string
	switch ch {
	case channels.Email:
		if c.Email != nil {
			out = []string{*c.Email}
		}
	case channels.SMS:
		if c.Phone != nil {
			out = []string{*c.Phone}
		}
	case channels.Telegram:
		if out, err = bindings.NewReads().OwnTelegramUsers(ctx, s, contactID); err != nil {
			return nil, err
		}
	}
	if len(out) == 0 {
		return nil, ErrNoDestination
	}
	return out, nil
}

// checkOffered holds an email source to what the Contact's page offers: an Automation must be one
// of the Workspace's, kept and sending email. On sms and telegram the Channel stops refuse any
// source but `everything` before they write (channelstop.AcceptsHand).
func (u *UseCase) checkOffered(ctx context.Context, s *ent.Scoped, ch channels.Channel, source sendingsource.Source) error {
	if err := sendingsource.Required(source); err != nil {
		return err
	}
	switch ch {
	case channels.SMS, channels.Telegram:
	case channels.Email:
		automationID, isAutomation := source.AutomationID()
		if !isAutomation {
			return nil
		}
		if err := u.checkSource(ctx, s, source); err != nil {
			return err
		}
		sends, err := u.automations.KeptEmailSender(ctx, s, automationID)
		if err != nil {
			return err
		}
		if !sends {
			return ErrAutomationSendsNoEmail
		}
	}
	return nil
}
