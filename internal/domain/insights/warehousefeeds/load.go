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

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds/warehouserows"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

const (
	// callLimit is the deadline of one call. The router ends it first, at the longest the contract gives:
	// a call ended by its caller would say nothing to the breakers.
	callLimit = providerexec.MaxCallDuration + 30*time.Second
	// callLease outlasts callLimit: past the deadline of a call nothing of it runs in the customer's
	// database, so a load that follows an unanswered one brings back no row removed since.
	callLease = callLimit + time.Minute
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
}

func (LoadArgs) Kind() string { return "warehouse_feed_load" }

// InsertOpts gives a table one job at a time (jobkind.QueuedOnce).
func (LoadArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce(), Queue: jobkind.QueueWarehouseFeeds}
}

func loadArgs(workspaceID, tableID int64) LoadArgs {
	return LoadArgs{WorkspaceID: workspaceID, TableID: tableID}
}

func (m *Module) enqueue(ctx context.Context, s *ent.Scoped, tableID int64) error {
	return m.bus.EnqueueNowIn(ctx, s, loadArgs(s.WorkspaceID(), tableID), nil)
}

// claim is one job's hold on a table.
type claim struct {
	row       *ent.WarehouseFeedTable
	operation string
	// authorization is the one the call was opened under, as the Connection stores it.
	authorization string
	startedAt     time.Time
	// leaseEndsAt is until when the call about to be made may write.
	leaseEndsAt time.Time
	// handed says a call was handed over and nothing was heard of it yet: it may still write.
	handed bool
}

// table names the claimed table to the runs of its Connection.
func (c *claim) table() connections.FeedTable {
	return connections.FeedTable{ConnectionID: c.row.Edges.Feed.ConnectionID, Table: c.row.TableName}
}

// errTaken is a claim that another job's has replaced: its own answer moves nothing any more.
var errTaken = errors.New("warehousefeeds: another job took the table")

// answer is what a call that was answered did. code is empty for one that loaded what it was given.
type answer struct {
	code syncrun.ErrorCode
	// incomplete says the database lacks a part of the load anew, so that it has to begin again.
	incomplete bool
	load       *load
}

// Load makes the call due for the table, if one is, and yields while more is to be loaded. A call that
// reached no executor leaves the table due, once a pause of its Provider or its account is over. One that was
// never answered keeps the table held until nothing of it can still run.
func (m *Module) Load(ctx context.Context, s *ent.Scoped, tableID int64) jobrun.Outcome {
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
	case result.code != "":
		if callErr != nil {
			slog.WarnContext(ctx, "warehouse feed: load again with another token", "table", tableID, "error", callErr)
		}
		if result.incomplete {
			// The next call begins the load anew again, under another name.
			if err := claimed(s, c).ClearReload().Exec(ctx); err != nil {
				return jobrun.Outcome{Err: err}
			}
		}
		return jobrun.Outcome{Err: m.fail(ctx, s, c, result.code)}
	case callErr == nil:
		more, err := m.advance(ctx, s, c, result.load)
		return jobrun.Outcome{Err: err, Yield: more && err == nil}
	case stopped != nil:
		if !c.handed {
			callErr = errors.Join(callErr, m.release(ctx, s, c, 0))
		}
		return jobrun.Outcome{Err: errors.Join(stopped, callErr)}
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
	return jobrun.Outcome{Err: m.fail(ctx, s, c, code)}
}

