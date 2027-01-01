package connections

import (
	"context"
	"errors"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerfeatures"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/importrights"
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

	// errImportUnanswered refuses a caller whose surface gave no answer for what the stream brings.
	errImportUnanswered = validation.Denied("connections: no authority for what the import brings", i18n.ErrorsPermissionUnknown).
				Coded(validation.CodePermissionRequired)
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
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce(), Queue: jobkind.QueueStreamReads}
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

// streamsHeld says whether the runs of row's streams wait: the Connection is paused, or stopped by
// settings the app cannot use (ADR 0349). Credentials that the Provider refused do not hold them, unlike
// what goes by TakesCalls: a held run shows as paused, while one that goes on is refused itself and fails
// with the reason, which the Member then sees beside the stream.
func streamsHeld(ctx context.Context, s *scoped.Scoped, row *ent.Connection) (bool, error) {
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
	phase := state.Phase
	if phase == importstream.InProgress && held {
		phase = importstream.Paused
	}
	return StreamImport{
		State: phase, SyncMode: state.Settings.SyncMode, Parameters: state.Settings.Parameters,
		Mode: state.Settings.Mode, Fields: state.Settings.Fields, Progress: state.Progress,
	}
}

// ReadStreamImport reads what is kept of a stream's import, for a caller who may take what it
// brings. It calls no Provider.
func (m *Module) ReadStreamImport(ctx context.Context, s *scoped.Scoped, command StreamImportCommand) (StreamImport, error) {
	if err := m.requireAuthority(ctx, s, command); err != nil {
		return StreamImport{}, err
	}
	return m.ReadStreamImportWithoutAuthority(ctx, s, command.Target)
}

