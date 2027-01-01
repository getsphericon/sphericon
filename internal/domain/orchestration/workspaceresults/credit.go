package workspaceresults

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/resultcredit"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/ent/workspaceresult"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/lastclick"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// MayCount reports whether a Result may name the action, so an Event of it may have a credit: a
// customer's own action, or a System action the use systemevent.UseResult allows. It reads nothing
// of a Workspace.
func MayCount(action string) bool {
	return eventmatcher.Matcher{Action: action}.Selection().Check(systemevent.UseResult) == nil
}

// Credit credits each Event of the rows eventRowIDs to each Result of the list it matches (ADR
// 0404), with the Contact's last human click on any Channel inside the Attribution window before the
// Event, found as an Order's is (outboundmessages' LastClick). An Order Completed takes the credit
// its Order holds instead, so it waits for the Order: one whose Order is not recorded, or has no
// credit, is credited to nothing. An order Event of the tracker is no Result (ADR 0355). An Event no
// Result names, or of no Contact, costs no click lookup, and one no click earns is credited to
// nothing. A Result that has credited an Event already keeps its credit, so it is safe to repeat. An
// Event that is gone is nothing to credit. Each Event is credited in a transaction of its own.
func (m *Module) Credit(ctx context.Context, s *scoped.Scoped, eventRowIDs []int64) error {
	listed, err := m.List(ctx, s)
	if err != nil || len(listed) == 0 {
		return err
	}
	stored, err := s.Event().Query().Where(event.IDIn(eventRowIDs...)).
		Order(ent.Asc(event.FieldID)).
		Select(event.FieldID, event.FieldAction, event.FieldVisitorID, event.FieldEventSourceID).
		All(ctx)
	if err != nil {
		return err
	}
	for _, ev := range stored {
		if orders.IsOrderAction(ev.Action) && !orders.ReportsStored(ev) {
			continue
		}
		named := lo.FilterMap(listed, func(r *ent.WorkspaceResult, _ int) (int64, bool) {
			return r.ID, r.Matcher.Action == ev.Action
		})
		if len(named) == 0 {
			continue
		}
		err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
			return m.credit(ctx, ts, ev.ID, named)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// credit is Credit of one Event in its transaction, over the Results of ids.
func (m *Module) credit(ctx context.Context, s *scoped.Scoped, eventRowID int64, ids []int64) error {
	// The Event is held: an Erasure either commits first, and the Event is gone or names no
	// Contact, or waits and deletes the credit made here.
	ev, err := s.Event().Query().Where(event.ID(eventRowID)).ForShare().Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if ev.ContactID == nil {
		return nil
	}
	matched, err := m.matching(ctx, s, ev.ID, ids)
	if err != nil || len(matched) == 0 {
		return err
	}
	found, err := m.creditOf(ctx, s, ev)
	if err != nil || found.click == nil {
		return err
	}
	found.event, found.results = ev, matched
	return record(ctx, s, found)
}

// creditOf is the click that earned the Event of a Contact, none when nothing did.
func (m *Module) creditOf(ctx context.Context, s *scoped.Scoped, ev *ent.Event) (creditInput, error) {
	if ev.Action == orders.ActionCompleted {
		return m.orderCreditOf(ctx, s, ev)
	}
	since, err := m.orders.WindowStart(ctx, s, ev.OccurredAt)
	if err != nil {
		return creditInput{}, err
	}
	// The credit is of the time of the Event, however late it is looked for (an Identify may come
	// days later), so it is what a run over the past gives.
	found, err := m.messages.LastClick(ctx, s, outboundmessages.LastClickInput{
		ContactID: *ev.ContactID, Since: since, Until: ev.OccurredAt, RecordedAt: ev.CreatedAt,
	})
	if err != nil {
		return creditInput{}, fmt.Errorf("find the credit of the Event: %w", err)
	}
	if found == nil {
		return creditInput{}, nil
	}
	return creditInput{click: &found.Click, withdrawnAt: found.WithdrawnAt}, nil
}

// orderCreditOf is creditOf for an Order Completed: its Order's credit, with the link of that click.
func (m *Module) orderCreditOf(ctx context.Context, s *scoped.Scoped, ev *ent.Event) (creditInput, error) {
	held, err := m.orders.CreditOf(ctx, s, ev.Properties)
	if err != nil || held == nil || held.ContactID != *ev.ContactID {
		return creditInput{}, err
	}
	link, err := m.messages.ClickedLink(ctx, s, outboundmessages.ClickedLinkInput{
		ContactID: held.ContactID, MessageID: held.Click.MessageID, At: held.Click.At,
	})
	if err != nil {
		return creditInput{}, fmt.Errorf("read the link of the Order's click: %w", err)
	}
	// Read again now the message is held: a withdrawal that was under way has cleared or marked the
	// Order's credit.
	held, err = m.orders.CreditOf(ctx, s, ev.Properties)
	if err != nil || held == nil {
		return creditInput{}, err
	}
	held.Click.URL = link
	return creditInput{click: &held.Click, withdrawnAt: held.TrackingWithdrawnAt}, nil
}

// stitchedPart is the most Events one job of CreditStitched reads, so that a long history ends
// within a job's time.
const stitchedPart = 200

// CreditStitched credits (Credit) the Events an Identify stitched from a Visitor onto its Contact
// (ADR 0404): each as of its own time. It reads a part of those a Result of the list names and queues
// the job of the next part. A Visitor that is gone, or a list that is empty, is nothing to credit.
func (m *Module) CreditStitched(ctx context.Context, s *scoped.Scoped, args visitors.EventsStitchedArgs) error {
	vis, err := s.Visitor().Query().Where(visitor.ID(args.VisitorRowID)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	listed, err := m.List(ctx, s)
	if err != nil || len(listed) == 0 {
		return err
	}
	named := lo.Uniq(lo.Map(listed, func(r *ent.WorkspaceResult, _ int) string { return r.Matcher.Action }))
	ref := events.VisitorRef{EventSourceID: vis.EventSourceID, VisitorID: vis.VisitorID}
	part, err := s.Event().Query().
		Where(
			ref.EventMatch(), event.ContactID(args.ContactID), event.LinkedOnRecording(false),
			event.ActionIn(named...), event.IDGT(args.AfterEventID),
		).
		Order(ent.Asc(event.FieldID)).
		Limit(stitchedPart).
		Select(event.FieldID).
		All(ctx)
	if err != nil {
		return err
	}
	ids := lo.Map(part, func(ev *ent.Event, _ int) int64 { return ev.ID })
	if err := m.Credit(ctx, s, ids); err != nil {
		return err
	}
	if len(part) < stitchedPart {
		return nil
	}
	args.AfterEventID = part[len(part)-1].ID
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return m.bus.EnqueueIn(ctx, ts, args, nil)
	})
}

// matching is the Results of ids the Event of the row eventRowID matches. Their rows are held until
// the transaction ends, so a change of a matcher, which drops the Result's credits, waits for the
// credit made here and drops it too.
func (m *Module) matching(ctx context.Context, s *scoped.Scoped, eventRowID int64, ids []int64) ([]int64, error) {
	results, err := s.WorkspaceResult().Query().
		Where(workspaceresult.IDIn(ids...)).
		Order(ent.Asc(workspaceresult.FieldID)).
		ForShare().
		All(ctx)
	if err != nil {
		return nil, err
	}
	matched := make([]int64, 0, len(results))
	for _, r := range results {
		match, err := occurrenceOf(s.WorkspaceID(), r)
		if err != nil {
			return nil, err
		}
		ok, err := s.Event().Query().Where(event.ID(eventRowID), match).Exist(ctx)
		if err != nil {
			return nil, err
		}
		if ok {
			matched = append(matched, r.ID)
		}
	}
	return matched, nil
}

// occurrenceOf is the predicate of the Events that are the Result's: those a credit is looked for
// and those a report counts.
func occurrenceOf(workspaceID int64, r *ent.WorkspaceResult) (predicate.Event, error) {
	match, err := condition.EventMatching(workspaceID, r.Matcher)
	if err != nil {
		return nil, fmt.Errorf("read the matcher of the Result %d: %w", r.ID, err)
	}
	if orders.IsOrderAction(r.Matcher.Action) {
		// An order Event of the tracker is none.
		match = event.And(match, orders.ReportedStored())
	}
	return match, nil
}

// creditInput is one Event's credit: the Results it counts in and the click that earned it.
type creditInput struct {
	event   *ent.Event
	results []int64
	click   *lastclick.Click
	// withdrawnAt is when the clicked message's tracking was withdrawn by the default, after the
	// Event was recorded.
	withdrawnAt *time.Time
	// runID is the Enrollment of an Automation's clicked message.
	runID *int64
}

// record keeps the click's credit of the Event for each of the Results, once each.
func record(ctx context.Context, s *scoped.Scoped, in creditInput) error {
	click := in.click
	if _, ok := click.Source.(lastclick.AutomationSource); ok {
		msg, err := s.OutboundMessage().Query().Where(outboundmessage.ID(click.MessageID)).
			Select(outboundmessage.FieldID, outboundmessage.FieldAutomationRunID).Only(ctx)
		if err != nil {
			return fmt.Errorf("read the clicked message's Enrollment: %w", err)
		}
		in.runID = msg.AutomationRunID
	}
	for _, id := range in.results {
		err := creditRow(s, id, in).OnConflictColumns(creditKey()...).DoNothing().Exec(ctx)
		if _, err := db.Inserted(err); err != nil {
			return fmt.Errorf("keep the Result's credit: %w", err)
		}
	}
	return nil
}

// creditKey is what keeps one credit per Result and Event.
func creditKey() []string {
	return []string{resultcredit.FieldWorkspaceID, resultcredit.FieldEventID, resultcredit.FieldResultID}
}

// creditRow is the credit of one Event for one Result, to insert.
func creditRow(s *scoped.Scoped, resultID int64, in creditInput) *scoped.ResultCreditScopedCreate {
	ev, click := in.event, in.click
	create := s.ResultCredit().Create().
		SetResultID(resultID).SetEventID(ev.ID).SetContactID(*ev.ContactID).SetOccurredAt(ev.OccurredAt).
		SetMessageID(click.MessageID).SetChannel(click.Channel).
		SetNillableURL(lo.EmptyableToPtr(click.URL)).
		SetNillableAutomationRunID(in.runID).
		SetNillableTrackingWithdrawnAt(in.withdrawnAt)
	switch source := click.Source.(type) {
	case lastclick.BroadcastSource:
		create.SetBroadcastID(source.BroadcastID)
	case lastclick.AutomationSource:
		create.SetAutomationID(source.AutomationID).SetVersionID(source.VersionID).SetStepID(source.StepID)
	}
	return create
}

// ClearCredits removes the credits earned by clicks of the Outbound messages messageIDs names: a
// refusal of tracking by their Destination leaves no credit its clicks earned (ADR 0120). Run it in
// the transaction that holds the messages' rows, so a credit found meanwhile waits for it and finds
// the message withdrawn.
func (m *Module) ClearCredits(ctx context.Context, s *scoped.Scoped, messageIDs []int64) error {
	if len(messageIDs) == 0 {
		return nil
	}
	if _, err := s.ResultCredit().Delete().Where(resultcredit.MessageIDIn(messageIDs...)).Exec(ctx); err != nil {
		return fmt.Errorf("delete the Result credits of withdrawn messages: %w", err)
	}
	return nil
}

// MarkCreditsWithdrawn records on the credits of the messages messageIDs names that the
// Workspace's default turned to `dont_track` withdrew their tracking (ADR 0120): the credit stays in
// a count and leaves every rate, as its message does (ADR 0191). Run it in the transaction that
// withdraws the messages and holds their rows. A credit marked before keeps its first moment.
func (m *Module) MarkCreditsWithdrawn(ctx context.Context, s *scoped.Scoped, messageIDs []int64) error {
	if len(messageIDs) == 0 {
		return nil
	}
	now := m.now()
	err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := s.ResultCredit().Update().
			Where(resultcredit.MessageIDIn(messageIDs...), resultcredit.TrackingWithdrawnAtIsNil()).
			SetTrackingWithdrawnAt(now).
			Save(ctx)
		return n > 0, err
	})
	// No credit of the messages, or every one marked before: nothing to record.
	if err != nil && !errors.Is(err, lifecycle.ErrInvalidTransition) {
		return fmt.Errorf("mark the Result credits of withdrawn messages: %w", err)
	}
	return nil
}
