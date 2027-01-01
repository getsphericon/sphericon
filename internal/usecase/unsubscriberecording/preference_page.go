package unsubscriberecording

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactconsent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferenceactions"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// PreferencePage reads and applies the recipient's choices from a Preference link.
type PreferencePage struct {
	link        *Link
	out         *outboundmessages.Module
	automations *automations.Module
	consent     *contactconsent.Module
	topics      *topics.Module
	actions     *preferenceactions.Module
}

// NewPreferencePage builds the page's source and consent reads and the actions it offers.
func NewPreferencePage(link *Link, out *outboundmessages.Module, enrollments *automations.Module, consent *contactconsent.Module, sourceTopics *topics.Module, actions *preferenceactions.Module) *PreferencePage {
	return &PreferencePage{link: link, out: out, automations: enrollments, consent: consent, topics: sourceTopics, actions: actions}
}

// MaskedDestination is the public label of a Destination. Its construction never retains the
// unmasked Destination.
type MaskedDestination struct {
	Label string
}

// PreferenceSource is one offered Sending source and its current state.
type PreferenceSource struct {
	Source     sendingsource.Source
	PublicName *string
	State      SourceState
	Widening   *Widening
	// Covered marks an Automation under a Topic that stands opted out (ADR 0276): the Topic already
	// stops it, so it offers no return of its own.
	Covered bool
	// Topic is the kept Topic an Automation is listed under, nil for any other source.
	Topic *int64
}

// PreferenceTopic is a Topic and the Automations under it that the page lists.
type PreferenceTopic struct {
	Source      PreferenceSource
	Automations []PreferenceSource
}

// PreferenceView is the public Preference page for one link.
type PreferenceView struct {
	Test           bool
	WorkspaceName  string
	Brand          brandkits.Kit
	Channel        *channels.Channel
	Destination    *MaskedDestination
	FirstAction    *sendingsource.Source
	Sources        []PreferenceSource
	Topics         []PreferenceTopic
	ChannelStop    *ChannelStop
	HasContact     bool
	Grant          Grant
	WideningReason *WideningReason
	Tracking       *PreferenceTracking
}

// SourceState is whether the Destination receives from a source or stands opted out of it.
type SourceState string

const (
	Receiving SourceState = "receiving"
	OptedOut  SourceState = "opted_out"
)

// Grant is how the page returns an opt-out of everything, or grants Engagement tracking: on the spot,
// through a fresh link sent to the Destination, or not at all.
type Grant string

const (
	GrantDirect      Grant = "direct"
	GrantFreshLink   Grant = "fresh_link"
	GrantUnavailable Grant = "unavailable"
)

// Widening is how the everything source of an email page returns its opt-out: on the spot, through a
// Confirmation request (the page's fresh link there), or not at all.
type Widening string

const (
	WideningDirect              Widening = "direct"
	WideningConfirmationRequest Widening = "confirmation_request"
	WideningUnavailable         Widening = "unavailable"
)

// sourceWidening is the Widening of the everything source of an email page whose Grant is g.
func sourceWidening(g Grant) Widening {
	switch g {
	case GrantDirect:
		return WideningDirect
	case GrantFreshLink:
		return WideningConfirmationRequest
	case GrantUnavailable:
		// No return, as after the switch.
	}
	return WideningUnavailable
}

// WideningReason is why a fresh link cannot be sent.
type WideningReason string

const (
	WideningCannotDeliver WideningReason = "cannot_deliver"
	WideningNoSender      WideningReason = "no_sender"
)

// ChannelStop is how a person ends a Channel-wide opt-out outside the page.
type ChannelStop string

const (
	StopStartKeyword ChannelStop = "start_keyword"
	StopBotStart     ChannelStop = "bot_start"
)

