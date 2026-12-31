package callbackinterpretation

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
)

// telegram reads what happens at a bot (ADR 0254, ADR 0077): the messages people send it, the
// buttons they press and their blocking or unblocking it. A `/start <token>` binds the chat to the
// Contact the token was issued for, and any `/start` lifts the sender's opt-out. `/stop`, a STOP
// keyword, the unsubscribe button and a block are the sender's Channel-wide opt-out. Any other
// message from a Destination Bound to a Contact is recorded as telegram.received. The bot never
// answers a message; a button press is only acknowledged.
type telegram struct {
	ignore

	integ    *integrations.Ingest
	messages *outboundmessages.Messages
	chats    *bindings.Chats
}

// InboundMessage reads a pressed button or a written message for what it means.
func (t telegram) InboundMessage(ctx context.Context, tx Tx, m inboundfacts.InboundMessage) error {
	if m.CallbackID != "" {
		return t.pressed(ctx, tx, m)
	}
	bound, err := t.chats.Redeem(ctx, tx.Scoped, tx.Integration.ID, bindings.Redemption{
		Destination: m.Destination, ChatID: m.ChatID, Text: m.Text, DedupKey: tx.DedupKey(m.ID),
	})
	if err != nil {
		return err
	}
	switch command(m.Text) {
	case bindings.StartCommand:
		return t.resume(ctx, tx, resumption{destination: m.Destination, id: m.ID, at: m.OccurredAt, by: startedBy(bound)})
	case "/stop":
		return t.stop(ctx, tx, m, events.UnsubscribedByKeyword, nil)
	}
	if channelstop.IsStopKeyword(m.Text) {
		return t.stop(ctx, tx, m, events.UnsubscribedByKeyword, nil)
	}
	return t.chats.Receive(ctx, tx.Scoped, tx.Integration.ID, bindings.Message{
		Destination: m.Destination, Text: m.Text, DedupKey: tx.DedupKey(m.ID),
	})
}

// pressed reads a button press. The unsubscribe button is the opt-out, attributed to the Broadcast
// or Automation of the message it was pressed on when that resolves to an Outbound message; any
// press is answered once the facts are written, so the person's client stops waiting.
func (t telegram) pressed(ctx context.Context, tx Tx, m inboundfacts.InboundMessage) error {
	if m.Payload == messaging.TelegramUnsubscribePayload {
		msg, err := t.messages.FindTelegramMessage(ctx, tx.Scoped, outboundmessages.FindTelegramMessageInput{
			IntegrationID: tx.Integration.ID, Destination: m.Destination, ProviderMessageID: m.MessageID,
		})
		if err != nil {
			return err
		}
		if err := t.stop(ctx, tx, m, events.UnsubscribedByButton, msg); err != nil {
			return err
		}
	}
	bot, err := t.integ.Bot(ctx, tx.Scoped, tx.Integration)
	if err != nil {
		slog.WarnContext(ctx, "ingest: cannot open the bot to answer a button press", "integration_id", tx.Integration.ID, "err", err)
		return nil
	}
	tx.After(func(ctx context.Context) {
		err := bot.AnswerCallbackQuery(ctx, m.CallbackID)
		if err != nil && !refusedPress(err) {
			slog.WarnContext(ctx, "ingest: answering a button press failed", "integration_id", tx.Integration.ID, "err", err)
		}
	})
	return nil
}

// refusedPress says that Telegram refused the answer to a press: of a press too old to answer, of the bot or for
// the rate of its calls. None is a fault of the application.
func refusedPress(err error) bool {
	_, refused := errors.AsType[*messaging.TelegramError](err)
	return refused || messaging.AccountRefused(err) || errors.Is(err, messaging.ErrBusy)
}

