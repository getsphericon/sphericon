package unsubscriberecording

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

var (
	errPreferenceLinkInvalid       = validation.InvalidReference("preference page: invalid link", i18n.ErrorsTrackingLinkInvalid)
	errPreferenceSourceUnavailable = validation.InvalidReference("preference page: source not offered", i18n.ErrorsSendingSourceInvalid)
)

// MaskedDestination is the public label of a Destination. Its construction never retains the
// unmasked Destination.
type MaskedDestination struct {
	Label string
}

// PreferenceSource is one offered Sending source and its current state.
type PreferenceSource struct {
	Source     sendingsource.Source
	PublicName *string
	State      string
	Widening   *string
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
	ChannelStop    *string
	HasContact     bool
	Widening       string
	WideningReason *string
	Tracking       *PreferenceTracking
}

const (
	receiving = "receiving"
	optedOut  = "opted_out"
)

// ReadPreferences uses a verified link and its Workspace's scope. An inert link has no recipient data.
func (u *UseCase) ReadPreferences(ctx context.Context, s *ent.Scoped, link messagetoken.UnsubLink) (PreferenceView, error) {
	if err := liveWorkspace(ctx, s); err != nil {
		return PreferenceView{}, err
	}
	ws, err := s.Workspace(ctx)
	if err != nil {
		return PreferenceView{}, fmt.Errorf("read the preference page's workspace: %w", err)
	}
	brand, err := brandkits.New().Get(ctx, s)
	if err != nil {
		return PreferenceView{}, fmt.Errorf("read the preference page's brand: %w", err)
	}
	page := PreferenceView{Test: link.Inert, WorkspaceName: ws.Name, Brand: brand, Widening: wideningUnavailable, Sources: []PreferenceSource{}}
	if link.Inert {
		return page, nil
	}

	target, proof, err := u.verifyPreference(ctx, s, link)
	if err != nil {
		return PreferenceView{}, err
	}
	consent, err := u.consent.ReadDestination(ctx, s, target.Channel, target.Destination)
	if err != nil {
		return PreferenceView{}, err
	}
	target.Destination = consent.Destination
	page.Channel = &target.Channel
	label, held, err := u.describe(ctx, s, target, link)
	if err != nil {
		return PreferenceView{}, err
	}
	page.Destination = &MaskedDestination{Label: label}
	page.HasContact = held
	if held && supportsSourceReturn(target.Channel) && proof.Matches(s.WorkspaceID(), target.Channel, target.Destination) {
		page.Widening = "direct"
	}
	if consent.Suppression != nil {
		page.WideningReason = new("cannot_deliver")
	}
	page.Sources, err = u.sources(ctx, s, target, consent.OptOuts)
	if err != nil {
		return PreferenceView{}, err
	}
	for _, choice := range page.Sources {
		if choice.Source == firstSource(target) {
			page.FirstAction = new(choice.Source)
		}
		if choice.Source == sendingsource.Everything() && choice.State == optedOut {
			page.ChannelStop = channelStop(target.Channel)
		}
	}
	if held && page.Widening != "direct" {
		page.Widening, page.WideningReason, err = u.freshLinkOption(ctx, s, target, link)
		if err != nil {
			return PreferenceView{}, err
		}
	}
	switch target.Channel {
	case channels.Email:
		for i := range page.Sources {
			choice := &page.Sources[i]
			if choice.Source == sendingsource.Everything() && choice.State == optedOut {
				widening := page.Widening
				if widening == "fresh_link" {
					widening = "confirmation_request"
				}
				choice.Widening = &widening
			}
		}
	case channels.SMS, channels.Telegram:
	}
	page.Tracking, err = u.preferenceTracking(ctx, s, target, proof, held, page.Widening, page.WideningReason)
	return page, err
}

// optOutPreference validates a selection against this Destination's sources and records the choice with its
// signed message attribution. A zero selection is the link's first action.
func (u *UseCase) optOutPreference(ctx context.Context, s *ent.Scoped, link messagetoken.UnsubLink, selection sendingsource.Source) error {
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
	originSource := target.Source
	target.Source = selection
	target.Source = firstSource(target)
	return u.record(ctx, s, target, stop{via: events.UnsubscribedByLink, at: u.now(), page: true, originSource: originSource})
}

