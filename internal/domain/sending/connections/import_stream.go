package connections

import (
	"bytes"
	"context"
	"maps"
	"slices"
	"strings"
	"time"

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
	row, err := readConnection(ctx, s, id, []string{connection.FieldImportStreams})
	if err != nil {
		return CustomerImportSettings{}, err
	}
	return customerSettings(streamState(row, streamID)), nil
}

func streamState(row *ent.Connection, streamID string) importstream.State {
	state := row.ImportStreams[streamID]
	if state.Settings.Mode == "" {
		state.Settings.Mode = customerimportmode.Disabled
	}
	return state
}

func customerSettings(state importstream.State) CustomerImportSettings {
	return CustomerImportSettings{
		Mode: state.Settings.Mode, Fields: state.Settings.Fields, SyncMode: state.Settings.SyncMode,
		Parameters: state.Settings.Parameters, Progress: state.Progress,
	}
}

func (m *Module) SaveCustomerImportSettings(ctx context.Context, s *ent.Scoped, id int64, streamID string, settings CustomerImportSettings) (CustomerImportSettings, error) {
	binding, err := m.RequireImportStream(ctx, s, id, streamID, fieldname.SyncMode)
	if err != nil {
		return CustomerImportSettings{}, err
	}
	if err := binding.validateImportStream(streamID, v1.ImportReader_IMPORT_READER_CUSTOMERS, settings.SyncMode, settings.Parameters); err != nil {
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
		row, err := m.readImportConnection(ctx, lock.Scope(), id)
		if err != nil {
			return err
		}
		saved := streamState(row, streamID)
		if saved.Settings.Mode != nextSettings.Mode || saved.Settings.SyncMode != nextSettings.SyncMode ||
			!slices.Equal(saved.Settings.Fields, nextSettings.Fields) || !maps.Equal(saved.Settings.Parameters, nextSettings.Parameters) {
			saved = importstream.State{Settings: nextSettings, Revision: saved.Revision + 1}
			if err := m.saveStreamIn(ctx, lock, row, binding, streamID, saved, false); err != nil {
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
		connection.FieldAuthorizationEncrypted, connection.FieldImportStreams,
		connection.FieldTopicSubscriptionsEncrypted,
	})
}

func (b AccountBinding) validateImportStream(id string, reader v1.ImportReader, mode string, params map[string]string) error {
	stream := b.importStream(id)
	if stream.GetReader() != reader {
		return providercatalog.ErrSetupUnsupported
	}
	if !slices.Contains(stream.GetSyncModes(), mode) {
		return validation.RefuseField(fieldname.SyncMode, "import stream sync mode unsupported", i18n.ErrorsProviderSettingsInvalid)
	}
	return providercatalog.ValidateOperationParameters(stream.GetParametersSchemaJson(), params)
}

func (m *Module) readImportPage(ctx context.Context, binding AccountBinding, id, mode string, params map[string]string, checkpoint []byte, window *v1.ImportReadWindow) (*v1.ReadImportPageResponse, error) {
	reader, ok := m.executor.(providerexec.ImportStreamReader)
	if !ok {
		return nil, errImportUnavailable
	}
	page, err := reader.ReadImportPage(ctx, &v1.ReadImportPageRequest{
		ProviderId: string(binding.ProviderID), SettingsVersion: binding.Version, AccountId: binding.AccountID,
		Credentials: binding.Credentials, Oauth: binding.OAuth, StreamId: id, SyncMode: mode, Parameters: params, Checkpoint: checkpoint, Window: window,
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

func (m *Module) PreviewCustomerImport(ctx context.Context, s *ent.Scoped, id int64, streamID string, config CustomerImportSettings, cursor string) (*v1.ReadImportPageResponse, AccountBinding, error) {
	if err := CheckCustomerCursor(cursor); err != nil {
		return nil, AccountBinding{}, err
	}
	binding, err := m.RequireImportStream(ctx, s, id, streamID, fieldname.SyncMode)
	if err != nil {
		return nil, AccountBinding{}, err
	}
	if err := binding.validateImportStream(streamID, v1.ImportReader_IMPORT_READER_CUSTOMERS, config.SyncMode, config.Parameters); err != nil {
		return nil, AccountBinding{}, err
	}
	page, err := m.readImportPage(ctx, binding, streamID, config.SyncMode, config.Parameters, []byte(cursor), nil)
	return page, binding, err
}

// PrepareImportEffects assembles a page's effects before the transaction that applies them and its checkpoint.
type PrepareImportEffects func(context.Context, AccountBinding, importstream.Settings, *v1.ReadImportPageResponse) (func(context.Context, *ent.Scoped, *importstream.Progress) error, error)

func (m *Module) RunImportPage(ctx context.Context, s *ent.Scoped, id int64, streamID string, reader v1.ImportReader, restart bool, prepare PrepareImportEffects) (importstream.Progress, error) {
	return m.runImportPage(ctx, s, id, streamID, reader, restart, nil, prepare)
}

func (m *Module) runImportPage(ctx context.Context, s *ent.Scoped, id int64, streamID string, reader v1.ImportReader, restart bool, config *importstream.Settings, prepare PrepareImportEffects) (importstream.Progress, error) {
	row, err := m.readImportConnection(ctx, s, id)
	if err != nil {
		return importstream.Progress{}, err
	}
	saved := streamState(row, streamID)
	if config == nil && saved.Settings.Mode == customerimportmode.Disabled {
		return saved.Progress, errCustomerImportDisabled
	}
	next := saved
	changed := config != nil && (config.SyncMode != saved.Settings.SyncMode || !maps.Equal(config.Parameters, saved.Settings.Parameters))
	if changed {
		next.Settings = *config
	}

	binding, err := m.RequireImportStream(ctx, s, id, streamID, fieldname.SyncMode)
	if err != nil {
		return saved.Progress, err
	}
	if err := binding.validateImportStream(streamID, reader, next.Settings.SyncMode, next.Settings.Parameters); err != nil {
		return saved.Progress, err
	}
	if saved.Progress.Phase == importstream.Complete && !restart && !changed {
		return saved.Progress, nil
	}
	if saved.Progress.Phase == importstream.Complete || changed {
		next.Progress = importstream.Progress{}
		next.Checkpoint = nil
		next.OccurredBefore = nil
	}
	var window *v1.ImportReadWindow
	var liveTopic string
	initialCutoff := reader == v1.ImportReader_IMPORT_READER_ORDERS && next.OccurredBefore == nil
	if reader == v1.ImportReader_IMPORT_READER_ORDERS {
		liveTopic = binding.importStream(streamID).GetLiveTopicId()
		if initialCutoff {
			since, err := m.topicSubscriptionSince(row, liveTopic)
			if err != nil {
				return saved.Progress, err
			}
			before := m.now().UTC().Truncate(time.Second)
			if !since.IsZero() && since.Before(before) {
				before = since
			}
			next.OccurredBefore = &before
		}
		window = &v1.ImportReadWindow{OccurredBefore: next.OccurredBefore.Format(time.RFC3339Nano)}
	}
	page, pageErr := m.readImportPage(ctx, binding, streamID, next.Settings.SyncMode, next.Settings.Parameters, next.Checkpoint, window)
	var apply func(context.Context, *ent.Scoped, *importstream.Progress) error
	if pageErr == nil {
		apply, pageErr = prepare(ctx, binding, next.Settings, page)
	}

	progress := saved.Progress
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(lock *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := lock.Scope()
		current, err := m.readImportConnection(ctx, ts, id)
		if err != nil {
			return err
		}
		actual := streamState(current, streamID)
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
		return m.saveStreamIn(ctx, lock, current, binding, streamID, next, next.Progress.Phase != importstream.Failed)
	})
	return progress, err
}

func (m *Module) saveStreamIn(ctx context.Context, lock *ent.WorkspaceLocked, row *ent.Connection, binding AccountBinding, id string, state importstream.State, synced bool) error {
	streams := row.ImportStreams
	if streams == nil {
		streams = make(map[string]importstream.State)
	}
	streams[id] = state
	update := lock.Scope().Connection().UpdateOneID(row.ID).Where(
		connection.Paused(false), connection.ProviderID(binding.ProviderID),
		connection.SettingsVersionEQ(narrow.Int32(int64(binding.Version))), connection.AuthorizationEncrypted(binding.sealed),
	).SetImportStreams(streams)
	if synced {
		update.SetLastStoreSyncAt(m.now())
	}
	if err := update.Exec(ctx); ent.IsNotFound(err) {
		return errImportUnavailable
	} else {
		return err
	}
}
