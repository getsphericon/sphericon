// Package callbackinterpretation is the Callback interpretation (GLOSSARY), behind the Ingest
// hook: it reads the facts an Inbound adapter parsed from an Integration's callbacks for what they
// mean (ADR 0254): the adapter parses, the core interprets. Each Channel has one Interpreter, picked by the
// Integration's Channel in interpreterFor, the one place a Channel plugs in; the facts are written
// in one transaction before the Ingest hook answers 2xx (ADR 0037). It is a domain module of the
// sending context without a table (ADR 0112): the Outbound messages it stamps and the Bindings it
// changes go through their modules (outboundmessages, bindings), and the rest is published as
// System events on the bus (a delivery, a stop or a start observed in the Channel, a received
// message, a number that reaches no handset), whose consumers write what follows from them; a
// notice that came before its message is queued as a job to be read again (LateNoticeArgs).
package callbackinterpretation

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Interpreter reads the facts of one Channel for what they mean there: a Delivery notice
// stamps and suppresses on email, a `/start <token>` binds a Telegram chat. Every call runs in
// the request's one transaction (Tx), so whatever it writes, and every System event it
// publishes, commits together or not at all.
type Interpreter interface {
	// NoticeLockKeys are the Destination locks the transaction takes for n, read through s before
	// it opens. It sets on n a Destination the callback did not name.
	NoticeLockKeys(ctx context.Context, s *ent.Scoped, integrationID int64, n *inboundfacts.DeliveryNotice) ([]int64, error)
	DeliveryNotice(ctx context.Context, tx Tx, n inboundfacts.DeliveryNotice) error
	InboundMessage(ctx context.Context, tx Tx, m inboundfacts.InboundMessage) error
	ReachabilityChange(ctx context.Context, tx Tx, c inboundfacts.ReachabilityChange) error
}

// ignore is the Interpreter that records nothing. A Channel's Interpreter embeds it and
// implements only the facts it reads; a Channel that reads none is ignore itself.
type ignore struct{}

// NoticeLockKeys takes no lock.
func (ignore) NoticeLockKeys(context.Context, *ent.Scoped, int64, *inboundfacts.DeliveryNotice) ([]int64, error) {
	return nil, nil
}

// DeliveryNotice records nothing.
func (ignore) DeliveryNotice(context.Context, Tx, inboundfacts.DeliveryNotice) error { return nil }

// InboundMessage records nothing.
func (ignore) InboundMessage(context.Context, Tx, inboundfacts.InboundMessage) error { return nil }

// ReachabilityChange records nothing.
func (ignore) ReachabilityChange(context.Context, Tx, inboundfacts.ReachabilityChange) error {
	return nil
}

// Tx is what one request's facts are interpreted with: the transaction, the Integration the
// callback came to, the Inbound adapter that parsed it, and the hook's clock.
type Tx struct {
	// Scoped is the Integration's Workspace, inside the transaction.
	Scoped *ent.Scoped
	// Pub publishes System events in the transaction.
	Pub         events.Publisher
	Integration *ent.Integration
	// Adapter is the Inbound adapter that parsed the request.
	Adapter inboundadapter.Adapter
	// Provider is the Provider the Integration sends through, which an email delivery Event names.
	Provider providers.ID
	// reporting is what the Integration's source reports, read from its adapter and
	// settings when the notice arrives (ADR 0232).
	reporting inbound.Reporting
	Now       time.Time

	after *[]func(context.Context)
	// queue queues a job in the transaction: a notice deferred until its message is committed.
	queue events.Enqueuer
	// attempt is how many times the facts were read before: 0 at the hook, n for a deferred
	// notice's nth reading again.
	attempt int
}

// After queues work for after the request's transaction commits, before the hook answers: a
// provider's acknowledgement (Telegram's answerCallbackQuery) that must not happen for facts that
// were rolled back. It is best effort: it cannot fail the request, which is already recorded, so
// it logs its own errors.
func (tx Tx) After(f func(context.Context)) { *tx.after = append(*tx.after, f) }

// DedupKey is the key a fact's writes deduplicate on: the provider's event id, which is unique
// only per provider account, prefixed with the Channel and the Integration (on Telegram
// `telegram:<integration id>:<update_id>`, since an update_id is per bot).
func (tx Tx) DedupKey(eventID string) string {
	if eventID == "" {
		return ""
	}
	return fmt.Sprintf("%s:%d:%s", tx.Integration.Channel, tx.Integration.ID, eventID)
}

// answerTimeout bounds one acknowledgement to a provider after the commit.
const answerTimeout = 5 * time.Second

// Module interprets the facts of an Ingest hook request.
type Module struct {
	bus *events.Bus
	// integ is what the hook reads of an Integration besides its row: its Inbound adapter's settings,
	// its hook URL, the confirmation of a subscription its provider asks for, and the bot
	// of a Telegram Integration.
	integ *integrations.Ingest
	// out finds the Outbound message a notice or a press names and stamps its delivery result.
	out *outboundmessages.Module
	// chats binds, reads and unbinds the chats of a Telegram bot.
	chats *bindings.Chats
	now   func() time.Time
}

// New builds the interpretation of Ingest facts over the event bus, Integrations, Outbound send,
// Telegram chats and the Instance clock.
func New(bus *events.Bus, integ *integrations.Ingest, out *outboundmessages.Module, chats *bindings.Chats, now func() time.Time) *Module {
	return &Module{
		bus: bus, integ: integ, out: out,
		chats: chats, now: now,
	}
}

