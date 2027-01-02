package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// silenceBatchSize bounds how many Connections one tick settles, the oldest silence first.
const silenceBatchSize = 100

// SweepSilentAccountsArgs is the minute's look for the silences of providers that have something to
// settle: one lapsed, or one due to be told (ADR 0327).
type SweepSilentAccountsArgs struct{}

func (SweepSilentAccountsArgs) Kind() string { return "silent_account_sweep" }

// run fans the tick out into one job per Connection, so that one that fails holds back no other.
func (SweepSilentAccountsArgs) run(ctx context.Context, d *Deps) error {
	due, err := d.Connections.SilencesToSettle(ctx, d.Unscoped, silenceBatchSize)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, due, func(row *ent.ConnectionProviderState) river.JobArgs {
		return SettleSilenceArgs{WorkspaceID: row.WorkspaceID, ConnectionID: row.ConnectionID}
	})
}

// SettleSilenceArgs settles the silence towards one Connection's account.
type SettleSilenceArgs struct {
	jobkind.Workspace

	ConnectionID int64 `json:"connection_id"`
}

func (SettleSilenceArgs) Kind() string { return "silent_account_settle" }

// SettleSilenceWorker settles one Connection's silence through its module.
type SettleSilenceWorker struct {
	river.WorkerDefaults[SettleSilenceArgs]

	ent         *scoped.Unscoped
	connections *connections.Module
}

// NewSettleSilenceWorker is the worker over the connections module.
func NewSettleSilenceWorker(unscoped *scoped.Unscoped, mod *connections.Module) *SettleSilenceWorker {
	return &SettleSilenceWorker{ent: unscoped, connections: mod}
}

func (w *SettleSilenceWorker) Work(ctx context.Context, job *river.Job[SettleSilenceArgs]) error {
	return w.connections.SettleSilence(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args.ConnectionID)
}
