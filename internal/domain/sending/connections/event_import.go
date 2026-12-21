package connections

import (
	"context"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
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
	row, err := readConnection(ctx, s, id, []string{connection.FieldImportStreams})
	if err != nil {
		return EventImportSettings{}, err
	}
	return eventImportSettings(streamState(row, streamID)), nil
}

func (m *Module) SaveEventImportSettings(ctx context.Context, s *ent.Scoped, id int64, streamID, mode string, params map[string]string) (EventImportSettings, error) {
	binding, err := m.RequireImportStream(ctx, s, id, streamID, fieldname.SyncMode)
	if err != nil {
		return EventImportSettings{}, err
	}
	if err := binding.validateImportStream(streamID, v1.ImportReader_IMPORT_READER_EVENTS, mode, params); err != nil {
		return EventImportSettings{}, err
	}
	state, err := m.saveImportSettings(ctx, s, id, binding, streamID, importstream.Settings{
		Mode: customerimportmode.All, SyncMode: mode, Parameters: params,
	})
	return eventImportSettings(state), err
}
