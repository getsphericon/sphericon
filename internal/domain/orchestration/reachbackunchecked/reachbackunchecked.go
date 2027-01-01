// Package reachbackunchecked is a refusal's reach-back (ADR 0120), a batch at a time: once a
// Destination refuses tracking, the tracking of its earlier Outbound messages is withdrawn, and the
// opens and clicks recorded of them (their Events, human and machine), their opened and clicked
// stamps, every copy a Wait for event kept of one of those Events (ADR 0136) and the credit of
// every Order credited through one of their clicks are deleted. What they did stays: an Automation
// the Events triggered, its Enrollment, the path a Wait for event took on one, a send, a Rule's
// action, a picked Winner. The Result credits their clicks earned are deleted too (ADR 0404), and the
// Sources of the messages' Contacts are found again, for a visit after one of those clicks no longer
// comes from the message (ADR 0425).
//
// It writes the rows of five owners, each through the owner's function: the Outbound messages
// (outboundmessagesunchecked's withdrawal and outboundmessages' ForgetEngagement), the Events
// (eventsunchecked), the Step records that keep a copy (automations), the Orders (orders) and the
// Result credits (workspaceresults). It is the one definition two use cases run, so that they reach the same
// outcome whichever runs first (ADR 0113): the refusal's own (internal/usecase/trackingwithdrawal),
// a transaction per batch, and a Contact's Erasure (internal/usecase/contacterasure), which runs it
// in its one transaction before it blanks the Destination the messages are found by. No one of
// the owners can call the others, and orchestration is the highest context it touches, so it lives
// here without an owner of its own.
//
// It is unchecked (ADR 0110): run for a Destination that refused nothing, it would delete what was
// lawfully recorded. Whether the refusal stands is the use case's to know, so only a use case may
// import this package, and each that does builds its Module. It runs the check the bus's deletion
// of the Events leaves to its caller itself: it deletes only the opens and clicks of the messages
// it withdrew in the same transaction.
package reachbackunchecked

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/outboundmessagesunchecked"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/eventsunchecked"
)

// Batch is the messages one batch of the reach-back takes: few enough that a Destination with a
// long history never holds a long lock when a batch is a transaction of its own.
const Batch = 500

// Module is the reach-back over the Outbound messages, the bus's Events, the Automations' kept
// Events and the Orders.
type Module struct {
	messages    *outboundmessages.Messages
	withdrawals *outboundmessagesunchecked.Module
	events      *eventsunchecked.Module
	automations *automations.Module
	credits     *orders.Module
	results     *workspaceresults.Module
	sources     *contactsources.Module
}

// Owners are the modules whose rows the reach-back deletes, and that of the Contacts' Sources, which
// are found again without the deleted clicks.
type Owners struct {
	OutboundMessages *outboundmessages.Module
	Automations      *automations.Module
	Orders           *orders.Module
	Results          *workspaceresults.Module
	Sources          *contactsources.Module
}

// New builds the reach-back over the owners, and the clock the withdrawal records its moment by.
func New(registry *events.Registry, owners Owners, now func() time.Time) *Module {
	return &Module{
		messages: outboundmessages.NewMessages(), withdrawals: outboundmessagesunchecked.New(owners.OutboundMessages, now),
		events: eventsunchecked.New(registry), automations: owners.Automations, credits: owners.Orders, results: owners.Results,
		sources: owners.Sources,
	}
}

// Progress is how far a reach-back got: the last message id a batch took (the cursor it was given
// when it took none) and whether messages may be left after it.
type Progress struct {
	Last int64
	More bool
}

// Withdraw takes the next batch of the messages of the Workspace of s that which matches, whose id
// is above after, in id order: it withdraws their tracking, whatever their status, and deletes what
// was recorded of them, in the transaction s is bound to, which holds their rows until it ends. A
// batch shorter than Batch is the last; the next starts after Progress.Last. It is idempotent: a
// message withdrawn before keeps its first moment and has nothing left to delete, so a second run,
// or one that resumes a run cut short, changes nothing more.
func (m *Module) Withdraw(ctx context.Context, s *scoped.Scoped, which predicate.OutboundMessage, after int64) (Progress, error) {
	taken, err := m.withdrawals.WithdrawTracking(ctx, s, outboundmessagesunchecked.WithdrawalBatch{Messages: which, After: after, Limit: Batch})
	if err != nil || len(taken) == 0 {
		return Progress{Last: after}, err
	}
	if err := m.forget(ctx, s, taken); err != nil {
		return Progress{Last: after}, err
	}
	return Progress{Last: taken[len(taken)-1].ID, More: len(taken) == Batch}, nil
}

// forget deletes what was recorded of the withdrawn messages: their stamps, their opens and clicks,
// the copies a Wait for event kept of them and the credits their clicks earned. The copies are
// cleared by the ids of the Events deleted in the same transaction, so a run that resumes finds
// neither the Events nor their copies left. A message of the Destination may have gone to another
// Contact that held it before, whose Enrollment kept one of these Events as `awaited.<name>`: its
// copy goes too.
func (m *Module) forget(ctx context.Context, s *scoped.Scoped, msgs []*ent.OutboundMessage) error {
	ids := lo.Map(msgs, func(msg *ent.OutboundMessage, _ int) int64 { return msg.ID })
	if err := m.messages.ForgetEngagement(ctx, s, ids); err != nil {
		return err
	}
	deleted, err := m.events.DeleteEngagementOf(ctx, s, msgs)
	if err != nil {
		return fmt.Errorf("delete the opens and clicks: %w", err)
	}
	if err := m.automations.ForgetKept(ctx, s, deleted); err != nil {
		return fmt.Errorf("clear the kept copies of the opens and clicks: %w", err)
	}
	if err := m.results.ClearCredits(ctx, s, ids); err != nil {
		return err
	}
	if err := m.credits.ClearCredits(ctx, s, ids); err != nil {
		return err
	}
	return m.sources.LaterIn(ctx, s, lo.Map(msgs, func(msg *ent.OutboundMessage, _ int) int64 { return lo.FromPtr(msg.ContactID) })...)
}
