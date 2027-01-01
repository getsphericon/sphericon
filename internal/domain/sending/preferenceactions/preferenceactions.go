// Package preferenceactions coordinates what a verified Preference page Destination can do
// across Contact consent and sending. The page owns its link and the collection of Sending sources.
package preferenceactions

import (
	"context"
	"unicode/utf8"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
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
	Label     string
	Held      bool
	FreshLink *FreshLink
}

// FreshLink describes whether a Destination's current holder can receive a fresh link.
type FreshLink struct {
	CanRequest bool
	Suppressed bool
	NoSender   bool
}

// Describe reads the identity and the available fresh-link action of the current Destination.
func (m *Module) Describe(ctx context.Context, s *scoped.Scoped, in LinkInput) (Description, error) {
	held, err := m.destinations.Holds(ctx, s, in.Target)
	if err != nil {
		return Description{}, err
	}
	target := in.Target
	fresh, err := m.preference.FreshLinkTarget(ctx, s, target, in.Link)
	if err != nil {
		return Description{}, err
	}
	d := Description{Held: held}
	switch target.Channel {
	case channels.Email:
		address := emailaddress.Address(target.Destination)
		local := address.Local()
		_, size := utf8.DecodeRuneInString(local)
		d.Label = local[:size] + "***@" + address.Domain()
	case channels.SMS, channels.WhatsApp:
		d.Label = target.Destination[len(target.Destination)-2:]
	case channels.Telegram:
		d.Label, err = m.integrations.BotLabel(ctx, s, fresh.IntegrationID)
		if err != nil {
			return Description{}, err
		}
	}
	if !held || unsubscribes.SupportsSourceReturn(target.Channel) && in.Proof.Matches(s.WorkspaceID(), target.Channel, target.Destination) {
		return d, nil
	}
	availability, err := m.preference.AvailableFor(ctx, s, fresh)
	if err != nil {
		return Description{}, err
	}
	d.FreshLink = &FreshLink{
		CanRequest: availability == preferencerequests.Available,
		Suppressed: availability == preferencerequests.CannotDeliver,
		NoSender:   availability == preferencerequests.NoSender,
	}
	return d, nil
}

// LinkInput carries the checked link, its normalized Destination, any proof it gives and the
// language of the page, which a message it asks for is in.
type LinkInput struct {
	Link     messagetoken.UnsubLink
	Target   linktarget.Unsubscribe
	Proof    destinationproof.Proof
	Language i18n.Language
}

// Request asks for mail or a Telegram message when the link itself cannot prove possession.
func (m *Module) Request(ctx context.Context, s *scoped.Scoped, in LinkInput, confirmation bool) error {
	if confirmation {
		return m.requests.AskFromPreference(ctx, s, confirmationrequests.PreferenceInput{Link: in.Link, Target: in.Target, Proof: in.Proof})
	}
	return m.preference.AskFromLink(ctx, s, preferencerequests.LinkInput{Link: in.Link, Target: in.Target, Language: in.Language}, in.Proof)
}

// RecordTracking applies a refusal or a proven grant from a live Preference link.
func (m *Module) RecordTracking(ctx context.Context, s *scoped.Scoped, in LinkInput, grant bool) error {
	if grant {
		return m.tracking.GrantFromPreference(ctx, s, in.Target, in.Proof)
	}
	return m.tracking.RefuseFromPreference(ctx, s, in.Target)
}

// ReturnChoice identifies the source the recipient chose and the source choices on their page.
type ReturnChoice struct {
	Source  sendingsource.Source
	Offered func(context.Context, *scoped.Scoped) ([]sendingsource.Source, error)
}

// Return restores email confirmation for everything or lifts a single source's opt-out.
func (m *Module) Return(ctx context.Context, s *scoped.Scoped, in LinkInput, choice ReturnChoice) error {
	if choice.Source == sendingsource.Everything() {
		return m.requests.ReturnFromEverything(ctx, s, in.Target, in.Proof)
	}
	return m.returns.LiftPreference(ctx, s, unsubscribes.PreferenceSourceReturn{
		Target:  in.Target,
		Source:  choice.Source,
		Offered: choice.Offered,
		ResolveIntegration: func(ctx context.Context, sc *scoped.Scoped) (int64, error) {
			return m.out.PreferenceBot(ctx, sc, in.Target, in.Link)
		},
	}, in.Proof)
}
