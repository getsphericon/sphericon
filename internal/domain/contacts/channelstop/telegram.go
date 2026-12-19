package channelstop

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// TelegramStop is a Telegram user stopping the Workspace's Telegram marketing.
type TelegramStop struct {
	// Destination is the Telegram user id: the opt-out is keyed by it, so it covers every bot of
	// the Workspace.
	Destination string
	// IntegrationID is the bot the stop came through.
	IntegrationID int64
	// Sequence is the bot's update_id of the update the stop came in, 0 when it came in none.
	Sequence int64
	// Via is how the person stopped: one of events.UnsubscribedBy*.
	Via string
	// Message attribution is the snapshot of the message the observation refers to.
	OutboundMessageID int64
	ContactID         int64
	BroadcastID       int64
	AutomationID      int64
	// At is when the stop occurred.
	At time.Time
	// DedupKey is the key of the fact the stop came from: the events derive theirs from it.
	DedupKey string
	// Source is the sending source the user stopped: the zero Source is `everything`, a stop in
	// the chat; an import brings `broadcasts` too (TelegramUnsubscribe).
	Source sendingsource.Source
}

// StopTelegram records the opt-out of the user (its Source, `everything` by default, on Channel
// `telegram` for the Destination) and telegram.unsubscribed for every Contact the Destination is
// Bound to by its own Bindings, on any bot (ADR 0171), keyed by the fact the stop came from
// (DedupKey). A Destination nobody is Bound to still gets the opt-out, and nothing else. It is
// idempotent: a user already opted out changes nothing and records no second event. A stop older
// than the user's opt-out state (a return of theirs occurred later) changes nothing and is
// recorded as contact.consent_superseded (ADR 0154). Run it inside the bus transaction s is bound
// to.
func (m *Module) StopTelegram(ctx context.Context, s *ent.Scoped, st TelegramStop) error {
	stopped, err := m.stopTelegram(ctx, s, st, func(int64) string { return st.DedupKey })
	if err != nil {
		return err
	}
	return m.PublishTelegramStop(ctx, s, stopped)
}

// TelegramLinkStop is an opt-out of a Telegram user by the unsubscribe link of a message: of the
// link's sending source, which may be narrower than `everything`, with the ids of the link for
// telegram.unsubscribed to carry, the Contact, the Broadcast and the Outbound message it names, and
// the bot and Automation the message went out through (0 when unknown).
type TelegramLinkStop struct {
	// Destination is the Telegram user id.
	Destination string
	Source      sendingsource.Source
	// At is when the person followed the link (ADR 0154).
	At                                                      time.Time
	ContactID, BroadcastID, AutomationID, OutboundMessageID int64
	IntegrationID                                           int64
}

// StopTelegramByLink records the opt-out of a Telegram link with the contacts effects StopTelegram
// gives a stop in the chat, but telegram.unsubscribed: the opt-out, made by the link, of the link's
// source, or contact.consent_superseded for a click older than the user's opt-out state. It
// reports whether it wrote a new opt-out, and PublishTelegramStop then records
// telegram.unsubscribed for every Contact the user is Bound to, after the caller's own effects.
// The Events are keyed by the opt-out the stop wrote, not by the link: a `/start` lifts an opt-out
// of everything, and a later click on the same link is a new opt-out with new Events. Run it
// inside the bus transaction s is bound to.
func (m *Module) StopTelegramByLink(ctx context.Context, s *ent.Scoped, in TelegramLinkStop) (TelegramStopped, error) {
	return m.stopTelegram(ctx, s, TelegramStop{
		Destination: in.Destination, Source: in.Source, Via: events.UnsubscribedByLink, At: in.At, IntegrationID: in.IntegrationID,
		ContactID: in.ContactID, BroadcastID: in.BroadcastID, AutomationID: in.AutomationID, OutboundMessageID: in.OutboundMessageID,
	}, func(optOutID int64) string { return fmt.Sprintf("opt-out:%d", optOutID) })
}

// TelegramStopped is what a Telegram stop recorded: whether it wrote a new opt-out, and the
// telegram.unsubscribed Events that a new one owes, which PublishTelegramStop publishes once the
// caller has added its own effects of the opt-out.
type TelegramStopped struct {
	stop       TelegramStop
	contactIDs []int64
	// contactID is the stop's own Contact as the opt-out holds it, 0 for none or one gone.
	contactID int64
	// dedupKey is the key the Events of each Contact derive theirs from.
	dedupKey string
	recorded bool
}

// Recorded reports whether the stop wrote a new opt-out. A user opted out of the source already,
// and a stop older than the user's opt-out state, did not.
func (d TelegramStopped) Recorded() bool { return d.recorded }

// ContactID is the Contact the stop was made on behalf of (the one its message went to), 0 for
// none or one gone since.
func (d TelegramStopped) ContactID() int64 { return d.contactID }

