package contacterasure

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/engagementtrackingconsent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps/consentstampsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking/engagementtrackingunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints/webhookendpointsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/forgotten"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// detachOptOuts keeps the Unsubscribe and active Suppression rows, which are keyed by
// Destination and keep honoring the refusal; their Contact reference is cleared by its foreign key
// when the Contact row goes. A lifted Suppression honors nothing, so it goes with the Contact. On
// sms and whatsapp the rows keep refusing the number by its hash, never by the number itself (ADR 0021): the
// phone leaves only its hash.
func (u *UseCase) detachOptOuts(ctx context.Context, s *scoped.Scoped, t *Target) error {
	if err := u.optOuts.ErasePhone(ctx, s, t.ContactID, t.Phone); err != nil {
		return err
	}
	return u.suppressions.EraseContact(ctx, s, t.ContactID, t.Phone)
}

// eraseWhatsAppKeys deletes the WhatsApp user id keys of the Contact's phone, of the numbers it had
// before whose WhatsApp opt-outs still name it, and of those its changes of identifiers named, unless
// an opt-out stands (ADR 0155). It comes
// before eraseConsentStamps, so it takes a key's row before a stamp's, as a stop that arrives by a
// user id does.
func (u *UseCase) eraseWhatsAppKeys(ctx context.Context, s *scoped.Scoped, t *Target) error {
	numbers, err := u.unsubs.PhoneNumbersOf(ctx, s, channels.WhatsApp, t.ContactID)
	if err != nil {
		return err
	}
	if t.Phone != "" {
		numbers = append(numbers, t.Phone)
	}
	// The numbers the Contact moved to, which it need not hold.
	moved, err := u.whatsappKeys.NumbersOfContact(ctx, s, t.ContactID)
	if err != nil {
		return err
	}
	for _, number := range lo.Uniq(append(numbers, moved...)) {
		if err := u.whatsappKeys.Erase(ctx, s, number); err != nil {
			return err
		}
	}
	return nil
}

// Consent stays keyed by Destination after a merge. A dropped identifier can
// be claimed by a new Contact, whose consent this Erasure must leave alone.
func (u *UseCase) findMergedTracking(ctx context.Context, s *scoped.Scoped, t *Target) error {
	rows, err := s.EngagementTrackingConsent().Query().Where(engagementtrackingconsent.ErasureContactID(t.ContactID)).All(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		holder, err := u.locks.Holder(ctx, s, row.Channel, row.Destination)
		if err != nil {
			return err
		}
		if holder == nil {
			t.mergedTracking = append(t.mergedTracking, heldDestination{channel: row.Channel, address: row.Destination})
		}
	}
	return nil
}

// eraseConsentStamps leaves of the times the subject's consent observations occurred only the time
// of a stop that still stands and of a tracking refusal (ADR 0154, ADR 0120), kept as its opt-out is: by the address on email, the
// user id on Telegram, the number's hash on sms and whatsapp. It reads the opt-outs before detachOptOuts rekeys
// them, and comes before the other
// deletions: an observation in flight holds its stamp first and the Contact after, so the Erasure,
// which holds the Contact, waits for it here rather than in the middle of rows that observation
// writes next.
func (u *UseCase) eraseConsentStamps(ctx context.Context, s *scoped.Scoped, t *Target) error {
	for _, d := range t.mergedTracking {
		if err := u.eraseStampsOf(ctx, s, d.channel, d.address, u.optOutStands(s, d.channel, d.address)); err != nil {
			return err
		}
	}
	if t.Email != "" {
		if err := u.eraseStampsOf(ctx, s, channels.Email, t.Email, u.optOutStands(s, channels.Email, t.Email)); err != nil {
			return err
		}
	}
	for _, user := range t.TelegramUsers {
		if err := u.eraseStampsOf(ctx, s, channels.Telegram, user, u.optOutStands(s, channels.Telegram, user)); err != nil {
			return err
		}
	}
	for _, channel := range channels.PhoneKeyed() {
		if err := u.erasePhoneStamps(ctx, s, t, channel); err != nil {
			return err
		}
	}
	return nil
}

// erasePhoneStamps erases the stamps of the Contact's phone on channel, and of the numbers it had
// before whose opt-outs on channel still name it.
func (u *UseCase) erasePhoneStamps(ctx context.Context, s *scoped.Scoped, t *Target, channel channels.Channel) error {
	numbers, err := u.unsubs.PhoneNumbersOf(ctx, s, channel, t.ContactID)
	if err != nil {
		return err
	}
	if t.Phone != "" {
		numbers = append(numbers, t.Phone)
	}
	for _, number := range lo.Uniq(numbers) {
		standing := func(ctx context.Context, _ sendingsource.Source) (bool, error) {
			optOut, err := u.unsubs.PhoneOptOut(ctx, s, channel, number)
			return optOut != nil, err
		}
		if err := u.eraseStampsOf(ctx, s, channel, number, standing); err != nil {
			return err
		}
	}
	return nil
}

