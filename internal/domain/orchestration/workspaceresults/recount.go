package workspaceresults

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/resultrecount"
	"github.com/getsphericon/sphericon/ent/workspaceresult"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
)

// The run that credits a Result over the past (ADR 0404) is a row of result_recounts, there while it
// is under way. The row is the revision of the matcher the run credits: a new or changed matcher
// writes a new one and removes the one before, so no run of an earlier matcher writes again.
//
// The run walks the Contacts' clicks, oldest first: for each batch of them it reads the matching
// Events the Contacts had while those clicks were their last, and credits them as the lookup of the
// moment they were recorded would have (outboundmessages.ClickHistory). A Result that counts Order
// Completed walks those Events instead, and each takes its Order's credit, as a live one does. The
// checkpoint is the time and id of the last Event walked, written with its credits.
//
// Each batch is one transaction that holds, in this order, the Result FOR SHARE, the run's row FOR
// UPDATE, the clicked messages FOR SHARE and the credited Events FOR SHARE. So a change or a removal
// of the Result, which takes its row for itself, waits for the batch and then drops what it wrote; a
// withdrawal of a message and an Erasure of a person wait the same way, or are done and found. A
// credit a live job made of the same Event stands, and the run's repeat of it has no effect.

// QueueRecounts isolates the runs, which read the whole history, from the jobs that send and record.
const QueueRecounts = "result_recounts"

const (
	// recountClicks and recountOrders are how many Events a batch walks: clicks, whose matching
	// Events are read together, or Order Completed, each credited by itself.
	recountClicks = 500
	recountOrders = 200
	// recountEventsMax is the most Events a batch of clicks reads before it walks half as many
	// clicks instead.
	recountEventsMax = 20_000
	// recountInsert keeps one insert of credits under the driver's bind-parameter limit.
	recountInsert = 1000
	// countingMax is the most a run that has not ended says it has counted.
	countingMax = 0.99
)

// RecountArgs is the job of one run.
type RecountArgs struct {
	jobkind.Workspace

	RecountID int64 `json:"recount_id"`
}

func (RecountArgs) Kind() string { return "recount_workspace_result" }

// InsertOpts keeps one job of a run at a time (jobkind.QueuedOnce).
func (RecountArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: QueueRecounts, UniqueOpts: jobkind.QueuedOnce()}
}

// Counting is the share, in [0,1], of the Result's past already credited while its run is under way,
// nil once it is not. r must be read with its run, as List and Get read it.
func Counting(r *ent.WorkspaceResult) *float32 {
	if len(r.Edges.Recounts) == 0 {
		return nil
	}
	run, share := r.Edges.Recounts[0], float32(0)
	if run.Total != nil {
		share = min(ratio.Of(run.Processed, *run.Total), countingMax)
	}
	return &share
}

// startRecount writes the run of the Result over the past, with the Attribution window of this
// moment, and queues its job.
func (m *Module) startRecount(ctx context.Context, l *ent.WorkspaceLocked, q events.Enqueuer, resultID int64) error {
	w, err := l.Scope().Workspace(ctx)
	if err != nil {
		return fmt.Errorf("read the Workspace: %w", err)
	}
	run, err := l.ResultRecount().Create().SetResultID(resultID).SetWindowDays(w.AttributionWindowDays).Save(ctx)
	if err != nil {
		return err
	}
	return q.Enqueue(ctx, RecountArgs{WorkspaceID: l.Scope().WorkspaceID(), RecountID: run.ID}, nil)
}

