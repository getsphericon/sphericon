package connections

import (
	"context"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionsyncrun"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// Where a Sync run stands is kept as run_state: a machine (ADR 0109). A run shown as paused is one
// whose stream waits, and is stored as running.

type runTrigger string

// runTriggers is the trigger that moves a run to a state.
var runTriggers = map[syncrun.State]runTrigger{
	// A resume, or a stream offered again, goes on in the run that failed.
	syncrun.Running:   "goOn",
	syncrun.Succeeded: "succeed",
	syncrun.Failed:    "fail",
	syncrun.Stopped:   "stop",
}

// moveRun writes fields to the run with its move to the state to, which may be the one it is in,
// and only while the row is still in the state it was read in.
func moveRun(ctx context.Context, s *scoped.Scoped, run *ent.ConnectionSyncRun, to syncrun.State,
	fields func(*scoped.ConnectionSyncRunScopedUpdate),
) error {
	storage := lifecycle.Storage[syncrun.State]{
		Write: func(ctx context.Context, from, to syncrun.State) (bool, error) {
			update := s.ConnectionSyncRun().Update()
			fields(update)
			n, err := update.Where(connectionsyncrun.ID(run.ID), connectionsyncrun.RunStateEQ(from)).SetRunState(to).Save(ctx)
			return n == 1, err
		},
	}
	m, rewrite := lifecycle.Loaded(run.RunState, storage.Write)
	configureRun(m)
	if to == run.RunState {
		m.Configure(to).InternalTransition(runTriggers[to], rewrite)
	}
	return m.FireCtx(ctx, runTriggers[to])
}

// configureRun is the table of a run's state. A run that succeeded or was stopped is over.
func configureRun(m *stateless.StateMachine) {
	m.Configure(syncrun.Running).
		Permit(runTriggers[syncrun.Succeeded], syncrun.Succeeded).
		Permit(runTriggers[syncrun.Failed], syncrun.Failed).
		Permit(runTriggers[syncrun.Stopped], syncrun.Stopped)
	m.Configure(syncrun.Failed).
		Permit(runTriggers[syncrun.Running], syncrun.Running).
		Permit(runTriggers[syncrun.Succeeded], syncrun.Succeeded)
}