// claim takes the table for the call due, or answers nil: nothing is due, another job has it, or its
// Connection or Workspace holds the loads.
func (m *Module) claim(ctx context.Context, s *ent.Scoped, tableID int64) (*claim, error) {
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

func claimedRow(ctx context.Context, s *ent.Scoped, tableID int64, operation string) (*ent.WarehouseFeedTable, error) {
	return s.WarehouseFeedTable().Query().
		Where(warehousefeedtable.ID(tableID), warehousefeedtable.Operation(operation)).WithFeed().Only(ctx)
}

// call makes the claimed call. No transaction is open while it runs.
func (m *Module) call(ctx context.Context, s *ent.Scoped, c *claim) (answer, error) {
	if err := m.startOverIfDue(ctx, s, c); err != nil {
		return answer{}, err
	}
	connectionID := c.row.Edges.Feed.ConnectionID
	var err error
	if c.authorization, err = m.connections.SealedAuthorization(ctx, s, connectionID); err != nil {
		return answer{}, err
	}
	binding, err := m.connections.GetAccountBinding(ctx, s, connectionID, true)
	if err != nil {
		if _, held := providerexecutor.Postponed(err); held || ctx.Err() != nil {
			return answer{}, err
		}
		slog.WarnContext(ctx, "warehouse feed: open the account", "table", c.row.ID, "error", err)
		return answer{code: connections.FailureCode(err)}, nil
	}
	feed, err := m.connections.WarehouseFeedName(ctx, s, connectionID)
	if err != nil {
		return answer{}, err
	}
	return m.connections.CallAs(ctx, s, binding, func(as connections.AccountBinding) (answer, bool, error) {
		result, err := m.loadAs(ctx, s, c, &v1.WarehouseTableTarget{
			ProviderId: string(as.ProviderID), SettingsVersion: as.Version, Credentials: as.Credentials, Oauth: as.OAuth,
			Feed: feed, Table: contractOf(c.row.TableName),
		})
		return result, result.code == syncrun.AuthorizationRejected, err
	})
}

// loadAs hands target what is to be loaded into it, or has a table loaded anew put in its place.
func (m *Module) loadAs(ctx context.Context, s *ent.Scoped, c *claim, target *v1.WarehouseTableTarget) (answer, error) {
	if c.row.LoadState == warehousefeedstate.LoadSwapping {
		return m.swap(ctx, s, c, target)
	}
	l, err := m.prepare(ctx, s, c.row)
	if err != nil {
		return answer{}, err
	}
	target.Reload = l.part(c.row.Reload)
	// The deadline is set before the lease, so the lease ends later however long either takes.
	ctx, cancel := context.WithTimeout(ctx, callLimit)
	defer cancel()
	if err := m.hold(ctx, s, c); err != nil {
		return answer{}, err
	}
	response, err := m.executor.LoadWarehouseTable(ctx, target, l.removals(), l.rows(ctx, s))
	return c.heard(response, l, err)
}

// heard is what the database answered to the call that hands l over, or that nothing was heard of it.
func (c *claim) heard(response interface {
	GetIssue() *v1.Issue
	GetIncompleteReload() bool
}, l *load, err error,
) (answer, error) {
	if err != nil {
		c.handed = !providerexecutor.NotHandedOver(err)
		return answer{}, err
	}
	c.handed = false
	if response.GetIssue().GetKind() != v1.IssueKind_ISSUE_KIND_UNSPECIFIED {
		return answer{code: connections.IssueCode(response.GetIssue()), incomplete: response.GetIncompleteReload()}, nil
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
	// removed are the removals of this call, in the order they were written.
	removed []*ent.AnalyticsRemoval
	// before is the oldest transaction running when the call was prepared.
	before uint64
	// version is that of the rows of a table sent whole (definition.whole).
	version int64
	// removedAt is the moment up to which the call leaves the table with the removals, and with the changed
	// rows once it is done.
	removedAt time.Time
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
func (m *Module) prepare(ctx context.Context, s *ent.Scoped, row *ent.WarehouseFeedTable) (*load, error) {
	now := m.now()
	before, err := m.removals.Horizon(ctx)
	if err != nil {
		return nil, err
	}
	l := loadOf(row)
	l.before = before
	l.removed, err = m.removals.List(ctx, s, analyticsstore.Span{
		After: l.removedTo, Before: before, Limit: callRemovals,
	}, []analyticsremovalkind.Kind{analyticsremovalkind.Contact, l.table.removed})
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
		l.removedTo = analyticsstore.Mark{XID: last.WrittenXid, Last: last.ID}
	} else {
		l.removedTo, l.removedAt = analyticsstore.Mark{XID: before}, now
	}
	return l, nil
}

// loadOf is a call that leaves the table where it is.
func loadOf(row *ent.WarehouseFeedTable) *load {
	return &load{
		table: definitionOf(row.TableName), versionColumn: contractOf(row.TableName).GetVersionColumn(),
		state: row.LoadState, history: row.HistoryXid, removedAt: row.RemovedAt,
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
				out = &v1.WarehouseRemoval{Removed: &v1.WarehouseRemoval_ContactId{ContactId: *removal.SubjectID}}
			}
			if !yield(out, nil) {
				return
			}
		}
	}
}

