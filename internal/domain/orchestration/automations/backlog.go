package automations

// The backlog of the Steps that send is their Enrollments' rows, and the queue holds jobs for a few of
// each sending account at a time (ADR 0419), by the places a Broadcast's recipients have (ADR 0398). An
// Enrollment whose queue_at is set waits in the backlog for a job; filling an account's places takes the
// ones due, the longest waiting first, marks them queued and inserts their jobs in one transaction, under
// a lock of the account.

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/samber/lo/mutable"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/sendingplaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/places"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/ratebucket"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationindex"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// TopUpInterval is how often the places of every account are filled, whatever became of the jobs
// that fill them as they end.
const TopUpInterval = 10 * time.Second

// stepPlaces is the queue the jobs of the Steps that send hold their places in.
var stepPlaces = sendingplaces.Queue{Name: QueueSends, Kind: RunStepArgs{}.Kind(), Places: "automation-places"}

// turn is the place in the backlog an Enrollment takes as it reaches a Step that sends: what the send
// goes through, since when it waits and why, and the chain its job is queued in.
type turn struct {
	route sendingplaces.Route
	since time.Time
	cause deferralcause.Cause
	chain json.RawMessage
}

// footing is how an Enrollment stands on the Step it reaches: until the end of a wait, in the backlog,
// or, the zero footing, with the job that runs the Step at once.
type footing struct {
	resumeAt *time.Time
	turn     *turn
}

// turnAt is the turn of an Enrollment that reaches step now, nil at a Step that sends nothing. It waits
// for the Provider limit of its account or, where that has none, for one of the calls the provider takes
// at once.
func (m *StepExecution) turnAt(ctx context.Context, s *scoped.Scoped, step automationstep.Step) (*turn, error) {
	ch, sends := step.Kind().Channel()
	if !sends {
		return nil, nil
	}
	t := &turn{route: sendingplaces.RouteOf(ch, step.Integration()), since: m.now(), cause: deferralcause.SlowDown}
	account, err := sendingplaces.NewAccounts().Of(ctx, s, t.route)
	if err != nil {
		return nil, err
	}
	if account.PerSecond != nil || account.PerDay != nil {
		t.cause = deferralcause.ProviderLimit
	}
	t.chain, err = events.ChainMetadata(ctx)
	return t, err
}

// arrive writes the turn on an Enrollment that reaches its Step: it waits from now on, as a deferred
// send does (ADR 0178), and the fill that gives it a job at once takes the wait back (release).
func (t *turn) arrive(u *scoped.AutomationRunScopedUpdate) {
	t.wait(u, t.since)
	u.SetDeferredSince(t.since).SetDeferralCause(t.cause)
}

// wait puts an Enrollment in the backlog, to be queued from the moment at.
func (t *turn) wait(u *scoped.AutomationRunScopedUpdate, at time.Time) {
	u.SetQueueAt(at).SetQueueChannel(t.route.Channel).SetQueueIntegrationID(t.route.Integration).SetQueueChain(t.chain)
}

// queueAgain is what follows a Deferral of the send of step, recorded in the transaction s is bound to
// (deferRun): a job due at d.until, or the backlog from then. A wait for what every send of the account
// waits for keeps its place, so that the few jobs of a spent account sleep and the rest wait behind them.
// A wait of the recipient's own gives it up, as does a job past the places the account has: one queued by
// a release that had no backlog, or before a slow provider shrank it. A message an attempt has left
// pending keeps its job, whatever its place: an exit leaves that message to the job to settle
// (settleLeft).
func (m *StepExecution) queueAgain(ctx context.Context, s *scoped.Scoped, runID int64, step automationstep.Step, d deferral) error {
	args := stepJob(s, runID, step)
	again, err := m.turnAt(ctx, s, step)
	if err != nil {
		return err
	}
	if !d.own {
		kept, err := m.keepPlace(ctx, s, args, again.route, d.until)
		if err != nil || kept {
			return err
		}
	}
	pending, err := s.OutboundMessage().Query().
		Where(outboundmessage.AutomationRunID(runID), outboundmessage.AutomationStepID(step.ID)).
		Exist(ctx)
	if err != nil {
		return fmt.Errorf("read the message of run %d: %w", runID, err)
	}
	if pending {
		return m.bus.EnqueueIn(ctx, s, args, scheduled(&d.until))
	}
	u := s.AutomationRun().Update().Where(automationrun.ID(runID))
	again.wait(u, d.until)
	return u.Exec(ctx)
}

