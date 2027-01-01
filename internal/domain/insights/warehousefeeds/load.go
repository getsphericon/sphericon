package warehousefeeds

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/warehousefeed"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/domain/insights/stateless/feedstep"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds/warehouserows"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

const (
	// callLimit is the deadline of one call. The executor ends it first, at the longest the contract gives:
	// a call ended by its caller would say nothing to the breakers.
	callLimit = providerexec.MaxCallDuration + 30*time.Second
	// callLease outlasts callLimit: past the deadline of a call nothing of it runs in the customer's
	// database, so a load that follows an unanswered one brings back no row removed since.
	callLease = callLimit + time.Minute
	// unansweredAfter is how long a call runs before the feed tells of it: most are answered sooner.
	unansweredAfter = time.Minute
	// openLease is the hold on a table while its account is opened.
	openLease = 2 * time.Minute
	// LoadTimeout bounds one job: the call, once more with another token, and the work around them.
	LoadTimeout = 2*callLimit + openLease
	// recordTimeout bounds the recording of an answer the job's context no longer waits for.
	recordTimeout = 15 * time.Second
	// callRows and callRemovals bound one call, so that little is sent again after one that failed and a
	// long history shares the workers with the other feeds.
	callRows     = 50_000
	callRemovals = 10_000
	// rowsPage is how many rows are read at a time.
	rowsPage = 1000
)

// LoadArgs is the job that makes the call due for one table of a feed.
type LoadArgs struct {
	jobkind.Workspace

	TableID int64 `json:"table_id"`
	// After is the job of the table that ran when this one was queued, 0 for none (jobsAfterRunning).
	After int64 `json:"after,omitempty"`
}

func (LoadArgs) Kind() string { return "warehouse_feed_load" }

// InsertOpts gives a table one job at a time (jobkind.QueuedOnce), and one more to follow a job that runs.
func (LoadArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce(), Queue: jobkind.QueueWarehouseFeeds}
}

// errHeld ends a load before its call: since the table was claimed its feed was paused or turned off, or its
// Connection was paused or deleted.
var errHeld = errors.New("warehousefeeds: the table is not loaded now")

// claim is one job's hold on a table.
type claim struct {
	row       *ent.WarehouseFeedTable
	operation string
	// authorization is the one the call was opened under, as the Connection stores it.
	authorization string
	// account is the one the call is made to.
	account   connections.AccountBinding
	startedAt time.Time
	// leaseEndsAt is until when the call about to be made may write.
	leaseEndsAt time.Time
	// handed says a call was handed over and nothing was heard of it yet: it may still write.
	handed bool
}

// table names the claimed table to the runs of its Connection.
func (c *claim) table() connections.FeedTable {
	return connections.FeedTable{ConnectionID: c.row.Edges.Feed.ConnectionID, Table: c.row.TableName}
}

// askedSince says whether a Member asked for a load since the table, as row has it now, was claimed. The call may
// lack what was written before they did, so it is not the load they asked for.
func (c *claim) askedSince(row *ent.WarehouseFeedTable) bool {
	return row.ExtraLoadAt != nil && (c.row.ExtraLoadAt == nil || !row.ExtraLoadAt.Equal(*c.row.ExtraLoadAt))
}

// answer is what a call that was answered did. code is empty for one that loaded what it was given.
type answer struct {
	code syncrun.ErrorCode
	// incomplete says the database lacks a part of the load anew, so that it has to begin again.
	incomplete bool
	// missing says the database lacks the present table, which an earlier load made.
	missing bool
	load    *load
}

