package callbackinterpretation

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/deliverynotice"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// email reads Delivery notices; email has no Inbound messages or Reachability changes.
type email struct {
	ignore

	out *outboundmessages.Module
}

// NoticeLockKeys locks the address the notice names.
func (email) NoticeLockKeys(_ context.Context, s *ent.Scoped, _ int64, n *inboundfacts.DeliveryNotice) ([]int64, error) {
	return []int64{suppressions.DestinationLockKey(s, channels.Email, n.Destination)}, nil
}

// DeliveryNotice publishes the notice as an email delivery Event, linked to the Contact with
// the address and to the Outbound message the provider's message id names, and stamps that
// message's delivery result. A redelivery of the same provider event dedupes downstream on its
// DedupID (the provider's event id plus the Destination), and a stamp is set only while it is
// empty, so it never changes. The Suppressions subscriber decides whether the notice suppresses.
func (e email) DeliveryNotice(ctx context.Context, tx Tx, n inboundfacts.DeliveryNotice) error {
	parsed, err := emailaddress.Parse(n.Destination)
	if err != nil {
		return nil //nolint:nilerr // a notice for what is no address has no Contact and nothing to suppress
	}
	address := parsed.String()
	var contactID int64
	c, err := contactlock.New().Reference(ctx, tx.Scoped, contact.EmailEQ(parsed))
	switch {
	case err == nil:
		contactID = c.ID
	case ent.IsNotFound(err):
		// An address that is no Contact is suppressed anyway, with no Contact link.
	default:
		return fmt.Errorf("lookup contact %q: %w", address, err)
	}
	ev := &sendingevents.MessageDelivery{
		ObservedAt:        tx.Now,
		Action:            deliverynotice.Action(n.Kind),
		WorkspaceID:       tx.Scoped.WorkspaceID(),
		ContactID:         contactID,
		Email:             address,
		Provider:          string(tx.Provider),
		SendingDomain:     n.SendingDomain,
		Reason:            n.Reason,
		ProviderMessageID: n.MessageID,
		DedupID:           tx.DedupKey(n.ID) + "/" + events.RecipientKey(address),
	}
	if n.Kind == inboundfacts.Delivery {
		ev.IntegrationID = tx.Integration.ID
		ev.Reason = ""
	}
	if n.Kind == inboundfacts.Delivery || n.Kind == inboundfacts.Complaint {
		// Kept on the Event, so a later change of the Inbound adapter changes no past figure (ADR 0232).
		ev.InComplaintRate = tx.reporting.InComplaintRate()
	}
	if n.Kind == inboundfacts.Bounce {
		ev.StatusCode = n.BounceStatusCode()
		ev.BounceKind = deliverynotice.BounceKind(n.Hard, ev.StatusCode)
	}
	if n.TestSend {
		ev.Surface = messagesurface.Test
		return tx.Pub.Publish(ctx, ev)
	}
	ref := outboundmessages.EmailCallbackReference{IntegrationID: tx.Integration.ID, Address: parsed, MessageID: n.MessageID}
	msg, err := e.out.FindEmailMessage(ctx, tx.Scoped, ref)
	if err != nil {
		return err
	}
	runEligible := true
	if msg == nil {
		match, err := e.out.MatchTestSend(ctx, tx.Scoped, ref)
		if err != nil {
			return err
		}
		runEligible = match == outboundmessages.NoTestSend
		if match == outboundmessages.ConfirmedTestSend {
			ev.Surface = messagesurface.Test
			return tx.Pub.Publish(ctx, ev)
		}
	}
	if msg != nil {
		ev.OutboundMessageID = msg.ID
		if n.Kind == inboundfacts.Delivery {
			ev.AutomationStep, ev.EnrollmentID = outboundmessages.SentStep(msg), lo.FromPtr(msg.AutomationRunID)
		}
		ev.Surface = outboundmessages.SurfaceOf(msg.Kind)
		ev.AutomationID = lo.FromPtr(msg.AutomationID)
		ev.BroadcastID = lo.FromPtr(msg.BroadcastID)
		ev.SendingSource = lo.FromPtr(msg.SendingSource)
		if ev.SendingDomain == "" {
			ev.SendingDomain = lo.FromPtr(msg.SendingDomain)
		}
		if ev.ContactID == 0 {
			ev.ContactID, err = contactlock.New().Referenced(ctx, tx.Scoped, lo.FromPtr(msg.ContactID))
			if err != nil {
				return fmt.Errorf("reference the message's contact: %w", err)
			}
		}
	}
	// A delivery wins a timestamp tie with a bounce. A notice without a linked sent
	// timestamp is ordered by the hook's clock.
	if runEligible && (n.Kind == inboundfacts.Delivery ||
		(n.Kind == inboundfacts.Bounce && ev.BounceKind == systemevent.BounceKindSoft && tx.reporting.Deliveries && deliverynotice.RecipientStatus(ev.StatusCode))) {
		ev.EmailRunAt = tx.Now
		if msg != nil && msg.SentAt != nil {
			ev.EmailRunAt = *msg.SentAt
		}
	}
	return tx.Pub.Publish(ctx, ev)
}