// keepPlace queues the job of args for until in the place its Enrollment holds, and reports whether the
// account of route has it one.
func (m *StepExecution) keepPlace(ctx context.Context, s *scoped.Scoped, args RunStepArgs, route sendingplaces.Route, until time.Time) (bool, error) {
	account, err := sendingplaces.NewAccounts().Of(ctx, s, route)
	if err != nil {
		return false, err
	}
	// The Enrollment's row is written before the lock is taken; a fill, which holds it, waits for no row.
	if err := m.places.LockIn(ctx, s, account); err != nil {
		return false, err
	}
	tally, err := m.tallyOf(ctx, s, account, args.RunID)
	if err != nil || places.Room(tally, m.places.Window(s, account)) == 0 {
		return false, err
	}
	metadata, err := m.places.Metadata(s, account)
	if err != nil {
		return false, err
	}
	if err := s.AutomationRun().Update().Where(automationrun.ID(args.RunID)).
		SetQueueChannel(route.Channel).SetQueueIntegrationID(route.Integration).
		Exec(ctx); err != nil {
		return false, err
	}
	return true, m.bus.EnqueueIn(ctx, s, args, &river.InsertOpts{ScheduledAt: until, Metadata: metadata})
}

// queuedThrough is what the send of the Enrollment args names was queued through, nil for a Step that
// sends nothing, an Enrollment erased with its Contact and one queued by a release that had no backlog.
// A failed read costs the refill and nothing else.
func (m *StepExecution) queuedThrough(ctx context.Context, s *scoped.Scoped, args RunStepArgs) *sendingplaces.Route {
	if !args.Sends {
		return nil
	}
	run, err := s.AutomationRun().Query().Where(automationrun.ID(args.RunID)).
		Select(automationrun.FieldQueueChannel, automationrun.FieldQueueIntegrationID).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		slog.WarnContext(ctx, "the route of an automation step not read", "error", err, "run_id", args.RunID)
		return nil
	}
	if run.QueueChannel == nil {
		return nil
	}
	return new(sendingplaces.RouteOf(*run.QueueChannel, run.QueueIntegrationID))
}

// fillAfter fills the places of the account of waits, whose Enrollment a committed transaction put in the
// backlog; nil for one that stands on a Step that sends nothing. The Enrollment is safe there, so a fill
// that fails is the top-up's to make good.
func (m *StepExecution) fillAfter(ctx context.Context, s *scoped.Scoped, waits *turn) {
	if waits == nil {
		return
	}
	if err := m.fill(ctx, s, waits.route, 0); err != nil {
		slog.WarnContext(ctx, "automation places not filled", "error", err)
	}
}

// fill fills the places of the account route goes through. ends is the Enrollment whose running job is
// done and holds its place no more, zero for none.
func (m *StepExecution) fill(ctx context.Context, s *scoped.Scoped, route sendingplaces.Route, ends int64) error {
	account, err := sendingplaces.NewAccounts().Of(ctx, s, route)
	if err != nil {
		return err
	}
	return m.fillAccount(ctx, s, filling{account: account, named: []sendingplaces.Route{route}, ends: ends})
}

// filling is the account a fill is for, the routes through it that are known to have a backlog, which are
// all of them for an account of no Integration, and the Enrollment whose job is done (fill).
type filling struct {
	account sendingplaces.Account
	named   []sendingplaces.Route
	ends    int64
}