// ReadStreamImportWithoutAuthority is ReadStreamImport for whoever the surface admitted: it asks
// nothing about what the stream brings.
func (m *Module) ReadStreamImportWithoutAuthority(ctx context.Context, s *scoped.Scoped, target ImportTarget) (StreamImport, error) {
	row, state, err := m.readImportStream(ctx, s, target.ConnectionID, target.StreamID)
	if err != nil {
		return StreamImport{}, err
	}
	held, err := streamsHeld(ctx, s, row)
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

// StreamImportCommand names a stream's import a caller reads or drives, and what the caller may
// take from it.
type StreamImportCommand struct {
	Target    ImportTarget
	Authority ImportAuthority
}

// ImportAuthority is whether a caller may take what an import brings, beyond the operation their
// surface admitted them to: each answer is asked for only when the stream needs it, and a nil one
// refuses.
type ImportAuthority struct {
	// Contacts allows importing Contacts.
	Contacts func() error
	// Events allows writing Events.
	Events func() error
}

// over is nil when the caller may take what a stream of reader's kind brings.
func (a ImportAuthority) over(reader v1.ImportReader) error {
	takes := importrights.Of(streamKind(reader))
	if takes.Contacts {
		if err := allowed(a.Contacts); err != nil {
			return err
		}
	}
	if takes.Events {
		return allowed(a.Events)
	}
	return nil
}

// streamKind is what a stream of reader reads. A stream the Provider no longer offers reads
// UNSPECIFIED.
func streamKind(reader v1.ImportReader) importrights.Kind {
	switch reader {
	case v1.ImportReader_IMPORT_READER_CUSTOMERS:
		return importrights.Customers
	case v1.ImportReader_IMPORT_READER_EVENTS:
		return importrights.Events
	case v1.ImportReader_IMPORT_READER_ORDERS:
		return importrights.Orders
	case v1.ImportReader_IMPORT_READER_UNSPECIFIED:
	}
	return importrights.Unknown
}

// allowed runs the check, or refuses when the caller gave none.
func allowed(check func() error) error {
	if check == nil {
		return errImportUnanswered
	}
	return check()
}

// requireAuthority asks command.Authority about what the stream brings, which only its Provider
// declares.
func (m *Module) requireAuthority(ctx context.Context, s *scoped.Scoped, command StreamImportCommand) error {
	row, err := m.readImportConnection(ctx, s, command.Target.ConnectionID)
	if err != nil {
		return err
	}
	source, _, err := m.declaredSource(ctx, row.ProviderID)
	if err != nil {
		return err
	}
	stream, err := providercatalog.ImportStream(source, command.Target.StreamID)
	if err != nil && !errors.Is(err, providercatalog.ErrSetupUnsupported) {
		return err
	}
	return command.Authority.over(stream.GetReader())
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
func (m *Module) SaveStreamImport(ctx context.Context, s *scoped.Scoped, command StreamImportCommand, settings importstream.Settings) (StreamImport, error) {
	if err := m.requireAuthority(ctx, s, command); err != nil {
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
	if err := m.saveImportSettings(ctx, s, target.ConnectionID, access.account, target.StreamID, next); err != nil {
		return StreamImport{}, err
	}
	return m.ReadStreamImportWithoutAuthority(ctx, s, target)
}

// StreamImportPatch is a change of a stream's saved import: a Mode or Fields left out keeps its value.
type StreamImportPatch struct {
	SyncMode   string
	Parameters map[string]string
	Mode       *customerimportmode.Mode
	Fields     []string
}

// PatchStreamImport saves a change of what a stream's import reads, as SaveStreamImport does.
func (m *Module) PatchStreamImport(ctx context.Context, s *scoped.Scoped, command StreamImportCommand, patch StreamImportPatch) (StreamImport, error) {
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
func (m *Module) StartStreamImport(ctx context.Context, s *scoped.Scoped, command StreamImportCommand) (StreamImport, error) {
	return m.run(ctx, s, command, func(state importstream.State) (importstream.State, error) {
		if state.Phase == importstream.InProgress {
			return state, ErrImportRunning
		}
		return importstream.State{DisplayName: state.DisplayName, Settings: state.Settings, Revision: state.Revision}, nil
	})
}

// ResumeStreamImport goes on with a paused or failed run from its position. A run that goes on
// already is left as it is.
func (m *Module) ResumeStreamImport(ctx context.Context, s *scoped.Scoped, command StreamImportCommand) (StreamImport, error) {
	return m.run(ctx, s, command, func(state importstream.State) (importstream.State, error) {
		switch state.Phase {
		case importstream.InProgress, importstream.Paused, importstream.Failed:
			return state, nil
		case importstream.Idle, importstream.Complete:
		}
		return state, ErrImportNotPaused
	})
}

// run sets a stream's import running from the position from gives, with its job, once the account
// can read the stream with its saved settings.
func (m *Module) run(ctx context.Context, s *scoped.Scoped, command StreamImportCommand, from func(importstream.State) (importstream.State, error)) (StreamImport, error) {
	if err := m.requireAuthority(ctx, s, command); err != nil {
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
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *scoped.WorkspaceLocked) error {
		ts := lock.Scope()
		_, state, err := m.readImportStream(ctx, ts, id, streamID)
		if err != nil {
			return err
		}
		next, err := from(state)
		if err != nil || next.Phase == importstream.InProgress {
			return err
		}
		next.DisplayName = access.stream.GetDisplayName()
		next.Phase, next.Progress.Failures = importstream.InProgress, 0
		fromBeginning := next.Progress.StartedAt == nil
		if fromBeginning {
			row, err := streamRow(ctx, ts, id, streamID)
			if err != nil {
				return err
			}
			next.Progress.StartedAt, next.Progress.KeepsSubscribers = new(m.now()), true
			next.Progress.OwesSubscribers = row != nil && row.ImportStartedAt != nil && state.Progress.LacksSubscribers()
		}
		next.Revision++
		if err := m.saveStreamIn(ctx, lock, id, access.account, streamUpdate{id: streamID, state: next}); err != nil {
			return err
		}
		if err := markImportStarted(ctx, ts, id, streamID, m.now()); err != nil {
			return err
		}
		if err := m.runImport(ctx, ts, target, next.Progress, fromBeginning); err != nil {
			return err
		}
		// A try of this stream may still wait out the retry of the run it replaces.
		return m.bus.EnqueueNowIn(ctx, lock, StreamReadArgs{WorkspaceID: ts.WorkspaceID(), ConnectionID: id, StreamID: streamID}, nil)
	})
	if err != nil {
		return StreamImport{}, err
	}
	return m.ReadStreamImportWithoutAuthority(ctx, s, target)
}

// PauseStreamImport stops a run until it is resumed. A page being read is dropped. An import that
// does not run is left as it is.
func (m *Module) PauseStreamImport(ctx context.Context, s *scoped.Scoped, command StreamImportCommand) (StreamImport, error) {
	if err := m.requireAuthority(ctx, s, command); err != nil {
		return StreamImport{}, err
	}
	target := command.Target
	id, streamID := target.ConnectionID, target.StreamID
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *scoped.WorkspaceLocked) error {
		ts := lock.Scope()
		_, state, err := m.readImportStream(ctx, ts, id, streamID)
		if err != nil || state.Phase != importstream.InProgress {
			return err
		}
		state.Phase = importstream.Paused
		state.Revision++
		return writeStreamState(ctx, ts, id, streamID, state)
	})
	if err != nil {
		return StreamImport{}, err
	}
	return m.ReadStreamImportWithoutAuthority(ctx, s, target)
}

// WorkStream reads and applies what is due of a stream page by page until nothing is, or it is until,
// when the job yields and its next try goes on. A running import comes before the reconciliation,
// which waits for it, also when the import is started while the job reads a window. A read of an
// import that fails is tried again after a growing wait, from the last committed page, and fails the
// run after importFailureLimit in a row. A try of a Connection that is held or gone ends at once: the
// sweeps queue it again (ImportsDue, ReconciliationsDue).
func (m *Module) WorkStream(ctx context.Context, s *scoped.Scoped, target ImportTarget, until time.Time) jobrun.Outcome {
	for {
		done, out := m.workStep(ctx, s, target)
		if interrupted, cause := jobrun.Interrupted(ctx, out.Err); interrupted {
			return jobrun.Outcome{Err: cause}
		}
		if done {
			return out
		}
		if !m.now().Before(until) {
			return jobrun.Outcome{Yield: true}
		}
	}
}

// workStep reads and commits one page of the stream; done ends the try with out.
func (m *Module) workStep(ctx context.Context, s *scoped.Scoped, target ImportTarget) (done bool, out jobrun.Outcome) {
	row, saved, err := m.readImportStream(ctx, s, target.ConnectionID, target.StreamID)
	if errors.Is(err, ErrNotFound) {
		return true, jobrun.Outcome{}
	}
	if err != nil {
		return true, jobrun.Outcome{Err: err}
	}
	held, err := streamsHeld(ctx, s, row)
	if err != nil || held {
		return true, jobrun.Outcome{Err: err}
	}
	if saved.Phase != importstream.InProgress {
		return m.reconcilePage(ctx, s, target)
	}
	return m.workPage(ctx, s, target, row, saved)
}

// workPage reads and commits one page of a running import.
func (m *Module) workPage(ctx context.Context, s *scoped.Scoped, target ImportTarget, row *ent.Connection, saved importstream.State) (done bool, out jobrun.Outcome) {
	access, err := m.requireImportStream(ctx, s, target.ConnectionID, target.StreamID)
	switch {
	case errors.Is(err, errStreamNotOffered):
		return m.stopPage(ctx, s, target, saved.Revision, syncrun.StreamUnsupported)
	case err != nil:
		return m.failPage(ctx, s, target, saved.Revision, err)
	case !providerfeatures.OffersSyncMode(access.stream, saved.Settings.SyncMode):
		return m.stopPage(ctx, s, target, saved.Revision, syncrun.SettingsRejected)
	}
	step := &importStep{target: target, access: access, saved: saved, next: saved}
	if err := m.readStep(ctx, s, row, step); err != nil {
		return true, jobrun.Outcome{Err: err}
	}
	if step.err != nil {
		return m.failPage(ctx, s, target, saved.Revision, step.err)
	}
	phase, wait, err := m.commitStep(ctx, s, step)
	switch {
	case errors.Is(err, errImportUnavailable):
		// The account changed under the page: the next one is read with what it holds now.
		return false, jobrun.Outcome{}
	case err != nil:
		return true, jobrun.Outcome{Err: err}
	case wait > 0:
		return true, jobrun.Outcome{Wait: wait}
	}
	return phase != importstream.InProgress, jobrun.Outcome{}
}

// stopPage ends the Sync run of an import whose stream, or saved sync mode, the adapter no longer
// offers: no retry helps. The import keeps its settings, its position and its phase, so a try that
// finds it offered again goes on, in the same run.
func (m *Module) stopPage(ctx context.Context, s *scoped.Scoped, target ImportTarget, revision int64, code syncrun.ErrorCode) (bool, jobrun.Outcome) {
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *scoped.WorkspaceLocked) error {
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
func (m *Module) failPage(ctx context.Context, s *scoped.Scoped, target ImportTarget, revision int64, cause error) (bool, jobrun.Outcome) {
	if interrupted, cause := jobrun.Interrupted(ctx, cause); interrupted {
		return true, jobrun.Outcome{Err: cause}
	}
	if wait, held := providerexecutor.Postponed(cause); held {
		return true, jobrun.Outcome{Wait: wait}
	}
	var wait time.Duration
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *scoped.WorkspaceLocked) error {
		ts := lock.Scope()
		_, state, err := m.readImportStream(ctx, ts, target.ConnectionID, target.StreamID)
		if err != nil || state.Revision != revision {
			return err
		}
		state.Revision++
		if wait, err = m.countImportFailure(ctx, ts, target, &state, cause); err != nil {
			return err
		}
		return writeStreamState(ctx, ts, target.ConnectionID, target.StreamID, state)
	})
	if err != nil {
		return true, jobrun.Outcome{Err: err}
	}
	return true, jobrun.Outcome{Wait: wait}
}

// countImportFailure counts one failed read into the state and records it in the run, which waits to
// be tried again after wait, or fails for good, wait being zero.
func (m *Module) countImportFailure(ctx context.Context, s *scoped.Scoped, target ImportTarget, state *importstream.State, cause error) (wait time.Duration, err error) {
	state.Progress.Failures++
	givenUp := state.Progress.Failures >= importFailureLimit
	state.Phase = importstream.InProgress
	if givenUp {
		state.Phase = importstream.Failed
	} else {
		wait = retryWait(state.Progress.Failures)
	}
	return wait, m.recordImportFailure(ctx, s, target, FailureCode(cause), givenUp)
}

// retryWait is how long a stream's read waits after failures of them in a row.
func retryWait(failures int) time.Duration {
	// The shift stops long after the ceiling is reached, before it could overflow.
	return min(importRetryDelay<<min(failures-1, 16), importRetryCeiling)
}