// Unfinished is the job of every run of every Workspace that has not ended, for the sweep to queue
// again those whose job is gone.
func (m *Module) Unfinished(ctx context.Context, unscoped *ent.Unscoped) ([]RecountArgs, error) {
	runs, err := unscoped.ResultRecount.Query().
		Order(ent.Asc(resultrecount.FieldID)).
		Select(resultrecount.FieldID, resultrecount.FieldWorkspaceID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(runs, func(r *ent.ResultRecount, _ int) RecountArgs {
		return RecountArgs{WorkspaceID: r.WorkspaceID, RecountID: r.ID}
	}), nil
}

// RecountInput is one try of a run's job.
type RecountInput struct {
	RecountID int64
	// Until is when the try yields to the next, zero for never.
	Until time.Time
	// Batch is how many Events a batch walks, zero for the usual number.
	Batch int
}

// Recount is a try of a run: batches from its checkpoint until the run ends, is gone or the try's
// time is up, when it yields. A batch that fails wrote nothing, and the next try makes it again.
func (m *Module) Recount(ctx context.Context, s *ent.Scoped, in RecountInput) jobrun.Outcome {
	for {
		more, err := m.recountBatch(ctx, s, in)
		if err != nil {
			return jobrun.Outcome{Err: err, Yield: errors.Is(ctx.Err(), context.Canceled)}
		}
		if !more {
			return jobrun.Outcome{}
		}
		if !in.Until.IsZero() && !m.now().Before(in.Until) {
			return jobrun.Outcome{Yield: true}
		}
	}
}

// recountBatch walks the next batch of the run and reports whether one is left.
func (m *Module) recountBatch(ctx context.Context, s *ent.Scoped, in RecountInput) (more bool, err error) {
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		run, result, err := holdRecount(ctx, ts, in.RecountID)
		if err != nil || run == nil {
			return err
		}
		match, err := condition.EventMatching(ts.WorkspaceID(), result.Matcher)
		if err != nil {
			return fmt.Errorf("read the matcher of the Result %d: %w", result.ID, err)
		}
		byOrder := result.Matcher.Action == orders.ActionCompleted
		walked, size := []predicate.Event{event.ContactIDNotNil(), outboundmessages.CreditableClicks()}, recountClicks
		if byOrder {
			walked, size = []predicate.Event{event.ContactIDNotNil(), match, orders.ReportedStored()}, recountOrders
		}
		if in.Batch > 0 {
			size = in.Batch
		}
		total := run.Total
		if total == nil {
			n, err := ts.Event().Query().Where(walked...).Count(ctx)
			if err != nil {
				return err
			}
			total = &n
		}
		part, err := walk(ctx, ts, run, walkInput{events: walked, size: size})
		if err != nil {
			return err
		}
		done := len(part)
		if byOrder {
			for _, ev := range part {
				if err := m.credit(ctx, ts, ev.ID, []int64{result.ID}); err != nil {
					return err
				}
			}
		} else if done > 0 {
			done, err = m.creditClicks(ctx, ts, clickBatch{result: result, window: run.WindowDays, match: match, clicks: part})
			if err != nil {
				return err
			}
		}
		if done == len(part) && len(part) < size {
			return ts.ResultRecount().DeleteOneID(run.ID).Exec(ctx)
		}
		more = true
		last := part[done-1]
		return ts.ResultRecount().UpdateOneID(run.ID).
			SetCheckpointAt(last.OccurredAt).SetCheckpointEventID(last.ID).
			SetTotal(*total).AddProcessed(done).
			Exec(ctx)
	})
	return more, err
}

// holdRecount reads the run and its Result and holds both until the transaction ends, the Result
// first, as a change of its matcher takes them. No run: it ended, or its Result was removed or
// changed.
func holdRecount(ctx context.Context, s *ent.Scoped, id int64) (*ent.ResultRecount, *ent.WorkspaceResult, error) {
	seen, err := s.ResultRecount().Query().Where(resultrecount.ID(id)).Only(ctx)
	if err != nil {
		return nil, nil, ignoreNotFound(err)
	}
	result, err := s.WorkspaceResult().Query().Where(workspaceresult.ID(seen.ResultID)).ForShare().Only(ctx)
	if err != nil {
		return nil, nil, ignoreNotFound(err)
	}
	run, err := s.ResultRecount().Query().Where(resultrecount.ID(id)).ForUpdate().Only(ctx)
	if err != nil {
		return nil, nil, ignoreNotFound(err)
	}
	return run, result, nil
}

func ignoreNotFound(err error) error {
	if ent.IsNotFound(err) {
		return nil
	}
	return err
}

// walkInput is which Events a run walks and how many of them a batch takes.
type walkInput struct {
	events []predicate.Event
	size   int
}

// walk is the next Events of the run after its checkpoint, oldest first.
func walk(ctx context.Context, s *ent.Scoped, run *ent.ResultRecount, in walkInput) ([]*ent.Event, error) {
	which := in.events
	if run.CheckpointAt != nil {
		which = append([]predicate.Event{
			event.OccurredAtGTE(*run.CheckpointAt),
			event.Or(event.OccurredAtGT(*run.CheckpointAt), event.IDGT(*run.CheckpointEventID)),
		}, in.events...)
	}
	return s.Event().Query().
		Where(which...).
		Order(ent.Asc(event.FieldOccurredAt), ent.Asc(event.FieldID)).
		Limit(in.size).
		Select(event.FieldID, event.FieldContactID, event.FieldOccurredAt).
		All(ctx)
}