func liveWorkspace(ctx context.Context, s *ent.Scoped) error {
	erased, err := workspaces.NewErasures().Erased(ctx, s)
	if ent.IsNotFound(err) || erased {
		return errPreferenceLinkInvalid
	}
	if err != nil {
		return fmt.Errorf("read the preference link's workspace: %w", err)
	}
	return nil
}

func firstSource(target linktarget.Unsubscribe) sendingsource.Source {
	switch target.Channel {
	case channels.SMS:
		return sendingsource.Everything()
	case channels.Email, channels.Telegram:
		return target.Source
	}
	return sendingsource.Source{}
}

func channelStop(channel channels.Channel) *string {
	switch channel {
	case channels.SMS:
		return new("start_keyword")
	case channels.Telegram:
		return new("bot_start")
	case channels.Email:
		return nil
	}
	return nil
}

func (u *UseCase) sources(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, optOuts []*ent.Unsubscribe) ([]PreferenceSource, error) {
	sent, err := u.out.DestinationSources(ctx, s, target.Channel, target.Destination)
	if err != nil {
		return nil, err
	}
	states := map[sendingsource.Source]string{
		sendingsource.Broadcasts(): receiving, sendingsource.Everything(): receiving,
	}
	for _, source := range append(sent, target.Source) {
		if !source.IsZero() {
			states[source] = receiving
		}
	}
	for _, row := range optOuts {
		source, err := unsubscribes.SourceOf(row)
		if err != nil {
			return nil, err
		}
		states[source] = optedOut
	}
	var ids []int64
	for source := range states {
		if id, ok := source.AutomationID(); ok {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	names, err := u.automations.PublicNames(ctx, s, ids)
	if err != nil {
		return nil, err
	}
	broadcasts, everything := sendingsource.Broadcasts(), sendingsource.Everything()
	list := []PreferenceSource{{Source: broadcasts, State: states[broadcasts]}}
	for _, id := range ids {
		if name, exists := names[id]; exists {
			source := sendingsource.Automation(id)
			list = append(list, PreferenceSource{Source: source, PublicName: name, State: states[source]})
		}
	}
	if id, ok := target.Source.TopicID(); ok {
		topic, err := u.topics.Get(ctx, s, id)
		if err != nil {
			return nil, err
		}
		list = append(list, PreferenceSource{Source: target.Source, PublicName: &topic.Name, State: states[target.Source]})
	}
	return append(list, PreferenceSource{Source: everything, State: states[everything]}), nil
}

func (u *UseCase) describe(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, link messagetoken.UnsubLink) (label string, hasContact bool, err error) {
	switch target.Channel {
	case channels.Email:
		address := emailaddress.Address(target.Destination)
		local := address.Local()
		_, size := utf8.DecodeRuneInString(local)
		held, err := u.contacts.HoldsEmail(ctx, s, address)
		return local[:size] + "***@" + address.Domain(), held, err
	case channels.SMS:
		digits := target.Destination[len(target.Destination)-2:]
		held, err := u.contacts.HoldsPhone(ctx, s, target.Destination)
		return digits, held, err
	case channels.Telegram:
		ids, err := bindings.NewReads().TelegramUserContacts(ctx, s, target.Destination)
		if err != nil {
			return "", false, err
		}
		integrationID, err := u.preferenceBot(ctx, s, target, link)
		if err != nil {
			return "", false, err
		}
		name, err := u.botName(ctx, s, integrationID)
		return name, len(ids) > 0, err
	}
	return "", false, errPreferenceLinkInvalid
}

func (u *UseCase) botName(ctx context.Context, s *ent.Scoped, integrationID int64) (string, error) {
	if integrationID == 0 {
		return "", nil
	}
	bot, err := u.integrations.Get(ctx, s, integrationID)
	if errors.Is(err, integrations.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	cfg, err := u.integrations.Redact(bot)
	if err != nil || cfg.Telegram == nil || cfg.Telegram.Username == "" {
		return "", err
	}
	return "@" + cfg.Telegram.Username, nil
}
