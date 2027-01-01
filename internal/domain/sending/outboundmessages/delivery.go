package outboundmessages

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/optional"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// EmailCallbackReference identifies the Integration, recipient and optional provider message id
// from an email delivery notice.
type EmailCallbackReference struct {
	IntegrationID int64
	Address       emailaddress.Address
	MessageID     string
}

// FindEmailMessages are the Outbound messages the Delivery notices of one Integration name by the
// provider's message id (ADR 0053), read together: a callback reports thousands. A reference with
// no message has no entry: its notice then stays at the level of the address. Several messages with
// the same id (a provider that reuses ids) resolve to the newest.
func (m *Messages) FindEmailMessages(ctx context.Context, s *scoped.Scoped, integrationID int64, refs []EmailCallbackReference) (map[EmailCallbackReference]*ent.OutboundMessage, error) {
	named := lo.Filter(refs, func(ref EmailCallbackReference, _ int) bool { return ref.MessageID != "" })
	found := map[EmailCallbackReference]*ent.OutboundMessage{}
	if len(named) == 0 {
		return found, nil
	}
	rows, err := s.OutboundMessage().Query().
		Where(
			outboundmessage.ProviderMessageIDIn(lo.Uniq(lo.Map(named, func(ref EmailCallbackReference, _ int) string { return ref.MessageID }))...),
			outboundmessage.ChannelEQ(channels.Email), outboundmessage.IntegrationID(integrationID),
			outboundmessage.DestinationIn(lo.Uniq(lo.Map(named, func(ref EmailCallbackReference, _ int) string { return ref.Address.String() }))...),
		).
		Order(outboundmessage.ByID()).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("find messages by provider id: %w", err)
	}
	// The newest is written last.
	byIDAndDestination := map[[2]string]*ent.OutboundMessage{}
	for _, row := range rows {
		byIDAndDestination[[2]string{lo.FromPtr(row.ProviderMessageID), row.Destination}] = row
	}
	for _, ref := range named {
		if row := byIDAndDestination[[2]string{ref.MessageID, ref.Address.String()}]; row != nil {
			found[ref] = row
		}
	}
	return found, nil
}

// FindTelegramMessage is the Outbound message a Telegram button press was made on, nil when none
// resolves. A Telegram message id is only unique within its chat, so the press is matched by the
// bot it came to, the user who pressed it (the Destination recorded as the first Binding the
// message was accepted for) and the message id. A message that went to several chats of one
// Contact is found through the first of them only; a press in another does not resolve and is
// not attributed, but is still the opt-out.
func (m *Messages) FindTelegramMessage(ctx context.Context, s *scoped.Scoped, in FindTelegramMessageInput) (*ent.OutboundMessage, error) {
	if in.ProviderMessageID == "" {
		return nil, nil
	}
	return newestMessage(ctx, s.OutboundMessage().Query().
		Where(
			outboundmessage.ChannelEQ(channels.Telegram),
			outboundmessage.IntegrationID(in.IntegrationID),
			outboundmessage.Destination(in.Destination),
			outboundmessage.ProviderMessageID(in.ProviderMessageID),
		),
		"find telegram message")
}

// FindTelegramMessageInput names a Telegram message a button press was made on: the Integration
// (the bot) the press came to, the user who pressed it and the message id in that user's chat.
type FindTelegramMessageInput struct {
	IntegrationID     int64
	Destination       string
	ProviderMessageID string
}

// FindPhoneMessageInput names a message of a phone Channel by the Integration it was sent through and
// the provider's id of it.
type FindPhoneMessageInput struct {
	Channel           channels.Channel
	IntegrationID     int64
	ProviderMessageID string
}

// FindPhoneMessage is the Outbound message a delivery report of a phone Channel (SMS, WhatsApp)
// names, nil when none resolves: the message with the provider's id sent through the Integration
// the report came to. The id is unique only per provider account, so a report never reaches a
// message of another Integration.
func (m *Messages) FindPhoneMessage(ctx context.Context, s *scoped.Scoped, in FindPhoneMessageInput) (*ent.OutboundMessage, error) {
	if in.ProviderMessageID == "" {
		return nil, nil
	}
	return newestMessage(ctx, phoneMessages(s, in).ForUpdate(), "find phone message")
}

