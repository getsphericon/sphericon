// Package contactconsent reads a Contact's consent on every Channel (ADR 0141, ADR 0213): the one
// read the Contact's page, the API and MCP answer. It owns no table and keeps no model of its own:
// it reads Send eligibility's Channel state with the consent rows behind it, the Engagement tracking
// consent of each Destination, and the consent Events that name the message an opt-out answered.
package contactconsent

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/closedset"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrContactNotFound is the refusal of a Contact the Workspace does not have.
var ErrContactNotFound = validation.NotFound("consent: contact not found", i18n.ErrorsContactNotFound)

// Module reads a Contact's consent.
type Module struct {
	states   *eligibility.Module
	tracking *engagementtracking.Module
}

// New is the consent read over Send eligibility's Channel state and the Engagement tracking
// consent.
func New(states *eligibility.Module, tracking *engagementtracking.Module) *Module {
	return &Module{states: states, tracking: tracking}
}

// Consent is a Contact's consent on each Channel it has a Destination on, or had one whose consent
// facts are kept, in the order email, sms, Telegram.
type Consent struct {
	Channels []Channel
}

// Channel is a Contact's consent on one Channel: its Destination there (on Telegram the chat that
// fares best), its State, the Confirmation and the Suppression behind it, every opt-out that stands
// whatever the State, and the Engagement tracking consent of each of the Contact's Destinations on
// the Channel (on Telegram the user of each of its chats), and the Consent history of each
// Destination it has or had there. On a Channel the Contact has no Destination on now, Destination is
// nil, State StateNone, and only History is read.
type Channel struct {
	Channel            channels.Channel
	Destination        *string
	State              eligibility.State
	Confirmation       *eligibility.ConfirmationFact
	Suppression        *eligibility.SuppressionFact
	OptOuts            []OptOut
	EngagementTracking []engagementtracking.Consent
	History            []DestinationHistory
}

// OptOut is an opt-out that stands: the Sending source left, when the person stopped, how (nil on
// one recorded before the way was kept), and the message whose link or button they used (nil when
// its Event names none).
type OptOut struct {
	Source  sendingsource.Source
	At      time.Time
	Via     *unsubscribe.Via
	Message *Message
}

// Message is the message an opt-out answered, by its Broadcast or its Automation.
type Message struct {
	BroadcastID  *int64
	AutomationID *int64
}

// pageOrder is every Channel in the order the Contact's page shows them: email, sms, Telegram.
var pageOrder = closedset.Order[channels.Channel]{channels.Email: 0, channels.SMS: 1, channels.Telegram: 2}

// unsubscribedActions are the consent Events of an opt-out on each Channel.
var unsubscribedActions = []string{systemevent.EmailUnsubscribed, systemevent.SmsUnsubscribed, systemevent.TelegramUnsubscribed}

// Read reads the consent of a Contact of the Workspace on every Channel it has a Destination on, or
// had one whose consent facts are kept; ErrContactNotFound for a Contact the Workspace does not have.
func (m *Module) Read(ctx context.Context, s *ent.Scoped, contactID int64) (Consent, error) {
	c, err := s.Contact().Get(ctx, contactID)
	if ent.IsNotFound(err) {
		return Consent{}, ErrContactNotFound
	}
	if err != nil {
		return Consent{}, fmt.Errorf("read contact: %w", err)
	}
	states, err := m.states.ChannelStates(ctx, s, []*ent.Contact{c})
	if err != nil {
		return Consent{}, err
	}
	tracking, err := m.tracking.ReadContact(ctx, s, contactID)
	if err != nil {
		return Consent{}, err
	}
	// The Contact's opt-out Events, the latest first: an opt-out that stands is the latest of its
	// source, past ones a return lifted come before it.
	unsubscribed, err := s.Event().Query().
		Where(event.ContactID(contactID), event.ActionIn(unsubscribedActions...)).
		Order(ent.Desc(event.FieldOccurredAt), ent.Desc(event.FieldID)).
		All(ctx)
	if err != nil {
		return Consent{}, fmt.Errorf("read the contact's opt-out events: %w", err)
	}
	cs := states[c.ID]
	chats, err := chatsOf(ctx, s, c.ID)
	if err != nil {
		return Consent{}, err
	}
	history, err := historyOf(ctx, s, c, chats, currentDestinations(c, cs, chats))
	if err != nil {
		return Consent{}, err
	}
	out := Consent{Channels: []Channel{}}
	for _, ch := range pageOrder.Members() {
		st := cs.On(ch)
		if st.State == eligibility.StateNone {
			// A Channel the Contact has no Destination on now shows the history of those it had.
			if len(history[ch]) > 0 {
				out.Channels = append(out.Channels, Channel{
					Channel: ch, State: eligibility.StateNone, OptOuts: []OptOut{},
					EngagementTracking: []engagementtracking.Consent{}, History: history[ch],
				})
			}
			continue
		}
		entry := channelOf(ch, st, tracking, unsubscribed, chats)
		entry.History = lo.CoalesceSliceOrEmpty(history[ch], []DestinationHistory{})
		out.Channels = append(out.Channels, entry)
	}
	return out, nil
}

// Destinations is the Destinations the Contact holds now on ch: its address, its number, or the
// Telegram user of each of its own chats, in the order the chats were made; ErrContactNotFound for a
// Contact the Workspace does not have.
func (m *Module) Destinations(ctx context.Context, s *ent.Scoped, contactID int64, ch channels.Channel) ([]string, error) {
	c, err := s.Contact().Get(ctx, contactID)
	if ent.IsNotFound(err) {
		return nil, ErrContactNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read contact: %w", err)
	}
	chats, err := chatsOf(ctx, s, contactID)
	if err != nil {
		return nil, err
	}
	held := destinationsOn(c, chats, nil)
	return held[ch], nil
}