// optOutStands answers whether the opt-out of destination on channel from a source, kept by the
// Destination, stands (email and Telegram).
func (u *UseCase) optOutStands(s *scoped.Scoped, channel channels.Channel, destination string) standingStop {
	return func(ctx context.Context, source sendingsource.Source) (bool, error) {
		_, err := u.unsubs.Get(ctx, s, unsubscribes.Key{Channel: channel, Destination: destination, Source: source})
		if ent.IsNotFound(err) {
			return false, nil
		}
		return err == nil, err
	}
}

// standingStop reports whether a stop from the source still stands.
type standingStop = func(ctx context.Context, source sendingsource.Source) (bool, error)

// eraseStampsOf erases the stamps of destination on channel but the time of a stop that standing
// reports, and that of a tracking refusal the Erasure keeps. The refusal is read at this step's own
// turn, as withdrawRefused reads it at its own: one an observation commits while the Erasure waits
// for its consent stamp (eraseConsentStamps) is one withdrawRefused must still find.
func (u *UseCase) eraseStampsOf(ctx context.Context, s *scoped.Scoped, channel channels.Channel, destination string, standing standingStop) error {
	denied, err := u.tracking.Refused(ctx, s, channel, destination)
	if err != nil {
		return err
	}
	return u.stamps.Erase(ctx, s, consentstampsunchecked.EraseInput{
		Channel: channel, Destination: destination, Standing: standing, TrackingDenied: denied,
	})
}

// withdrawRefused is a refusal's reach-back (ADR 0120) for each Destination of the subject whose
// tracking refusal stands: the tracking of its messages is withdrawn, and the opens and clicks
// recorded of them, their stamps and the credits their clicks earned are deleted, by the same
// reach-back the job runs (reachbackunchecked). That job finds the messages by their Destination,
// which anonymizeDelivery blanks, and the Events by the message ids EraseSubject strips: an Erasure
// that comes first does the job's work itself, so the outcome does not depend on which runs first
// (ADR 0113). A run after the job finds the messages withdrawn and nothing left to delete, and so
// does the job when it runs after the Erasure, which leaves it queued (ADR 0021). It reads the
// refusals before eraseTracking rekeys a number's to its hash.
func (u *UseCase) withdrawRefused(ctx context.Context, s *scoped.Scoped, t *Target) error {
	for _, d := range t.held() {
		denied, err := u.tracking.Refused(ctx, s, d.channel, d.address)
		if err != nil {
			return err
		}
		if !denied {
			continue
		}
		if err := u.withdrawFrom(ctx, s, d); err != nil {
			return err
		}
	}
	return nil
}

// withdrawFrom runs the reach-back of d a batch at a time, every batch in the Erasure's
// transaction.
func (u *UseCase) withdrawFrom(ctx context.Context, s *scoped.Scoped, d heldDestination) error {
	which := outboundmessages.OfDestination(d.channel, d.address)
	var after int64
	for {
		got, err := u.reachBack.Withdraw(ctx, s, which, after)
		if err != nil || !got.More {
			return err
		}
		after = got.Last
	}
}

// heldDestination is one Destination of the subject on a Channel.
type heldDestination struct {
	channel channels.Channel
	address string
}

// held is the subject's Destinations that take an Engagement tracking consent: its address, its
// phone and the Telegram users of its chats.
func (t *Target) held() []heldDestination {
	var out []heldDestination
	if t.Email != "" {
		out = append(out, heldDestination{channel: channels.Email, address: t.Email})
	}
	if t.Phone != "" {
		for _, channel := range channels.PhoneKeyed() {
			out = append(out, heldDestination{channel: channel, address: t.Phone})
		}
	}
	for _, user := range t.TelegramUsers {
		out = append(out, heldDestination{channel: channels.Telegram, address: user})
	}
	return append(out, t.mergedTracking...)
}