// FindPhoneMessageDestination reads the Destination of the matched Outbound message before the
// Ingest transaction takes its destination locks. Reports can omit the Destination.
func (m *Messages) FindPhoneMessageDestination(ctx context.Context, s *scoped.Scoped, in FindPhoneMessageInput) (string, error) {
	if in.ProviderMessageID == "" {
		return "", nil
	}
	msg, err := newestMessage(ctx, phoneMessages(s, in), "find phone message destination")
	if err != nil || msg == nil {
		return "", err
	}
	return msg.Destination, nil
}

func phoneMessages(s *scoped.Scoped, in FindPhoneMessageInput) *ent.OutboundMessageQuery {
	return s.OutboundMessage().Query().Where(outboundmessage.ChannelEQ(in.Channel),
		outboundmessage.IntegrationID(in.IntegrationID), outboundmessage.ProviderMessageID(in.ProviderMessageID))
}

// StampRead stamps when the message id was read, keeping the earliest report, and answers whether
// this was the first. A message reported undelivered is never read.
func (m *Messages) StampRead(ctx context.Context, s *scoped.Scoped, id int64, at time.Time) (bool, error) {
	sent := []predicate.OutboundMessage{
		outboundmessage.ID(id), outboundmessage.DeliveryStateIn(deliverystate.Sent, deliverystate.Unconfirmed),
		outboundmessage.UndeliveredAtIsNil(),
	}
	n, err := s.OutboundMessage().Update().Where(append(sent, outboundmessage.ReadAtIsNil())...).SetReadAt(at).Save(ctx)
	if err != nil {
		return false, fmt.Errorf("stamp message %d read: %w", id, err)
	}
	if n == 1 {
		return true, nil
	}
	_, err = s.OutboundMessage().Update().Where(append(sent, outboundmessage.ReadAtGT(at))...).SetReadAt(at).Save(ctx)
	if err != nil {
		return false, fmt.Errorf("keep the earliest read of message %d: %w", id, err)
	}
	return false, nil
}

// newestMessage is the newest Outbound message q matches, nil for none: a provider that reuses
// its ids resolves to the latest message that carries one.
func newestMessage(ctx context.Context, q *ent.OutboundMessageQuery, what string) (*ent.OutboundMessage, error) {
	msg, err := q.Order(outboundmessage.ByID(sql.OrderDesc())).First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	return msg, nil
}

// Origin is the Broadcast or the Automation an Outbound message came from, and the Integration it
// went out through, 0 for none.
type Origin struct {
	Found         bool
	BroadcastID   int64
	AutomationID  int64
	IntegrationID int64
}

// FindOrigin is the Origin of the Outbound message id, the zero Origin when the message is not the
// scope's: an SMS unsubscribe link carries only the message, since its source is everything (ADR
// 0077).
func (m *Messages) FindOrigin(ctx context.Context, s *scoped.Scoped, id int64) (Origin, error) {
	msg, err := s.OutboundMessage().Query().Where(outboundmessage.ID(id)).
		Select(outboundmessage.FieldBroadcastID, outboundmessage.FieldAutomationID, outboundmessage.FieldIntegrationID).
		Only(ctx)
	if ent.IsNotFound(err) {
		return Origin{}, nil
	}
	if err != nil {
		return Origin{}, fmt.Errorf("find the message's origin: %w", err)
	}
	return Origin{
		Found:       true,
		BroadcastID: lo.FromPtr(msg.BroadcastID), AutomationID: lo.FromPtr(msg.AutomationID), IntegrationID: lo.FromPtr(msg.IntegrationID),
	}, nil
}