// Load makes the call due for the table, if one is, and yields while more is to be loaded. A call that
// reached no executor leaves the table due, once a pause of its Provider or its account is over. One that was
// never answered keeps the table held until nothing of it can still run.
func (m *Module) Load(ctx context.Context, s *scoped.Scoped, tableID int64) jobrun.Outcome {
	c, err := m.claim(ctx, s, tableID)
	if err != nil || c == nil {
		return jobrun.Outcome{Err: err}
	}
	result, callErr := m.call(ctx, s, c)
	// A job whose own context ended, as when its worker stops, heard nothing of the database.
	stopped := ctx.Err()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()
	switch {
	case result.missing:
		again, err := m.startOverMissing(ctx, s, c)
		return jobrun.Outcome{Err: err, Yield: again && err == nil}
	case result.code != "":
		if result.incomplete {
			// The next call begins the load anew again, under another name.
			if err := claimed(s, c).ClearReload().Exec(ctx); err != nil {
				return jobrun.Outcome{Err: err}
			}
		}
		again, err := m.fail(ctx, s, c, result.code)
		return jobrun.Outcome{Err: err, Yield: again && err == nil}
	case callErr == nil:
		more, err := m.advance(ctx, s, c, result.load)
		return jobrun.Outcome{Err: err, Yield: more && err == nil}
	case errors.Is(callErr, errHeld):
		return jobrun.Outcome{Err: m.release(ctx, s, c, 0)}
	case stopped != nil:
		if !c.handed {
			callErr = errors.Join(callErr, m.release(ctx, s, c, 0))
		}
		return jobrun.Outcome{Err: errors.Join(stopped, callErr)}
	case errors.Is(callErr, providerexecutor.ErrSaturated):
		// The calls of the feed's other tables take the account. This one stays due, so that it keeps its turn, and is
		// called when one of them ends (callNext); its own job asks again in case none tells it.
		return jobrun.Outcome{Err: errors.Join(callErr, giveBack(s, c).Exec(ctx))}
	case !c.handed:
		wait, held := providerexecutor.Postponed(callErr)
		if err := m.release(ctx, s, c, wait); err != nil {
			return jobrun.Outcome{Err: errors.Join(callErr, err)}
		}
		if !held && providerexecutor.NotHandedOver(callErr) {
			slog.WarnContext(ctx, "warehouse feed: the load reached no executor", "table", tableID, "error", callErr)
			return jobrun.Outcome{}
		}
		return jobrun.Outcome{Err: callErr}
	}
	slog.WarnContext(ctx, "warehouse feed: the load was not answered", "table", tableID, "error", callErr)
	code := syncrun.ServiceUnavailable
	if errors.Is(callErr, providerexec.ErrInvalidRequest) {
		// A row the contract does not take, whichever executor runs.
		code = syncrun.RecordsRejected
	}
	_, err = m.fail(ctx, s, c, code) // The next try waits for the end of the lease.
	return jobrun.Outcome{Err: err}
}

// claim takes the table for the call due, or answers nil: nothing is due, another job has it, or its
// Connection or Workspace holds the loads.
func (m *Module) claim(ctx context.Context, s *scoped.Scoped, tableID int64) (*claim, error) {
	operation, now := rand.Text(), m.now()
	n, err := s.WarehouseFeedTable().Update().Where(warehousefeedtable.ID(tableID), m.due(), loadable()).
		SetOperation(operation).SetLeaseEndsAt(now.Add(openLease)).Save(ctx)
	if err != nil || n == 0 {
		return nil, err
	}
	row, err := claimedRow(ctx, s, tableID, operation)
	if ent.IsNotFound(err) {
		return nil, nil //nolint:nilnil // no claim: the Workspace's erase took the row
	}
	if err != nil {
		return nil, err
	}
	return &claim{row: row, operation: operation, startedAt: now}, nil
}

func claimedRow(ctx context.Context, s *scoped.Scoped, tableID int64, operation string) (*ent.WarehouseFeedTable, error) {
	return s.WarehouseFeedTable().Query().
		Where(warehousefeedtable.ID(tableID), warehousefeedtable.Operation(operation)).WithFeed().Only(ctx)
}