// eraseTracking deletes the tracking grants of the subject's addresses, phone and Telegram users
// and keeps their refusals, the phone's by its hash (ADR 0120). It comes after eraseConsentStamps,
// which reads the refusals to keep their times.
func (u *UseCase) eraseTracking(ctx context.Context, s *scoped.Scoped, t *Target) error {
	held := make([]engagementtrackingunchecked.EraseInput, 0, 4+len(t.mergedTracking))
	held = append(held,
		engagementtrackingunchecked.EraseInput{Channel: channels.Email, Destinations: t.addresses()},
		engagementtrackingunchecked.EraseInput{Channel: channels.SMS, Destinations: lo.Compact([]string{t.Phone})},
		engagementtrackingunchecked.EraseInput{Channel: channels.WhatsApp, Destinations: lo.Compact([]string{t.Phone})},
		engagementtrackingunchecked.EraseInput{Channel: channels.Telegram, Destinations: t.TelegramUsers},
	)
	for _, d := range t.mergedTracking {
		held = append(held, engagementtrackingunchecked.EraseInput{Channel: d.channel, Destinations: []string{d.address}})
	}
	for _, in := range held {
		if err := u.trackingSteps.Erase(ctx, s, in); err != nil {
			return err
		}
	}
	return nil
}

// eraseCopies reaches what repeats an Event that carries the subject's address or number beside the
// Contact's own rows: the kept webhook deliveries that name it, about no Contact or about another who
// had it before, and the copies of an Event the Enrollments and Rule Firings of that other Contact
// keep, and its Sources, which its visits may have given the address. The Events that carry it say who that is, so it runs before they lose it.
func (u *UseCase) eraseCopies(ctx context.Context, s *scoped.Scoped, t *Target) error {
	var carrying []predicate.Event
	if t.Email != "" {
		carrying = append(carrying, event.Email(emailaddress.Address(t.Email)))
	}
	if t.Phone != "" {
		carrying = append(carrying, event.Phone(t.Phone))
	}
	if len(carrying) == 0 {
		return nil
	}
	var holders []int64
	err := s.Event().Query().
		Where(event.Or(carrying...), event.ContactIDNotNil(), event.ContactIDNEQ(t.ContactID)).
		Unique(true).Select(event.FieldContactID).Scan(ctx, &holders)
	if err != nil {
		return err
	}
	if err := u.webhooks.EraseNaming(ctx, s, webhookendpointsunchecked.EraseInput{Destinations: t.destinations(), Holders: holders}); err != nil {
		return err
	}
	values := forgotten.Of(t.destinations()...)
	if err := u.automations.Forget(ctx, s, holders, values); err != nil {
		return err
	}
	if err := u.rules.Forget(ctx, s, holders, values); err != nil {
		return err
	}
	return u.sources.AnewIn(ctx, s, holders...)
}

// anonymizeDelivery turns the subject's delivery records into anonymous rows: they keep
// their status and timing, so reports keep their totals, but no longer name anyone. The
// Contact's Outbound messages go first, then the messages to its addresses and number, which a
// transactional send may have made without a Contact. Its Broadcast recipients name it only by
// the Contact reference, which their foreign key sets null when the Contact row goes. The places
// those messages took under the Frequency cap go before them, found by the Contact the anonymizing
// clears: they name the Destination, and its count restarts (ADR 0178).
func (u *UseCase) anonymizeDelivery(ctx context.Context, s *scoped.Scoped, t *Target) error {
	if err := u.counts.EraseContact(ctx, s, t.ContactID, t.destinations()); err != nil {
		return err
	}
	if err := u.outbound.AnonymizeContact(ctx, s, t.ContactID, t.Phone); err != nil {
		return err
	}
	return u.outbound.AnonymizeDestinations(ctx, s, t.destinations())
}

// eraseFromDeliveries removes the subject from the Business event deliveries that wait or have failed and name
// it by its address, its number or its subject_id (ADR 0337); each settles as any other.
func (u *UseCase) eraseFromDeliveries(ctx context.Context, s *scoped.Scoped, t *Target) error {
	return u.deliveries.ErasePerson(ctx, s, t.InDeliveries)
}

// publishErased emits the PII-free contact.erased Event in the erasure's transaction, which s is
// bound to, once per Erasure. The subject id travels in the message for the webhook delivery
// and is not stored on the Event (contactevents.ContactErased.Project).
func (u *UseCase) publishErased(ctx context.Context, s *scoped.Scoped, t *Target) error {
	return u.bus.PublishIn(ctx, s, &contactevents.ContactErased{
		WorkspaceID:    s.WorkspaceID(),
		SubjectID:      t.SubjectID,
		IdentifierKind: t.IdentifierKind,
		RequesterKind:  t.Requester.Kind,
		RequesterID:    t.Requester.ID,
		ContactID:      t.ContactID,
		Visitors: lo.Map(t.Visitors, func(v events.VisitorRef, _ int) visitornamespace.Visitor {
			return visitornamespace.Visitor{VisitorID: v.VisitorID, Namespace: v.Namespace}
		}),
		EmailHash: hash(t.Email),
		PhoneHash: hash(t.Phone),
	})
}
