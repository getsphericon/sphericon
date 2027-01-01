package outboundmessages

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
)

type preferenceRef struct {
	// language is that of the page the link was asked for on.
	language i18n.Language
}

func (preferenceRef) Kind() messagekind.Kind                       { return messagekind.Preference }
func (preferenceRef) stampIDs(*scoped.OutboundMessageScopedCreate) {}
func (preferenceRef) owners() (broadcastID, automationID int64)    { return 0, 0 }
func (preferenceRef) check() error                                 { return nil }
func (preferenceRef) mode() eligibility.Mode                       { return eligibility.Preference() }

// PreferenceKey is the key of the message of the Preference page request named request.
func PreferenceKey(request string) string { return "preference:" + request }

// PreferenceMessage is what the message with a fresh Preference page link is made of. Request is the
// id of the request for it, which keys the message; Language is that of the page it was asked for on,
// which the app's own words of the message are in (ADR 0381).
type PreferenceMessage struct {
	Request  string
	Target   linktarget.Preference
	Contact  *ent.Contact
	Sender   workspaces.ConfirmationEmail
	Language i18n.Language
}

// Preference sends a new link to the requested Destination using the selected bot or email From.
func Preference(m PreferenceMessage) Request {
	target, sender := m.Target, m.Sender
	req := Request{
		Key: PreferenceKey(m.Request), Destination: target.Destination, Contact: m.Contact, Ref: preferenceRef{language: m.Language},
	}
	switch target.Channel {
	case channels.Telegram:
		req.Content = TelegramContent{}
		req.IntegrationID = new(target.IntegrationID)
	case channels.Email:
		req.Content = EmailContent{
			Subject: sender.Subject, Body: sender.Intro, FromEmail: sender.FromEmail, FromName: sender.FromName,
		}
	case channels.SMS, channels.WhatsApp:
		// Preference messages go only to email and Telegram.
	}
	return req
}

func (m *Module) preferenceURL(ctx context.Context, s *scoped.Scoped, in rendering) (string, error) {
	req, dest := in.req, in.dest
	tr, err := m.trackerFor(ctx, s)
	if err != nil {
		return "", err
	}
	target := linktarget.Preference{WorkspaceID: s.WorkspaceID(), Channel: req.Channel(), Destination: dest, Captured: !in.delivers}
	if req.IntegrationID != nil {
		target.IntegrationID = *req.IntegrationID
	}
	url, err := tr.PreferenceURL(target)
	if err != nil {
		return "", fmt.Errorf("outbound: preference link: %w", err)
	}
	return url, nil
}

// NarrowingLink is the link a customer's server gets for the Preference page of an email address
// (ADR 0278), on the Workspace's Tracking domain as its messages' links are, and when it expires.
func (m *Module) NarrowingLink(ctx context.Context, s *scoped.Scoped, raw string) (messagetoken.NarrowingLink, error) {
	address, err := unsubscribes.EmailDestination(raw)
	if err != nil {
		return messagetoken.NarrowingLink{}, err
	}
	tr, err := m.trackerFor(ctx, s)
	if err != nil {
		return messagetoken.NarrowingLink{}, err
	}
	link, err := tr.NarrowingURL(linktarget.Preference{WorkspaceID: s.WorkspaceID(), Channel: channels.Email, Destination: address.String()})
	if err != nil {
		return messagetoken.NarrowingLink{}, fmt.Errorf("outbound: narrowing preference link: %w", err)
	}
	return link, nil
}

func (m *Module) renderPreferenceEmail(ctx context.Context, s *scoped.Scoped, in rendering) (messaging.EmailMessage, error) {
	content, err := emailContentOf(in.req.Content)
	if err != nil {
		return messaging.EmailMessage{}, err
	}
	url, err := m.preferenceURL(ctx, s, in)
	if err != nil {
		return messaging.EmailMessage{}, err
	}
	language := preferenceLanguage(in.req)
	frame := confirmationFrame{
		intro: paragraphs(content.Body),
		url:   url, buttonLabel: i18n.TIn(language, i18n.EmailPreferenceLinkButton, nil),
		closing: i18n.TIn(language, i18n.EmailPreferenceLinkUnchanged, nil),
	}
	return renderLinkEmail(ctx, s, content.Subject, frame)
}

func (m *Module) renderPreferenceTelegram(ctx context.Context, s *scoped.Scoped, in rendering) (telegramMessage, error) {
	url, err := m.preferenceURL(ctx, s, in)
	if err != nil {
		return telegramMessage{}, err
	}
	language := preferenceLanguage(in.req)
	return telegramMessage{
		text:          i18n.TIn(language, i18n.EmailPreferenceLinkUnchanged, nil),
		buttons:       []messaging.TelegramButton{{Label: i18n.TIn(language, i18n.EmailPreferenceLinkButton, nil), URL: url}},
		noLinkPreview: true,
	}, nil
}

// preferenceLanguage is the language of the page the message of req was asked for on.
func preferenceLanguage(req Request) i18n.Language {
	ref, _ := req.Ref.(preferenceRef)
	return ref.language
}

// PreferenceBot reads the bot of the verified link, taking the oldest current Binding only after
// the message that supplied the link is gone.
func (m *Module) PreferenceBot(ctx context.Context, s *scoped.Scoped, target linktarget.Unsubscribe, link messagetoken.UnsubLink) (int64, error) {
	if link.Fresh() {
		return link.IntegrationID(), nil
	}
	if target.OutboundMessageID != 0 {
		origin, err := NewMessages().FindOrigin(ctx, s, target.OutboundMessageID)
		if err != nil || origin.Found {
			return origin.IntegrationID, err
		}
	}
	row, err := bindings.NewReads().TelegramRecipient(ctx, s, target.Destination, 0)
	if err != nil || row == nil {
		return 0, err
	}
	return row.IntegrationID, nil
}