// ReadPreferences uses a verified link and its Workspace's scope. An inert link has no recipient data.
func (u *PreferencePage) ReadPreferences(ctx context.Context, s *scoped.Scoped, link messagetoken.UnsubLink) (PreferenceView, error) {
	if err := workspaces.NewErasures().RequirePreferenceWorkspace(ctx, s); err != nil {
		return PreferenceView{}, preferenceRefusal(err)
	}
	ws, err := s.Workspace(ctx)
	if err != nil {
		return PreferenceView{}, fmt.Errorf("read the preference page's workspace: %w", err)
	}
	brand, err := brandkits.New().Get(ctx, s)
	if err != nil {
		return PreferenceView{}, fmt.Errorf("read the preference page's brand: %w", err)
	}
	page := PreferenceView{Test: link.Inert, WorkspaceName: ws.Name, Brand: brand, Grant: GrantUnavailable, Sources: []PreferenceSource{}, Topics: []PreferenceTopic{}}
	if link.Inert {
		return page, nil
	}

	target, proof, err := u.verifyPreference(ctx, s, link)
	if err != nil {
		return PreferenceView{}, preferenceRefusal(err)
	}
	consent, err := u.consent.ReadDestination(ctx, s, target.Channel, target.Destination)
	if err != nil {
		return PreferenceView{}, preferenceRefusal(err)
	}
	target.Destination = consent.Destination
	// The page of a Captured message's link shows what its own returns and grants did.
	if target.Captured {
		consent.OptOuts = slices.DeleteFunc(consent.OptOuts, func(o *ent.Unsubscribe) bool { return o.ReturnedByCapture })
		consent.Tracking = consent.Tracking.ForCapture(true)
	}
	page.Channel = &target.Channel
	description, err := u.actions.Describe(ctx, s, preferenceactions.LinkInput{Link: link, Target: target, Proof: proof})
	if err != nil {
		return PreferenceView{}, preferenceRefusal(err)
	}
	page.Destination = &MaskedDestination{Label: description.Label}
	page.HasContact = description.Held
	proven := proof.Matches(s.WorkspaceID(), target.Channel, target.Destination)
	if page.HasContact && unsubscribes.SupportsSourceReturn(target.Channel) && proven {
		page.Grant = GrantDirect
	}
	if consent.Suppression != nil {
		page.WideningReason = new(WideningCannotDeliver)
	}
	listed, err := u.sources(ctx, s, target, consent.OptOuts)
	if err != nil {
		return PreferenceView{}, preferenceRefusal(err)
	}
	page.Sources, page.Topics = nest(listed)
	for _, choice := range listed {
		if choice.Source == firstSource(target) {
			page.FirstAction = new(choice.Source)
		}
		if choice.Source == sendingsource.Everything() && choice.State == OptedOut {
			page.ChannelStop = channelStop(target.Channel)
			switch target.Channel {
			case channels.Email, channels.SMS, channels.Telegram:
			case channels.WhatsApp:
				page.Grant = GrantUnavailable
			}
		}
	}
	if description.FreshLink != nil {
		page.Grant, page.WideningReason = freshLinkOption(*description.FreshLink)
	}
	switch target.Channel {
	case channels.Email:
		for i := range page.Sources {
			choice := &page.Sources[i]
			if choice.Source == sendingsource.Everything() && choice.State == OptedOut {
				choice.Widening = new(sourceWidening(page.Grant))
			}
		}
	case channels.SMS, channels.WhatsApp, channels.Telegram:
	}
	page.Tracking = preferenceTracking(consent.Tracking, page, proven)
	return page, nil
}

var errPreferenceSourceUnavailable = validation.InvalidReference("preference page: source not offered", i18n.ErrorsSendingSourceInvalid)

// optOutPreference validates a selection against this Destination's sources and records the choice with its
// signed message attribution. A zero selection is the link's first action.
func (u *PreferencePage) optOutPreference(ctx context.Context, s *scoped.Scoped, link messagetoken.UnsubLink, selection sendingsource.Source) error {
	target := link.Target()
	if selection.IsZero() {
		selection = firstSource(target)
	}
	if selection != sendingsource.Everything() && selection != sendingsource.Broadcasts() {
		consent, err := u.consent.ReadDestination(ctx, s, target.Channel, target.Destination)
		if err != nil {
			return err
		}
		target.Destination = consent.Destination
		sources, err := u.sources(ctx, s, target, consent.OptOuts)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(sources, func(c PreferenceSource) bool { return c.Source == selection }) {
			return errPreferenceSourceUnavailable
		}
	}
	target.Source = selection
	target.Source = firstSource(target)
	return u.link.record(ctx, s, target, events.UnsubscribedByLink)
}

func firstSource(target linktarget.Unsubscribe) sendingsource.Source {
	switch target.Channel {
	case channels.SMS:
		return sendingsource.Everything()
	case channels.Email, channels.Telegram, channels.WhatsApp:
		return target.Source
	}
	return sendingsource.Source{}
}

func channelStop(channel channels.Channel) *ChannelStop {
	switch channel {
	case channels.SMS, channels.WhatsApp:
		return new(StopStartKeyword)
	case channels.Telegram:
		return new(StopBotStart)
	case channels.Email:
		return nil
	}
	return nil
}

