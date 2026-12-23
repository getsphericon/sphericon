package contacterasure

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/deliveryperson"
	"github.com/getsphericon/sphericon/internal/kernel/destkey"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingconsent"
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
	// UnsettledOrderDeliveries are the store order deliveries that wait or have failed and name the
	// address, a count, never their content (ADR 0337).
	UnsettledOrderDeliveries int
	// OptOuts are the opt-outs that stand, oldest first, each with its Automation or its Topic
	// loaded when it is of one, archived or not.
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
func normalizeEmail(raw string) (emailaddress.Address, error) {
	email, err := validation.ParseEmail(fieldname.Email, raw)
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
		return u.lookupNumber(ctx, s, number)
	}
	email, err := validation.ParseEmail(fieldname.Address, address)
	if err != nil {
		return Holdings{}, ErrInvalidAddress
	}
	return u.lookupEmail(ctx, s, email)
}

// lookupEmail counts what the Workspace holds for an address: the Contact with it, that Contact's
// Events and the Events carrying it, the delivery records to it, the Captured messages sent to it,
// the store order deliveries that wait or have failed for it, and the Unsubscribes and Suppressions
// on it; and lists the refusals that stand for it on email.
func (u *UseCase) lookupEmail(ctx context.Context, s *ent.Scoped, address emailaddress.Address) (Holdings, error) {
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
	h.DeliveryRecords, err = s.OutboundMessage().Query().Where(outboundmessage.Destination(address.String())).Count(ctx)
	if err != nil {
		return h, err
	}
	h.CapturedMessages, err = s.CapturedMessage().Query().Where(capturedmessage.Recipient(address.String())).Count(ctx)
	if err != nil {
		return h, err
	}
	h.UnsettledOrderDeliveries, err = s.StoreOrderEvent().Query().Where(businesseventdeliveries.UnsettledDeliveriesOf(s.WorkspaceID(), deliveryperson.Person{Email: address.String()})).Count(ctx)
	if err != nil {
		return h, err
	}
	return u.standing(ctx, s, h, channels.Email, address.String())
}

// lookupNumber reads what stands for a phone number on sms, by the number and by its hash, the
// form an Erasure keeps it in (ADR 0021). It reads no Contact, Event or delivery record: Export
// and Erasure find a person by email address, so the counts that lead to them stay zero.
func (u *UseCase) lookupNumber(ctx context.Context, s *ent.Scoped, number string) (Holdings, error) {
	return u.standing(ctx, s, Holdings{AddressKind: AddressPhone}, channels.SMS, number)
}

// standing adds to h the Unsubscribes and Suppressions on destination as counts, and the opt-outs,
// active Suppressions and tracking refusals that stand for it on channel as rows, matched by every
// key the rows keep it by (destkey): the consent rows are read once, through their owner.
func (u *UseCase) standing(ctx context.Context, s *ent.Scoped, h Holdings, channel channels.Channel, destination string) (Holdings, error) {
	// Only the Destination's Channel names keys; the others are listed, empty, for every Channel to be named.
	keys := lo.SliceToMap(channels.All(), func(ch channels.Channel) (channels.Channel, []string) { return ch, nil })
	keys[channel] = destkey.Keys(channel, destination)
	rows, err := eligibility.New().ConsentRows(ctx, s, eligibility.RowsInput{Keys: keys, Lifted: true, Tracking: true})
	if err != nil {
		return h, err
	}
	// The oldest first, as the rows were first recorded.
	h.OptOuts = rows.OptOuts
	oldestFirst(h.OptOuts, func(o *ent.Unsubscribe) (time.Time, int64) { return o.CreatedAt, o.ID })
	h.Unsubscribes = len(h.OptOuts)
	named, err := u.automationsRead.ByIDs(ctx, s, lo.FilterMap(h.OptOuts, func(o *ent.Unsubscribe, _ int) (int64, bool) {
		return lo.FromPtr(o.AutomationID), o.AutomationID != nil
	}))
	if err != nil {
		return h, err
	}
	topicsNamed, err := u.topicsRead.ByIDs(ctx, s, lo.FilterMap(h.OptOuts, func(o *ent.Unsubscribe, _ int) (int64, bool) {
		return lo.FromPtr(o.TopicID), o.TopicID != nil
	}))
	if err != nil {
		return h, err
	}
	for _, o := range h.OptOuts {
		if o.AutomationID != nil {
			o.Edges.Automation = named[*o.AutomationID]
		}
		if o.TopicID != nil {
			o.Edges.Topic = topicsNamed[*o.TopicID]
		}
	}
	suppressions := rows.Suppressions
	oldestFirst(suppressions, func(r *ent.Suppression) (time.Time, int64) { return r.CreatedAt, r.ID })
	h.Suppressions = len(suppressions)
	h.ActiveSuppressions = lo.Filter(suppressions, func(r *ent.Suppression, _ int) bool { return r.LiftedAt == nil })
	h.TrackingRefusals = lo.Filter(rows.Tracking, func(r *ent.EngagementTrackingConsent, _ int) bool {
		return r.State == trackingconsent.Denied
	})
	oldestFirst(h.TrackingRefusals, func(r *ent.EngagementTrackingConsent) (time.Time, int64) { return r.CreatedAt, r.ID })
	return h, nil
}

// oldestFirst orders rows as they were first recorded: by the creation time and the id that at
// returns.
func oldestFirst[T any](rows []T, at func(T) (time.Time, int64)) {
	slices.SortStableFunc(rows, func(a, b T) int {
		ta, ia := at(a)
		tb, ib := at(b)
		return cmp.Or(ta.Compare(tb), cmp.Compare(ia, ib))
	})
}
