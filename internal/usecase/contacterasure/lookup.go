package contacterasure

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/whatsappuserkey"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/capturedmessages"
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

// ErrInvalidAddress means the address a Privacy request was given is neither a plain email address
// nor a phone number with its country code.
var ErrInvalidAddress = validation.RefuseField(fieldname.Address, "erasure: invalid email address or phone number",
	i18n.ErrorsPrivacyAddressInvalid)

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
	// UnsettledDeliveries are the Business event deliveries that wait or have failed and name the
	// address, a count, never their content (ADR 0337).
	UnsettledDeliveries int
	// WhatsappUserIds are the WhatsApp user id keys of the number, and those the Contact's changes
	// of identifiers made (ADR 0155).
	WhatsappUserIds int
	// OptOuts are the opt-outs that stand, oldest first, each with its Automation or its Topic
	// loaded when it is of one, archived or not.
	OptOuts []*ent.Unsubscribe
	// ActiveSuppressions are the Suppressions not lifted, oldest first.
	ActiveSuppressions []*ent.Suppression
	// TrackingRefusals are the Engagement tracking refusals (`denied`) that stand, in the order their
	// rows were first recorded.
	TrackingRefusals []*ent.EngagementTrackingConsent
}

// readAddress reads what a Privacy request typed: a value with an `@` is an email address, in its
// Email case, any other a phone number with its country code, in E.164. It refuses what is neither,
// and anything the rule of a stored address refuses (validation.Email: no display name, no list),
// with ErrInvalidAddress.
func readAddress(raw string) (email emailaddress.Address, number string, err error) {
	if strings.Contains(raw, "@") {
		email, err = validation.ParseEmail(fieldname.Address, raw)
	} else {
		number, err = phone.Normalize(raw, "")
	}
	if err != nil {
		return "", "", ErrInvalidAddress
	}
	return email, number, nil
}

// Lookup reads what the Workspace of s holds for the address typed (readAddress): the Contact with
// it, that Contact's Events and the Events carrying it, the delivery records to it, the Captured
// messages sent to it, the Business event deliveries that wait or have failed for it, and the
// Unsubscribes and Suppressions on it; and lists the refusals that stand for it. It reads only
// through s, so another Workspace's rows never match, and changes nothing.
func (u *UseCase) Lookup(ctx context.Context, s *scoped.Scoped, address string) (Holdings, error) {
	email, number, err := readAddress(address)
	if err != nil {
		return Holdings{}, err
	}
	var (
		h           = Holdings{AddressKind: AddressEmail}
		channel     = channels.Email
		destination = email.String()
		holds       = contact.Email(email)
		carries     = event.Email(email)
	)
	if number != "" {
		h.AddressKind, channel, destination = AddressPhone, channels.SMS, number
		holds, carries = contact.Phone(number), event.Phone(number)
	}

	c, err := s.Contact().Query().Where(holds).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return h, err
	}
	h.ContactHeld = err == nil

	if h.ContactHeld {
		carries = event.Or(carries, event.ContactID(c.ID))
	}
	h.Events, err = s.Event().Query().Where(carries).Count(ctx)
	if err != nil {
		return h, err
	}
	h.DeliveryRecords, err = s.OutboundMessage().Query().Where(outboundmessage.Destination(destination)).Count(ctx)
	if err != nil {
		return h, err
	}
	// Captured messages are of email alone, so a number finds none.
	h.CapturedMessages, err = s.CapturedMessage().Query().Where(capturedmessages.Naming(destination)).Count(ctx)
	if err != nil {
		return h, err
	}
	h.WhatsappUserIds, err = whatsAppKeys(ctx, s, number, c)
	if err != nil {
		return h, err
	}
	named := deliveryperson.Person{Email: email.String(), Phone: number}
	h.UnsettledDeliveries, err = s.BusinessEventDelivery().Query().Where(businesseventdeliveries.UnsettledDeliveriesOf(s.WorkspaceID(), named)).Count(ctx)
	if err != nil {
		return h, err
	}
	return u.standing(ctx, s, h, channel, destination)
}

// whatsAppKeys counts the WhatsApp user id keys of number, "" for an address, and of the Contact c,
// nil when none holds what was looked up.
func whatsAppKeys(ctx context.Context, s *scoped.Scoped, number string, c *ent.Contact) (int, error) {
	var of []predicate.WhatsAppUserKey
	if number != "" {
		of = append(of, whatsappuserkey.DestinationIn(destkey.Keys(channels.WhatsApp, number)...))
	}
	if c != nil {
		of = append(of, whatsappuserkey.ContactID(c.ID))
	}
	if len(of) == 0 {
		return 0, nil
	}
	return s.WhatsAppUserKey().Query().Where(whatsappuserkey.Or(of...)).Count(ctx)
}

// standing adds to h the Unsubscribes and Suppressions on destination as counts, and the opt-outs,
// active Suppressions and tracking refusals that stand for it on channel as rows, matched by every
// key the rows keep it by (destkey): the consent rows are read once, through their owner.
func (u *UseCase) standing(ctx context.Context, s *scoped.Scoped, h Holdings, channel channels.Channel, destination string) (Holdings, error) {
	// Only the Destination's Channel names keys; the others are listed, empty, for every Channel to be named.
	keys := lo.SliceToMap(channels.All(), func(ch channels.Channel) (channels.Channel, []string) { return ch, nil })
	keys[channel] = destkey.Keys(channel, destination)
	// A number is a Destination of both Channels keyed by a phone.
	switch channel {
	case channels.SMS, channels.WhatsApp:
		for _, ch := range channels.PhoneKeyed() {
			keys[ch] = destkey.Keys(ch, destination)
		}
	case channels.Email, channels.Telegram:
	}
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
