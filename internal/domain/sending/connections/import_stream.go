package connections

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

var errImportUnavailable = validation.Unavailable("import stream unavailable", i18n.ErrorsConnectionVerificationUnavailable)

type CustomerImportSettings struct {
	Mode       customerimportmode.Mode
	Fields     []string
	SyncMode   string
	Parameters map[string]string
	Progress   importstream.Progress
}

func (m *Module) CustomerImportSettings(ctx context.Context, s *ent.Scoped, id int64, streamID string) (CustomerImportSettings, error) {
	if _, err := readConnection(ctx, s, id, []string{connection.FieldID}); err != nil {
		return CustomerImportSettings{}, err
	}
	state, err := readStreamState(ctx, s, id, streamID)
	return customerSettings(state), err
}

func customerSettings(state importstream.State) CustomerImportSettings {
	return CustomerImportSettings{
		Mode: state.Settings.Mode, Fields: state.Settings.Fields, SyncMode: state.Settings.SyncMode,
		Parameters: state.Settings.Parameters, Progress: state.Progress,
	}
}

// customerSelection checks what a stream of customers is to read and takes.
func customerSelection(binding AccountBinding, stream *v1.ImportStream, settings importstream.Settings) (importstream.Settings, error) {
	if err := providercatalog.ValidateImportStream(stream, v1.ImportReader_IMPORT_READER_CUSTOMERS, settings.SyncMode, settings.Parameters); err != nil {
		return importstream.Settings{}, err
	}
	if !slices.Contains(customerimportmode.Modes(), settings.Mode) || len(settings.Fields) > maxSelectedFields {
		return importstream.Settings{}, ErrCustomerImportSettings
	}
	if settings.Mode != customerimportmode.Manual {
		settings.Fields = nil
	}
	for _, key := range settings.Fields {
		if slices.ContainsFunc(CustomerImportFields, func(f CustomerField) bool { return f.Key == key }) {
			continue
		}
		raw, ok := strings.CutPrefix(key, string(binding.ProviderID)+".")
		if !ok || !storeProperty.MatchString(raw) {
			return importstream.Settings{}, ErrCustomerImportSettings
		}
	}
	fields := slices.Clone(settings.Fields)
	slices.Sort(fields)
	settings.Fields = slices.Compact(fields)
	return settings, nil
}

func (m *Module) saveImportSettings(ctx context.Context, s *ent.Scoped, id int64, binding AccountBinding, streamID string, nextSettings importstream.Settings) (importstream.State, error) {
	var result importstream.State
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *ent.WorkspaceLocked, _ events.Publisher) error {
		_, saved, err := m.readImportStream(ctx, lock.Scope(), id, streamID)
		if err != nil {
			return err
		}
		if !sameSettings(saved.Settings, nextSettings) {
			stream, err := providercatalog.ImportStream(binding.definition, streamID)
			if err != nil {
				return err
			}
			reader := stream.GetReader()
			saved = importstream.State{Settings: nextSettings, Revision: saved.Revision + 1}
			if err := m.saveStreamIn(ctx, lock, id, binding, streamUpdate{id: streamID, state: saved}); err != nil {
				return err
			}
			// A disabled import of customers reads nothing, its changes included.
			disabled := nextSettings.Mode == customerimportmode.Disabled && reader == v1.ImportReader_IMPORT_READER_CUSTOMERS
			if err := m.endChangedStream(ctx, lock.Scope(), ImportTarget{ConnectionID: id, StreamID: streamID}, disabled); err != nil {
				return err
			}
		}
		result = saved
		return nil
	})
	return result, err
}

// endChangedStream stops the import's run of a stream whose settings changed, and ends the
// reconciliation of one the change disabled. A window read under the old settings starts over, from
// where it began, under the new ones.
func (m *Module) endChangedStream(ctx context.Context, s *ent.Scoped, target ImportTarget, disabled bool) error {
	if err := stopRun(ctx, s, target, syncrun.Import, m.now()); err != nil {
		return err
	}
	windows, err := reconciliations(ctx, s, target.ConnectionID)
	if err != nil {
		return err
	}
	window, reconciled := windows[target.StreamID]
	switch {
	case !reconciled:
		return nil
	case disabled:
		err = writeReconciliation(ctx, s, target.ConnectionID, target.StreamID, nil, time.Time{})
	case window.Until.IsZero():
		return nil
	default:
		window = importstream.Reconciliation{Topic: window.Topic, Since: window.Since, From: window.From}
		err = writeReconciliation(ctx, s, target.ConnectionID, target.StreamID, &window, m.now())
	}
	if err != nil {
		return err
	}
	return stopRun(ctx, s, target, syncrun.Reconciliation, m.now())
}

func (m *Module) readImportConnection(ctx context.Context, s *ent.Scoped, id int64) (*ent.Connection, error) {
	return readConnection(ctx, s, id, []string{
		connection.FieldID, connection.FieldProviderID, connection.FieldSettingsVersion, connection.FieldPaused,
		connection.FieldAuthorizationEncrypted,
	})
}

