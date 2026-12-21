package integrations

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/bindingchannel"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// StartLinks issues Telegram start links and reads the chats bound through them.
type StartLinks struct {
	cipher *secrets.Cipher
	chats  *bindings.Chats
}

// NewStartLinks builds Telegram start link issuance and chat reads.
func NewStartLinks(cipher *secrets.Cipher, chats *bindings.Chats) *StartLinks {
	return &StartLinks{cipher: cipher, chats: chats}
}

var (
	// ErrContactNotFound: no such Contact in this Workspace.
	ErrContactNotFound = validation.NotFound("bindings: contact not found", i18n.ErrorsContactNotFound)
	// ErrNoIntegration: no Integration to issue the link for: the Workspace has no default
	// Telegram Integration.
	ErrNoIntegration = validation.RefuseField(fieldname.IntegrationID, "bindings: no default Telegram integration", i18n.ErrorsTelegramStartNoIntegration)
	// ErrIntegrationNotFound: the named Integration is not one of the Workspace's.
	ErrIntegrationNotFound = validation.NotFound("bindings: integration not found", i18n.ErrorsIntegrationNotFound)
	// ErrNotTelegram: the named Integration is not a Telegram bot.
	ErrNotTelegram = validation.RefuseField(fieldname.IntegrationID, "bindings: not a Telegram integration", i18n.ErrorsTelegramStartNotTelegram)
	// ErrBotOff: the named bot holds no webhook (disabled or archived), so a link to it would
	// bind nothing.
	ErrBotOff = validation.RefuseField(fieldname.IntegrationID, "bindings: the bot is off", i18n.ErrorsTelegramStartBotOff)
)

// StartLink is a start link and when it lapses.
type StartLink struct {
	URL       string
	ExpiresAt time.Time
}

// IssueStartLink issues a single-use Start token for the Contact and returns the link
// `https://t.me/<bot>?start=<token>` that carries it. Only the token's hash is stored. The bot is
// the named Integration, or the default Telegram one when integrationID is nil.
func (m *StartLinks) IssueStartLink(ctx context.Context, s *ent.Scoped, contactID int64, integrationID *int64) (StartLink, error) {
	if err := requireChatContact(ctx, s, contactID); err != nil {
		return StartLink{}, err
	}
	return m.issue(ctx, s, integrationID, bindings.Owner{ContactID: &contactID})
}

// IssueVisitorStartLink issues a single-use Start token for the Visitor with row id
// visitorID on the default Telegram Integration.
// The chat that starts with it binds to the Visitor and reaches no Contact until a proven Identify
// hands it over (ADR 0171).
// ErrNoIntegration and ErrBotOff when there is no bot to link to.
func (m *StartLinks) IssueVisitorStartLink(ctx context.Context, s *ent.Scoped, visitorID int64) (StartLink, error) {
	return m.issue(ctx, s, nil, bindings.Owner{VisitorID: &visitorID})
}

// issue resolves the bot, stores the owner's Start token and builds the link that carries it.
func (m *StartLinks) issue(ctx context.Context, s *ent.Scoped, integrationID *int64, owner bindings.Owner) (StartLink, error) {
	row, err := startLinkBot(ctx, s, integrationID)
	if err != nil {
		return StartLink{}, err
	}
	cfg, err := redact(m.cipher, row)
	if err != nil || cfg.Generic == nil || cfg.Generic.Address == "" {
		return StartLink{}, fmt.Errorf("open the bot of integration %d: %w", row.ID, err)
	}
	token, err := m.chats.StoreStartToken(ctx, s, row.ID, owner)
	if err != nil {
		return StartLink{}, err
	}
	link := applink.At("", cfg.Generic.Address).With(url.Values{"start": {token.Secret}})
	return StartLink{URL: link.On(telegramLinks), ExpiresAt: token.ExpiresAt}, nil
}

// telegramLinks is Telegram's origin of a bot's deep link (t.me/<bot>?start=<token>).
var telegramLinks = origin.Origin("https://t.me")

// startLinkBot is the Integration a link is issued for: the named one, or the default Telegram one.
func startLinkBot(ctx context.Context, s *ent.Scoped, id *int64) (*ent.Integration, error) {
	q := s.Integration().Query().Where(integration.DiscardedAtIsNil())
	if id != nil {
		q = q.Where(integration.ID(*id))
	} else {
		q = q.Where(integration.ChannelEQ(channels.Telegram), integration.IsDefault(true))
	}
	row, err := q.Only(ctx)
	switch {
	case ent.IsNotFound(err) && id == nil:
		return nil, ErrNoIntegration
	case ent.IsNotFound(err):
		return nil, ErrIntegrationNotFound
	case err != nil:
		return nil, fmt.Errorf("find integration: %w", err)
	}
	switch row.Channel {
	case channels.Telegram:
		if !row.Enabled {
			return nil, ErrBotOff
		}
		return row, nil
	case channels.Email, channels.SMS: // Only a Telegram Integration can own a bot.
	}
	return nil, ErrNotTelegram
}

// Chat is a Binding as the Contact's card shows it: the bot and since when.
type Chat struct {
	ID              int64
	IntegrationID   int64
	IntegrationName string
	// BotUsername is the bot's @username without the @-sign, "" when it cannot be read.
	BotUsername string
	BoundAt     time.Time
}

// ChatsForContact lists the Telegram Bindings a Contact is reached through, with the bot each is on,
// oldest first.
func (m *StartLinks) ChatsForContact(ctx context.Context, s *ent.Scoped, contactID int64) ([]Chat, error) {
	if err := requireChatContact(ctx, s, contactID); err != nil {
		return nil, err
	}
	rows, err := s.Binding().Query().
		Where(binding.ChannelEQ(bindingchannel.Telegram), binding.ContactID(contactID)).
		WithIntegration().
		Order(binding.ByBoundAt(), binding.ByID()).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list bindings: %w", err)
	}
	return lo.Map(rows, func(b *ent.Binding, _ int) Chat {
		bot := b.Edges.Integration
		c := Chat{ID: b.ID, IntegrationID: bot.ID, IntegrationName: bot.Name, BoundAt: b.BoundAt}
		if cfg, err := redact(m.cipher, bot); err == nil && cfg.Generic != nil {
			c.BotUsername = cfg.Generic.Address
		}
		return c
	}), nil
}

// requireChatContact checks the Contact before looking up its chats or a bot for its link.
func requireChatContact(ctx context.Context, s *ent.Scoped, contactID int64) error {
	exists, err := s.Contact().Query().Where(contact.ID(contactID)).Exist(ctx)
	if err != nil {
		return fmt.Errorf("find contact: %w", err)
	}
	if !exists {
		return ErrContactNotFound
	}
	return nil
}