// chatsOf is the Contact's own Telegram chats, in the order they were made.
func chatsOf(ctx context.Context, s *ent.Scoped, contactID int64) ([]*ent.Binding, error) {
	chats, err := s.Binding().Query().
		Where(binding.ChannelEQ(binding.ChannelTelegram), binding.ContactID(contactID)).
		Order(ent.Asc(binding.FieldID)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the contact's chats: %w", err)
	}
	return chats, nil
}

// currentDestinations is each Channel's Destinations the Contact holds now, the Telegram user that
// fares best first.
func currentDestinations(c *ent.Contact, cs eligibility.ContactStates, chats []*ent.Binding) map[channels.Channel][]string {
	return destinationsOn(c, chats, lo.Compact([]string{cs.Telegram.Destination}))
}

// destinationsOn is each Channel's Destinations the Contact holds now: its address, its number, and
// the Telegram user of each of its chats, once each, after the Telegram users first lists.
func destinationsOn(c *ent.Contact, chats []*ent.Binding, first []string) map[channels.Channel][]string {
	telegram := first
	for _, b := range chats {
		if !slices.Contains(telegram, b.Destination) {
			telegram = append(telegram, b.Destination)
		}
	}
	return map[channels.Channel][]string{
		channels.Email:    lo.Compact([]string{lo.FromPtr(c.Email)}),
		channels.SMS:      lo.Compact([]string{lo.FromPtr(c.Phone)}),
		channels.Telegram: telegram,
	}
}

// channelOf is the consent of the Channel whose state st is, with the tracking consent of its
// Destinations and the message each opt-out answered; chats are the Contact's Telegram chats.
func channelOf(ch channels.Channel, st eligibility.ChannelState, tracking engagementtracking.ContactConsents, unsubscribed []*ent.Event, chats []*ent.Binding) Channel {
	out := Channel{
		Channel: ch, Destination: new(st.Destination), State: st.State,
		Confirmation: st.Confirmation, Suppression: st.Suppression,
		OptOuts: make([]OptOut, 0, len(st.OptOuts)), EngagementTracking: []engagementtracking.Consent{},
	}
	for _, o := range st.OptOuts {
		opt := OptOut{Source: o.Scope, At: o.At, Via: o.Via}
		if e := eventOf(ch, st.Destination, o.Scope, unsubscribed, chats); e != nil {
			opt.Message = messageOf(ch, e)
		}
		out.OptOuts = append(out.OptOuts, opt)
	}
	for _, t := range tracking.Destinations {
		if t.Channel == ch {
			out.EngagementTracking = append(out.EngagementTracking, t)
		}
	}
	return out
}

// eventOf is the latest Event of an opt-out of destination from src on ch, nil when none is kept.
// An email.unsubscribed names its address and the source it left; sms.unsubscribed names its
// number, and both it and telegram.unsubscribed carry no source, so the latest of the Channel's is
// taken. chats are the Contact's Telegram chats, which tie a telegram.unsubscribed to a user.
func eventOf(ch channels.Channel, destination string, src sendingsource.Source, unsubscribed []*ent.Event, chats []*ent.Binding) *ent.Event {
	for _, e := range unsubscribed {
		if e.Action == unsubscribedAction(ch) && names(ch, destination, src, e, chats) {
			return e
		}
	}
	return nil
}

// names reports whether e, an opt-out Event of ch, is about destination's opt-out from src.
// telegram.unsubscribed names the Contact and the bot it came through, not the Telegram user: it is
// destination's when the Contact's chats with that bot are destination's alone, and an Event that
// names no bot, or a bot the Contact has no chat or several users' chats with, is no one user's.
func names(ch channels.Channel, destination string, src sendingsource.Source, e *ent.Event, chats []*ent.Binding) bool {
	switch ch {
	case channels.Email:
		left, ok := events.UnsubscribedSource(e)
		return ok && left == src && e.Email != nil && *e.Email == destination
	case channels.SMS:
		return e.Phone != nil && *e.Phone == destination
	case channels.Telegram:
		fact, ok := events.ConsentFactOf(e)
		if !ok || fact.IntegrationID == 0 {
			return false
		}
		// The users of the Contact's chats with the bot: one of destination's alone, or the Event is
		// no one user's.
		users := lo.Uniq(lo.FilterMap(chats, func(b *ent.Binding, _ int) (string, bool) {
			return b.Destination, b.IntegrationID == fact.IntegrationID
		}))
		return slices.Equal(users, []string{destination})
	}
	return false
}

// unsubscribedAction is the consent Event of an opt-out on ch.
func unsubscribedAction(ch channels.Channel) string {
	switch ch {
	case channels.Email:
		return systemevent.EmailUnsubscribed
	case channels.SMS:
		return systemevent.SmsUnsubscribed
	case channels.Telegram:
		return systemevent.TelegramUnsubscribed
	}
	return ""
}

// messageOf is the message an opt-out Event of ch answered, nil when it names none. An
// email.unsubscribed names the Automation of an `automation` source however the opt-out was made,
// so on email only an Event that names the Outbound message (a message's link, a one-click request)
// names a message; an SMS or Telegram one names a Broadcast or an Automation only for a message's
// link or button.
func messageOf(ch channels.Channel, e *ent.Event) *Message {
	switch ch {
	case channels.Email:
		if _, fromMessage := events.OutboundMessageID(e); !fromMessage {
			return nil
		}
	case channels.SMS, channels.Telegram:
	}
	if e.BroadcastID == nil && e.AutomationID == nil {
		return nil
	}
	return &Message{BroadcastID: e.BroadcastID, AutomationID: e.AutomationID}
}