// call makes the claimed call. No transaction is open while it runs.
func (m *Module) call(ctx context.Context, s *scoped.Scoped, c *claim) (answer, error) {
	if err := m.startOverIfDue(ctx, s, c); err != nil {
		return answer{}, err
	}
	connectionID := c.row.Edges.Feed.ConnectionID
	var err error
	c.authorization, err = m.connections.SealedAuthorization(ctx, s, connectionID)
	if errors.Is(err, connections.ErrNotFound) {
		return answer{}, errHeld
	}
	if err != nil {
		return answer{}, err
	}
	binding, err := m.connections.GetAccountBinding(ctx, s, connectionID, true)
	if err != nil {
		return unopened(ctx, c, err)
	}
	feed, err := m.connections.WarehouseFeedName(ctx, s, connectionID)
	if err != nil {
		return answer{}, err
	}
	// unanswered is why the last call was not answered, nil when it was.
	var unanswered error
	result, err := m.connections.CallAs(ctx, s, binding, func(as connections.AccountBinding) (answer, bool, error) {
		var result answer
		c.account = as
		result, unanswered = m.loadAs(ctx, s, c, &v1.WarehouseTableTarget{
			Account: as.Account, Feed: feed, Table: contractOf(c.row.TableName), Views: viewsOf(c.row.TableName),
		})
		return result, result.code == syncrun.AuthorizationRejected, unanswered
	})
	switch {
	case err == nil:
		return result, nil
	case unanswered != nil:
		// The refusal of a token before this call says nothing of it.
		return answer{}, unanswered
	}
	// The token was refused and no other was brought. Why not decides what follows: the keys may be as good as ever.
	return unopened(ctx, c, err)
}

// unopened is what a call comes to whose account was not opened, or got no other token: nothing of it can be
// running in the database.
func unopened(ctx context.Context, c *claim, cause error) (answer, error) {
	if errors.Is(cause, connections.ErrNotFound) {
		return answer{}, errHeld
	}
	if _, held := providerexecutor.Postponed(cause); held || ctx.Err() != nil {
		return answer{}, cause
	}
	code := connections.FailureCode(cause)
	if code == syncrun.ServiceUnavailable {
		// Only what did not answer is logged: a refusal is told to the Workspace.
		slog.WarnContext(ctx, "warehouse feed: open the account", "table", c.row.ID, "error", cause)
	}
	return answer{code: code}, nil
}

// loadAs hands target what is to be loaded into it, or has a table loaded anew put in its place.
func (m *Module) loadAs(ctx context.Context, s *scoped.Scoped, c *claim, target *v1.WarehouseTableTarget) (answer, error) {
	if c.row.LoadState == warehousefeedstate.LoadSwapping {
		return m.swap(ctx, s, c, target)
	}
	l, err := m.prepare(ctx, s, c.row)
	if err != nil {
		return answer{}, err
	}
	if target.Reload = l.part(c.row.Reload); target.GetReload() != nil {
		// The views stay over the present table until the swap, which names them.
		target.Views = nil
	} else {
		target.Continues = l.continues()
	}
	// The deadline is set before the lease, so the lease ends later however long either takes.
	ctx, cancel := context.WithTimeout(ctx, callLimit)
	defer cancel()
	if err := m.hold(ctx, s, c); err != nil {
		return answer{}, err
	}
	response, err := m.executor.LoadWarehouseTable(ctx, target, l.removals(), l.rows(ctx, s))
	result, err := c.heard(response, l, err)
	// To a call that continues nothing it is a refusal like any other: a load anew would mend nothing.
	result.missing = target.GetContinues() && response.GetMissingTable()
	return result, err
}

