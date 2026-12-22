package connections

import (
	"context"
	"errors"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerfeatures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// A stream's import is background work of the app (ADR 0350): a Member starts, pauses and resumes
// it, and a job reads it page by page, committing each page with its position. The same job reads
// the stream's reconciliation when it is due, so one job at a time works a stream.

var (
	// ErrImportRunning means a start of an import that runs.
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

// StreamReadArgs is the job that reads what is due of one stream: its running import, or the window
// of its reconciliation.
type StreamReadArgs struct {
	jobkind.Workspace

	ConnectionID int64  `json:"connection_id"`
	StreamID     string `json:"stream_id"`
}

func (StreamReadArgs) Kind() string { return "connection_stream_read" }

// InsertOpts gives a stream one job at a time (jobkind.QueuedOnce).
func (StreamReadArgs) InsertOpts() river.InsertOpts {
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

// ReadStreamImport reads what is kept of a stream's import. It calls no Provider. A command with no
// Allow reads for whoever the surface admitted.
func (m *Module) ReadStreamImport(ctx context.Context, s *ent.Scoped, command StreamImportCommand) (StreamImport, error) {
	if command.Allow != nil {
		if err := m.allow(ctx, s, command); err != nil {
			return StreamImport{}, err
		}
	}
	target := command.Target
	row, state, err := m.readImportStream(ctx, s, target.ConnectionID, target.StreamID)
	if err != nil {
		return StreamImport{}, err
	}
	held, err := importHeld(ctx, s, row)
	if err != nil {
		return StreamImport{}, err
	}
	// A run of a stream the adapter no longer offers waits like a held one.
	offered, err := m.streamOffered(ctx, s, row, target.StreamID, true)
	if err != nil {
		return StreamImport{}, err
	}
	return streamImport(state, held || !offered), nil
}

// StreamImportCommand names a stream's import a caller reads or drives. Allow refuses the caller by
// what the stream reads, which only its Provider declares.
type StreamImportCommand struct {
	Target ImportTarget
	Allow  func(v1.ImportReader) error
}

// allow asks command.Allow about what the stream reads: UNSPECIFIED of a stream the Provider no
// longer offers.
func (m *Module) allow(ctx context.Context, s *ent.Scoped, command StreamImportCommand) error {
	row, err := m.readImportConnection(ctx, s, command.Target.ConnectionID)
	if err != nil {
		return err
	}
	source, err := m.catalog.DataSource(ctx, row.ProviderID)
	if err != nil && !errors.Is(err, providercatalog.ErrSetupUnsupported) {
		return err
	}
	stream, err := providercatalog.ImportStream(source, command.Target.StreamID)
	if err != nil && !errors.Is(err, providercatalog.ErrSetupUnsupported) {
		return err
	}
	return command.Allow(stream.GetReader())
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
func (m *Module) SaveStreamImport(ctx context.Context, s *ent.Scoped, command StreamImportCommand, settings importstream.Settings) (StreamImport, error) {
	if err := m.allow(ctx, s, command); err != nil {
		return StreamImport{}, err
	}
	target := command.Target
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
	return m.ReadStreamImport(ctx, s, StreamImportCommand{Target: target})
}

// StreamImportPatch is a change of a stream's saved import: a Mode or Fields left out keeps its value.
type StreamImportPatch struct {
	SyncMode   string
	Parameters map[string]string
	Mode       *customerimportmode.Mode
	Fields     []string
}

// PatchStreamImport saves a change of what a stream's import reads, as SaveStreamImport does.
func (m *Module) PatchStreamImport(ctx context.Context, s *ent.Scoped, command StreamImportCommand, patch StreamImportPatch) (StreamImport, error) {
	saved, err := m.ReadStreamImport(ctx, s, command)
	if err != nil {
		return StreamImport{}, err
	}
	next := importstream.Settings{SyncMode: patch.SyncMode, Parameters: patch.Parameters, Mode: saved.Mode, Fields: saved.Fields}
	if patch.Mode != nil {
		next.Mode = *patch.Mode
	}
	if patch.Fields != nil {
		next.Fields = patch.Fields
	}
	return m.SaveStreamImport(ctx, s, command, next)
}

// StartStreamImport starts a run from the beginning with the saved settings.
func (m *Module) StartStreamImport(ctx context.Context, s *ent.Scoped, command StreamImportCommand) (StreamImport, error) {
	return m.run(ctx, s, command, func(state importstream.State) (importstream.State, error) {
		if state.Progress.Phase == importstream.InProgress {
			return state, ErrImportRunning
		}
		return importstream.State{Settings: state.Settings, Revision: state.Revision}, nil
	})
}

// ResumeStreamImport goes on with a paused or failed run from its position. A run that goes on
// already is left as it is.
func (m *Module) ResumeStreamImport(ctx context.Context, s *ent.Scoped, command StreamImportCommand) (StreamImport, error) {
	return m.run(ctx, s, command, func(state importstream.State) (importstream.State, error) {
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
func (m *Module) run(ctx context.Context, s *ent.Scoped, command StreamImportCommand, from func(importstream.State) (importstream.State, error)) (StreamImport, error) {
	if err := m.allow(ctx, s, command); err != nil {
		return StreamImport{}, err
	}
	target := command.Target
	id, streamID := target.ConnectionID, target.StreamID
	row, saved, err := m.readImportStream(ctx, s, id, streamID)
	if err != nil {
		return StreamImport{}, err
	}
	if row.Paused {
		return StreamImport{}, ErrImportConnectionPaused
	}
	if err := m.requireDeclaredStream(ctx, s, id, streamID); err != nil {
		return StreamImport{}, err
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
		fromBeginning := next.Progress.StartedAt == nil
		if fromBeginning {
			next.Progress.StartedAt = new(m.now())
		}
		next.Revision++
		if err := m.saveStreamIn(ctx, lock, id, access.account, streamUpdate{id: streamID, state: next}); err != nil {
			return err
		}
		if err := m.runImport(ctx, ts, target, next.Progress, fromBeginning); err != nil {
			return err
		}
		// A try of this stream may still wait out the retry of the run it replaces.
		return q.EnqueueNow(ctx, StreamReadArgs{WorkspaceID: ts.WorkspaceID(), ConnectionID: id, StreamID: streamID}, nil)
	})
	if err != nil {
		return StreamImport{}, err
	}
	return m.ReadStreamImport(ctx, s, StreamImportCommand{Target: target})
}

// PauseStreamImport stops a run until it is resumed. A page being read is dropped. An import that
// does not run is left as it is.
func (m *Module) PauseStreamImport(ctx context.Context, s *ent.Scoped, command StreamImportCommand) (StreamImport, error) {
	if err := m.allow(ctx, s, command); err != nil {
		return StreamImport{}, err
	}
	target := command.Target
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
	return m.ReadStreamImport(ctx, s, StreamImportCommand{Target: target})
}

// WorkStreamInput is one try of a stream's job: the stream, how the records of what it reads are
// applied, by an import and by a reconciliation, and when the try yields.
type WorkStreamInput struct {
	Target    ImportTarget
	Prepare   func(v1.ImportReader) PrepareImportEffects
	Reconcile func(reader v1.ImportReader, liveSince time.Time) PrepareImportEffects
	Until     time.Time
}

// WorkStream reads what is due of a stream page by page until nothing is, or the try's time is up,
// when the job yields and its next try goes on. A running import comes before the reconciliation,
// which waits for it, also when the import is started while the job reads a window. A read of an
// import that fails is tried again after a growing wait, from the last committed page, and fails the
// run after importFailureLimit in a row. A try of a Connection that is held or gone ends at once: the
// sweeps queue it again (ImportsDue, ReconciliationsDue).
func (m *Module) WorkStream(ctx context.Context, s *ent.Scoped, in WorkStreamInput) jobrun.Outcome {
	for {
		done, out := m.workStep(ctx, s, in)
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

// workStep reads and commits one page of the stream; done ends the try with out.
func (m *Module) workStep(ctx context.Context, s *ent.Scoped, in WorkStreamInput) (done bool, out jobrun.Outcome) {
	id, streamID := in.Target.ConnectionID, in.Target.StreamID
	row, saved, err := m.readImportStream(ctx, s, id, streamID)
	if errors.Is(err, ErrNotFound) {
		return true, jobrun.Outcome{}
	}
	if err != nil {
		return true, jobrun.Outcome{Err: err}
	}
	held, err := importHeld(ctx, s, row)
	if err != nil || held {
		return true, jobrun.Outcome{Err: err}
	}
	if saved.Progress.Phase != importstream.InProgress {
		return m.reconcilePage(ctx, s, in)
	}
	return m.workPage(ctx, s, in, row, saved)
}

// workPage reads and commits one page of a running import.
func (m *Module) workPage(ctx context.Context, s *ent.Scoped, in WorkStreamInput, row *ent.Connection, saved importstream.State) (done bool, out jobrun.Outcome) {
	id, streamID := in.Target.ConnectionID, in.Target.StreamID
	access, err := m.requireImportStream(ctx, s, id, streamID)
	switch {
	case errors.Is(err, errStreamNotOffered):
		return m.stopPage(ctx, s, in.Target, saved.Revision, syncrun.StreamUnsupported)
	case err != nil:
		return m.failPage(ctx, s, in.Target, saved.Revision, err)
	case !providerfeatures.OffersSyncMode(access.stream, saved.Settings.SyncMode):
		return m.stopPage(ctx, s, in.Target, saved.Revision, syncrun.SettingsRejected)
	}
	step := &importStep{target: in.Target, access: access, saved: saved, next: saved}
	if err := m.readStep(ctx, s, row, step, in.Prepare(access.stream.GetReader())); err != nil {
		return true, jobrun.Outcome{Err: err}
	}
	if step.err != nil {
		return m.failPage(ctx, s, in.Target, saved.Revision, step.err)
	}
	progress, wait, err := m.commitStep(ctx, s, step)
	switch {
	case errors.Is(err, errImportUnavailable):
		// The account changed under the page: the next one is read with what it holds now.
		return false, jobrun.Outcome{}
	case err != nil:
		return true, jobrun.Outcome{Err: err}
	case wait > 0:
		return true, jobrun.Outcome{Wait: wait}
	}
	return progress.Phase != importstream.InProgress, jobrun.Outcome{}
}

// stopPage ends the Sync run of an import whose stream, or saved sync mode, the adapter no longer
// offers: no retry helps. The import keeps its settings, its position and its phase, so a try that
// finds it offered again goes on, in the same run.
func (m *Module) stopPage(ctx context.Context, s *ent.Scoped, target ImportTarget, revision int64, code syncrun.ErrorCode) (bool, jobrun.Outcome) {
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := lock.Scope()
		_, state, err := m.readImportStream(ctx, ts, target.ConnectionID, target.StreamID)
		if err != nil || state.Revision != revision {
			return err
		}
		if err := stopRun(ctx, ts, target, syncrun.Reconciliation, m.now()); err != nil {
			return err
		}
		return m.endImportRun(ctx, ts, target, code)
	})
	return true, jobrun.Outcome{Err: err}
}

// failPage counts a failed read of the run at revision: the run waits to be tried again, or fails.
// A run written meanwhile is read anew. A read held back, by the Provider's breaker or for want of
// room in its share of the workers, counts nothing (ADR 0351): the run waits.
func (m *Module) failPage(ctx context.Context, s *ent.Scoped, target ImportTarget, revision int64, cause error) (bool, jobrun.Outcome) {
	if errors.Is(ctx.Err(), context.Canceled) {
		return true, jobrun.Outcome{Err: cause}
	}
	if wait, held := providerexecutor.Postponed(cause); held {
		return true, jobrun.Outcome{Wait: wait}
	}
	var wait time.Duration
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := lock.Scope()
		_, state, err := m.readImportStream(ctx, ts, target.ConnectionID, target.StreamID)
		if err != nil || state.Revision != revision {
			return err
		}
		state.Revision++
		if wait, err = m.countImportFailure(ctx, ts, target, &state.Progress, cause); err != nil {
			return err
		}
		return writeStreamState(ctx, ts, target.ConnectionID, target.StreamID, state)
	})
	if err != nil {
		return true, jobrun.Outcome{Err: err}
	}
	return true, jobrun.Outcome{Wait: wait}
}

// countImportFailure counts one failed read into progress and records it in the run, which waits to
// be tried again after wait, or fails for good, wait being zero.
func (m *Module) countImportFailure(ctx context.Context, s *ent.Scoped, target ImportTarget, progress *importstream.Progress, cause error) (wait time.Duration, err error) {
	progress.Failures++
	givenUp := progress.Failures >= importFailureLimit
	progress.Phase = importstream.InProgress
	if givenUp {
		progress.Phase = importstream.Failed
	} else {
		wait = retryWait(progress.Failures)
	}
	return wait, m.recordImportFailure(ctx, s, target, syncErrorCode(cause), givenUp)
}

// retryWait is how long a stream's read waits after failures of them in a row.
func retryWait(failures int) time.Duration {
	// The shift stops long after the ceiling is reached, before it could overflow.
	return min(importRetryDelay<<min(failures-1, 16), importRetryCeiling)
}
