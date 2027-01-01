// Package bindings keeps the Bindings: the record that one Integration can reach one Destination
// of a Channel whose Destination is no attribute of the Contact, and whose it is, a Contact's or a
// Visitor's (ADR 0075). A Visitor's Binding reaches nobody until an Identify the customer's server
// proved hands it, on whatever Channel, to the Contact (ADR 0171, ADR 0179). On Telegram a Binding
// is a chat: the Start token a start link carries and the Binding a `/start <token>` makes
// (ADR 0254), made only by what the bot receives, never written through an API; the token is
// issued for a Contact through the APIs, and for a Visitor by the tracker. A Start token also
// serves WhatsApp, where it binds nothing (ADR 0088).
package bindings

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/starttoken"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/bindingchannel"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// TokenTTL is how long a start link works: a link waits in an inbox for weeks (ADR 0254).
const TokenTTL = 30 * 24 * time.Hour

// tokenPattern is what a Start token may be: Telegram's limit on a deep-link parameter.
var tokenPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// Chats is the Telegram side of the Bindings, what the bots learn about the chats bound to them: a
// `/start <token>` that binds one, a message read from one, a chat Telegram no longer reaches, the
// Telegram users a Contact is Bound as, and the Start tokens that lapsed. The hand-over of a
// Visitor's Bindings on every Channel is Owners'.
// It records the System events of those changes in the transaction of the scope it is given, so
// that scope must be bound to a transaction of its bus (events.Bus.PublishIn).
type Chats struct {
	bus *events.Bus
	// locks takes the owner Contact's row lock before a redemption binds the chat to it.
	locks *contactlock.Module
	now   func() time.Time
}

// NewChats builds the chats' side of the Bindings over the bus their events are published on; now
// is the clock a Binding is dated and a Start token is spent and lapses by.
func NewChats(bus *events.Bus, now func() time.Time) *Chats {
	return &Chats{bus: bus, locks: contactlock.New(), now: now}
}

// The unique constraints of the Bindings and Start tokens (ADR 0106): no client can break them.
var _ = db.Declare(
	db.Fault("bindings_workspace_id_integration_destination",
		"a Binding is written with ON CONFLICT DO NOTHING, and a redemption that meets one goes on with it"),
	db.Fault("start_tokens_token_hash", "a Start token is random (newToken), stored by its hash"),
)

// StartToken is the secret for a start link and the time it expires.
type StartToken struct {
	Secret    string
	ExpiresAt time.Time
}

// StoreStartToken issues a single-use token on integrationID for owner. Only its hash is stored.
func (c *Chats) StoreStartToken(ctx context.Context, s *scoped.Scoped, integrationID int64, owner Owner) (StartToken, error) {
	if (owner.ContactID == nil) == (owner.VisitorID == nil) {
		return StartToken{}, errors.New("start token requires exactly one contact or visitor")
	}
	token := credentials.GenerateTokenSecret()
	expires := c.now().Add(TokenTTL)
	err := s.StartToken().Create().
		SetIntegrationID(integrationID).
		SetNillableContactID(owner.ContactID).
		SetNillableVisitorID(owner.VisitorID).
		SetTokenHash(credentials.HashSecret(token)).
		SetExpiresAt(expires).
		Exec(ctx)
	if err != nil {
		return StartToken{}, fmt.Errorf("store start token: %w", err)
	}
	return StartToken{Secret: token, ExpiresAt: expires}, nil
}

// Redemption is what a `/start <token>` carries to Redeem.
type Redemption struct {
	// Destination is the sender's Telegram user id and ChatID the chat the bot answers in.
	Destination string
	ChatID      string
	// Text is the message as sent.
	Text string
	// DedupKey is the update's key (callbackinterpretation.Tx.DedupKey): the events it records derive theirs from it.
	DedupKey string
}

