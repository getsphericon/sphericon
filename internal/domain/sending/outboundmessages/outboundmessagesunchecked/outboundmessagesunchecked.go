// Package outboundmessagesunchecked holds the Outbound message writes whose check is a use case's
// (ADR 0110). Only a use case may import it, and the reach-back a use case runs
// (reachbackunchecked); the outboundmessages module does not import it.
//
// The parts of a Contact's Erasure (ADR 0021), its short links and the anonymizing of its delivery
// records, harm a live Contact when they run alone: the use case internal/usecase/contacterasure
// runs each owner's step in its order, in the one transaction of the Erasure.
//
// The withdrawal of tracking (ADR 0120, WithdrawTracking and WithdrawUngrantedIn) is never given
// back: run for a Destination that refused nothing, or under a default never turned to dont_track,
// it would stop tracking what the person consented to. Whether the refusal stands or the default
// was turned is the use case's to know (internal/usecase/trackingwithdrawal).
package outboundmessagesunchecked

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/testsendreceipt"
	"github.com/getsphericon/sphericon/ent/trackedlink"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/testsendreceipts"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Module holds the Outbound message module's unchecked operations: the parts of a Contact's
// Erasure and the withdrawal of tracking. Each use case that runs them builds its own in its
// constructor (docs/architecture/modules.md, the unchecked operations).
type Module struct {
	messages *outboundmessages.Module
	now      func() time.Time
}

// New builds the unchecked operations over the Outbound messages, whose Destinations without a
// granted the withdrawal by the default reads, and the clock a withdrawal records its moment by.
func New(messages *outboundmessages.Module, now func() time.Time) *Module {
	return &Module{messages: messages, now: now}
}

// The Outbound message parts of a Contact's Erasure (ADR 0021). Each runs inside the Erasure's
// transaction (s comes from it); contactID is 0 for a subject without a Contact.

// EraseShortLinks deletes the short links of the Contact's Outbound messages, Telegram's and
// SMS's (ADR 0083): a link names its message, and following it would record a click of the person.
// The messages themselves stay as anonymous rows (AnonymizeContact), which clears the contact_id
// the links are found by, so this runs before it. A Test send's links name no message and carry
// only sample data: they are not the person's.
func (m *Module) EraseShortLinks(ctx context.Context, s *ent.Scoped, contactID int64) error {
	if contactID == 0 {
		return nil
	}
	_, err := s.TrackedLink().Delete().Where(
		trackedlink.HasOutboundMessageWith(outboundmessage.ContactID(contactID))).Exec(ctx)
	return err
}

// AnonymizeContact turns the Contact's delivery records into anonymous rows: they keep their
// status and timing, so reports keep their totals, but no longer name anyone. Its SMS messages
// first forget what they hold besides their destination (forgetTexts); phone is the Contact's
// number, "" when it has none.
func (m *Module) AnonymizeContact(ctx context.Context, s *ent.Scoped, contactID int64, phone string) error {
	if err := forgetTexts(ctx, s, contactID, phone); err != nil {
		return err
	}
	_, err := s.OutboundMessage().Update().Where(outboundmessage.ContactID(contactID)).
		ClearContactID().ClearDestination().ClearDestinations().ClearSubject().Save(ctx)
	return err
}

// AnonymizeDestinations turns the delivery records to the subject's addresses and phone number
// into anonymous rows like AnonymizeContact: a transactional send to the address may never have
// had a Contact, so it is found by destination.
func (m *Module) AnonymizeDestinations(ctx context.Context, s *ent.Scoped, destinations []string) error {
	if len(destinations) == 0 {
		return nil
	}
	digests := lo.Map(destinations, func(addr string, _ int) string {
		return testsendreceipts.Destination(s.WorkspaceID(), addr)
	})
	if _, err := s.TestSendReceipt().Delete().Where(testsendreceipt.DestinationDigestIn(digests...)).Exec(ctx); err != nil {
		return err
	}
	_, err := s.OutboundMessage().Update().Where(outboundmessage.DestinationIn(destinations...)).
		ClearContactID().ClearDestination().ClearDestinations().ClearSubject().Save(ctx)
	return err
}

// erasedNumber stands for the number where a provider's words on an erased Contact's text quote it.
const erasedNumber = "[erased]"