// heard is what the database answered to the call that hands l over, or that nothing was heard of it.
func (c *claim) heard(response interface {
	GetIssue() *v1.Issue
	GetForeignTable() bool
	GetForeignViews() []string
	GetIncompleteReload() bool
}, l *load, err error,
) (answer, error) {
	if err != nil {
		c.handed = !providerexecutor.NotHandedOver(err)
		return answer{}, err
	}
	c.handed = false
	if response.GetIssue().GetKind() != v1.IssueKind_ISSUE_KIND_UNSPECIFIED {
		foreign := response.GetForeignTable() || len(response.GetForeignViews()) != 0
		return answer{code: c.account.LoadFailure(response.GetIssue(), foreign), incomplete: response.GetIncompleteReload()}, nil
	}
	return answer{load: l}, nil
}

// load is what one call hands over, and how far it came.
type load struct {
	table definition
	// versionColumn is the table's column of the version.
	versionColumn string
	// state is the step of the table the call is of.
	state warehousefeedstate.LoadState
	// history is where the passes go on from after a load of the whole history.
	history uint64
	// removalsReadAt is when every removal up to removedTo was read.
	removalsReadAt time.Time
	// removed are the removals of this call, in the order they were written.
	removed []*ent.AnalyticsRemoval
	// before is the oldest transaction running when the call was prepared.
	before uint64
	// preparedAt is when it was: what was written before is in the load.
	preparedAt time.Time
	// version is that of the rows of a table sent whole (definition.whole).
	version int64
	// sent is how many rows the call handed over.
	sent int64
	// removedTo and loadedTo are where the call leaves the two positions of the table.
	removedTo, loadedTo analyticsstore.Mark
	// moreRemovals says the removals did not fit, so no row goes yet: one of them may be of a removed
	// person. more says the rows did not either.
	moreRemovals, more bool
}

// prepare reads the removals of the next call and where it stops. The horizon comes first: what is removed
// after it is found by the call that follows, and so is a row this call read before it changed.
func (m *Module) prepare(ctx context.Context, s *scoped.Scoped, row *ent.WarehouseFeedTable) (*load, error) {
	preparedAt := m.now()
	before, err := m.removals.Horizon(ctx)
	if err != nil {
		return nil, err
	}
	l := loadOf(row)
	l.before, l.preparedAt = before, preparedAt
	l.removed, err = m.removals.List(ctx, s, analyticsstore.Span{
		After: l.removedTo, Before: before, Limit: callRemovals,
	}, lo.Compact([]analyticsremovalkind.Kind{analyticsremovalkind.Contact, l.table.removed}))
	if err != nil {
		return nil, err
	}
	if l.table.whole != nil {
		stamp, err := m.removals.Stamp(ctx)
		if err != nil {
			return nil, err
		}
		l.version = warehouserows.Version(stamp)
	}
	l.moreRemovals = len(l.removed) == callRemovals
	if l.moreRemovals {
		last := l.removed[len(l.removed)-1]
		l.removedTo, l.removalsReadAt = analyticsstore.Mark{XID: last.WrittenXid, Last: last.ID}, last.CreatedAt
	} else {
		l.removedTo, l.removalsReadAt = analyticsstore.Mark{XID: before}, preparedAt
	}
	return l, nil
}

// loadOf is a call that leaves the table where it is.
func loadOf(row *ent.WarehouseFeedTable) *load {
	return &load{
		table: definitionOf(row.TableName), versionColumn: contractOf(row.TableName).GetVersionColumn(),
		state: row.LoadState, history: row.HistoryXid, removalsReadAt: row.RemovalsReadAt,
		removedTo: analyticsstore.Mark{XID: row.RemovedXid, Last: row.RemovedLast},
		loadedTo:  analyticsstore.Mark{XID: row.LoadedXid, Last: row.LoadedLast},
	}
}

// done says that nothing is left of the step the call is of.
func (l *load) done() bool { return !l.moreRemovals && !l.more }

