// Package visitorretention is the use case of the deletion of the Visitors nobody identified (GLOSSARY:
// Retention; ADR 0215): once a day every live Workspace deletes those last seen longer ago than it keeps one.
// A Visitor's Events are the bus's rows and the Visitor and its Bindings the contacts context's, so no single
// module owns it.
//
// It is upkeep, not an Erasure: it takes an Erasure's rule of what a System event keeps without the person
// (eventsunchecked.Module.EraseSubject), and records no contact.erased and sends no webhook.
package visitorretention

import (
	"context"
	"log/slog"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitorcutoff"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors/visitorsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/eventsunchecked"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitorretention"
)

// Batch is the most one transaction deletes. Every Event deleted leaves a row for the Analytics store and
// the Warehouse feeds (analyticsstore.Hook), so a batch is sized by the Events too. The first Visitor of a
// batch goes whole though it has more than that: none is ever left with a part of them, which an Identify
// between two transactions would lose.
type Batch struct {
	Visitors int
	Events   int
	// OfVisitor is the most Events a Visitor is deleted with. One with more, which no person makes, could outlast
	// the time a try has, in every try, and keep the run from the Visitors after it: it is left, and logged. The
	// console's texts of the setting name the number (settings.visitorRetention).
	OfVisitor int
}

// DefaultBatch is the Batch of the daily run.
var DefaultBatch = Batch{Visitors: 200, Events: 2000, OfVisitor: 100_000}

// UseCase deletes the Visitors nobody identified.
type UseCase struct {
	bus        *events.Bus
	workspaces *workspaces.Module
	visitors   *visitorsunchecked.Module
	events     *eventsunchecked.Module
	batch      Batch
	now        func() time.Time
}

// New builds the use case over the bus whose transactions it opens and the Workspaces, whose period it reads
// and whose moment it moves, in batches of batch, on the clock a Visitor's age is counted by. It builds the
// unchecked steps itself (ADR 0110: only a use case imports them).
func New(bus *events.Bus, w *workspaces.Module, batch Batch, now func() time.Time) *UseCase {
	return &UseCase{
		bus: bus, workspaces: w, visitors: visitorsunchecked.New(), events: eventsunchecked.New(bus.Registry()),
		batch: batch, now: now,
	}
}

// Past is how many Visitors of the Workspace of s are past the period p now: what the next run would delete
// with it. A period that is none of the contract's is refused with workspaces.ErrVisitorRetention.
func (u *UseCase) Past(ctx context.Context, s *scoped.Scoped, p visitorretention.Period) (int, error) {
	if err := workspaces.CheckVisitorRetention(p); err != nil {
		return 0, err
	}
	return s.Visitor().Query().Where(visitors.Unidentified(visitorcutoff.Before(u.now(), p))).Count(ctx)
}

// Run deletes the Visitors of the Workspace of s that nobody identified and that were last seen longer ago
// than it keeps one, a batch at a time until none is left, or until the time until is past, when it yields to
// a next run. Each batch is a transaction of its own that persists at once and reads the period in force, so
// a run cut short goes on from what is left, and one under way when the period is made longer stops at it.
// A Visitor with too many Events to delete at once (Batch.OfVisitor) is passed over, and the run goes on with
// the others.
func (u *UseCase) Run(ctx context.Context, s *scoped.Scoped, until time.Time) jobrun.Outcome {
	var left []int64
	for {
		more, tooLarge, err := u.deleteBatch(ctx, s, left)
		if err != nil {
			return jobrun.Outcome{Err: err}
		}
		left = append(left, tooLarge...)
		if !more {
			return jobrun.Outcome{}
		}
		if !u.now().Before(until) {
			return jobrun.Outcome{Yield: true}
		}
	}
}

// deleteBatch deletes one batch of the Visitors but those of except, and reports whether more may be left and
// which it passed over for having too many Events. The Visitors are locked first, as
// an Identify and a visit lock theirs, so each either commits before the batch, which then leaves the Visitor
// alone, or waits for it and starts a new Visitor.
func (u *UseCase) deleteBatch(ctx context.Context, s *scoped.Scoped, except []int64) (more bool, tooLarge []int64, err error) {
	err = u.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		ws, err := ts.Workspace(ctx)
		if err != nil || ws.DiscardedAt != nil {
			return err // the Workspace's erase deletes all of a deleted one
		}
		upTo := visitorcutoff.Before(u.now(), workspaces.VisitorRetention(ws))
		taken, err := u.visitors.TakeUnidentifiedIn(ctx, ts, visitorsunchecked.TakeUnidentifiedInInput{Before: upTo, Except: except, Limit: u.batch.Visitors})
		if err != nil || len(taken) == 0 {
			return err
		}
		refs := lo.Map(taken, func(v *ent.Visitor, _ int) events.VisitorRef {
			return events.VisitorRef{EventSourceID: v.EventSourceID, VisitorID: v.VisitorID}
		})
		counts, err := u.events.CountOfVisitors(ctx, ts, refs)
		if err != nil {
			return err
		}
		more = len(taken) == u.batch.Visitors
		var deletable []sizedVisitor
		for i, v := range taken {
			if counts[i] > u.batch.OfVisitor {
				slog.WarnContext(ctx, "a visitor nobody identified is left: it has too many events to delete at once",
					"workspace_id", ts.WorkspaceID(), "visitor_row_id", v.ID, "events", counts[i])
				tooLarge = append(tooLarge, v.ID)
				continue
			}
			deletable = append(deletable, sizedVisitor{id: v.ID, ref: refs[i], events: counts[i]})
		}
		if len(deletable) == 0 {
			return nil
		}
		batch := fitting(deletable, u.batch.Events)
		more = more || len(batch) < len(deletable)
		if err := u.events.EraseSubject(ctx, ts, eventsunchecked.Subject{Visitors: lo.Map(batch, func(v sizedVisitor, _ int) events.VisitorRef { return v.ref })}); err != nil {
			return err
		}
		if err := u.visitors.DeleteIn(ctx, ts, lo.Map(batch, func(v sizedVisitor, _ int) int64 { return v.id })); err != nil {
			return err
		}
		return u.workspaces.VisitorsDeletedIn(ctx, ts, upTo)
	})
	return more, tooLarge, err
}

// sizedVisitor is a Visitor of a batch with how many Events go with it.
type sizedVisitor struct {
	id     int64
	ref    events.VisitorRef
	events int
}

// fitting is the Visitors, from the first on, whose Events add up to most at most, and the first in any case.
func fitting(vs []sizedVisitor, most int) []sizedVisitor {
	sum := 0
	for i, v := range vs {
		if sum += v.events; i > 0 && sum > most {
			return vs[:i]
		}
	}
	return vs
}
