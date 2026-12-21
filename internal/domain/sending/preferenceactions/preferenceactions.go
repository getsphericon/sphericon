// Package preferenceactions coordinates what a verified Preference page Destination can do
// across Contact consent and sending. The page owns its link and the collection of Sending sources.
package preferenceactions

import (
	"context"
	"unicode/utf8"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// Module coordinates the Preference page actions that depend on the person's Destination.
type Module struct {
	destinations *contacts.DestinationReads
	integrations *integrations.Module
	tracking     *engagementtracking.Module
	preference   *preferencerequests.Module
	requests     *confirmationrequests.Module
	returns      *unsubscribes.Returns
	out          *outboundmessages.Module
}

// New builds the Destination actions of the Preference page.
func New(bots *integrations.Module, tracking *engagementtracking.Module, preference *preferencerequests.Module, requests *confirmationrequests.Module, returns *unsubscribes.Returns, out *outboundmessages.Module) *Module {
	return &Module{destinations: contacts.NewDestinationReads(), integrations: bots, tracking: tracking, preference: preference, requests: requests, returns: returns, out: out}
}

// Description is the public identity of a Destination and whether a Contact still holds it.
type Description struct {
	Label string
	Held  bool
}

// Describe masks an email or SMS Destination or labels the Telegram bot associated with the link.
func (m *Module) Describe(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, link messagetoken.UnsubLink) (Description, error) {
	held, err := m.destinations.Holds(ctx, s, target)
	if err != nil {
		return Description{}, err
	}
	var label string
	switch target.Channel {
	case channels.Email:
		address := emailaddress.Address(target.Destination)
		local := address.Local()
		_, size := utf8.DecodeRuneInString(local)
		label = local[:size] + "***@" + address.Domain()
	case channels.SMS:
		label = target.Destination[len(target.Destination)-2:]
	case channels.Telegram:
		botID, err := m.out.PreferenceBot(ctx, s, target, link)
		if err != nil {
			return Description{}, err
		}
		label, err = m.integrations.BotLabel(ctx, s, botID)
		return Description{Label: label, Held: held}, err
	}
	return Description{Label: label, Held: held}, err
}

// FreshLinkStatus is the delivery result the page can present.
type FreshLinkStatus = preferencerequests.Availability

const (
	FreshLinkUnavailable   = preferencerequests.Unavailable
	FreshLinkAvailable     = preferencerequests.Available
	FreshLinkCannotDeliver = preferencerequests.CannotDeliver
	FreshLinkNoSender      = preferencerequests.NoSender
)

// FreshLinkOption checks whether the page can offer a fresh link in the absence of a direct grant.
func (m *Module) FreshLinkOption(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, link messagetoken.UnsubLink) (FreshLinkStatus, error) {
	return m.preference.AvailabilityFromLink(ctx, s, preferencerequests.LinkInput{Link: link, Target: target})
}

// LinkInput carries the checked link, its normalized Destination and any proof it gives.
type LinkInput struct {
	Link   messagetoken.UnsubLink
	Target linktarget.Unsubscribe
	Proof  destinationproof.Proof
}

// Request asks for mail or a Telegram message when the link itself cannot prove possession.
func (m *Module) Request(ctx context.Context, s *ent.Scoped, in LinkInput, confirmation bool) error {
	if confirmation {
		return m.requests.AskFromPreference(ctx, s, in.Target, in.Proof)
	}
	return m.preference.AskFromLink(ctx, s, preferencerequests.LinkInput{Link: in.Link, Target: in.Target}, in.Proof)
}

// RecordTracking applies a refusal or a proven grant from a live Preference link.
func (m *Module) RecordTracking(ctx context.Context, s *ent.Scoped, in LinkInput, grant bool) error {
	if grant {
		return m.tracking.GrantFromPreference(ctx, s, in.Target, in.Proof)
	}
	return m.tracking.RefuseFromPreference(ctx, s, in.Target)
}

// ReturnChoice identifies the source the recipient chose and the source choices on their page.
type ReturnChoice struct {
	Source  sendingsource.Source
	Offered func(context.Context, *ent.Scoped) ([]sendingsource.Source, error)
}

// Return restores email confirmation for everything or lifts a single source's opt-out.
func (m *Module) Return(ctx context.Context, s *ent.Scoped, in LinkInput, choice ReturnChoice) error {
	if choice.Source == sendingsource.Everything() {
		return m.requests.ReturnFromEverything(ctx, s, in.Target, in.Proof)
	}
	return m.returns.LiftPreference(ctx, s, unsubscribes.PreferenceSourceReturn{
		Target:  in.Target,
		Source:  choice.Source,
		Offered: choice.Offered,
		ResolveIntegration: func(ctx context.Context, sc *ent.Scoped) (int64, error) {
			return m.out.PreferenceBot(ctx, sc, in.Target, in.Link)
		},
	}, in.Proof)
}
