package connections

import (
	"context"
	"errors"
	"time"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
)

// A stream's import is background work of the app (ADR 0350): a Member starts, pauses and resumes
// it, and a job reads it page by page, committing each page with its position.

var (
	// ErrImportRunning means a start, or a page run one by one, of an import that runs.
	ErrImportRunning = validation.Conflict("connections: the import is already running", i18n.ErrorsStreamImportRunning)
	// ErrImportNotPaused means a resume of an import that was never started or has finished.
	ErrImportNotPaused = validation.Conflict("connections: the import has nothing to resume", i18n.ErrorsStreamImportNotPaused)
	// ErrImportConnectionPaused means a start or a resume of an import of a paused Connection.
	ErrImportConnectionPaused = validation.Conflict("connections: the Connection is paused", i18n.ErrorsStreamImportConnectionPaused)
)

const (
	// importFailureLimit is how many reads in a row may fail before a run fails.
	importFailureLimit = 8
	importRetryDelay   = 10 * time.Second
	importRetryCeiling = 10 * time.Minute
)

// StreamImportArgs is the job that reads the running import of one stream.
type StreamImportArgs struct {
	jobkind.Workspace

	ConnectionID int64  `json:"connection_id"`
	StreamID     string `json:"stream_id"`
}

func (StreamImportArgs) Kind() string { return "connection_stream_import" }

// InsertOpts gives a stream one job at a time (jobkind.QueuedOnce).
func (StreamImportArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce(), Queue: jobkind.QueueHTTPCalls}
}

// StreamImport is the saved configuration of a stream's import and where its run stands.
type StreamImport struct {
	State      importstream.Phase
	SyncMode   string
	Parameters map[string]string
	Mode       customerimportmode.Mode
	Fields     []string
	Progress   importstream.Progress
}

// importHeld says whether the runs of row's streams wait: the Connection is paused, or stopped by
// settings the app cannot use (ADR 0349).
func importHeld(ctx context.Context, s *ent.Scoped, row *ent.Connection) (bool, error) {
	if row.Paused {
		return true, nil
	}
	state, err := readState(ctx, s, row.ID)
	if err != nil {
		return false, err
	}
	return settingsStandingOf(state) == settingsStopped, nil
}

// streamImport shows where the run of a stream stands: a held run waits, so it shows as paused.
func streamImport(state importstream.State, held bool) StreamImport {
	phase := state.Progress.Phase
	if phase == importstream.InProgress && held {
		phase = importstream.Paused
	}
	return StreamImport{
		State: phase, SyncMode: state.Settings.SyncMode, Parameters: state.Settings.Parameters,
		Mode: state.Settings.Mode, Fields: state.Settings.Fields, Progress: state.Progress,
	}
}

// ReadStreamImport reads what is kept of a stream's import. It calls no Provider.
func (m *Module) ReadStreamImport(ctx context.Context, s *ent.Scoped, target ImportTarget) (StreamImport, error) {
	row, state, err := m.readImportStream(ctx, s, target.ConnectionID, target.StreamID)
	if err != nil {
		return StreamImport{}, err
	}
	held, err := importHeld(ctx, s, row)
	if err != nil {
		return StreamImport{}, err
	}
	return streamImport(state, held), nil
}

// StreamReader is what the stream reads, as its Provider declares it.
func (m *Module) StreamReader(ctx context.Context, s *ent.Scoped, target ImportTarget) (v1.ImportReader, error) {
	row, err := m.readImportConnection(ctx, s, target.ConnectionID)
	if err != nil {
		return 0, err
	}
	source, err := m.catalog.DataSource(ctx, row.ProviderID)
	if err != nil {
		return 0, err
	}
	stream, err := providercatalog.ImportStream(source, target.StreamID)
	return stream.GetReader(), err
}

// importSettings checks settings against what the stream declares and keeps what its reader takes.
func importSettings(access importAccess, settings importstream.Settings) (importstream.Settings, error) {
	reader := access.stream.GetReader()
	if reader == v1.ImportReader_IMPORT_READER_CUSTOMERS {
		return customerSelection(access.account, access.stream, settings)
	}
	if err := providercatalog.ValidateImportStream(access.stream, reader, settings.SyncMode, settings.Parameters); err != nil {
		return importstream.Settings{}, err
	}
	kept := importstream.Settings{SyncMode: settings.SyncMode, Parameters: settings.Parameters}
	if reader == v1.ImportReader_IMPORT_READER_EVENTS {
		kept.Mode = customerimportmode.All
	}
	return kept, nil
}

// SaveStreamImport saves what a stream's import reads. Changed settings end its run.
func (m *Module) SaveStreamImport(ctx context.Context, s *ent.Scoped, target ImportTarget, settings importstream.Settings) (StreamImport, error) {
	access, err := m.requireImportStream(ctx, s, target.ConnectionID, target.StreamID)
	if err != nil {
		return StreamImport{}, err
	}
	next, err := importSettings(access, settings)
	if err != nil {
		return StreamImport{}, err
	}
	if _, err := m.saveImportSettings(ctx, s, target.ConnectionID, access.account, target.StreamID, next); err != nil {
		return StreamImport{}, err
	}
	return m.ReadStreamImport(ctx, s, target)
}

