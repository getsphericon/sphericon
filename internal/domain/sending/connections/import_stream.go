package connections

import (
	"bytes"
	"context"
	"encoding/base64"
	"maps"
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
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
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

func (m *Module) SaveCustomerImportSettings(ctx context.Context, s *ent.Scoped, target ImportTarget, settings CustomerImportSettings) (CustomerImportSettings, error) {
	id, streamID := target.ConnectionID, target.StreamID
	access, err := m.requireImportStream(ctx, s, id, streamID)
	if err != nil {
		return CustomerImportSettings{}, err
	}
	binding := access.account
	if err := providercatalog.ValidateImportStream(access.stream, v1.ImportReader_IMPORT_READER_CUSTOMERS, settings.SyncMode, settings.Parameters); err != nil {
		return CustomerImportSettings{}, err
	}
	if !slices.Contains(customerimportmode.Modes(), settings.Mode) || len(settings.Fields) > maxSelectedFields {
		return CustomerImportSettings{}, ErrCustomerImportSettings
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
			return CustomerImportSettings{}, ErrCustomerImportSettings
		}
	}
	fields := slices.Clone(settings.Fields)
	slices.Sort(fields)
	nextSettings := importstream.Settings{
		Mode: settings.Mode, Fields: slices.Compact(fields), SyncMode: settings.SyncMode, Parameters: settings.Parameters,
	}
	saved, err := m.saveImportSettings(ctx, s, id, binding, streamID, nextSettings)
	return customerSettings(saved), err
}

func (m *Module) saveImportSettings(ctx context.Context, s *ent.Scoped, id int64, binding AccountBinding, streamID string, nextSettings importstream.Settings) (importstream.State, error) {
	var result importstream.State
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *ent.WorkspaceLocked, _ events.Publisher) error {
		_, saved, err := m.readImportStream(ctx, lock.Scope(), id, streamID)
		if err != nil {
			return err
		}
		if saved.Settings.Mode != nextSettings.Mode || saved.Settings.SyncMode != nextSettings.SyncMode ||
			!slices.Equal(saved.Settings.Fields, nextSettings.Fields) || !maps.Equal(saved.Settings.Parameters, nextSettings.Parameters) {
			saved = importstream.State{Settings: nextSettings, Revision: saved.Revision + 1}
			if err := m.saveStreamIn(ctx, lock, id, binding, streamUpdate{id: streamID, state: saved}); err != nil {
				return err
			}
		}
		result = saved
		return nil
	})
	return result, err
}

func (m *Module) readImportConnection(ctx context.Context, s *ent.Scoped, id int64) (*ent.Connection, error) {
	return readConnection(ctx, s, id, []string{
		connection.FieldID, connection.FieldProviderID, connection.FieldSettingsVersion, connection.FieldPaused,
		connection.FieldAuthorizationEncrypted,
		connection.FieldTopicSubscriptionsEncrypted,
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

type ImportRun struct {
	Target  ImportTarget
	Restart bool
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
	if err != nil || page == nil {
		return nil, errImportUnavailable
	}
	if page.GetIssue() != v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED {
		return nil, refuseResourceAccess(CheckUnavailable, checkIssue(page.GetIssue()), fieldname.SyncMode)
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

type ImportPageInput struct {
	Run     ImportRun
	Reader  v1.ImportReader
	Prepare PrepareImportEffects
}

func (m *Module) RunImportPage(ctx context.Context, s *ent.Scoped, in ImportPageInput) (importstream.Progress, error) {
	return m.runImportPage(ctx, s, in, nil)
}

func (m *Module) runImportPage(ctx context.Context, s *ent.Scoped, in ImportPageInput, config *importstream.Settings) (importstream.Progress, error) {
	id, streamID := in.Run.Target.ConnectionID, in.Run.Target.StreamID
	reader := in.Reader
	row, saved, err := m.readImportStream(ctx, s, id, streamID)
	if err != nil {
		return importstream.Progress{}, err
	}
	if config == nil && saved.Settings.Mode == customerimportmode.Disabled {
		return saved.Progress, errCustomerImportDisabled
	}
	next := saved
	changed := config != nil && (config.SyncMode != saved.Settings.SyncMode || !maps.Equal(config.Parameters, saved.Settings.Parameters))
	if changed {
		next.Settings = *config
	}

	access, err := m.requireImportStream(ctx, s, id, streamID)
	if err != nil {
		return saved.Progress, err
	}
	binding := access.account
	if err := providercatalog.ValidateImportStream(access.stream, reader, next.Settings.SyncMode, next.Settings.Parameters); err != nil {
		return saved.Progress, err
	}
	if saved.Progress.Phase == importstream.Complete && !in.Run.Restart && !changed {
		return saved.Progress, nil
	}
	if saved.Progress.Phase == importstream.Complete || changed {
		next.Progress = importstream.Progress{}
		next.Checkpoint = nil
		next.OccurredBefore = nil
	}
	window, liveTopic, initialCutoff, err := m.importWindow(row, access.stream, &next)
	if err != nil {
		return saved.Progress, err
	}
	page, pageErr := m.readImportPage(ctx, binding, streamID, ImportOptions{SyncMode: next.Settings.SyncMode, Parameters: next.Settings.Parameters}, next.Checkpoint, window)
	var apply func(context.Context, *ent.Scoped, *importstream.Progress) error
	if pageErr == nil {
		apply, pageErr = in.Prepare(ctx, binding, next.Settings, page)
	}

	progress := saved.Progress
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := lock.Scope()
		current, actual, err := m.readImportStream(ctx, ts, id, streamID)
		if err != nil {
			return err
		}
		if actual.Revision != saved.Revision {
			progress = actual.Progress
			return nil
		}
		if current.Paused || current.AuthorizationEncrypted != binding.sealed ||
			current.ProviderID != binding.ProviderID || int64(current.SettingsVersion) != int64(binding.Version) {
			return errImportUnavailable
		}
		if initialCutoff {
			since, err := m.topicSubscriptionSince(current, liveTopic)
			if err != nil {
				return err
			}
			if !since.IsZero() && next.OccurredBefore.After(since) {
				return errImportUnavailable
			}
		}
		next.Revision++
		next.Progress.Phase = importstream.Failed
		if pageErr == nil {
			applied := next.Progress
			if err := ts.Savepoint(ctx, func() error { return apply(ctx, ts, &applied) }); err == nil {
				applied.Phase = importstream.InProgress
				if page.GetComplete() {
					applied.Phase = importstream.Complete
				}
				next.Progress = applied
				next.Checkpoint = page.GetCheckpoint()
			}
		}
		progress = next.Progress
		return m.saveStreamIn(ctx, lock, id, binding, streamUpdate{id: streamID, state: next, synced: next.Progress.Phase != importstream.Failed})
	})
	return progress, err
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

func (m *Module) importWindow(row *ent.Connection, stream *v1.ImportStream, next *importstream.State) (window *v1.ImportReadWindow, liveTopic string, initialCutoff bool, err error) {
	if stream.GetReader() != v1.ImportReader_IMPORT_READER_ORDERS {
		return nil, "", false, nil
	}
	liveTopic = stream.GetLiveTopicId()
	initialCutoff = next.OccurredBefore == nil
	if initialCutoff {
		since, err := m.topicSubscriptionSince(row, liveTopic)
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