// TopUp fills the places of every account that has an Enrollment due in its backlog, in every
// Workspace: what a lost job left empty, and what became due with no job ending. The accounts are taken
// in a random order, so that where one run does not reach them all, none is always the one left out.
func (m *StepExecution) TopUp(ctx context.Context, unscoped *scoped.Unscoped) error {
	var waiting []struct {
		WorkspaceID int64            `json:"workspace_id"`
		Channel     channels.Channel `json:"queue_channel"`
		Integration int64            `json:"queue_integration_id"`
	}
	err := unscoped.AutomationRun.Query().
		Where(inBacklog(), automationrun.QueueAtLTE(m.now())).
		GroupBy(automationrun.FieldWorkspaceID, automationrun.FieldQueueChannel, automationrun.FieldQueueIntegrationID).
		Scan(ctx, &waiting)
	if err != nil {
		return fmt.Errorf("automations: the routes of the backlog: %w", err)
	}
	var failed []error
	workspaces := map[int64]*sendingplaces.Accounts{}
	fillings := map[string]*filling{}
	scopes := map[string]*scoped.Scoped{}
	for _, w := range waiting {
		s := unscoped.Scoped(w.WorkspaceID)
		if workspaces[w.WorkspaceID] == nil {
			workspaces[w.WorkspaceID] = sendingplaces.NewAccounts()
		}
		route := sendingplaces.Route{Channel: w.Channel, Integration: w.Integration}
		account, err := workspaces[w.WorkspaceID].Of(ctx, s, route)
		if err != nil {
			failed = append(failed, fmt.Errorf("workspace %d: %w", w.WorkspaceID, err))
			continue
		}
		key := fmt.Sprintf("%d/%s", w.WorkspaceID, account.Name)
		if fillings[key] == nil {
			fillings[key], scopes[key] = &filling{account: account}, s
		}
		fillings[key].named = append(fillings[key].named, route)
	}
	keys := lo.Keys(fillings)
	mutable.Shuffle(keys)
	for _, key := range keys {
		if err := ctx.Err(); err != nil {
			return errors.Join(append(failed, err)...)
		}
		if err := m.fillAccount(ctx, scopes[key], *fillings[key]); err != nil {
			failed = append(failed, fmt.Errorf("account %s: %w", key, err))
		}
	}
	return errors.Join(failed...)
}

// fillAccount queues the Enrollments the account has places for, the longest waiting first, in one
// transaction under the account's lock.
func (m *StepExecution) fillAccount(ctx context.Context, s *scoped.Scoped, f filling) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		if err := m.places.LockIn(ctx, ts, f.account); err != nil {
			return err
		}
		tally, err := m.tallyOf(ctx, ts, f.account, f.ends)
		if err != nil {
			return err
		}
		room := places.Room(tally, m.places.Window(ts, f.account))
		if room == 0 {
			return nil
		}
		routes, err := sendingplaces.NewAccounts().RoutesOf(ctx, ts, f.account)
		if err != nil {
			return err
		}
		due, err := m.dueOf(ctx, ts, lo.Uniq(append(routes, f.named...)), room)
		if err != nil || len(due) == 0 {
			return err
		}
		return m.release(ctx, ts, f.account, due)
	})
}

// inBacklog matches the Enrollments that wait for a job.
func inBacklog() predicate.AutomationRun {
	return func(sel *sql.Selector) {
		// raw sql: Postgres reads a partial index only for a condition that implies its predicate, which a
		// bound argument never does once the statement runs on a generic plan; the predicate is the index's
		// own, from the schema.
		sel.Where(sql.P(func(b *sql.Builder) { b.WriteString(automationindex.BacklogWhere) }))
	}
}

// tallyOf counts the places the account's jobs hold. A job of an Enrollment that ended, moved on or is
// back in the backlog holds none, nor does the running one of the Enrollment ends.
func (m *StepExecution) tallyOf(ctx context.Context, s *scoped.Scoped, account sendingplaces.Account, ends int64) (places.Tally, error) {
	rows, err := m.places.JobsIn(ctx, s, account)
	if err != nil {
		return places.Tally{}, err
	}
	args := make([]RunStepArgs, len(rows))
	for i, row := range rows {
		if err := json.Unmarshal(row.EncodedArgs, &args[i]); err != nil {
			return places.Tally{}, fmt.Errorf("automations: job %d: %w", row.ID, err)
		}
	}
	standing, err := s.AutomationRun().Query().
		Where(automationrun.IDIn(lo.Map(args, func(a RunStepArgs, _ int) int64 { return a.RunID })...),
			automationrun.ProgressStateEQ(runstate.ProgressStateActive), automationrun.QueueAtIsNil()).
		Select(automationrun.FieldCurrentStepID, automationrun.FieldDeferralCause).
		All(ctx)
	if err != nil {
		return places.Tally{}, fmt.Errorf("automations: the enrollments of the account's jobs: %w", err)
	}
	runs := lo.KeyBy(standing, func(run *ent.AutomationRun) int64 { return run.ID })
	jobs := make([]places.Job, 0, len(rows))
	for i, row := range rows {
		run, running := runs[args[i].RunID], row.State == rivertype.JobStateRunning
		if run == nil || lo.FromPtr(run.CurrentStepID) != args[i].StepID || running && run.ID == ends {
			continue
		}
		cause := lo.FromPtr(run.DeferralCause)
		if row.State == rivertype.JobStateRetryable {
			// It sleeps after an error, whatever the Enrollment waited for before. The backoff of a Step's
			// attempts grows to days, and an account must not stand behind it.
			cause = ""
		}
		jobs = append(jobs, places.Job{
			Recipient: run.ID, Undecided: true, Running: running,
			AttemptedAt: lo.FromPtr(row.AttemptedAt), ScheduledAt: row.ScheduledAt, Cause: cause,
		})
	}
	open := func(int64) bool { return true }
	return places.Count(jobs, open, river.JobTimeoutDefault, m.now()), nil
}

