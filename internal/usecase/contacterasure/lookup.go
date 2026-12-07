package contacterasure

import (
	"context"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/engagementtrackingconsent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/destkey"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var (
	// ErrInvalidEmail means the address of a Privacy request's Erasure is not a plain email address.
	ErrInvalidEmail = validation.RefuseField(fieldname.Email, "erasure: invalid email address", i18n.ErrorsPrivacyEmailInvalid)
	// ErrInvalidAddress means the address a Privacy request lookup was given is neither a plain
	// email address nor a phone number with its country code.
	ErrInvalidAddress = validation.RefuseField(fieldname.Address, "erasure: invalid email address or phone number",
		i18n.ErrorsPrivacyAddressInvalid)
)

// AddressKind is how a Privacy request lookup read the address typed.
type AddressKind string

const (
	// AddressEmail is an email address, in its Email case.
	AddressEmail AddressKind = "email_address"
	// AddressPhone is a phone number, in E.164.
	AddressPhone AddressKind = "phone_number"
)

// Holdings is what a Workspace holds for one email address or phone number (a Privacy request
// lookup): counts, and the refusals that still stand for it (ADR 0141), which an Erasure keeps.
// Nothing held is zero counts and no rows.
type Holdings struct {
	AddressKind     AddressKind
	ContactHeld     bool
	Events          int
	DeliveryRecords int
	Unsubscribes    int
	Suppressions    int
	// CapturedMessages are the Captured messages (Test inbox) sent to the address.
	CapturedMessages int
	// OptOuts are the opt-outs that stand, oldest first, each with its Automation loaded when it is
	// of one, archived or not.
	OptOuts []*ent.Unsubscribe
	// ActiveSuppressions are the Suppressions not lifted, oldest first.
	ActiveSuppressions []*ent.Suppression
	// TrackingRefusals are the Engagement tracking refusals (`denied`) that stand, in the order their
	// rows were first recorded.
	TrackingRefusals []*ent.EngagementTrackingConsent
}

// normalizeEmail returns the address in its Email case, the one form an address is matched in, and
// refuses anything the rule of a stored address refuses (validation.Email: no display name, no
// list) with ErrInvalidEmail. Erase reads an address through it.
func normalizeEmail(raw string) (string, error) {
	email, err := validation.Email(fieldname.Email, raw)
	if err != nil {
		return "", ErrInvalidEmail
	}
	return email, nil
}

// Lookup reads what the Workspace of s holds for the address typed: an email address (one with an
// `@`) or else a phone number with its country code, refused with ErrInvalidAddress when it is
// neither. It reads only through s, so another Workspace's rows never match, and changes nothing.
func (u *UseCase) Lookup(ctx context.Context, s *ent.Scoped, address string) (Holdings, error) {
	if !strings.Contains(address, "@") {
		number, err := phone.Normalize(address, "")
		if err != nil {
			return Holdings{}, ErrInvalidAddress
		}
		return lookupNumber(ctx, s, number)
	}
	email, err := validation.Email(fieldname.Address, address)
	if err != nil {
		return Holdings{}, ErrInvalidAddress
	}
	return lookupEmail(ctx, s, email)
}

// lookupEmail counts what the Workspace holds for an address: the Contact with it, that Contact's
// Events and the Events carrying it, the delivery records to it, the Captured messages sent to it,
// and the Unsubscribes and Suppressions on it; and lists the refusals that stand for it on email.
func lookupEmail(ctx context.Context, s *ent.Scoped, address string) (Holdings, error) {
	h := Holdings{AddressKind: AddressEmail}
	c, err := s.Contact().Query().Where(contact.Email(address)).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return h, err
	}
	h.ContactHeld = err == nil

	eventMatch := event.Email(address)
	if h.ContactHeld {
		eventMatch = event.Or(eventMatch, event.ContactID(c.ID))
	}
	h.Events, err = s.Event().Query().Where(eventMatch).Count(ctx)
	if err != nil {
		return h, err
	}
	h.DeliveryRecords, err = s.OutboundMessage().Query().Where(outboundmessage.Destination(address)).Count(ctx)
	if err != nil {
		return h, err
	}
	h.CapturedMessages, err = s.CapturedMessage().Query().Where(capturedmessage.Recipient(address)).Count(ctx)
	if err != nil {
		return h, err
	}
	return standing(ctx, s, h, channels.Email, address)
}

// lookupNumber reads what stands for a phone number on sms, by the number and by its hash, the
// form an Erasure keeps it in (ADR 0021). It reads no Contact, Event or delivery record: Export
// and Erasure find a person by email address, so the counts that lead to them stay zero.
func lookupNumber(ctx context.Context, s *ent.Scoped, number string) (Holdings, error) {
	return standing(ctx, s, Holdings{AddressKind: AddressPhone}, channels.SMS, number)
}

// standing adds to h the Unsubscribes and Suppressions on destination as counts, and the opt-outs,
// active Suppressions and tracking refusals that stand for it on channel as rows, matched by every
// key the rows keep it by (destkey).
func standing(ctx context.Context, s *ent.Scoped, h Holdings, channel channels.Channel, destination string) (Holdings, error) {
	keys := destkey.Keys(channel, destination)
	var err error
	h.OptOuts, err = s.Unsubscribe().Query().
		Where(unsubscribe.ChannelEQ(channel), unsubscribe.DestinationIn(keys...)).
		WithAutomation().
		Order(ent.Asc(unsubscribe.FieldCreatedAt), ent.Asc(unsubscribe.FieldID)).
		All(ctx)
	if err != nil {
		return h, err
	}
	h.Unsubscribes = len(h.OptOuts)
	suppressions, err := s.Suppression().Query().
		Where(suppression.ChannelEQ(channel), suppression.DestinationIn(keys...)).
		Order(ent.Asc(suppression.FieldCreatedAt), ent.Asc(suppression.FieldID)).
		All(ctx)
	if err != nil {
		return h, err
	}
	h.Suppressions = len(suppressions)
	h.ActiveSuppressions = lo.Filter(suppressions, func(r *ent.Suppression, _ int) bool { return r.LiftedAt == nil })
	h.TrackingRefusals, err = s.EngagementTrackingConsent().Query().
		Where(
			engagementtrackingconsent.ChannelEQ(channel),
			engagementtrackingconsent.DestinationIn(keys...),
			engagementtrackingconsent.StateEQ(engagementtrackingconsent.StateDenied),
		).
		Order(ent.Asc(engagementtrackingconsent.FieldCreatedAt), ent.Asc(engagementtrackingconsent.FieldID)).
		All(ctx)
	return h, err
}