// rows reads the rows while they are sent, a page at a time.
func (l *load) rows(ctx context.Context, s *ent.Scoped) providerexec.WarehouseRowList {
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
func (l *load) page(ctx context.Context, s *ent.Scoped, until uint64) ([]record, error) {
	if l.table.whole != nil {
		return l.table.whole(ctx, s, l.loadedTo.Last, rowsPage, l.version)
	}
	return l.table.rows(ctx, s, analyticsstore.Span{After: l.loadedTo, Before: until, Limit: rowsPage})
}

// hold keeps the table for as long as the call about to be made may write, and counts it as handed over.
func (m *Module) hold(ctx context.Context, s *ent.Scoped, c *claim) error {
	c.leaseEndsAt = m.now().Add(callLease)
	n, err := claimed(s, c).SetLeaseEndsAt(c.leaseEndsAt).Save(ctx)
	if err == nil && n == 0 {
		return errTaken
	}
	c.handed = err == nil
	return err
}

// claimed is an update of the table only while the claim stands.
func claimed(s *ent.Scoped, c *claim) *ent.WarehouseFeedTableScopedUpdate {
	return s.WarehouseFeedTable().Update().Where(warehousefeedtable.ID(c.row.ID), warehousefeedtable.Operation(c.operation))
}

// advance moves the table past what the database took, and says whether more is to be loaded now: until a pass
// has sent all that changed, the next step follows at once. Only after the first load of a table sent whole it
// does not: the next run has everything anyway. An answer to a table that was started over meanwhile moves
// nothing, and gives it back.
func (m *Module) advance(ctx context.Context, s *ent.Scoped, c *claim, l *load) (more bool, err error) {
	now := m.now()
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error {
		following := l.state == warehousefeedstate.LoadFollowing
		first := l.state == warehousefeedstate.LoadFirst
		more = !l.done() || (!following && (!first || l.table.whole == nil))
		// A table loaded anew has everything only once it was swapped.
		full := l.done() && l.state != warehousefeedstate.LoadAgain && l.state != warehousefeedstate.LoadClosing
		call := connections.FeedCall{StartedAt: c.startedAt, Rows: l.sent, More: !full}
		if err := m.connections.RecordFeedCall(ctx, ts, c.table(), call); err != nil {
			return err
		}
		update := unmoved(ts, c).
			SetRemovedXid(l.removedTo.XID).SetRemovedLast(l.removedTo.Last).SetRemovedAt(l.removedAt).
			SetLoadedXid(l.loadedTo.XID).SetLoadedLast(l.loadedTo.Last).
			ClearErrorCode().SetFailures(0).ClearFailingSince().
			ClearLeaseEndsAt().ClearOperation().SetNextLoadAt(now)
		if !more {
			update.SetNextLoadAt(now.Add(c.row.Edges.Feed.LoadInterval.Duration())).SetLastLoadedAt(l.removedAt)
		}
		n, err := update.Save(ctx)
		if err != nil {
			return err
		}
		if n == 0 {
			return errTaken
		}
		if !l.done() || following {
			return nil
		}
		return moveLoad(ctx, ts, c.row, triggerComplete, func(update *ent.WarehouseFeedTableScopedUpdate) {
			if l.state == warehousefeedstate.LoadSwapping {
				update.ClearReload().ClearStartOverReason()
			}
		})
	})
	if errors.Is(err, errTaken) {
		return true, m.release(ctx, s, c, 0)
	}
	return more, err
}

// release gives the table back as it was, due after wait.
func (m *Module) release(ctx context.Context, s *ent.Scoped, c *claim, wait time.Duration) error {
	return claimed(s, c).SetNextLoadAt(m.now().Add(wait)).ClearLeaseEndsAt().ClearOperation().Exec(ctx)
}

type trigger string

const (
	// triggerComplete is all there was to do in a step having been done.
	triggerComplete trigger = "complete"
	// triggerStartOver is the table being loaded anew, one that is loaded anew already included.
	triggerStartOver trigger = "startOver"
)

// moveLoad moves the table to its next step, and writes with it what the step changes.
func moveLoad(
	ctx context.Context, s *ent.Scoped, row *ent.WarehouseFeedTable, on trigger, change func(update *ent.WarehouseFeedTableScopedUpdate),
) error {
	storage := lifecycle.Storage[warehousefeedstate.LoadState]{
		Write: func(ctx context.Context, from, to warehousefeedstate.LoadState) (bool, error) {
			update := s.WarehouseFeedTable().Update().Where(warehousefeedtable.ID(row.ID), warehousefeedtable.LoadStateEQ(from)).
				SetLoadState(to)
			change(update)
			n, err := update.Save(ctx)
			return n == 1, err
		},
	}
	m, rewrite := lifecycle.Loaded(row.LoadState, storage.Write)
	m.Configure(warehousefeedstate.LoadFirst).
		Permit(triggerComplete, warehousefeedstate.LoadFollowing).Permit(triggerStartOver, warehousefeedstate.LoadAgain)
	m.Configure(warehousefeedstate.LoadFollowing).Permit(triggerStartOver, warehousefeedstate.LoadAgain)
	m.Configure(warehousefeedstate.LoadAgain).
		Permit(triggerComplete, warehousefeedstate.LoadClosing).InternalTransition(triggerStartOver, rewrite)
	m.Configure(warehousefeedstate.LoadClosing).
		Permit(triggerComplete, warehousefeedstate.LoadSwapping).Permit(triggerStartOver, warehousefeedstate.LoadAgain)
	m.Configure(warehousefeedstate.LoadSwapping).
		Permit(triggerComplete, warehousefeedstate.LoadFollowing).Permit(triggerStartOver, warehousefeedstate.LoadAgain)
	return m.FireCtx(ctx, on)
}