// clickBatch is a batch of clicks, oldest first, of a run.
type clickBatch struct {
	result *ent.WorkspaceResult
	window int
	match  predicate.Event
	clicks []*ent.Event
}

// creditClicks credits the matching Events whose last click is one of the batch's, and answers how
// many clicks, from the first, it did: all of them, unless they cover too many Events to read at once.
func (m *Module) creditClicks(ctx context.Context, s *ent.Scoped, batch clickBatch) (int, error) {
	clicks, candidates, err := candidatesOf(ctx, s, batch)
	if err != nil || len(candidates) == 0 {
		return len(clicks), err
	}
	// The window is counted from the Event back, in calendar days, so the span read is a day wider
	// than the clicks' own.
	since, until := clicks[0].OccurredAt, clicks[len(clicks)-1].OccurredAt.AddDate(0, 0, batch.window+1)
	history, err := m.messages.ClickHistory(ctx, s, outboundmessages.ClickHistoryInput{
		ContactIDs: contactsOf(clicks), Since: since.AddDate(0, 0, -1), Until: until,
	})
	if err != nil {
		return 0, err
	}
	mine := lo.SliceToMap(clicks, func(c *ent.Event) (int64, bool) { return c.ID, true })
	found := map[int64]*outboundmessages.PastClick{}
	for _, ev := range candidates {
		click, err := history.LastClick(outboundmessages.PastClickInput{
			ContactID: *ev.ContactID, Since: ev.OccurredAt.AddDate(0, 0, -batch.window),
			At: ev.OccurredAt, RecordedAt: ev.CreatedAt,
		})
		if err != nil {
			return 0, err
		}
		if click != nil && mine[click.EventID] {
			found[ev.ID] = click
		}
	}
	return len(clicks), keepPast(ctx, s, batch.result.ID, found)
}

// candidatesOf is the matching Events the batch's Contacts had from its first click to the end of
// the window of its last, and the clicks they are of: the batch's, or its first half, quarter and
// so on while the Events are too many.
func candidatesOf(ctx context.Context, s *ent.Scoped, batch clickBatch) (clicks, candidates []*ent.Event, err error) {
	clicks = batch.clicks
	for {
		which := []predicate.Event{
			event.ContactIDIn(contactsOf(clicks)...), batch.match,
			event.OccurredAtGTE(clicks[0].OccurredAt),
			event.OccurredAtLTE(clicks[len(clicks)-1].OccurredAt.AddDate(0, 0, batch.window+1)),
		}
		if orders.IsOrderAction(batch.result.Matcher.Action) {
			which = append(which, orders.ReportedStored())
		}
		q := s.Event().Query().Where(which...)
		if len(clicks) > 1 {
			q.Limit(recountEventsMax + 1)
		}
		found, err := q.Select(event.FieldID, event.FieldContactID, event.FieldOccurredAt, event.FieldCreatedAt).All(ctx)
		if err != nil {
			return nil, nil, err
		}
		if len(clicks) == 1 || len(found) <= recountEventsMax {
			return clicks, found, nil
		}
		clicks = clicks[:len(clicks)/2]
	}
}

func contactsOf(clicks []*ent.Event) []int64 {
	return lo.Uniq(lo.Map(clicks, func(c *ent.Event, _ int) int64 { return *c.ContactID }))
}

// keepPast holds the Events found, so an Erasure of their person waits or is done, and keeps the
// credit of each that is still of its Contact.
func keepPast(ctx context.Context, s *ent.Scoped, resultID int64, found map[int64]*outboundmessages.PastClick) error {
	for _, ids := range lo.Chunk(lo.Keys(found), recountInsert) {
		held, err := s.Event().Query().
			Where(event.IDIn(ids...), event.ContactIDNotNil()).
			Order(ent.Asc(event.FieldID)).
			Select(event.FieldID, event.FieldContactID, event.FieldOccurredAt).
			ForShare().
			All(ctx)
		if err != nil {
			return err
		}
		if len(held) == 0 {
			continue
		}
		rows := lo.Map(held, func(ev *ent.Event, _ int) *ent.ResultCreditScopedCreate {
			click := found[ev.ID]
			return creditRow(s, resultID, creditInput{event: ev, click: &click.Click, withdrawnAt: click.WithdrawnAt, runID: click.RunID})
		})
		err = s.ResultCredit().CreateBulk(rows...).
			OnConflictColumns(creditKey()...).
			DoNothing().
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("keep the Results' credits of the past: %w", err)
		}
	}
	return nil
}