// forgetTexts drops what an SMS Outbound message of the subject holds besides its destination: the
// provider's reference (Twilio's SID), which names the message, its number and its text in the
// provider's log, and the number where the provider's words on a refused text quote it (Twilio's
// 21211 does). A delivery report that arrives later finds no message and records nothing. It runs
// before the rows lose the Contact and the number they are found by.
func forgetTexts(ctx context.Context, s *ent.Scoped, contactID int64, phone string) error {
	if contactID == 0 {
		return nil
	}
	texts := []predicate.OutboundMessage{outboundmessage.ContactID(contactID)}
	if phone != "" {
		texts = append(texts, outboundmessage.Destination(phone))
	}
	which := outboundmessage.And(outboundmessage.ChannelEQ(channels.SMS), outboundmessage.Or(texts...))
	if _, err := s.OutboundMessage().Update().Where(which).ClearProviderMessageID().Save(ctx); err != nil {
		return err
	}
	if phone == "" {
		return nil
	}
	digits := strings.TrimPrefix(phone, "+")
	quoting, err := s.OutboundMessage().Query().Where(which, outboundmessage.FailureContains(digits)).All(ctx)
	if err != nil {
		return err
	}
	for _, m := range quoting {
		failure := strings.ReplaceAll(strings.ReplaceAll(lo.FromPtr(m.Failure), phone, erasedNumber), digits, erasedNumber)
		if err := s.OutboundMessage().UpdateOneID(m.ID).SetFailure(failure).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// WithdrawalBatch is one batch of a withdrawal: the messages of the Workspace it reaches, the
// cursor it continues from and how many it takes at most.
type WithdrawalBatch struct {
	// Messages narrows the messages the withdrawal reaches: a Destination's
	// (outboundmessages.OfDestination), or those of every Destination without a grant.
	Messages predicate.OutboundMessage
	// After is the cursor: only messages whose id is above it (0 to start).
	After int64
	// Limit is the most messages the batch takes.
	Limit int
}

// WithdrawTracking takes up to in.Limit of the Workspace's messages that in.Messages matches and
// whose id is above in.After, in id order, and holds their rows FOR UPDATE until the transaction s
// is bound to ends. It records the withdrawal, now, on those not withdrawn already, whatever their
// status (a claimed one renders untracked on its retry), and returns every message it took,
// withdrawn now or before, as it was before the batch. Run it inside a bus transaction; the
// next batch starts after the last id returned, and a batch shorter than in.Limit is the last.
func (m *Module) WithdrawTracking(ctx context.Context, s *ent.Scoped, in WithdrawalBatch) ([]*ent.OutboundMessage, error) {
	taken, err := s.OutboundMessage().Query().
		Where(in.Messages, outboundmessage.IDGT(in.After)).
		Order(outboundmessage.ByID()).
		Limit(in.Limit).
		ForUpdate().
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("outbound: take the messages to withdraw: %w", err)
	}
	if len(taken) == 0 {
		return nil, nil
	}
	ids := lo.Map(taken, func(msg *ent.OutboundMessage, _ int) int64 { return msg.ID })
	now := m.now()
	err = lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := s.OutboundMessage().Update().
			Where(outboundmessage.IDIn(ids...), outboundmessage.TrackingWithdrawnAtIsNil()).
			SetTrackingWithdrawnAt(now).
			Save(ctx)
		return n > 0, err
	})
	// Every message of the batch withdrawn before is the idempotent case: nothing to record.
	if err != nil && !errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil, fmt.Errorf("outbound: record the withdrawal of tracking: %w", err)
	}
	return taken, nil
}

// UngrantedPage is one batch of the withdrawal by the default: up to Limit messages created up to
// Before, after the message id After.
type UngrantedPage struct {
	Before time.Time
	After  int64
	Limit  int
}

// WithdrawUngrantedIn is one batch of the withdrawal by the default (the use case
// internal/usecase/trackingwithdrawal runs the batches), in the transaction ts is bound to
// (WithdrawTracking): up to in.Limit messages after the message id in.After, created up to
// in.Before, that are tracked (outboundmessages.TrackedMessages) and with a Destination that has no
// granted on their Channel (outboundmessages.Module.Ungranted), whatever their status: a message
// rendered tracked whose send has not ended is withdrawn too, so its retry renders untracked. A
// message no render decided yet is left to its render, which reads the default then. The consent
// is read as it stands now: a Destination granted before the withdrawal reaches its messages keeps
// them tracked, and one granted after gets nothing back. It returns the messages it withdrew, in id
// order; fewer than in.Limit means none is left.
func (m *Module) WithdrawUngrantedIn(ctx context.Context, ts *ent.Scoped, in UngrantedPage) ([]*ent.OutboundMessage, error) {
	return m.WithdrawTracking(ctx, ts, WithdrawalBatch{
		Messages: outboundmessage.And(outboundmessages.TrackedMessages(),
			outboundmessage.CreatedAtLTE(in.Before), m.messages.Ungranted()),
		After: in.After,
		Limit: in.Limit,
	})
}