// readImportStream is the Connection an import reads through and what is kept of one of its streams.
func (m *Module) readImportStream(ctx context.Context, s *ent.Scoped, id int64, streamID string) (*ent.Connection, importstream.State, error) {
	row, err := m.readImportConnection(ctx, s, id)
	if err != nil {
		return nil, importstream.State{}, err
	}
	state, err := readStreamState(ctx, s, id, streamID)
	return row, state, err
}

type ImportTarget struct {
	ConnectionID int64
	StreamID     string
}

type ImportOptions struct {
	SyncMode   string
	Parameters map[string]string
}

func (m *Module) readImportPage(ctx context.Context, binding AccountBinding, id string, options ImportOptions, checkpoint []byte, window *v1.ImportReadWindow) (*v1.ReadImportPageResponse, error) {
	reader, ok := m.executor.(providerexec.ImportStreamReader)
	if !ok {
		return nil, errImportUnavailable
	}
	page, err := reader.ReadImportPage(ctx, &v1.ReadImportPageRequest{
		ProviderId: string(binding.ProviderID), SettingsVersion: binding.Version, AccountId: binding.AccountID,
		Credentials: binding.Credentials, Oauth: binding.OAuth, StreamId: id, SyncMode: options.SyncMode, Parameters: options.Parameters, Checkpoint: checkpoint, Window: window,
	})
	if _, held := providerexecutor.Postponed(err); held {
		return nil, errors.Join(errImportUnavailable, err)
	}
	if err != nil || page == nil {
		return nil, errImportUnavailable
	}
	if page.GetIssue() != v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED {
		// A stream's job waits out a throttle instead of counting a failed read.
		return nil, providerexecutor.Throttle(page.GetIssue(), refuseResourceAccess(CheckUnavailable, checkIssue(page.GetIssue()), fieldname.SyncMode))
	}
	if len(page.GetCheckpoint()) > maxCustomerCursor ||
		(!page.GetComplete() && (len(page.GetCheckpoint()) == 0 || bytes.Equal(checkpoint, page.GetCheckpoint()))) {
		return nil, errImportUnavailable
	}
	return page, nil
}

type CustomerPreviewInput struct {
	SyncMode   string
	Parameters map[string]string
	PageToken  string
}

type CustomerPreview struct {
	Page    *v1.ReadImportPageResponse
	Binding AccountBinding
}

func (m *Module) PreviewCustomerImport(ctx context.Context, s *ent.Scoped, target ImportTarget, in CustomerPreviewInput) (CustomerPreview, error) {
	checkpoint, err := base64.RawURLEncoding.DecodeString(in.PageToken)
	if err != nil || len(checkpoint) > maxCustomerCursor {
		return CustomerPreview{}, ErrCustomerImportSettings
	}
	access, err := m.requireImportStream(ctx, s, target.ConnectionID, target.StreamID)
	if err != nil {
		return CustomerPreview{}, err
	}
	binding := access.account
	if err := providercatalog.ValidateImportStream(access.stream, v1.ImportReader_IMPORT_READER_CUSTOMERS, in.SyncMode, in.Parameters); err != nil {
		return CustomerPreview{}, err
	}
	page, err := m.readImportPage(ctx, binding, target.StreamID, ImportOptions{SyncMode: in.SyncMode, Parameters: in.Parameters}, checkpoint, nil)
	return CustomerPreview{Page: page, Binding: binding}, err
}

// PrepareImportEffects assembles a page's effects before the transaction that applies them and its checkpoint.
type PrepareImportEffects func(context.Context, AccountBinding, importstream.Settings, *v1.ReadImportPageResponse) (func(context.Context, *ent.Scoped, *importstream.Progress) error, error)

// importStep is one page of a stream read outside any transaction, waiting to be committed.
type importStep struct {
	target ImportTarget
	access importAccess
	// saved is what the stream held when the page was asked for, next what its commit is to keep.
	saved, next   importstream.State
	liveTopic     string
	initialCutoff bool
	page          *v1.ReadImportPageResponse
	apply         func(context.Context, *ent.Scoped, *importstream.Progress) error
	// err is why the page was not read.
	err error
}

// readStep reads the page at the step's position and prepares its effects.
func (m *Module) readStep(ctx context.Context, s *ent.Scoped, row *ent.Connection, step *importStep, prepare PrepareImportEffects) error {
	window, liveTopic, initialCutoff, err := m.importWindow(ctx, s, row.ID, step.access.stream, &step.next)
	if err != nil {
		return err
	}
	step.liveTopic, step.initialCutoff = liveTopic, initialCutoff
	settings := step.next.Settings
	step.page, step.err = m.readImportPage(ctx, step.access.account, step.target.StreamID,
		ImportOptions{SyncMode: settings.SyncMode, Parameters: settings.Parameters}, step.next.Checkpoint, window)
	if step.err == nil {
		step.apply, step.err = prepare(ctx, step.access.account, settings, step.page)
		if step.err != nil {
			step.err = errors.Join(errRecordsRejected, step.err)
		}
	}
	return nil
}