// StartStreamImport starts a run from the beginning with the saved settings.
func (m *Module) StartStreamImport(ctx context.Context, s *ent.Scoped, target ImportTarget) (StreamImport, error) {
	return m.run(ctx, s, target, func(state importstream.State) (importstream.State, error) {
		if state.Progress.Phase == importstream.InProgress {
			return state, ErrImportRunning
		}
		return importstream.State{Settings: state.Settings, Revision: state.Revision}, nil
	})
}

// ResumeStreamImport goes on with a paused or failed run from its position. A run that goes on
// already is left as it is.
func (m *Module) ResumeStreamImport(ctx context.Context, s *ent.Scoped, target ImportTarget) (StreamImport, error) {
	return m.run(ctx, s, target, func(state importstream.State) (importstream.State, error) {
		switch state.Progress.Phase {
		case importstream.InProgress, importstream.Paused, importstream.Failed:
			return state, nil
		case importstream.Idle, importstream.Complete:
		}
		return state, ErrImportNotPaused
	})
}

// run sets a stream's import running from the position from gives, with its job, once the account
// can read the stream with its saved settings.
func (m *Module) run(ctx context.Context, s *ent.Scoped, target ImportTarget, from func(importstream.State) (importstream.State, error)) (StreamImport, error) {
	id, streamID := target.ConnectionID, target.StreamID
	row, saved, err := m.readImportStream(ctx, s, id, streamID)
	if err != nil {
		return StreamImport{}, err
	}
	if row.Paused {
		return StreamImport{}, ErrImportConnectionPaused
	}
	if _, err := from(saved); err != nil {
		return StreamImport{}, err
	}
	access, err := m.requireImportStream(ctx, s, id, streamID)
	if err != nil {
		return StreamImport{}, err
	}
	if access.stream.GetReader() == v1.ImportReader_IMPORT_READER_CUSTOMERS && saved.Settings.Mode == customerimportmode.Disabled {
		return StreamImport{}, errCustomerImportDisabled
	}
	if _, err := importSettings(access, saved.Settings); err != nil {
		return StreamImport{}, err
	}
	err = m.bus.WithinWorkspaceLockEnqueueTx(ctx, s, func(lock *ent.WorkspaceLocked, _ events.Publisher, q events.Enqueuer) error {
		ts := lock.Scope()
		_, state, err := m.readImportStream(ctx, ts, id, streamID)
		if err != nil {
			return err
		}
		next, err := from(state)
		if err != nil || next.Progress.Phase == importstream.InProgress {
			return err
		}
		next.Progress.Phase, next.Progress.Failures = importstream.InProgress, 0
		next.Revision++
		if err := m.saveStreamIn(ctx, lock, id, access.account, streamUpdate{id: streamID, state: next}); err != nil {
			return err
		}
		return q.Enqueue(ctx, StreamImportArgs{Workspace: jobkind.Workspace{WorkspaceID: ts.WorkspaceID()}, ConnectionID: id, StreamID: streamID}, nil)
	})
	if err != nil {
		return StreamImport{}, err
	}
	return m.ReadStreamImport(ctx, s, target)
}

// PauseStreamImport stops a run until it is resumed. A page being read is dropped. An import that
// does not run is left as it is.
func (m *Module) PauseStreamImport(ctx context.Context, s *ent.Scoped, target ImportTarget) (StreamImport, error) {
	id, streamID := target.ConnectionID, target.StreamID
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := lock.Scope()
		_, state, err := m.readImportStream(ctx, ts, id, streamID)
		if err != nil || state.Progress.Phase != importstream.InProgress {
			return err
		}
		state.Progress.Phase = importstream.Paused
		state.Revision++
		return writeStreamState(ctx, ts, id, streamID, state)
	})
	if err != nil {
		return StreamImport{}, err
	}
	return m.ReadStreamImport(ctx, s, target)
}

// WorkImportInput is one try of a stream's import job: the stream, how the records of what it reads
// are applied, and when the try yields.
type WorkImportInput struct {
	Target  ImportTarget
	Prepare func(v1.ImportReader) PrepareImportEffects
	Until   time.Time
}

// WorkStreamImport reads the running import of a stream page by page until it ends, is paused or the
// try's time is up, when the job yields and its next try goes on. A read that fails is tried again
// after a growing wait, from the last committed page, and fails the run after importFailureLimit in a
// row. A try of a Connection that is held or gone ends at once: the sweep queues it again
// (ImportsDue).
func (m *Module) WorkStreamImport(ctx context.Context, s *ent.Scoped, in WorkImportInput) jobrun.Outcome {
	for {
		done, out := m.workPage(ctx, s, in)
		if out.Err != nil && errors.Is(ctx.Err(), context.Canceled) {
			return jobrun.Outcome{Err: out.Err, Yield: true}
		}
		if done {
			return out
		}
		if !m.now().Before(in.Until) {
			return jobrun.Outcome{Yield: true}
		}
	}
}

