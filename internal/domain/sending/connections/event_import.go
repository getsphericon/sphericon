package connections

import (
	"context"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
)

type EventImportSettings struct {
	SyncMode   string
	Parameters map[string]string
	Progress   importstream.Progress
}

func eventImportSettings(saved importstream.State) EventImportSettings {
	return EventImportSettings{
		SyncMode: saved.Settings.SyncMode, Parameters: saved.Settings.Parameters, Progress: saved.Progress,
	}
}

func (m *Module) EventImportSettings(ctx context.Context, s *ent.Scoped, id int64, streamID string) (EventImportSettings, error) {
	if _, err := readConnection(ctx, s, id, []string{connection.FieldID}); err != nil {
		return EventImportSettings{}, err
	}
	state, err := readStreamState(ctx, s, id, streamID)
	return eventImportSettings(state), err
}

func (m *Module) SaveEventImportSettings(ctx context.Context, s *ent.Scoped, target ImportTarget, options ImportOptions) (EventImportSettings, error) {
	id, streamID := target.ConnectionID, target.StreamID
	access, err := m.requireImportStream(ctx, s, id, streamID)
	if err != nil {
		return EventImportSettings{}, err
	}
	if err := providercatalog.ValidateImportStream(access.stream, v1.ImportReader_IMPORT_READER_EVENTS, options.SyncMode, options.Parameters); err != nil {
		return EventImportSettings{}, err
	}
	state, err := m.saveImportSettings(ctx, s, id, access.account, streamID, importstream.Settings{
		Mode: customerimportmode.All, SyncMode: options.SyncMode, Parameters: options.Parameters,
	})
	return eventImportSettings(state), err
}
