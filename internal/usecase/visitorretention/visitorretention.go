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
// batch goes whole however many Events it has: none is ever left with a part of them.
type Batch struct {
	Visitors int
	Events   int
}

// DefaultBatch is the Batch of the daily run.
var DefaultBatch = Batch{Visitors: 200, Events: 2000}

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
func (u *UseCase) Run(ctx context.Context, s *scoped.Scoped, until time.Time) jobrun.Outcome {
	for {
		more, err := u.deleteBatch(ctx, s)
		if err != nil {
			return jobrun.Outcome{Err: err}
		}
		if !more {
			return jobrun.Outcome{}
		}
		if !u.now().Before(until) {
			return jobrun.Outcome{Yield: true}
		}
	}
}

// deleteBatch deletes one batch and reports whether more may be left. The Visitors are locked first, as
// an Identify and a visit lock theirs, so each either commits before the batch, which then leaves the Visitor
// alone, or waits for it and starts a new Visitor.
func (u *UseCase) deleteBatch(ctx context.Context, s *scoped.Scoped) (more bool, err error) {
	err = u.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		ws, err := ts.Workspace(ctx)
		if err != nil || ws.DiscardedAt != nil {
			return err // the Workspace's erase deletes all of a deleted one
		}
		upTo := visitorcutoff.Before(u.now(), workspaces.VisitorRetention(ws))
		taken, err := u.visitors.TakeUnidentifiedIn(ctx, ts, upTo, u.batch.Visitors)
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
		n := fitting(counts, u.batch.Events)
		if err := u.events.EraseSubject(ctx, ts, eventsunchecked.Subject{Visitors: refs[:n]}); err != nil {
			return err
		}
		if err := u.visitors.DeleteIn(ctx, ts, lo.Map(taken[:n], func(v *ent.Visitor, _ int) int64 { return v.ID })); err != nil {
			return err
		}
		more = n < len(taken) || len(taken) == u.batch.Visitors
		return u.workspaces.VisitorsDeletedIn(ctx, ts, upTo)
	})
	return more, err
}

// fitting is how many of the counts, from the first on, add up to most at most, and the first in any case.
func fitting(counts []int, most int) int {
	sum := 0
	for i, n := range counts {
		if sum += n; i > 0 && sum > most {
			return i
		}
	}
	return len(counts)
}
