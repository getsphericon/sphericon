package outboundmessages

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

const (
	outcomeInvalidContent   = "invalid_content"
	outcomeProviderRefused  = "provider_refused"
	outcomeRetriesExhausted = "retries_exhausted"
	outcomeRecipientFailed  = "recipient_failed"
	outcomeAnswerUnknown    = "provider_answer_unknown"
	outcomeLeaseExpired     = "lease_expired"
)

// withinOutcome joins the transaction protecting the decision when the caller
// already holds one. The row and its event always commit together.
func (m *Module) withinOutcome(ctx context.Context, s *ent.Scoped, write func(*ent.Scoped) error) error {
	if _, inTx := s.Underlying(); inTx {
		return write(s)
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return write(ts)
	})
}

// publishOutcome reads the winning row in its write transaction. A concurrent
// Erasure may have cleared the identity since the attempt last read the message.
func (m *Module) publishOutcome(ctx context.Context, s *ent.Scoped, id int64, action, reason, contactEmail string) error {
	msg, err := s.OutboundMessage().Get(ctx, id)
	if err != nil {
		return err
	}
	switch msg.Channel {
	case channels.Email:
		contactEmail = msg.Destination
	case channels.SMS, channels.Telegram:
		if msg.ContactID == nil {
			contactEmail = ""
		}
	}
	outcome := &sendingevents.MessageOutcome{
		Action: action, Reason: reason, ObservedAt: m.now(), Channel: msg.Channel, WorkspaceID: s.WorkspaceID(),
		OutboundMessageID: id, Surface: SurfaceOf(msg.Kind), ContactID: lo.FromPtr(msg.ContactID), Email: contactEmail,
		Destination: msg.Destination, SendingSource: lo.FromPtr(msg.SendingSource), SendingDomain: lo.FromPtr(msg.SendingDomain),
		ProviderMessageID: lo.FromPtr(msg.ProviderMessageID), IntegrationID: lo.FromPtr(msg.IntegrationID),
		BroadcastID: lo.FromPtr(msg.BroadcastID), AutomationID: lo.FromPtr(msg.AutomationID), Captured: msg.Captured,
		AutomationStep: SentStep(msg), EnrollmentID: lo.FromPtr(msg.AutomationRunID),
	}
	if action == systemevent.MessageSent {
		outcome.ObservedAt = lo.FromPtr(msg.SentAt)
	}
	return m.bus.PublishIn(ctx, s, outcome)
}

type outcomeTransition struct {
	state  deliverystate.State
	action string
	reason string
}

func (m *Module) moveToOutcome(ctx context.Context, s *ent.Scoped, msg *ent.OutboundMessage, outcome outcomeTransition, write func(*ent.Scoped, deliverystate.State) error) error {
	return m.withinOutcome(ctx, s, func(ts *ent.Scoped) error {
		if err := write(ts, outcome.state); err != nil {
			return err
		}
		return m.publishOutcome(ctx, ts, msg.ID, outcome.action, outcome.reason, "")
	})
}