// commitStep commits a step's records, counts and position together. A page read before another write of the stream is dropped; so is, with
// errImportUnavailable, one read before the Connection was paused or authorized anew.
func (m *Module) commitStep(ctx context.Context, s *ent.Scoped, step *importStep) (progress importstream.Progress, wait time.Duration, err error) {
	id, streamID := step.target.ConnectionID, step.target.StreamID
	binding, next := step.access.account, step.next
	progress = step.saved.Progress
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := lock.Scope()
		current, actual, err := m.readImportStream(ctx, ts, id, streamID)
		if err != nil {
			return err
		}
		if actual.Revision != step.saved.Revision {
			progress = actual.Progress
			return nil
		}
		held, err := importHeld(ctx, ts, current)
		if err != nil {
			return err
		}
		if held || current.AuthorizationEncrypted != binding.sealed ||
			current.ProviderID != binding.ProviderID || int64(current.SettingsVersion) != int64(binding.Version) {
			return errImportUnavailable
		}
		if step.initialCutoff {
			since, err := topicSubscriptionSince(ctx, ts, id, step.liveTopic)
			if err != nil {
				return err
			}
			if !since.IsZero() && next.OccurredBefore.After(since) {
				return errImportUnavailable
			}
		}
		next.Revision++
		applied := next.Progress
		synced := ts.Savepoint(ctx, func() error { return step.apply(ctx, ts, &applied) }) == nil
		if synced {
			applied.Phase, applied.Failures = importstream.InProgress, 0
			if step.page.GetComplete() {
				applied.Phase = importstream.Complete
			}
			next.Progress = applied
			next.Checkpoint = step.page.GetCheckpoint()
		} else if wait, err = m.countImportFailure(ctx, ts, step.target, &next.Progress, errRecordsRejected); err != nil {
			// Records the app cannot apply count as a failed read, in the transaction that saw them.
			return err
		}
		progress = next.Progress
		if err := m.saveStreamIn(ctx, lock, id, binding, streamUpdate{id: streamID, state: next, synced: synced}); err != nil {
			return err
		}
		if synced {
			if err := m.recordImportPage(ctx, ts, step.target, next.Progress); err != nil {
				return err
			}
		}
		if next.Progress.Phase != importstream.Complete {
			return nil
		}
		return m.startReconciliation(ctx, ts, step.target, step.access.stream, next.Progress.StartedAt)
	})
	return progress, wait, err
}

type streamUpdate struct {
	id     string
	state  importstream.State
	synced bool
}

// saveStreamIn saves a stream's settings and position while the account they were read under is
// still the Connection's and it is not paused.
func (m *Module) saveStreamIn(ctx context.Context, lock *ent.WorkspaceLocked, connectionID int64, binding AccountBinding, change streamUpdate) error {
	s := lock.Scope()
	// The lock an update of the row takes, so no change of the account passes under the write.
	_, err := s.Connection().Query().Where(
		connection.ID(connectionID), connection.Paused(false), connection.ProviderID(binding.ProviderID),
		connection.SettingsVersionEQ(narrow.Int32(int64(binding.Version))), connection.AuthorizationEncrypted(binding.sealed),
	).ForUpdate(func(o *sql.LockOptions) { o.Strength = sql.LockNoKeyUpdate }).OnlyID(ctx)
	if ent.IsNotFound(err) {
		return errImportUnavailable
	}
	if err != nil {
		return err
	}
	if err := writeStreamState(ctx, s, connectionID, change.id, change.state); err != nil {
		return err
	}
	if !change.synced {
		return nil
	}
	return s.Connection().UpdateOneID(connectionID).SetLastStoreSyncAt(m.now()).Exec(ctx)
}

func (m *Module) importWindow(ctx context.Context, s *ent.Scoped, id int64, stream *v1.ImportStream, next *importstream.State) (window *v1.ImportReadWindow, liveTopic string, initialCutoff bool, err error) {
	if stream.GetReader() != v1.ImportReader_IMPORT_READER_ORDERS {
		return nil, "", false, nil
	}
	liveTopic = stream.GetLiveTopicId()
	initialCutoff = next.OccurredBefore == nil
	if initialCutoff {
		since, err := topicSubscriptionSince(ctx, s, id, liveTopic)
		if err != nil {
			return nil, "", false, err
		}
		before := m.now().UTC().Truncate(time.Second)
		if !since.IsZero() && since.Before(before) {
			before = since
		}
		next.OccurredBefore = &before
	}
	return &v1.ImportReadWindow{OccurredBefore: next.OccurredBefore.Format(time.RFC3339Nano)}, liveTopic, initialCutoff, nil
}
