package callbackinterpretation

import (
	"context"
	"fmt"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// email reads Delivery notices; email has no Inbound messages or Reachability changes.
type email struct {
	ignore

	out *outboundmessages.Module
}

// DeliveryNotice publishes the notice as an email delivery Event, linked to the Contact with
// the address and to the Outbound message the provider's message id names, and stamps that
// message's delivery result. A redelivery of the same provider event dedupes downstream on its
// DedupID (the provider's event id plus the Destination), and a stamp is set only while it is
// empty, so it never changes. The Suppressions subscriber decides whether the notice suppresses.
func (e email) DeliveryNotice(ctx context.Context, tx Tx, n inbound.DeliveryNotice) error {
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
		Action:            actionOf(n.Kind),
		WorkspaceID:       tx.Scoped.WorkspaceID(),
		ContactID:         contactID,
		Email:             address,
		Provider:          string(tx.Adapter),
		SendingDomain:     n.SendingDomain,
		Reason:            n.Reason,
		ProviderMessageID: n.MessageID,
		DedupID:           tx.DedupKey(n.ID) + "/" + address,
	}
	if n.Kind == inbound.Delivery {
		ev.IntegrationID = tx.Integration.ID
		ev.Reason = ""
	}
	if n.Kind == inbound.Delivery || n.Kind == inbound.Complaint {
		// Kept on the Event, so a later change of the Inbound adapter changes no past figure (ADR 0232).
		ev.InComplaintRate = tx.reporting.InComplaintRate()
	}
	if n.Kind == inbound.Bounce {
		ev.StatusCode = n.BounceStatusCode()
		ev.BounceKind = bounceKind(n.Hard, ev.StatusCode)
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
		if n.Kind == inbound.Delivery {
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
	if runEligible && (n.Kind == inbound.Delivery ||
		(n.Kind == inbound.Bounce && ev.BounceKind == systemevent.BounceKindSoft && tx.reporting.Deliveries && recipientStatus(ev.StatusCode))) {
		ev.EmailRunAt = tx.Now
		if msg != nil && msg.SentAt != nil {
			ev.EmailRunAt = *msg.SentAt
		}
	}
	return tx.Pub.Publish(ctx, ev)
}

// bounceKind is the kind of a bounce, decided once for every Inbound adapter (ADR 0267): a code
// that says the receiving side refused the sender or the message, not the address, makes it a
// Sender rejection whatever its class digit and whatever the adapter's verdict; any other code, and
// no code, keeps the adapter's hard or soft.
func bounceKind(hard bool, code string) systemevent.BounceKind {
	if senderStatus(code) {
		return systemevent.BounceKindSender
	}
	if hard {
		return systemevent.BounceKindHard
	}
	return systemevent.BounceKindSoft
}

// statusParts splits an RFC 3463 code, class.subject.detail, into its subject and detail; ok is
// false for a text that is no code of three parts.
func statusParts(code string) (subject, detail string, ok bool) {
	_, rest, _ := strings.Cut(code, ".")
	return strings.Cut(rest, ".")
}

// senderStatus recognizes the codes of a Sender rejection: subject 7 (security and policy), subject 6
// (content), and x.3.4 and x.2.3 (the message is too large), x.1.7 and x.1.8 (the sender's address is bad).
func senderStatus(code string) bool {
	subject, detail, ok := statusParts(code)
	if !ok {
		return false
	}
	switch subject {
	case "6", "7":
		return true
	case "3":
		return detail == "4"
	case "2":
		return detail == "3"
	case "1":
		return detail == "7" || detail == "8"
	}
	return false
}

// recipientStatus recognizes the address and mailbox subjects of an RFC 3463 code.
func recipientStatus(code string) bool {
	subject, _, ok := statusParts(code)
	return ok && (subject == "1" || subject == "2")
}

// actionOf is the Event action a Delivery notice kind becomes.
func actionOf(k inbound.Kind) string {
	switch k {
	case inbound.Delivery:
		return systemevent.MessageDelivered
	case inbound.Delay:
		return systemevent.EmailDelayed
	case inbound.Drop:
		return systemevent.EmailDropped
	case inbound.Complaint:
		return systemevent.EmailComplained
	default:
		return systemevent.EmailBounced
	}
}