func (telegram) stop(ctx context.Context, tx Tx, m inboundfacts.InboundMessage, via string, msg *ent.OutboundMessage) error {
	seq, err := sequence(m.ID)
	if err != nil {
		return err
	}
	e := &sendingevents.TelegramStopObserved{
		WorkspaceID: tx.Scoped.WorkspaceID(), Destination: m.Destination, IntegrationID: tx.Integration.ID,
		Sequence: seq, Via: via, ObservedAt: occurred(tx, m.OccurredAt), DedupID: tx.DedupKey(m.ID),
	}
	if msg != nil {
		e.ContactID, err = contactlock.New().Referenced(ctx, tx.Scoped, lo.FromPtr(msg.ContactID))
		if err != nil {
			return err
		}
		e.OutboundMessageID = msg.ID
		e.BroadcastID, e.AutomationID = lo.FromPtr(msg.BroadcastID), lo.FromPtr(msg.AutomationID)
		e.TopicID = lo.FromPtr(outboundmessages.SourceTopicID(msg))
	}
	return tx.publish(ctx, e)
}

// ReachabilityChange reads Telegram saying the person blocked the bot (their Channel-wide
// opt-out), unblocked it (which lifts it) or deleted their account (the Binding goes, no opt-out).
func (t telegram) ReachabilityChange(ctx context.Context, tx Tx, c inboundfacts.ReachabilityChange) error {
	switch {
	case c.Reachable:
		return t.resume(ctx, tx, resumption{destination: c.Destination, id: c.ID, at: c.OccurredAt, by: sendingevents.ResumedByUnblock})
	case c.Reason == inboundfacts.Deactivated:
		return t.chats.Remove(ctx, tx.Scoped, tx.Integration.ID, bindings.Removal{Destination: c.Destination, DedupKey: tx.DedupKey(c.ID)})
	default:
		seq, err := sequence(c.ID)
		if err != nil {
			return err
		}
		return tx.publish(ctx, &sendingevents.TelegramStopObserved{
			WorkspaceID: tx.Scoped.WorkspaceID(),
			Destination: c.Destination, IntegrationID: tx.Integration.ID, Sequence: seq, Via: events.UnsubscribedByBlock,
			ObservedAt: occurred(tx, c.OccurredAt), DedupID: tx.DedupKey(c.ID),
		})
	}
}

// sequence is the bot's update_id an update's id is (the adapter's id): it orders two observations
// of one bot (ADR 0154). An id that is no update_id is refused, as a fact the adapter made wrong.
func sequence(id string) (int64, error) {
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("ingest: the telegram update id %q is not an update_id", id)
	}
	return n, nil
}

// occurred is when an observation occurred: the provider's time where it gives one, else when it
// was received. A time after the receipt is the provider's clock or the adapter gone wrong, and is
// read as the receipt: no observation is ordered after what really happened later.
func occurred(tx Tx, provider time.Time) time.Time {
	if provider.IsZero() || provider.After(tx.Now) {
		return tx.Now
	}
	return provider
}

// command is the lower-cased name of the command text starts with, without the argument or a bot's
// name (`/Start@name token` is `/start`), "" when text is no command.
func command(text string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(text), " ")
	name, _, _ := strings.Cut(strings.ToLower(first), "@")
	if !strings.HasPrefix(name, "/") {
		return ""
	}
	return name
}

// resumption is a person asking a bot to send again, by a `/start`, which may have bound their
// chat anew, or an unblock. id is the update's.
type resumption struct {
	destination, id string
	at              time.Time
	by              sendingevents.TelegramResumption
}

// startedBy is how a `/start` asked: by binding the chat anew when it did, else by the command
// alone.
func startedBy(bound bool) sendingevents.TelegramResumption {
	if bound {
		return sendingevents.ResumedByBinding
	}
	return sendingevents.ResumedByStart
}

func (telegram) resume(ctx context.Context, tx Tx, r resumption) error {
	seq, err := sequence(r.id)
	if err != nil {
		return err
	}
	return tx.publish(ctx, &sendingevents.TelegramResumeObserved{
		WorkspaceID: tx.Scoped.WorkspaceID(), Destination: r.destination, IntegrationID: tx.Integration.ID,
		Sequence: seq, By: r.by, DedupID: tx.DedupKey(r.id), ObservedAt: occurred(tx, r.at),
	})
}