func (l *load) removals() providerexec.WarehouseRemovalList {
	return func(yield func(*v1.WarehouseRemoval, error) bool) {
		for _, removal := range l.removed {
			if removal.SubjectID == nil {
				yield(nil, fmt.Errorf("warehousefeeds: the removal %d names nothing", removal.ID))
				return
			}
			out := &v1.WarehouseRemoval{Removed: &v1.WarehouseRemoval_RowId{RowId: *removal.SubjectID}}
			if removal.Kind == analyticsremovalkind.Contact {
				if *removal.SubjectID == 0 {
					// A release before this one records one for the Erasure of an address that no Contact has.
					continue
				}
				out = &v1.WarehouseRemoval{Removed: &v1.WarehouseRemoval_ContactId{ContactId: *removal.SubjectID}}
			}
			if !yield(out, nil) {
				return
			}
		}
	}
}

// rows reads the rows while they are sent, a page at a time.
func (l *load) rows(ctx context.Context, s *scoped.Scoped) providerexec.WarehouseRowList {
	return func(yield func(*v1.WarehouseRow, error) bool) {
		if l.moreRemovals || l.state == warehousefeedstate.LoadClosing {
			return
		}
		// Where the rows of this step end, and where the next one goes on once they are all sent.
		until, end := l.before, l.before
		if takesHistory(l.state) {
			until, end = everything, l.history
		}
		for sent := 0; sent < callRows; sent += rowsPage {
			page, err := l.page(ctx, s, until)
			if err != nil {
				yield(nil, err)
				return
			}
			for _, r := range page {
				if r.at.XID >= l.before {
					if err := lowestVersion(r.row, l.versionColumn); err != nil {
						yield(nil, err)
						return
					}
				}
				if !yield(r.row, nil) {
					return
				}
				l.loadedTo = r.at
				l.sent++
			}
			if len(page) < rowsPage {
				l.loadedTo = analyticsstore.Mark{XID: end}
				return
			}
		}
		l.more = true
	}
}

// page reads the next rows of the load, those a transaction before until wrote. A table sent whole goes by id.
func (l *load) page(ctx context.Context, s *scoped.Scoped, until uint64) ([]record, error) {
	if l.table.whole != nil {
		return l.table.whole(ctx, s, l.loadedTo.Last, rowsPage, l.version)
	}
	return l.table.rows(ctx, s, analyticsstore.Span{After: l.loadedTo, Before: until, Limit: rowsPage})
}

// hold keeps the table for as long as the call about to be made may write, and counts it as handed over, or
// answers errHeld: the table is not to be loaded any more, or another job took it.
func (m *Module) hold(ctx context.Context, s *scoped.Scoped, c *claim) error {
	c.leaseEndsAt = m.now().Add(callLease)
	n, err := claimed(s, c).Where(loadable()).SetLeaseEndsAt(c.leaseEndsAt).Save(ctx)
	if err == nil && n == 0 {
		return errHeld
	}
	c.handed = err == nil
	return err
}

// claimed is an update of the table only while the claim stands.
func claimed(s *scoped.Scoped, c *claim) *scoped.WarehouseFeedTableScopedUpdate {
	return s.WarehouseFeedTable().Update().Where(warehousefeedtable.ID(c.row.ID), warehousefeedtable.Operation(c.operation))
}