// stopTelegram is the one definition of a Telegram stop's contacts effects but its Events: the
// opt-out, named for the stop's own Contact or else the first the user is Bound to, or
// contact.consent_superseded keyed by st.DedupKey. keyed is the key the Events of a new opt-out
// derive theirs from, given the opt-out's id: the fact's for a stop in the chat, the opt-out's own
// for a link.
func (m *Module) stopTelegram(ctx context.Context, s *ent.Scoped, st TelegramStop, keyed func(optOutID int64) string) (TelegramStopped, error) {
	contactIDs, err := contactsOf(ctx, s, st.Destination)
	if err != nil {
		return TelegramStopped{}, err
	}
	if st.ContactID != 0 && !slices.Contains(contactIDs, st.ContactID) {
		contactIDs = append([]int64{st.ContactID}, contactIDs...)
	}
	via, err := viaOf(st.Via)
	if err != nil {
		return TelegramStopped{}, err
	}
	o := unsubscribes.OptOut{
		Channel: channels.Telegram, Destination: st.Destination, Source: cmp.Or(st.Source, sendingsource.Everything()),
		// The ways of stopping (events.UnsubscribedBy*) are the row's own values.
		Via: via,
		At:  consentorder.Occurrence{At: st.At, IntegrationID: st.IntegrationID, Sequence: st.Sequence},
		// The opt-out holds the Contact the stop was made for, else the first one Bound.
		ContactID: st.ContactID,
	}
	if o.ContactID == 0 && len(contactIDs) > 0 {
		o.ContactID = contactIDs[0]
	}
	change, err := m.unsubs.Add(ctx, s, o)
	if err != nil {
		return TelegramStopped{}, err
	}
	if change.Superseded {
		return TelegramStopped{}, m.superseded.Publish(ctx, s, consentstamps.Key{Channel: channels.Telegram, Destination: st.Destination, Source: o.Source}, contactevents.ConsentSuperseded{
			Observation: events.ObservationStop, Via: st.Via, IntegrationID: st.IntegrationID, DedupID: st.DedupKey, ObservedAt: st.At, Scope: o.Source.String(),
		})
	}
	if change.ID == 0 {
		return TelegramStopped{}, nil
	}
	st.Source = o.Source
	stopped := TelegramStopped{stop: st, contactIDs: contactIDs, dedupKey: keyed(change.ID), recorded: true}
	if st.ContactID != 0 {
		stopped.contactID = change.ContactID
	}
	return stopped, nil
}

// PublishTelegramStop records telegram.unsubscribed for every Contact a new Telegram opt-out
// covers (eachContact): only the stop's own Contact's Event names the Broadcast or the Automation
// its message came from, and a press of the button on a received message is attributed to it
// (message.unsubscribed). A stop that wrote nothing records nothing. Run it inside the bus
// transaction of the stop.
func (m *Module) PublishTelegramStop(ctx context.Context, s *ent.Scoped, d TelegramStopped) error {
	if !d.recorded {
		return nil
	}
	st := d.stop
	err := eachContact(ctx, s, d.contactIDs, func(c *ent.Contact) error {
		e := &contactevents.TelegramUnsubscribed{
			WorkspaceID: s.WorkspaceID(), ContactID: c.ID, Email: lo.FromPtr(c.Email).String(), Destination: st.Destination,
			ObservedAt: st.At, IntegrationID: st.IntegrationID, Via: st.Via, Scope: st.Source.String(), DedupID: fmt.Sprintf("%s/unsubscribed/%d", d.dedupKey, c.ID),
		}
		if st.ContactID == c.ID {
			// The public Contact event names the source; anonymous attribution is published below.
			e.BroadcastID, e.AutomationID = st.BroadcastID, st.AutomationID
		}
		return m.bus.PublishIn(ctx, s, e)
	})
	if err != nil {
		return err
	}
	// Only an action on a received message attributes the stop; a provider refusing a new send
	// reports an existing refusal, not a reaction to that new Broadcast. A link's is its caller's.
	if st.Via == events.UnsubscribedByButton && st.OutboundMessageID != 0 {
		return m.bus.PublishIn(ctx, s, &contactevents.MessageUnsubscribed{WorkspaceID: s.WorkspaceID(), OutboundMessageID: st.OutboundMessageID, ObservedAt: st.At})
	}
	return nil
}

// publishTelegramReturn records what a resumption that lifted the user's opt-out returns them by.
// A `/start` that bound no chat anew, or an unblock, records telegram.resubscribed for every
// Contact the user is Bound to, on any bot (eachContact), as the stop recorded
// telegram.unsubscribed for each (ADR 0211), each naming the bot asked and occurring at at. The
// unblock counts as blocking counts as a stop, and restarting a blocked bot unblocks it before its
// `/start`, which then lifts nothing. A `/start` that bound the chat anew has telegram.bound, its
// caller's, as the evidence. Run it inside the bus transaction of the observation.
func (m *Module) publishTelegramReturn(ctx context.Context, s *ent.Scoped, e *sendingevents.TelegramResumeObserved, at time.Time) error {
	switch e.By {
	case sendingevents.ResumedByStart, sendingevents.ResumedByUnblock:
		return m.publishResubscribed(ctx, s, e, at)
	case sendingevents.ResumedByBinding:
		return nil
	}
	return fmt.Errorf("telegram resumption %q is none of the known ones", e.By)
}