// dueOf is the room Enrollments of the routes that are due longest. Each route is a range of the
// backlog's index read from its start, so a fill reads no more rows than it has room for in each,
// however many wait.
func (m *StepExecution) dueOf(ctx context.Context, s *scoped.Scoped, routes []sendingplaces.Route, room int) ([]*ent.AutomationRun, error) {
	var due []*ent.AutomationRun
	for _, r := range routes {
		waiting, err := s.AutomationRun().Query().
			Where(inBacklog(), automationrun.QueueChannelEQ(r.Channel), automationrun.QueueIntegrationID(r.Integration),
				automationrun.QueueAtLTE(m.now())).
			Order(ent.Asc(automationrun.FieldQueueAt), ent.Asc(automationrun.FieldID)).
			Limit(room).
			ForUpdate(sql.WithLockAction(sql.SkipLocked)).
			All(ctx)
		if err != nil {
			return nil, fmt.Errorf("automations: the backlog of %s: %w", r.Channel, err)
		}
		due = append(due, waiting...)
	}
	slices.SortFunc(due, func(a, b *ent.AutomationRun) int {
		return cmp.Or(lo.FromPtr(a.QueueAt).Compare(lo.FromPtr(b.QueueAt)), cmp.Compare(a.ID, b.ID))
	})
	return lo.Slice(due, 0, room), nil
}

// release gives each Enrollment of due its job, in the transaction of s. One queued as soon as it reached
// its Step has not waited: no longer than a send waits for its slot in a worker, which records no wait
// either.
func (m *StepExecution) release(ctx context.Context, s *scoped.Scoped, account sendingplaces.Account, due []*ent.AutomationRun) error {
	now := m.now()
	atOnce, waited := lo.FilterReject(due, func(run *ent.AutomationRun, _ int) bool {
		return run.DeferredSince != nil && run.DeferredSince.Equal(*run.QueueAt) && now.Sub(*run.QueueAt) <= ratebucket.MaxSlotWait
	})
	ids := func(runs []*ent.AutomationRun) []int64 {
		return lo.Map(runs, func(run *ent.AutomationRun, _ int) int64 { return run.ID })
	}
	if len(atOnce) > 0 {
		if err := s.AutomationRun().Update().Where(automationrun.IDIn(ids(atOnce)...)).
			ClearQueueAt().ClearDeferredSince().ClearDeferralCause().
			Exec(ctx); err != nil {
			return fmt.Errorf("automations: mark the enrollments queued: %w", err)
		}
	}
	if len(waited) > 0 {
		if err := s.AutomationRun().Update().Where(automationrun.IDIn(ids(waited)...)).
			ClearQueueAt().
			Exec(ctx); err != nil {
			return fmt.Errorf("automations: mark the enrollments queued: %w", err)
		}
	}
	place, err := m.places.Metadata(s, account)
	if err != nil {
		return err
	}
	for _, run := range due {
		metadata, err := inChain(run.QueueChain, place)
		if err != nil {
			return fmt.Errorf("automations: the chain of run %d: %w", run.ID, err)
		}
		args := RunStepArgs{WorkspaceID: s.WorkspaceID(), RunID: run.ID, StepID: lo.FromPtr(run.CurrentStepID), Sends: true}
		// The job is given no time, and river stamps it with the database's: a time of this process's
		// clock, even a moment past the start of the transaction, would make it a scheduled job, which
		// waits for river's next pass of them.
		if err := m.bus.EnqueueIn(ctx, s, args, &river.InsertOpts{Metadata: metadata}); err != nil {
			return fmt.Errorf("automations: queue run %d: %w", run.ID, err)
		}
	}
	return nil
}

// inChain is a job's metadata place in the chain of its Enrollment, not in that of the job whose end
// queues it.
func inChain(chain, place json.RawMessage) (json.RawMessage, error) {
	metadata := map[string]json.RawMessage{}
	for _, part := range []json.RawMessage{chain, place} {
		if len(part) == 0 {
			continue
		}
		if err := json.Unmarshal(part, &metadata); err != nil {
			return nil, err
		}
	}
	return json.Marshal(metadata)
}