// advance moves the table past what the database took, and says whether more is to be loaded now: until a pass
// has sent all that changed, the next step follows at once. Only after the first load of a table sent whole it
// does not: the next run has everything anyway. A load asked for meanwhile follows at once too.
func (m *Module) advance(ctx context.Context, s *scoped.Scoped, c *claim, l *load) (more bool, err error) {
	err = m.settle(ctx, s, c, func(ts *scoped.Scoped, row *ent.WarehouseFeedTable) error {
		following := l.state == warehousefeedstate.LoadFollowing
		first := l.state == warehousefeedstate.LoadFirst
		after := feedstep.After(l.state, !l.done(), l.table.whole != nil)
		more = after.More
		now := m.now()
		call := connections.FeedCall{StartedAt: c.startedAt, Rows: l.sent, More: !after.Full}
		if err := m.connections.RecordFeedCall(ctx, ts, c.table(), call); err != nil {
			return err
		}
		update := claimed(ts, c).
			SetRemovedXid(l.removedTo.XID).SetRemovedLast(l.removedTo.Last).SetRemovalsReadAt(l.removalsReadAt).
			SetLoadedXid(l.loadedTo.XID).SetLoadedLast(l.loadedTo.Last).
			ClearErrorCode().SetFailures(0).ClearFailingSince().ClearLeaseEndsAt().ClearOperation()
		switch {
		case !more:
			m.schedule(update, row)
			if more = c.askedSince(row); !more {
				update.ClearExtraLoadAt()
			}
		case !row.NextLoadAt.After(now):
			update.SetNextLoadAt(now)
		}
		if l.done() && (first || following) {
			update.SetLastLoadedAt(l.preparedAt)
		}
		if err := update.Exec(ctx); err != nil {
			return err
		}
		if !l.done() || following {
			return nil
		}
		return moveLoad(ctx, ts, row, triggerComplete, func(update *scoped.WarehouseFeedTableScopedUpdate) {
			if l.state == warehousefeedstate.LoadSwapping {
				update.ClearReload().ClearStartOverReason()
			}
		})
	})
	return more && err == nil, err
}

// schedule sets the load of row that follows this one an interval away, unless that of the interval was not due
// yet: it then stays when it was.
func (m *Module) schedule(update *scoped.WarehouseFeedTableScopedUpdate, row *ent.WarehouseFeedTable) {
	if now := m.now(); !row.NextLoadAt.After(now) {
		update.SetNextLoadAt(now.Add(row.Edges.Feed.LoadInterval.Duration()))
	}
}

// settle records what became of the call with the row as it is now, since a Member may have changed the feed
// meanwhile, and holds the row to the end. The tables that waited for the call to end are called then. A feed turned off, or one whose Connection was deleted, has no
// position to move any more, and one turned on again has another load, as a table another job took has: record
// is not called then, and the table is only given back.
func (m *Module) settle(ctx context.Context, s *scoped.Scoped, c *claim, record func(ts *scoped.Scoped, row *ent.WarehouseFeedTable) error) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *scoped.WorkspaceLocked) error {
		ts := lock.Scope()
		row, err := ts.WarehouseFeedTable().Query().Where(
			warehousefeedtable.ID(c.row.ID), warehousefeedtable.Operation(c.operation),
			warehousefeedtable.HasFeedWith(
				warehousefeed.FeedStateNEQ(warehousefeedstate.FeedOff), warehousefeed.HasConnectionWith(connection.DiscardedAtIsNil()),
			),
		).WithFeed().ForUpdate().Only(ctx)
		switch {
		case ent.IsNotFound(err) && c.handed:
			return nil // The call may still write: its lease ends by itself.
		case ent.IsNotFound(err):
			return m.release(ctx, ts, c, 0)
		case err != nil:
			return err
		}
		if err := record(ts, row); err != nil {
			return err
		}
		return m.callNext(ctx, ts, row)
	})
}

// giveBack ends the claim and leaves the table as it was.
func giveBack(s *scoped.Scoped, c *claim) *scoped.WarehouseFeedTableScopedUpdate {
	return claimed(s, c).ClearLeaseEndsAt().ClearOperation()
}

// release gives the table back as it was, its load due after wait.
func (m *Module) release(ctx context.Context, s *scoped.Scoped, c *claim, wait time.Duration) error {
	at := m.now().Add(wait)
	update := giveBack(s, c)
	if c.row.ExtraLoadAt != nil {
		update.SetExtraLoadAt(at)
	}
	if !c.row.NextLoadAt.After(c.startedAt) {
		update.SetNextLoadAt(at)
	}
	return update.Exec(ctx)
}
