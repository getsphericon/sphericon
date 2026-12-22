package connections

import (
	"context"
	"fmt"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
)

// Where the run of a stream's import stands is kept as import_state: a machine (ADR 0109).

type importTrigger string

// importTriggers is the trigger that moves a stream to a phase.
var importTriggers = map[importstream.Phase]importTrigger{
	importstream.InProgress: "run",
	importstream.Paused:     "pause",
	importstream.Complete:   "complete",
	importstream.Failed:     "giveUp",
	// A change of the settings starts the stream over.
	importstream.Idle: "reset",
}

// moveImport writes fields to the stream's row with the move of its run to the phase to, which may
// be the one it is in, and only while the row is still in the state it was read in.
func moveImport(ctx context.Context, s *ent.Scoped, row *ent.ConnectionImportStream, to importstream.Phase,
	fields func(*ent.ConnectionImportStreamScopedUpdate),
) error {
	storage := lifecycle.Storage[importstream.Phase]{
		Read: func(context.Context) (importstream.Phase, error) { return row.ImportState, nil },
		Write: func(ctx context.Context, from, to importstream.Phase) (bool, error) {
			update := s.ConnectionImportStream().Update()
			fields(update)
			n, err := update.Where(connectionimportstream.ID(row.ID), connectionimportstream.ImportStateEQ(from)).
				SetImportState(to).Save(ctx)
			return n == 1, err
		},
	}
	m := lifecycle.New(storage)
	configureImport(m)
	if to == row.ImportState {
		m.Configure(to).InternalTransition(importTriggers[to], func(ctx context.Context, _ ...any) error {
			written, err := storage.Write(ctx, to, to)
			if err == nil && !written {
				return fmt.Errorf("%w: the import is no longer %s", lifecycle.ErrInvalidTransition, to)
			}
			return err
		})
	}
	return m.FireCtx(ctx, importTriggers[to])
}

// configureImport is the table of an import's state.
func configureImport(m *stateless.StateMachine) {
	run, reset := importTriggers[importstream.InProgress], importTriggers[importstream.Idle]
	m.Configure(importstream.Idle).Permit(run, importstream.InProgress)
	m.Configure(importstream.InProgress).
		Permit(importTriggers[importstream.Paused], importstream.Paused).
		Permit(importTriggers[importstream.Complete], importstream.Complete).
		Permit(importTriggers[importstream.Failed], importstream.Failed).
		Permit(reset, importstream.Idle)
	for _, stopped := range []importstream.Phase{importstream.Paused, importstream.Complete, importstream.Failed} {
		m.Configure(stopped).Permit(run, importstream.InProgress).Permit(reset, importstream.Idle)
	}
}