// sources lists every source this Destination is offered, flat: Broadcasts, each Topic that is not
// archived (a Topic is offered whether or not a message was sent under it, and never on SMS, whose
// opt-out is Channel-wide), the Automations and Everything. An Automation of a listed Topic carries
// it, and is Covered while the Topic stands opted out.
func (u *PreferencePage) sources(ctx context.Context, s *scoped.Scoped, target linktarget.Unsubscribe, optOuts []*ent.Unsubscribe) ([]PreferenceSource, error) {
	history, err := outboundmessages.NewMessages().DestinationHistory(ctx, s, target.Channel, target.Destination)
	if err != nil {
		return nil, err
	}
	states := map[sendingsource.Source]SourceState{
		sendingsource.Broadcasts(): Receiving, sendingsource.Everything(): Receiving,
	}
	for _, source := range append(history.Sources, target.Source) {
		if !source.IsZero() {
			states[source] = Receiving
		}
	}
	for _, id := range history.Automations {
		states[sendingsource.Automation(id)] = Receiving
	}
	var kept []*ent.Topic
	switch target.Channel {
	case channels.Email, channels.Telegram, channels.WhatsApp:
		if kept, err = u.topics.Kept(ctx, s); err != nil {
			return nil, err
		}
		// The link's own Topic is offered even when it was archived since the message went out, so the
		// person can leave it and its opt-out is not refused; another archived Topic stays unlisted.
		if kept, err = u.withLinkTopic(ctx, s, kept, target.Source); err != nil {
			return nil, err
		}
	case channels.SMS:
	}
	for _, topic := range kept {
		states[sendingsource.Topic(topic.ID)] = Receiving
	}
	for _, row := range optOuts {
		source, err := unsubscribes.SourceOf(row)
		if err != nil {
			return nil, err
		}
		states[source] = OptedOut
	}
	var ids []int64
	for source := range states {
		if id, ok := source.AutomationID(); ok {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	listings, err := u.automations.PublicListings(ctx, s, ids)
	if err != nil {
		return nil, err
	}
	broadcasts, everything := sendingsource.Broadcasts(), sendingsource.Everything()
	list := []PreferenceSource{{Source: broadcasts, State: states[broadcasts]}}
	listed := make(map[int64]bool, len(kept))
	for _, topic := range kept {
		source := sendingsource.Topic(topic.ID)
		listed[topic.ID] = true
		list = append(list, PreferenceSource{Source: source, PublicName: &topic.Name, State: states[source]})
	}
	for _, id := range ids {
		listing, exists := listings[id]
		if !exists {
			continue
		}
		source := sendingsource.Automation(id)
		choice := PreferenceSource{Source: source, PublicName: listing.PublicName, State: states[source]}
		if listing.TopicID != nil {
			// A Topic the person left covers its Automations, listed or archived: a return of their own
			// would bring nothing back.
			choice.Covered = states[sendingsource.Topic(*listing.TopicID)] == OptedOut
			if listed[*listing.TopicID] {
				choice.Topic = listing.TopicID
			}
		}
		list = append(list, choice)
	}
	return append(list, PreferenceSource{Source: everything, State: states[everything]}), nil
}

// withLinkTopic adds the Topic the link names to the kept ones when it is archived, in id order.
func (u *PreferencePage) withLinkTopic(ctx context.Context, s *scoped.Scoped, kept []*ent.Topic, source sendingsource.Source) ([]*ent.Topic, error) {
	id, ok := source.TopicID()
	if !ok || slices.ContainsFunc(kept, func(t *ent.Topic) bool { return t.ID == id }) {
		return kept, nil
	}
	own, err := u.topics.Get(ctx, s, id)
	if errors.Is(err, topics.ErrNotFound) {
		return kept, nil
	}
	if err != nil {
		return nil, err
	}
	kept = append(kept, own)
	slices.SortFunc(kept, func(a, b *ent.Topic) int { return cmp.Compare(a.ID, b.ID) })
	return kept, nil
}

// nest splits the flat list into what stands on its own and the Topics with the Automations under them.
func nest(list []PreferenceSource) ([]PreferenceSource, []PreferenceTopic) {
	sources, groups := []PreferenceSource{}, []PreferenceTopic{}
	at := map[int64]int{}
	for _, choice := range list {
		if id, ok := choice.Source.TopicID(); ok {
			at[id] = len(groups)
			groups = append(groups, PreferenceTopic{Source: choice, Automations: []PreferenceSource{}})
		}
	}
	for _, choice := range list {
		switch {
		case choice.Source.Kind() == sendingsource.KindTopic:
		case choice.Topic != nil:
			i := at[*choice.Topic]
			groups[i].Automations = append(groups[i].Automations, choice)
		default:
			sources = append(sources, choice)
		}
	}
	return sources, groups
}