// Redeem reads a message for a `/start <token>`. A token that is unused, unexpired and of this
// Integration is consumed, and the chat is bound to its owner: a new Binding, or the existing one
// moved to the token's owner (the latest owner wins). It records telegram.bound for a Contact that
// gained the chat and telegram.unbound moved for the Contact that lost it, and reports whether the chat
// was bound anew so. Anything else (another message, a bare `/start`, a used, expired or other
// bot's token, a chat that stays with the token's owner) records nothing and reports false: the
// bot never answers. Run it inside a transaction of the bus that s is bound to.
func (c *Chats) Redeem(ctx context.Context, s *scoped.Scoped, integrationID int64, r Redemption) (bool, error) {
	now := c.now()
	token, ok := startToken(r.Text)
	if !ok {
		return false, nil
	}
	own, err := c.UseStartToken(ctx, s, integrationID, token)
	if err != nil || own == nil {
		return false, err
	}
	if own.ContactID != nil {
		// The owner's row is locked first, as every write about a Contact does (contactlock), so
		// an Erasure of it and this bind are ordered.
		if _, err := c.locks.Lock(ctx, s, *own.ContactID); err != nil {
			if ent.IsNotFound(err) {
				return false, nil
			}
			return false, fmt.Errorf("lock contact: %w", err)
		}
	}
	return c.bind(ctx, s, integrationID, now, *own, r)
}

// UseStartToken consumes token on integrationID and returns whom it was issued to. Nil, with
// nothing written, for a token that is used, lapsed, unknown or of another Integration (so of
// another Workspace or Channel too). Single use is one conditional write of the token's row: a
// redelivery or a second sender racing for the token finds it used. Run it inside a transaction.
func (c *Chats) UseStartToken(ctx context.Context, s *scoped.Scoped, integrationID int64, token string) (*Owner, error) {
	now := c.now()
	tok, err := s.StartToken().Query().
		Where(starttoken.TokenHash(credentials.HashSecret(token)), starttoken.IntegrationID(integrationID), starttoken.UsedAtIsNil(), starttoken.ExpiresAtGT(now)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find start token: %w", err)
	}
	err = lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		used, err := s.StartToken().Update().
			Where(starttoken.ID(tok.ID), starttoken.UsedAtIsNil()).
			SetUsedAt(now).
			Save(ctx)
		return used > 0, err
	})
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("use start token: %w", err)
	}
	return &Owner{ContactID: tok.ContactID, VisitorID: tok.VisitorID}, nil
}

// TextedStartToken is the token of a `START <token>` text, which a person sends from a phone
// Channel's prefilled link (ADR 0088): `start` in any case, then one word of what a Start token may
// be.
func TextedStartToken(text string) (string, bool) {
	words := strings.Fields(text)
	if len(words) != 2 || !strings.EqualFold(words[0], "start") || !tokenPattern.MatchString(words[1]) {
		return "", false
	}
	return words[1], true
}

// Owner identifies exactly one Contact or Visitor that holds a Binding or a Start token.
type Owner struct{ ContactID, VisitorID *int64 }

// StartCommand is the command a Telegram user sends to bind a chat, `/start <token>`.
const StartCommand = "/start"

// startToken is the token of a `/start <token>` message: `/start` in any case, optionally addressed
// to a bot (`/start@name`), then one word of what a Start token may be, its case kept.
func startToken(text string) (string, bool) {
	command, rest, found := strings.Cut(strings.TrimSpace(text), " ")
	if !found {
		return "", false
	}
	if name, _, _ := strings.Cut(command, "@"); !strings.EqualFold(name, StartCommand) {
		return "", false
	}
	token := strings.TrimSpace(rest)
	return token, tokenPattern.MatchString(token)
}

// bind gives the chat of r to own: a new Binding, or the chat's Binding on bot moved to it. A
// Binding another redemption wrote since the read is found on the second read, which the insert's
// conflict and the read share the key of.
func (c *Chats) bind(ctx context.Context, s *scoped.Scoped, integrationID int64, now time.Time, own Owner, r Redemption) (bool, error) {
	for range 2 {
		existing, err := bindingOf(ctx, s, integrationID, r.Destination)
		if err != nil {
			return false, err
		}
		if existing != nil {
			return c.rebind(ctx, s, now, own, r, existing)
		}
		created, err := createBinding(ctx, s, integrationID, now, own, r)
		switch {
		case err != nil:
			return false, err
		case created:
			return true, c.bound(ctx, s, integrationID, own.ContactID, r.DedupKey+"/bound")
		}
		// Another redemption bound the chat since the read: read its Binding.
	}
	return false, fmt.Errorf("bind: the Binding of the chat on bot %d was neither written nor found", integrationID)
}

