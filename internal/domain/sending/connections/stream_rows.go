package connections

import (
	"cmp"
	"context"
	"errors"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
)

// What the app keeps of each Import stream of a Connection (ADR 0350) lives in the stream's own row,
// made by the first write of it. Every write of a row is under the Workspace lock.

var _ = db.Declare(
	db.Fault("connectionimportstream_workspace_id_connection_id_stream_id", "a stream's row is read and made under the Workspace lock"),
)

// streamRow is the stored row of a Connection's stream, nil when nothing of the stream is kept yet.
func streamRow(ctx context.Context, s *scoped.Scoped, connectionID int64, streamID string) (*ent.ConnectionImportStream, error) {
	row, err := s.ConnectionImportStream().Query().
		Where(connectionimportstream.ConnectionID(connectionID), connectionimportstream.StreamID(streamID)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return row, err
}

// readStreamState is the settings and position of a stream, those of a new one when it has no row.
func readStreamState(ctx context.Context, s *scoped.Scoped, connectionID int64, streamID string) (importstream.State, error) {
	row, err := streamRow(ctx, s, connectionID, streamID)
	if err != nil {
		return importstream.State{}, err
	}
	return streamState(row), nil
}

func streamState(row *ent.ConnectionImportStream) importstream.State {
	var state importstream.State
	if row != nil {
		state = importstream.State{
			DisplayName: row.DisplayName, Phase: row.ImportState, Settings: row.Settings, Progress: row.Progress, Checkpoint: row.Checkpoint,
			OccurredBefore: row.OccurredBefore, Revision: row.Revision,
		}
	}
	if state.Phase == "" {
		state.Phase = importstream.Idle
	}
	if state.Settings.Mode == "" {
		state.Settings.Mode = customerimportmode.Disabled
	}
	return state
}

// reconciliationOf is the window a stream's row holds; reconciled is false of one with none, and of a
// stream with no row.
func reconciliationOf(row *ent.ConnectionImportStream) (window importstream.Reconciliation, reconciled bool) {
	if row == nil || row.Reconciliation == nil {
		return window, false
	}
	return *row.Reconciliation, true
}

// writeStreamState saves the settings and position of a stream and leaves its reconciliation window.
func writeStreamState(ctx context.Context, s *scoped.Scoped, connectionID int64, streamID string, state importstream.State) error {
	row, err := streamRow(ctx, s, connectionID, streamID)
	if err != nil {
		return err
	}
	if row == nil {
		create := s.ConnectionImportStream().Create().SetConnectionID(connectionID).SetStreamID(streamID).
			SetDisplayName(state.DisplayName).SetImportState(cmp.Or(state.Phase, importstream.Idle)).
			SetSettings(state.Settings).SetProgress(state.Progress).SetNillableOccurredBefore(state.OccurredBefore).
			SetRevision(state.Revision)
		if len(state.Checkpoint) != 0 {
			create.SetCheckpoint(state.Checkpoint)
		}
		return create.Exec(ctx)
	}
	return moveImport(ctx, s, row, cmp.Or(state.Phase, importstream.Idle), func(update *scoped.ConnectionImportStreamScopedUpdate) {
		update.SetDisplayName(state.DisplayName).SetSettings(state.Settings).SetProgress(state.Progress).SetRevision(state.Revision)
		if len(state.Checkpoint) == 0 {
			update.ClearCheckpoint()
		} else {
			update.SetCheckpoint(state.Checkpoint)
		}
		if state.OccurredBefore == nil {
			update.ClearOccurredBefore()
		} else {
			update.SetOccurredBefore(*state.OccurredBefore)
		}
	})
}

// openReconciliation saves the window a topic subscription opens over a stream and when it is first
// due. It may be the first write of the stream.
func openReconciliation(ctx context.Context, s *scoped.Scoped, connectionID int64, stream *v1.ImportStream, window importstream.Reconciliation, due time.Time) error {
	row, err := streamRow(ctx, s, connectionID, stream.GetId())
	if err != nil {
		return err
	}
	if row == nil {
		return s.ConnectionImportStream().Create().SetConnectionID(connectionID).SetStreamID(stream.GetId()).SetDisplayName(stream.GetDisplayName()).
			SetImportState(importstream.Idle).SetSettings(importstream.Settings{}).SetProgress(importstream.Progress{}).SetReconciliation(&window).SetReconcileAt(due).Exec(ctx)
	}
	return s.ConnectionImportStream().UpdateOneID(row.ID).SetDisplayName(stream.GetDisplayName()).SetReconciliation(&window).SetReconcileAt(due).Exec(ctx)
}

// writeReconciliation saves the window left to read of a stream that has a row and when it is next
// due, or ends its reconciliation with a nil window.
func writeReconciliation(ctx context.Context, s *scoped.Scoped, connectionID int64, streamID string, window *importstream.Reconciliation, due time.Time) error {
	row, err := streamRow(ctx, s, connectionID, streamID)
	if err != nil || row == nil {
		return err
	}
	if window == nil {
		return s.ConnectionImportStream().UpdateOneID(row.ID).ClearReconciliation().ClearReconcileAt().Exec(ctx)
	}
	return s.ConnectionImportStream().UpdateOneID(row.ID).SetReconciliation(window).SetReconcileAt(due).Exec(ctx)
}

// reconciliations are the windows of the Connection's reconciled streams, by stream.
func reconciliations(ctx context.Context, s *scoped.Scoped, connectionID int64) (map[string]importstream.Reconciliation, error) {
	rows, err := s.ConnectionImportStream().Query().
		Where(connectionimportstream.ConnectionID(connectionID), connectionimportstream.ReconciliationNotNil()).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(rows, func(row *ent.ConnectionImportStream) (string, importstream.Reconciliation) {
		return row.StreamID, *row.Reconciliation
	}), nil
}

// markImportStarted records when a run of the import of a stream that has a row was first started.
func markImportStarted(ctx context.Context, s *scoped.Scoped, connectionID int64, streamID string, at time.Time) error {
	err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := s.ConnectionImportStream().Update().Where(
			connectionimportstream.ConnectionID(connectionID), connectionimportstream.StreamID(streamID),
			connectionimportstream.ImportStartedAtIsNil(),
		).SetImportStartedAt(at).Save(ctx)
		return n == 1, err
	})
	// A later start finds it recorded.
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil
	}
	return err
}