func (m *Module) publishResubscribed(ctx context.Context, s *ent.Scoped, e *sendingevents.TelegramResumeObserved, at time.Time) error {
	contactIDs, err := contactsOf(ctx, s, e.Destination)
	if err != nil {
		return err
	}
	return eachContact(ctx, s, contactIDs, func(c *ent.Contact) error {
		return m.PublishTelegramReturn(ctx, s, c, TelegramReturn{
			Destination: e.Destination, IntegrationID: e.IntegrationID, Source: sendingsource.Everything(),
			Via: string(e.By), DedupID: fmt.Sprintf("%s/resubscribed/%d", e.DedupID, c.ID), ObservedAt: at,
		})
	})
}

// TelegramReturn is the return of a Telegram user to a sending source, on the bot of IntegrationID.
type TelegramReturn struct {
	Destination   string
	IntegrationID int64
	Source        sendingsource.Source
	Via           string
	// DedupID keys the Event of a return an observation made; "" for one a person made.
	DedupID    string
	ObservedAt time.Time
}

// PublishTelegramReturn records telegram.resubscribed for the Contact c, read under contactlock,
// of a user whose opt-out a lift deleted. Run it inside the bus transaction s is bound to.
func (m *Module) PublishTelegramReturn(ctx context.Context, s *ent.Scoped, c *ent.Contact, r TelegramReturn) error {
	automationID, _ := r.Source.AutomationID()
	topicID, _ := r.Source.TopicID()
	return m.bus.PublishIn(ctx, s, &contactevents.TelegramResubscribed{
		WorkspaceID: s.WorkspaceID(), ContactID: c.ID, Email: lo.FromPtr(c.Email).String(), Destination: r.Destination, IntegrationID: r.IntegrationID,
		Source: r.Source.Kind(), AutomationID: automationID, TopicID: topicID, Via: r.Via, DedupID: r.DedupID, ObservedAt: r.ObservedAt,
	})
}

// eachContact calls publish with each Contact of ids, read under contactlock, in order: one gone
// since has nobody to name and is skipped.
func eachContact(ctx context.Context, s *ent.Scoped, ids []int64, publish func(*ent.Contact) error) error {
	for _, id := range ids {
		c, err := contactlock.New().Reference(ctx, s, contact.ID(id))
		if ent.IsNotFound(err) {
			continue
		}
		if err != nil {
			return fmt.Errorf("read contact: %w", err)
		}
		if err := publish(c); err != nil {
			return err
		}
	}
	return nil
}

// contactsOf are the Contacts a Telegram Destination is Bound to on any bot of the Workspace by
// their own Bindings, in the order the Bindings were made; a Visitor's Binding reaches no Contact
// (ADR 0171).
func contactsOf(ctx context.Context, s *ent.Scoped, destination string) ([]int64, error) {
	ids, err := bindings.NewReads().TelegramUserContacts(ctx, s, destination)
	if err != nil {
		return nil, fmt.Errorf("list bindings: %w", err)
	}
	return ids, nil
}

// ErrTelegramSource refuses a hand-recorded Telegram opt-out of a narrower source: it is
// Channel-wide. An imported one may be of `broadcasts` too.
var ErrTelegramSource = validation.RefuseField(fieldname.SendingSource, "consent: a telegram opt-out is for everything", i18n.ErrorsSendingSourceTelegram)

// TelegramUnsubscribe records the Channel-wide opt-out of a Telegram user id that reached the
// Workspace by another route (HandStop), with the effects of the user stopping in Telegram
// (StopTelegram): the row and telegram.unsubscribed for every Contact the id is Bound to. Such an
// opt-out is Channel-wide: only the `everything` source is accepted here; a source-scoped one
// comes from the link in a message (the unsubscribe use case), or from an import
// (events.UnsubscribedByImported), which keeps an opt-out of `broadcasts` as the link recorded it
// in the Workspace it came from (ADR 0138). Idempotent.
func (m *Module) TelegramUnsubscribe(ctx context.Context, s *ent.Scoped, in HandStop) (*ent.Unsubscribe, error) {
	dest, err := unsubscribes.Destination(channels.Telegram, in.Destination)
	if err != nil {
		return nil, err
	}
	if !AcceptsHand(channels.Telegram, in.Source, in.Via) {
		return nil, ErrTelegramSource
	}
	at := in.At
	if at.IsZero() {
		at = m.now()
	}
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return m.StopTelegram(ctx, ts, TelegramStop{
			Destination: dest, Via: in.Via, At: at, Source: in.Source,
			DedupKey: in.Via + ":" + dest + ":" + strconv.FormatInt(at.UnixNano(), 10),
		})
	})
	if err != nil {
		return nil, err
	}
	return m.unsubs.Get(ctx, s, unsubscribes.Key{Channel: channels.Telegram, Destination: dest, Source: in.Source})
}
