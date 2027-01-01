package outboundmessages

import (
	"context"
	"errors"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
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
func (m *Module) withinOutcome(ctx context.Context, s *scoped.Scoped, write func(*scoped.Scoped) error) error {
	if db.IsInTx(s) {
		return write(s)
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return write(ts)
	})
}

// publishOutcome reads the winning row in its write transaction. A concurrent
// Erasure may have cleared the identity since the attempt last read the message.
func (m *Module) publishOutcome(ctx context.Context, s *scoped.Scoped, id int64, action, reason, contactEmail string) error {
	msg, err := s.OutboundMessage().Get(ctx, id)
	if err != nil {
		return err
	}
	switch msg.Channel {
	case channels.Email:
		contactEmail = msg.Destination
	case channels.SMS, channels.WhatsApp, channels.Telegram:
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

// outcomeTransition is the final state a claim moves to, and the Event that says so.
type outcomeTransition struct {
	state  deliverystate.State
	action string
	reason string
}

// moveToOutcome moves msg to outcome under fence, set writing the move's other columns, and
// publishes the outcome's Event in the same transaction. A lost fence is ErrInProgress.
func (m *Module) moveToOutcome(ctx context.Context, s *scoped.Scoped, msg *ent.OutboundMessage, outcome outcomeTransition, fence []predicate.OutboundMessage, set func(*scoped.OutboundMessageScopedUpdate)) error {
	return m.withinOutcome(ctx, s, func(ts *scoped.Scoped) error {
		err := move(ctx, ts, msg, fence, outcome.state, set)
		if errors.Is(err, lifecycle.ErrInvalidTransition) {
			return ErrInProgress // the fence no longer holds: the claim moved under us
		}
		if err != nil {
			return err
		}
		return m.publishOutcome(ctx, ts, msg.ID, outcome.action, outcome.reason, "")
	})
}
