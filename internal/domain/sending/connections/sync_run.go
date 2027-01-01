package connections

import (
	"context"
	"errors"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionsyncrun"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/syncedrecords"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// A Sync run is one execution of an Import stream (ADR 0350). Every write of one is under the
// Workspace lock, in the transaction that writes what of the stream it records. The runs of a Warehouse
// feed are in feed_run.go, and the reads of ad spend in spend_run.go.
//
// An import's run lasts from a start to the import's end: its jobs, pauses and retries are the run,
// and a resume of a failed import goes on in it. A reconciliation's run lasts until its window is
// read whole or a read of it fails; the failed run then covers every retry, until a read succeeds
// and begins the next. Of the reconciliations in a row that found nothing only the newest is kept,
// so that a quiet stream holds one run and not one every few minutes.

// SyncRun is a run as a caller reads it.
type SyncRun struct {
	ID         int64
	Kind       syncrun.Kind
	RunState   syncrun.State
	StartedAt  time.Time
	FinishedAt *time.Time
	Counts     importstream.Progress
	// Error is the last failed read, of a failed run or of a running one that waits to try again.
	Error *SyncRunError
	// LastSkipped is the last record the run could not take, nil when it took them all.
	LastSkipped *syncedrecords.SkippedRecord
}

// SyncRunError is why a read failed and what to do about it.
type SyncRunError struct {
	Code   syncrun.ErrorCode
	Action syncrun.Action
}

// FailureCode names, from the app's own closed set, why an account did not open, or a read or a load through
// it failed. It reads the kind of the error and never its text. What no kind names did not answer.
func FailureCode(cause error) syncrun.ErrorCode {
	if refused, ok := errors.AsType[*issueError](cause); ok {
		switch refused.issue {
		case IssueInvalidCredentials:
			return syncrun.AuthorizationRejected
		case IssueSetupRequired:
			return syncrun.SetupRequired
		case IssueRequestRefused:
			return syncrun.RequestRefused
		case IssueUnsupported:
			return syncrun.StreamUnsupported
		case IssueTemporarilyUnavailable:
			return syncrun.ServiceUnavailable
		case "", IssuePermissionDenied:
			return syncrun.PermissionDenied
		}
	}
	switch {
	case errors.Is(cause, syncedrecords.ErrRejected):
		return syncrun.RecordsRejected
	case errors.Is(cause, errOAuthRequired), errors.Is(cause, errSettingsUnusable), errors.Is(cause, errSettingsChanged):
		return syncrun.AuthorizationRejected
	case errors.Is(cause, providercatalog.ErrSetupUnsupported):
		return syncrun.StreamUnsupported
	case errors.Is(cause, errImportUnavailable), errors.Is(cause, ErrVerificationUnavailable):
		return syncrun.ServiceUnavailable
	}
	if refusal, ok := errors.AsType[*validation.RefusalError](cause); ok && refusal.Kind() != validation.KindUnavailable {
		return syncrun.SettingsRejected
	}
	return syncrun.ServiceUnavailable
}

// ListSyncRuns reads a page of a stream's runs, newest first, for a caller who may take what its
// import brings.
func (m *Module) ListSyncRuns(ctx context.Context, s *scoped.Scoped, command StreamImportCommand, p pagination.Params) (pagination.Page[SyncRun], error) {
	if err := m.requireAuthority(ctx, s, command); err != nil {
		return pagination.Page[SyncRun]{}, err
	}
	return m.ListSyncRunsWithoutAuthority(ctx, s, command.Target, p)
}

// ListSyncRunsWithoutAuthority is ListSyncRuns for whoever the surface admitted: it asks nothing
// about what the stream brings.
func (m *Module) ListSyncRunsWithoutAuthority(ctx context.Context, s *scoped.Scoped, target ImportTarget, p pagination.Params) (pagination.Page[SyncRun], error) {
	var none pagination.Page[SyncRun]
	id, streamID := target.ConnectionID, target.StreamID
	row, state, err := m.readImportStream(ctx, s, id, streamID)
	if err != nil {
		return none, err
	}
	held, err := streamsHeld(ctx, s, row)
	if err != nil {
		return none, err
	}
	rows, err := pagination.List(ctx, p, streamRuns(s, target).Order(ent.Desc(connectionsyncrun.FieldID)))
	if err != nil {
		return none, err
	}
	// A running run of a stream nothing reads now waits.
	waits := map[syncrun.Kind]bool{
		syncrun.Import:         held || state.Phase == importstream.Paused,
		syncrun.Reconciliation: held || row.AuthorizationEncrypted == "",
	}
	return rows.Map(func(run *ent.ConnectionSyncRun) SyncRun {
		return readRun(run, waits[run.Kind])
	}), nil
}

// readRun is the run as a caller reads it. waits says that nothing reads its stream now.
func readRun(run *ent.ConnectionSyncRun, waits bool) SyncRun {
	read := SyncRun{
		ID: run.ID, Kind: run.Kind, RunState: run.RunState, StartedAt: run.StartedAt, FinishedAt: run.FinishedAt,
		Counts: importstream.Progress{Created: run.Created, Updated: run.Updated, Skipped: run.Skipped, Processed: run.Processed},
	}
	if read.RunState == syncrun.Running && waits {
		read.RunState = syncrun.Paused
	}
	if run.ErrorCode != nil {
		read.Error = &SyncRunError{Code: *run.ErrorCode, Action: run.ErrorCode.Action()}
	}
	if run.SkipReason != nil {
		read.LastSkipped = &syncedrecords.SkippedRecord{ID: lo.FromPtr(run.SkippedRecordID), Reason: *run.SkipReason}
	}
	return read
}

// streamRuns are the runs of an Import stream. A table of a Warehouse feed may have the name of one.
func streamRuns(s *scoped.Scoped, target ImportTarget) *ent.ConnectionSyncRunQuery {
	return runsOf(s, target, syncrun.Import, syncrun.Reconciliation)
}

func runsOf(s *scoped.Scoped, target ImportTarget, kinds ...syncrun.Kind) *ent.ConnectionSyncRunQuery {
	return s.ConnectionSyncRun().Query().Where(
		connectionsyncrun.ConnectionID(target.ConnectionID), connectionsyncrun.StreamID(target.StreamID), connectionsyncrun.KindIn(kinds...),
	)
}

// latestRun is the stream's newest run of kind, nil when it has none.
func latestRun(ctx context.Context, s *scoped.Scoped, target ImportTarget, kind syncrun.Kind) (*ent.ConnectionSyncRun, error) {
	run, err := runsOf(s, target, kind).Order(ent.Desc(connectionsyncrun.FieldID)).First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return run, err
}

func createRun(ctx context.Context, s *scoped.Scoped, target ImportTarget, kind syncrun.Kind, started time.Time) (*ent.ConnectionSyncRun, error) {
	return s.ConnectionSyncRun().Create().SetConnectionID(target.ConnectionID).SetStreamID(target.StreamID).
		SetKind(kind).SetRunState(syncrun.Running).SetStartedAt(started).Save(ctx)
}

// stopRun ends the stream's running run of kind short of its end.
func stopRun(ctx context.Context, s *scoped.Scoped, target ImportTarget, kind syncrun.Kind, at time.Time) error {
	run, err := latestRun(ctx, s, target, kind)
	if err != nil || run == nil || run.RunState != syncrun.Running {
		return err
	}
	return moveRun(ctx, s, run, syncrun.Stopped, func(u *scoped.ConnectionSyncRunScopedUpdate) { u.SetFinishedAt(at).ClearErrorCode() })
}

// importRun is the import's latest run, or a new one begun at started when it has none: the sweep
// removed that of an import that waited longer than a run is kept.
func importRun(ctx context.Context, s *scoped.Scoped, target ImportTarget, started *time.Time) (*ent.ConnectionSyncRun, error) {
	run, err := latestRun(ctx, s, target, syncrun.Import)
	if err != nil || run != nil {
		return run, err
	}
	return createRun(ctx, s, target, syncrun.Import, *started)
}

// runImport puts the import into a run: a new one from the beginning, and otherwise the one that was
// paused or failed, or a new one holding the counts so far when the sweep removed that.
func (m *Module) runImport(ctx context.Context, s *scoped.Scoped, target ImportTarget, progress importstream.Progress, fromBeginning bool) error {
	if fromBeginning {
		if err := stopRun(ctx, s, target, syncrun.Import, m.now()); err != nil {
			return err
		}
		_, err := createRun(ctx, s, target, syncrun.Import, *progress.StartedAt)
		return err
	}
	run, err := importRun(ctx, s, target, progress.StartedAt)
	if err != nil {
		return err
	}
	return moveRun(ctx, s, run, syncrun.Running, func(u *scoped.ConnectionSyncRunScopedUpdate) {
		u.ClearFinishedAt().ClearErrorCode().
			SetCreated(progress.Created).SetUpdated(progress.Updated).SetSkipped(progress.Skipped).SetProcessed(progress.Processed)
	})
}

// recordImportPage records the import's counts after a committed page, and its end.
func (m *Module) recordImportPage(ctx context.Context, s *scoped.Scoped, target ImportTarget, applied syncedrecords.Applied, complete bool) error {
	run, err := importRun(ctx, s, target, applied.StartedAt)
	if err != nil {
		return err
	}
	// A run ended because its stream was not offered goes on with the import.
	to := syncrun.Running
	if complete {
		to = syncrun.Succeeded
	}
	return moveRun(ctx, s, run, to, func(u *scoped.ConnectionSyncRunScopedUpdate) {
		u.ClearErrorCode().
			SetCreated(applied.Created).SetUpdated(applied.Updated).SetSkipped(applied.Skipped).SetProcessed(applied.Processed)
		keepSkipped(u, applied.LastSkipped)
		if complete {
			u.SetFinishedAt(m.now())
		} else {
			u.ClearFinishedAt()
		}
	})
}

// recordImportFailure records why a read of the import failed, and ends the run of one given up.
func (m *Module) recordImportFailure(ctx context.Context, s *scoped.Scoped, target ImportTarget, code syncrun.ErrorCode, givenUp bool) error {
	run, err := latestRun(ctx, s, target, syncrun.Import)
	if err != nil || run == nil {
		return err
	}
	to := syncrun.Running
	if givenUp {
		to = syncrun.Failed
	}
	return moveRun(ctx, s, run, to, func(u *scoped.ConnectionSyncRunScopedUpdate) {
		u.SetErrorCode(code)
		if givenUp {
			u.SetFinishedAt(m.now())
		} else {
			u.ClearFinishedAt()
		}
	})
}

// endImportRun ends the import's running run with a failure no retry of its own mends.
func (m *Module) endImportRun(ctx context.Context, s *scoped.Scoped, target ImportTarget, code syncrun.ErrorCode) error {
	run, err := latestRun(ctx, s, target, syncrun.Import)
	if err != nil || run == nil || run.RunState != syncrun.Running {
		return err
	}
	return moveRun(ctx, s, run, syncrun.Failed, func(u *scoped.ConnectionSyncRunScopedUpdate) { u.SetErrorCode(code).SetFinishedAt(m.now()) })
}

// recordReconciliationPage adds a committed page of a window to the reconciliation's run, which
// began at started when the page is its first, and ends the run of a window read whole.
func (m *Module) recordReconciliationPage(ctx context.Context, s *scoped.Scoped, target ImportTarget, started time.Time, page syncedrecords.Applied, complete bool) error {
	run, err := latestRun(ctx, s, target, syncrun.Reconciliation)
	if err != nil {
		return err
	}
	if run == nil || run.RunState != syncrun.Running {
		if run, err = createRun(ctx, s, target, syncrun.Reconciliation, started); err != nil {
			return err
		}
	}
	to := run.RunState
	if complete {
		to = syncrun.Succeeded
	}
	err = moveRun(ctx, s, run, to, func(u *scoped.ConnectionSyncRunScopedUpdate) {
		u.ClearErrorCode().AddCreated(page.Created).AddUpdated(page.Updated).AddSkipped(page.Skipped).AddProcessed(page.Processed)
		keepSkipped(u, page.LastSkipped)
		if complete {
			u.SetFinishedAt(m.now())
		}
	})
	if err != nil || !complete {
		return err
	}
	run, err = s.ConnectionSyncRun().Get(ctx, run.ID)
	if err != nil || !foundNothing(run) {
		return err
	}
	previous, err := streamRuns(s, target).Where(connectionsyncrun.IDLT(run.ID)).Order(ent.Desc(connectionsyncrun.FieldID)).First(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil || previous.Kind != syncrun.Reconciliation || previous.RunState != syncrun.Succeeded || !foundNothing(previous) {
		return err
	}
	return s.ConnectionSyncRun().DeleteOneID(previous.ID).Exec(ctx)
}

// keepSkipped keeps the page's last skipped record as the run's; a page that skipped none leaves the
// run's as it was.
func keepSkipped(u *scoped.ConnectionSyncRunScopedUpdate, last *syncedrecords.SkippedRecord) {
	if last != nil {
		u.SetSkippedRecordID(last.ID).SetSkipReason(last.Reason)
	}
}

func foundNothing(run *ent.ConnectionSyncRun) bool {
	return run.Created == 0 && run.Updated == 0 && run.Skipped == 0 && run.Processed == 0
}

// recordReconciliationFailure records a failed read of a window: in the failed run that covers the
// retries since the last success, and otherwise in the run that was reading, or a new one.
func (m *Module) recordReconciliationFailure(ctx context.Context, s *scoped.Scoped, target ImportTarget, started time.Time, code syncrun.ErrorCode) error {
	run, err := latestRun(ctx, s, target, syncrun.Reconciliation)
	if err != nil {
		return err
	}
	if run == nil || run.RunState != syncrun.Running && run.RunState != syncrun.Failed {
		if run, err = createRun(ctx, s, target, syncrun.Reconciliation, started); err != nil {
			return err
		}
	}
	return moveRun(ctx, s, run, syncrun.Failed, func(u *scoped.ConnectionSyncRunScopedUpdate) { u.SetErrorCode(code).SetFinishedAt(m.now()) })
}
