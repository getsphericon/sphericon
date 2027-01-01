package callbackinterpretation

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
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

	out      *outboundmessages.Module
	messages *outboundmessages.Messages
}

// NoticeLockKeys locks the address the notice names.
func (email) NoticeLockKeys(_ context.Context, s *scoped.Scoped, _ int64, n *inboundfacts.DeliveryNotice) ([]int64, error) {
	return []int64{suppressions.DestinationLockKey(s, channels.Email, n.Destination)}, nil
}

// emailLookups is what the notices of one transaction look up, read once for all of them.
type emailLookups struct {
	// contacts are the ids of the Contacts with the addresses the notices name.
	contacts map[emailaddress.Address]int64
	messages map[outboundmessages.EmailCallbackReference]*ent.OutboundMessage
	// testSent are the addresses a Test send went to through the Integration.
	testSent map[emailaddress.Address]bool
}

func (e email) look(ctx context.Context, tx Tx, notices []inboundfacts.DeliveryNotice) (emailLookups, error) {
	var addresses []emailaddress.Address
	var refs []outboundmessages.EmailCallbackReference
	for i := range notices {
		n := &notices[i]
		parsed, err := emailaddress.Parse(n.Destination)
		if err != nil {
			continue
		}
		addresses = append(addresses, parsed)
		refs = append(refs, outboundmessages.EmailCallbackReference{IntegrationID: tx.Integration.ID, Address: parsed, MessageID: n.MessageID})
	}
	found := emailLookups{contacts: map[emailaddress.Address]int64{}}
	contacts, err := contactlock.New().ReferenceAll(ctx, tx.Scoped, contact.EmailIn(addresses...))
	if err != nil {
		return found, fmt.Errorf("lookup the contacts: %w", err)
	}
	for _, c := range contacts {
		found.contacts[lo.FromPtr(c.Email)] = c.ID
	}
	found.messages, err = e.messages.FindEmailMessages(ctx, tx.Scoped, tx.Integration.ID, refs)
	if err != nil {
		return found, err
	}
	found.testSent, err = e.out.TestSendDestinations(ctx, tx.Scoped, tx.Integration.ID, addresses)
	return found, err
}

// DeliveryNotices records each notice over what all of them look up.
func (e email) DeliveryNotices(ctx context.Context, tx Tx, notices []inboundfacts.DeliveryNotice) error {
	found, err := e.look(ctx, tx, notices)
	if err != nil {
		return err
	}
	for i := range notices {
		if err := e.deliveryNotice(ctx, tx, found, notices[i]); err != nil {
			return err
		}
	}
	return nil
}

// deliveryNotice publishes the notice as an email delivery Event, linked to the Contact with
// the address and to the Outbound message the provider's message id names, and stamps that
// message's delivery result. A redelivery of the same provider event dedupes downstream on its
// DedupID (the provider's event id plus the Destination), and a stamp is set only while it is
// empty, so it never changes. The Suppressions subscriber decides whether the notice suppresses.
func (e email) deliveryNotice(ctx context.Context, tx Tx, found emailLookups, n inboundfacts.DeliveryNotice) error {
	parsed, err := emailaddress.Parse(n.Destination)
	if err != nil {
		return nil //nolint:nilerr // a notice for what is no address has no Contact and nothing to suppress
	}
	address := parsed.String()
	// An address that is no Contact is suppressed anyway, with no Contact link.
	contactID := found.contacts[parsed]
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
		return tx.publish(ctx, ev)
	}
	ref := outboundmessages.EmailCallbackReference{IntegrationID: tx.Integration.ID, Address: parsed, MessageID: n.MessageID}
	msg := found.messages[ref]
	runEligible := true
	if msg == nil && found.testSent[parsed] {
		match, err := e.out.MatchTestSend(ctx, tx.Scoped, ref)
		if err != nil {
			return err
		}
		runEligible = match == outboundmessages.NoTestSend
		if match == outboundmessages.ConfirmedTestSend {
			ev.Surface = messagesurface.Test
			return tx.publish(ctx, ev)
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
	return tx.publish(ctx, ev)
}