// rebind moves the chat's existing Binding on bot to own, announces what changed hands and reports
// whether it did: a chat that stays with its owner is not bound anew.
func (c *Chats) rebind(ctx context.Context, s *scoped.Scoped, now time.Time, own Owner, r Redemption, existing *ent.Binding) (bool, error) {
	if lo.FromPtr(existing.ContactID) == lo.FromPtr(own.ContactID) && lo.FromPtr(existing.VisitorID) == lo.FromPtr(own.VisitorID) {
		// The chat stays with its owner: nobody gains or loses it, so nothing is announced.
		if lo.FromPtr(existing.ChatID) == r.ChatID {
			return false, nil
		}
		if err := s.Binding().UpdateOneID(existing.ID).SetChatID(r.ChatID).Exec(ctx); err != nil {
			return false, fmt.Errorf("update binding chat: %w", err)
		}
		return false, nil
	}
	move := s.Binding().UpdateOneID(existing.ID).SetChatID(r.ChatID).SetBoundAt(now)
	if own.ContactID != nil {
		move.SetContactID(*own.ContactID).ClearVisitorID()
	} else {
		move.SetVisitorID(*own.VisitorID).ClearContactID()
	}
	if err := move.Exec(ctx); err != nil {
		return false, fmt.Errorf("move binding: %w", err)
	}
	if err := c.unbind(ctx, s, existing.IntegrationID, existing.ContactID, systemevent.TelegramUnboundMoved, r.DedupKey+"/unbound"); err != nil {
		return false, err
	}
	return true, c.bound(ctx, s, existing.IntegrationID, own.ContactID, r.DedupKey+"/bound")
}

// createBinding writes the Binding of the chat; false, with nothing written, when the chat already
// has a Binding on bot.
func createBinding(ctx context.Context, s *scoped.Scoped, integrationID int64, now time.Time, own Owner, r Redemption) (bool, error) {
	c := s.Binding().Create().
		SetIntegrationID(integrationID).
		SetChannel(bindingchannel.Telegram).
		SetDestination(r.Destination).
		SetChatID(r.ChatID).
		SetBoundAt(now).
		SetNillableContactID(own.ContactID).
		SetNillableVisitorID(own.VisitorID)
	_, err := c.OnConflictColumns(binding.FieldWorkspaceID, binding.FieldIntegrationID, binding.FieldDestination).DoNothing().ID(ctx)
	created, err := db.Inserted(err)
	if err != nil {
		return false, fmt.Errorf("create binding: %w", err)
	}
	return created, nil
}

// DestinationsOf are the Telegram user ids Bound to the Contact on any bot of the Workspace, its own
// or through one of its Visitors; the Destinations of its Bindings on another Channel are not
// Telegram users.
func (c *Chats) DestinationsOf(ctx context.Context, s *scoped.Scoped, contactID int64) ([]string, error) {
	ids, err := s.Binding().Query().
		Where(
			binding.ChannelEQ(bindingchannel.Telegram),
			binding.Or(binding.ContactID(contactID), binding.HasVisitorWith(visitor.ContactID(contactID))),
		).
		Unique(true).
		Select(binding.FieldDestination).
		Strings(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the contact's bindings: %w", err)
	}
	return ids, nil
}

// Removal is a chat Remove unbinds: the Destination on the bot, and the key its event is
// deduplicated by.
type Removal struct {
	Destination string
	DedupKey    string
}

// Remove deletes the Binding of the Destination on bot, a chat Telegram says no longer reaches a
// person (a deactivated user, a chat that does not exist), and records telegram.unbound gone for
// the Contact it reached, if it was a Contact's. No Binding is nothing to remove. The removal's
// DedupKey keys the event, so a retried removal records it once. Run it inside a transaction of
// the bus that s is bound to.
func (c *Chats) Remove(ctx context.Context, s *scoped.Scoped, integrationID int64, r Removal) error {
	b, err := bindingOf(ctx, s, integrationID, r.Destination)
	if err != nil || b == nil {
		return err
	}
	if err := s.Binding().DeleteOneID(b.ID).Exec(ctx); err != nil {
		return fmt.Errorf("delete binding: %w", err)
	}
	return c.unbind(ctx, s, integrationID, b.ContactID, systemevent.TelegramUnboundGone, r.DedupKey)
}

