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
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/destkey"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// ErrContactNotFound is the refusal of a Contact the Workspace does not have.
var ErrContactNotFound = validation.NotFound("consent: contact not found", i18n.ErrorsContactNotFound)

// Module reads a Contact's consent.
type Module struct {
	states   *eligibility.Module
	tracking *engagementtracking.Module
	chats    *bindings.Reads
}

// New is the consent read over Send eligibility's Channel state and the Engagement tracking
// consent.
func New(states *eligibility.Module, tracking *engagementtracking.Module) *Module {
	return &Module{states: states, tracking: tracking, chats: bindings.NewReads()}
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
	Channel      channels.Channel
	Destination  *string
	State        eligibility.State
	Confirmation *eligibility.ConfirmationFact
	Suppression  *eligibility.SuppressionFact
	OptOuts      []OptOut
	// OptedOutBy is the one of OptOuts that puts the Destination in StateOptedOut, nil in every other
	// State (eligibility.ChannelState.OptedOutBy).
	OptedOutBy         *OptOut
	EngagementTracking []engagementtracking.Consent
	History            []DestinationHistory
}

// OptOut is an opt-out that stands: the Sending source left, when the person stopped, how (nil on
// one recorded before the way was kept), and the message whose link or button they used (nil when
// its Event names none).
type OptOut struct {
	Source  sendingsource.Source
	At      time.Time
	Via     *unsubscribevia.Via
	Message *Message
	// ReturnedByCapture says the person returned through a Captured message's link (ADR 0058): the
	// opt-out stands all the same for every send that delivers outside.
	ReturnedByCapture bool
}

// Message is the message an opt-out answered, by its Broadcast or its Automation.
type Message struct {
	BroadcastID  *int64
	AutomationID *int64
}

// pageOrder is every Channel in the order the Contact's page shows them: email, sms, WhatsApp, Telegram.
var pageOrder = closedset.Order[channels.Channel]{channels.Email: 0, channels.SMS: 1, channels.WhatsApp: 2, channels.Telegram: 3}

// Read reads the consent of a Contact of the Workspace on every Channel it has a Destination on, or
// had one whose consent facts are kept; ErrContactNotFound for a Contact the Workspace does not have.
func (m *Module) Read(ctx context.Context, s *scoped.Scoped, contactID int64) (Consent, error) {
	c, err := contactOf(ctx, s, contactID)
	if err != nil {
		return Consent{}, err
	}
	selected, err := m.states.Select(ctx, s, []*ent.Contact{c})
	if err != nil {
		return Consent{}, err
	}
	chats, err := m.chats.OwnTelegramUsersInOrder(ctx, s, c.ID)
	if err != nil {
		return Consent{}, fmt.Errorf("read the contact's chats: %w", err)
	}
	// The Destinations the Contact holds now, the Telegram user that fares best first.
	current := engagementtracking.DestinationsOf(c, slices.Concat(lo.Compact([]string{selected.Destinations(c.ID)[channels.Telegram]}), chats))
	// The consent rows are read once, for every Destination the history names, with the tracking
	// consents of the Contact's Destinations; the Channel states and the history are then derived
	// from them, with nothing more read.
	r, err := m.readHistory(ctx, s, c, current)
	if err != nil {
		return Consent{}, err
	}
	tracking, err := m.tracking.ContactConsentsOf(ctx, s, engagementtracking.ContactConsentsOfInput{Contact: c, TelegramUsers: chats, Rows: r.rows.Tracking})
	if err != nil {
		return Consent{}, err
	}
	states, err := selected.StatesFrom(r.rows, []*ent.Contact{c})
	if err != nil {
		return Consent{}, err
	}
	cs := states[c.ID]
	history, err := r.histories()
	if err != nil {
		return Consent{}, err
	}
	out := Consent{Channels: []Channel{}}
	for _, ch := range pageOrder.Members() {
		st := cs[ch]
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
		entry := channelOf(ch, st, tracking, &r)
		entry.History = lo.CoalesceSliceOrEmpty(history[ch], []DestinationHistory{})
		out.Channels = append(out.Channels, entry)
	}
	return out, nil
}

// Destination is what the Workspace holds about one Destination, whether or not a Contact holds it:
// the rows Send eligibility reads for it. Channel and Destination are the normalized form the rows
// are kept by.
type Destination struct {
	Channel      channels.Channel
	Destination  string
	Suppression  *ent.Suppression
	Confirmation *ent.Confirmation
	OptOuts      []*ent.Unsubscribe
	Tracking     engagementtracking.Consent
}