// StampFinal sets a message's final delivery state, delivered or undelivered (ADR 0079). Only a
// message the provider accepted or may have accepted takes one. The first final
// report stamps it. Subsequent reports return lifecycle.ErrInvalidTransition but can move the
// same result's timestamp earlier. An undelivered
// stamp keeps the provider's error code, nil when it gave none.
//
// The final report is one latch over the pair (ADR 0109): the write that sets either moment
// matches only while both are null.
func (m *Messages) StampFinal(ctx context.Context, s *scoped.Scoped, id int64, in StampFinalInput) error {
	result, code, at := in.Result, in.Code, in.At
	switch result {
	case ResultDelivered, ResultUndelivered:
	case ResultBounced, ResultComplained:
		return fmt.Errorf("%s is no final delivery state", result)
	default:
		return fmt.Errorf("unknown delivery result %q", result)
	}
	if err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		u := s.OutboundMessage().Update().
			Where(
				outboundmessage.ID(id), outboundmessage.DeliveryStateIn(deliverystate.Sent, deliverystate.Unconfirmed),
				outboundmessage.DeliveredAtIsNil(), outboundmessage.UndeliveredAtIsNil(),
			)
		if result == ResultDelivered {
			u.SetDeliveredAt(at)
		} else {
			u.SetUndeliveredAt(at)
			optional.Set(lo.EmptyableToPtr(code), u.SetUndeliveredCode)
			if in.ContentRefused {
				u.Where(outboundmessage.ContentRefusedAtIsNil()).SetContentRefusedAt(at)
			}
		}
		n, err := u.Save(ctx)
		if err != nil || n == 1 {
			return n == 1, err
		}
		// A late report can refine the time of the same result. It did not
		// win the latch and must not publish a second reaction.
		earlier := s.OutboundMessage().Update().Where(outboundmessage.ID(id))
		if result == ResultDelivered {
			earlier.Where(outboundmessage.DeliveredAtGT(at)).SetDeliveredAt(at)
		} else {
			earlier.Where(outboundmessage.UndeliveredAtGT(at)).SetUndeliveredAt(at)
		}
		if _, err := earlier.Save(ctx); err != nil {
			return false, fmt.Errorf("keep earliest final delivery of message %d: %w", id, err)
		}
		return false, nil
	}); err != nil {
		return fmt.Errorf("stamp message %d %s: %w", id, result, err)
	}
	return nil
}

// StampFinalInput is a message's final delivery report: its Result (delivered or undelivered),
// the provider's error Code of an undelivered one, "" when it gave none, and the moment At it was
// received. ContentRefused records the provider's normalized verdict on an undelivered SMS.
type StampFinalInput struct {
	Result         DeliveryResult
	Code           string
	At             time.Time
	ContentRefused bool
}

// DeliveryResult is one of the stamps of a message's delivery result.
type DeliveryResult string

const (
	ResultDelivered   DeliveryResult = "delivered"
	ResultUndelivered DeliveryResult = "undelivered"
	ResultBounced     DeliveryResult = "bounced"
	ResultComplained  DeliveryResult = "complained"
)

// stampDelivery retains the earliest observed email result of each kind (ADR 0113), so
// reversed consumer order and retries cannot change the report's meaning. SMS's mutually
// exclusive final result still goes through StampFinal synchronously.
func stampDelivery(ctx context.Context, s *scoped.Scoped, id int64, result DeliveryResult, at time.Time) error {
	var column stampColumn
	switch result {
	case ResultDelivered:
		column = deliveredAt
	case ResultBounced:
		column = bouncedAt
	case ResultComplained:
		column = complainedAt
	default:
		return fmt.Errorf("unknown delivery result %q", result)
	}
	if err := stampEarliest(ctx, s, id, at, column); err != nil {
		return fmt.Errorf("stamp message %d %s: %w", id, result, err)
	}
	return nil
}

// stampHardBounce keeps the earliest hard bounce of a message (ADR 0269), as stampDelivery keeps
// each result: bounced_at counts a bounce of any kind, and a Broadcast's hold reads this one.
func stampHardBounce(ctx context.Context, s *scoped.Scoped, id int64, at time.Time) error {
	if err := stampEarliest(ctx, s, id, at, hardBouncedAt); err != nil {
		return fmt.Errorf("stamp message %d hard bounce: %w", id, err)
	}
	return nil
}

// sentWindow selects a message delivered to one Destination in an inclusive time window.
type sentWindow struct {
	ID           int64
	Channel      channels.Channel
	Destination  string
	Since, Until time.Time
}

// sentBetween reports whether the scoped message was sent to the Destination in the given window.
func sentBetween(ctx context.Context, s *scoped.Scoped, window sentWindow) (bool, error) {
	sent, err := s.OutboundMessage().Query().Where(
		outboundmessage.ID(window.ID), outboundmessage.ChannelEQ(window.Channel), outboundmessage.DestinationEQ(window.Destination),
		outboundmessage.SentAtGTE(window.Since), outboundmessage.SentAtLTE(window.Until),
	).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("check when the message was sent: %w", err)
	}
	return sent, nil
}