// unbind records telegram.unbound of a Contact losing the chat, saying why by via; a Visitor with
// no Contact has none to record it for.
func (c *Chats) unbind(ctx context.Context, s *scoped.Scoped, integrationID int64, contactID *int64, via systemevent.TelegramUnboundVia, dedup string) error {
	person, err := c.person(ctx, s, contactID)
	if err != nil || person == nil {
		return err
	}
	return c.bus.PublishIn(ctx, s, &contactevents.TelegramUnbound{
		WorkspaceID: s.WorkspaceID(), ContactID: person.ID, Email: lo.FromPtr(person.Email).String(),
		IntegrationID: integrationID, Via: via, DedupID: dedup,
	})
}

// bound records telegram.bound of a Contact gaining the chat; a Visitor with no Contact has none to
// record it for.
func (c *Chats) bound(ctx context.Context, s *scoped.Scoped, integrationID int64, contactID *int64, dedup string) error {
	person, err := c.person(ctx, s, contactID)
	if err != nil || person == nil {
		return err
	}
	return c.bus.PublishIn(ctx, s, bindingChange(s, systemevent.TelegramBound, person, integrationID, dedup))
}

// bindingOf is the Binding of destination on the bot integrationID, nil when it has none.
func bindingOf(ctx context.Context, s *scoped.Scoped, integrationID int64, destination string) (*ent.Binding, error) {
	b, err := s.Binding().Query().
		Where(binding.IntegrationID(integrationID), binding.Destination(destination)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find binding: %w", err)
	}
	return b, nil
}

// person is the Contact contactID, referenced to the end of the transaction (contactlock); nil for
// a Binding of no Contact (a Visitor's) or a Contact gone by now.
func (c *Chats) person(ctx context.Context, s *scoped.Scoped, contactID *int64) (*ent.Contact, error) {
	if contactID == nil {
		return nil, nil
	}
	person, err := c.locks.Reference(ctx, s, contact.ID(*contactID))
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read contact: %w", err)
	}
	return person, nil
}

// bindingChange describes a Contact gaining a Binding, whichever role moved it.
func bindingChange(s *scoped.Scoped, action string, person *ent.Contact, integrationID int64, dedup string) *contactevents.BindingChange {
	return &contactevents.BindingChange{
		Action: action, WorkspaceID: s.WorkspaceID(), ContactID: person.ID, Email: lo.FromPtr(person.Email).String(),
		IntegrationID: integrationID, DedupID: dedup,
	}
}

// Message is a message read from a Destination, whatever it says.
type Message struct {
	Destination string
	Text        string
	// DedupKey is the update's key (callbackinterpretation.Tx.DedupKey).
	DedupKey string
}

// Receive records telegram.received for the Contact the message's Destination is Bound to on bot,
// with the text cut by events.ReceivedText. A Destination that is unknown, or Bound to a Visitor,
// records nothing and creates no Contact. Run it inside a transaction of the bus that s is bound
// to.
func (c *Chats) Receive(ctx context.Context, s *scoped.Scoped, integrationID int64, m Message) error {
	b, err := bindingOf(ctx, s, integrationID, m.Destination)
	if err != nil || b == nil {
		return err
	}
	person, err := c.person(ctx, s, b.ContactID)
	if err != nil || person == nil {
		return err
	}
	return c.bus.PublishIn(ctx, s, &contactevents.TelegramReceived{
		WorkspaceID: s.WorkspaceID(), ContactID: person.ID, Email: lo.FromPtr(person.Email).String(), IntegrationID: integrationID,
		Text: events.ReceivedText(m.Text), DedupID: m.DedupKey,
	})
}

// PruneStartTokens deletes the Start tokens that lapsed by the clock or were used, in every
// Workspace, drain.Size rows per DELETE so a large backlog never holds a long lock, and returns how
// many went. A lapsed or used token redeems nothing; the tracker and a merge tag issue a fresh one
// per call, so they would otherwise pile up. The one operation of the package that takes the raw
// client, called by a river job: the tokens belong to no one Workspace's request.
func (c *Chats) PruneStartTokens(ctx context.Context, unscoped *scoped.Unscoped) (int, error) {
	spent := db.Batch(drain.Size, starttoken.Or(starttoken.ExpiresAtLTE(c.now()), starttoken.UsedAtNotNil()))
	n, err := drain.Batches(drain.Size, func() (int, error) {
		return unscoped.StartToken.Delete().Where(spent).Exec(ctx)
	})
	if err != nil {
		return n, fmt.Errorf("prune start tokens: %w", err)
	}
	return n, nil
}