// ReadDestination reads the consent rows of the Destination raw names on channel: its standing
// Suppression, its Confirmation, every opt-out that stands and its Engagement tracking consent.
// The rows are the ones Send eligibility matches, on sms by the number or its hash. raw that is no
// Destination of the Channel is refused as an opt-out's is (unsubscribes.ErrDestinationInvalid).
func (m *Module) ReadDestination(ctx context.Context, s *scoped.Scoped, channel channels.Channel, raw string) (Destination, error) {
	dest, err := unsubscribes.Destination(channel, raw)
	if err != nil {
		return Destination{}, err
	}
	// Only the Destination's Channel names keys; the others are listed, empty, for every Channel to be named.
	keys := map[channels.Channel][]string{channels.Email: nil, channels.SMS: nil, channels.WhatsApp: nil, channels.Telegram: nil}
	keys[channel] = destkey.Keys(channel, dest)
	rows, err := m.states.ConsentRows(ctx, s, eligibility.RowsInput{Keys: keys})
	if err != nil {
		return Destination{}, err
	}
	tracking, err := m.tracking.Of(ctx, s, channel, dest)
	if err != nil {
		return Destination{}, err
	}
	return Destination{
		Channel: channel, Destination: dest,
		Suppression:  lo.FirstOr(rows.Suppressions, nil),
		Confirmation: lo.FirstOr(rows.Confirmations, nil),
		OptOuts:      rows.OptOuts,
		Tracking:     tracking,
	}, nil
}

// Destinations is the Destinations the Contact holds now on ch: its address, its number, or the
// Telegram user of each of its own chats, in the order the chats were made; ErrContactNotFound for a
// Contact the Workspace does not have.
func (m *Module) Destinations(ctx context.Context, s *scoped.Scoped, contactID int64, ch channels.Channel) ([]string, error) {
	c, err := contactOf(ctx, s, contactID)
	if err != nil {
		return nil, err
	}
	var chats []string
	switch ch {
	case channels.Telegram:
		if chats, err = m.chats.OwnTelegramUsersInOrder(ctx, s, contactID); err != nil {
			return nil, fmt.Errorf("read the contact's chats: %w", err)
		}
	case channels.Email, channels.SMS, channels.WhatsApp:
	}
	return engagementtracking.DestinationsOf(c, chats)[ch], nil
}

// contactOf reads the Contact; ErrContactNotFound for one the Workspace does not have.
func contactOf(ctx context.Context, s *scoped.Scoped, contactID int64) (*ent.Contact, error) {
	c, err := s.Contact().Get(ctx, contactID)
	if ent.IsNotFound(err) {
		return nil, ErrContactNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read contact: %w", err)
	}
	return c, nil
}

// channelOf is the consent of the Channel whose state st is, with the tracking consent of its
// Destinations and the message each opt-out answered, the one its latest Event of the Contact's
// names (historyRead.optOutEvent).
func channelOf(ch channels.Channel, st eligibility.ChannelState, tracking engagementtracking.ContactConsents, r *historyRead) Channel {
	out := Channel{
		Channel: ch, Destination: new(st.Destination), State: st.State,
		Confirmation: st.Confirmation, Suppression: st.Suppression,
		OptOuts: make([]OptOut, 0, len(st.OptOuts)), EngagementTracking: []engagementtracking.Consent{},
	}
	for _, o := range st.OptOuts {
		opt := OptOut{Source: o.Scope, At: o.At, Via: o.Via, ReturnedByCapture: o.ReturnedByCapture}
		if e := r.optOutEvent(ch, st.Destination, o.Scope); e != nil {
			opt.Message = messageOf(ch, e)
		}
		out.OptOuts = append(out.OptOuts, opt)
	}
	if st.OptedOutBy != nil {
		if o, ok := lo.Find(out.OptOuts, func(o OptOut) bool { return o.Source == st.OptedOutBy.Scope }); ok {
			out.OptedOutBy = &o
		}
	}
	for _, t := range tracking.Destinations {
		if t.Channel == ch {
			out.EngagementTracking = append(out.EngagementTracking, t)
		}
	}
	return out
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
	case channels.SMS, channels.WhatsApp, channels.Telegram:
	}
	if e.BroadcastID == nil && e.AutomationID == nil {
		return nil
	}
	return &Message{BroadcastID: e.BroadcastID, AutomationID: e.AutomationID}
}