// workPage reads and commits one page of a running import; done ends the try with out.
func (m *Module) workPage(ctx context.Context, s *ent.Scoped, in WorkImportInput) (done bool, out jobrun.Outcome) {
	id, streamID := in.Target.ConnectionID, in.Target.StreamID
	row, saved, err := m.readImportStream(ctx, s, id, streamID)
	if errors.Is(err, ErrNotFound) {
		return true, jobrun.Outcome{}
	}
	if err != nil {
		return true, jobrun.Outcome{Err: err}
	}
	held, err := importHeld(ctx, s, row)
	if err != nil {
		return true, jobrun.Outcome{Err: err}
	}
	if saved.Progress.Phase != importstream.InProgress || held {
		return true, jobrun.Outcome{}
	}
	access, err := m.requireImportStream(ctx, s, id, streamID)
	if err != nil {
		return m.failPage(ctx, s, in.Target, saved.Revision, err)
	}
	step, err := m.readStep(ctx, row, importStep{target: in.Target, access: access, saved: saved, next: saved}, in.Prepare(access.stream.GetReader()))
	if err != nil {
		return true, jobrun.Outcome{Err: err}
	}
	if step.err != nil {
		return m.failPage(ctx, s, in.Target, saved.Revision, step.err)
	}
	progress, err := m.commitStep(ctx, s, step, importstream.InProgress)
	switch {
	case errors.Is(err, errImportUnavailable):
		// The account changed under the page: the next one is read with what it holds now.
		return false, jobrun.Outcome{}
	case err != nil:
		return true, jobrun.Outcome{Err: err}
	case progress.Phase == importstream.Failed:
		// commitStep stopped the run on records it could not apply.
		return m.failPage(ctx, s, in.Target, saved.Revision+1, errImportUnavailable)
	}
	return progress.Phase != importstream.InProgress, jobrun.Outcome{}
}

// failPage counts a failed read of the run at revision: the run waits to be tried again, or fails.
// A run written meanwhile is read anew.
func (m *Module) failPage(ctx context.Context, s *ent.Scoped, target ImportTarget, revision int64, cause error) (bool, jobrun.Outcome) {
	if errors.Is(ctx.Err(), context.Canceled) {
		return true, jobrun.Outcome{Err: cause}
	}
	var wait time.Duration
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := lock.Scope()
		_, state, err := m.readImportStream(ctx, ts, target.ConnectionID, target.StreamID)
		if err != nil || state.Revision != revision {
			return err
		}
		state.Progress.Failures++
		state.Revision++
		if state.Progress.Failures < importFailureLimit {
			state.Progress.Phase = importstream.InProgress
			wait = min(importRetryDelay<<(state.Progress.Failures-1), importRetryCeiling)
		} else {
			state.Progress.Phase = importstream.Failed
		}
		return writeStreamState(ctx, ts, target.ConnectionID, target.StreamID, state)
	})
	if err != nil {
		return true, jobrun.Outcome{Err: err}
	}
	return true, jobrun.Outcome{Wait: wait}
}

// DueImport names a running import, and its Workspace.
type DueImport struct {
	WorkspaceID  int64
	ConnectionID int64
	StreamID     string
}

// ImportsDue lists, across Workspaces, the running imports of the kept, unheld Connections of the
// live Workspaces: those the periodic sweep queues a job for, one whose job waits or works already
// getting none beside it.
func (m *Module) ImportsDue(ctx context.Context, u *ent.Unscoped) ([]DueImport, error) {
	rows, err := u.ConnectionImportStream.Query().
		Where(running(), connectionimportstream.HasConnectionWith(
			connection.Paused(false), connection.DiscardedAtIsNil(), connection.HasWorkspaceWith(workspaces.Live()),
			connection.HasProviderStateWith(connectionproviderstate.SettingsStoppedAtIsNil()),
		)).
		Order(ent.Asc(connectionimportstream.FieldID)).
		Select(connectionimportstream.FieldID, connectionimportstream.FieldWorkspaceID, connectionimportstream.FieldConnectionID,
			connectionimportstream.FieldStreamID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	due := make([]DueImport, len(rows))
	for i, row := range rows {
		due[i] = DueImport{WorkspaceID: row.WorkspaceID, ConnectionID: row.ConnectionID, StreamID: row.StreamID}
	}
	return due, nil
}

func running() predicate.ConnectionImportStream {
	return func(s *sql.Selector) {
		s.Where(sqljson.ValueEQ(connectionimportstream.FieldProgress, string(importstream.InProgress), sqljson.Path("Phase")))
	}
}