// InterpretInput is one Ingest hook request: the Integration the callback came to, the Inbound
// adapter that parsed it and the facts it read.
type InterpretInput struct {
	Integration *ent.Integration
	Adapter     inboundadapter.Adapter
	// Provider is the Provider the Integration sends through.
	Provider providers.ID
	Result   inboundfacts.Result
	// Body is the request as it came, which a Result with a SignedNonce is held to.
	Body []byte
}

// interpreterFor is the Interpreter of a Channel. A new Channel value fails the exhaustive
// lint here until its Channel is given one: its own, or ignore while it reads nothing.
func (m *Module) interpreterFor(ch channels.Channel) Interpreter {
	switch ch {
	case channels.Email:
		return email{out: m.out}
	case channels.Telegram:
		return telegram{integ: m.integ, out: m.out, chats: m.chats}
	case channels.SMS:
		return sms{out: m.out}
	}
	return ignore{}
}

// Interpret writes what the facts of one request mean on the Integration's Channel, in one
// transaction of s's Workspace. A Delivery notice or an Inbound message that names another
// Channel than the Integration's (an Integration serves one Channel, ADR 0074) is the adapter's
// mistake: it is dropped and logged, so the rest of the request still counts and the provider
// does not redeliver it forever.
func (m *Module) Interpret(ctx context.Context, s *ent.Scoped, in InterpretInput) error {
	return m.interpret(ctx, s, in, m.now(), 0)
}

// interpret is Interpret for the facts read for the attempt-th time before (InterpretLate).
func (m *Module) interpret(ctx context.Context, s *ent.Scoped, in InterpretInput, now time.Time, attempt int) error {
	row, adapter, res := in.Integration, in.Adapter, in.Result
	// A signature that came with nothing to record is used up as well.
	if res.Empty() && res.SignedNonce == "" {
		return nil
	}
	interp := m.interpreterFor(row.Channel)
	// The facts of another Channel than the Integration's are dropped before any lock is read.
	var notices []inboundfacts.DeliveryNotice
	for i := range res.Notices {
		n := &res.Notices[i]
		if n.Channel != inboundfacts.ChannelOf(row.Channel) {
			slog.WarnContext(ctx, "ingest: a Delivery notice of another Channel than its Integration's is dropped",
				"integration_id", row.ID, "adapter", adapter, "channel", n.Channel, "event_id", n.ID)
			continue
		}
		notices = append(notices, *n)
	}
	var messages []inboundfacts.InboundMessage
	for i := range res.InboundMessages {
		msg := &res.InboundMessages[i]
		if string(msg.Channel) != string(row.Channel) {
			slog.WarnContext(ctx, "ingest: an Inbound message of another Channel than its Integration's is dropped",
				"integration_id", row.ID, "adapter", adapter, "channel", msg.Channel, "event_id", msg.ID)
			continue
		}
		messages = append(messages, *msg)
	}
	var after []func(context.Context)
	var keys []int64
	for i := range notices {
		noticeKeys, err := interp.NoticeLockKeys(ctx, s, row.ID, &notices[i])
		if err != nil {
			return err
		}
		keys = append(keys, noticeKeys...)
	}
	reporting, err := m.reportingOf(row, adapter)
	if err != nil {
		return err
	}
	err = m.bus.WithinDestinationLockEnqueueTx(ctx, s, keys, func(l *ent.DestinationLocked, pub events.Publisher, q events.Enqueuer) error {
		ts := l.Scope()
		if err := m.holdToBody(ctx, ts, in); err != nil {
			return err
		}
		after = after[:0]
		tx := Tx{Scoped: ts, Pub: pub, Integration: row, Adapter: adapter, Provider: in.Provider, reporting: reporting, Now: now, after: &after, queue: q, attempt: attempt}
		for i := range notices {
			if err := interp.DeliveryNotice(ctx, tx, notices[i]); err != nil {
				return err
			}
		}
		for i := range messages {
			if err := interp.InboundMessage(ctx, tx, messages[i]); err != nil {
				return err
			}
		}
		for _, c := range res.ReachabilityChanges {
			if err := interp.ReachabilityChange(ctx, tx, c); err != nil {
				return err
			}
		}
		if len(notices) > 0 && attempt == 0 && adapter != "" {
			return m.integ.RecordDeliveryNotice(ctx, ts, row.ID, now)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, f := range after {
		answerCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), answerTimeout)
		f(answerCtx)
		cancel()
	}
	return nil
}

// holdToBody takes a signature that leaves the body out for the first body it came with. The same body
// again is the provider's retry; another body is a forgery made with a signature someone saw, and is
// not authentic. The receipts live and roll back with the facts, so a request that failed is not held.
func (m *Module) holdToBody(ctx context.Context, s *ent.Scoped, in InterpretInput) error {
	if in.Result.SignedNonce == "" {
		return nil
	}
	signature := fmt.Sprintf("%d:%s", in.Integration.ID, in.Result.SignedNonce)
	first, err := m.bus.ClaimReceiptIn(ctx, s, "callback.signature", signature)
	if err != nil {
		return err
	}
	unseen, err := m.bus.ClaimReceiptIn(ctx, s, "callback.signed_body", fmt.Sprintf("%s:%x", signature, sha256.Sum256(in.Body)))
	if err != nil {
		return err
	}
	if !first && unseen {
		return inboundfacts.ErrUnauthentic
	}
	return nil
}

// reportingOf is what the source behind the Integration reports (ADR 0232): its Inbound adapter's
// answer for its settings, as long as the Integration still reads with the adapter the notice came
// through.
func (m *Module) reportingOf(row *ent.Integration, adapter inboundadapter.Adapter) (inbound.Reporting, error) {
	if adapter == "" || row.InboundAdapter == nil || adapter != *row.InboundAdapter {
		return inbound.Reporting{}, nil
	}
	return m.integ.InboundReporting(row)
}
