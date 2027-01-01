package preferencerequests

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// LinkInput is a checked Preference page link, its normalized target and the language of the page.
type LinkInput struct {
	Link     messagetoken.UnsubLink
	Target   linktarget.Unsubscribe
	Language i18n.Language
}

// AskFromLink sends a new proof when the existing link has no fresh proof and its Destination is reachable.
func (m *Module) AskFromLink(ctx context.Context, s *scoped.Scoped, in LinkInput, proof destinationproof.Proof) error {
	if proof.Matches(s.WorkspaceID(), in.Target.Channel, in.Target.Destination) {
		return nil
	}
	fresh, err := m.FreshLinkTarget(ctx, s, in.Target, in.Link)
	if err != nil {
		return err
	}
	email := m.budget.TakeLinkConfirmation
	if in.Link.Narrowing() {
		// The external API made this link: the API's requests keep both caps (ADR 0315).
		email = m.budget.TakeConfirmation
	}
	return m.ask(ctx, s, PageRequest{Target: fresh, Language: in.Language}, email)
}

// FreshLinkTarget is where a fresh link for the Destination of a Preference page link goes: on
// Telegram, through the bot the page speaks for.
func (m *Module) FreshLinkTarget(ctx context.Context, s *scoped.Scoped, target linktarget.Unsubscribe, link messagetoken.UnsubLink) (linktarget.Preference, error) {
	fresh := linktarget.Preference{WorkspaceID: s.WorkspaceID(), Channel: target.Channel, Destination: target.Destination}
	switch target.Channel {
	case channels.Telegram:
		bot, err := m.out.PreferenceBot(ctx, s, target, link)
		fresh.IntegrationID = bot
		return fresh, err
	case channels.Email, channels.SMS, channels.WhatsApp:
	}
	return fresh, nil
}
