package jobs

import (
	"context"
	"database/sql"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// SweepConnectionSettingsArgs is a pass over the stored settings of every Connection.
type SweepConnectionSettingsArgs struct{}

func (SweepConnectionSettingsArgs) Kind() string { return "connection_settings_sweep" }

// InsertOpts keeps one pass at a time, since a tick of the schedule may come while one is under way.
func (SweepConnectionSettingsArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce()}
}

// QueueSettingsSweep queues a pass for manifests the executors have just begun to run, so that they
// wait for no tick of the schedule. It answers false when no pass was queued: one that is under way
// may have begun with the manifests before, so the caller asks again.
func QueueSettingsSweep(ctx context.Context, client *river.Client[*sql.Tx]) bool {
	queued, err := client.Insert(ctx, SweepConnectionSettingsArgs{}, nil)
	cleanup.Report("queue a pass over the stored settings of connections", err)
	return err == nil && !queued.UniqueSkippedAsDuplicate
}

// settingsSweepTimeout bounds one pass. A pass cut short is tried again, and passes quickly over
// what an earlier one rewrote.
const settingsSweepTimeout = 30 * time.Minute

// SweepConnectionSettingsWorker rewrites the stored settings of an older version than the Provider's
// manifest writes, and stops the Connections whose settings cannot be used (ADR 0349).
type SweepConnectionSettingsWorker struct {
	river.WorkerDefaults[SweepConnectionSettingsArgs]

	unscoped    *ent.Unscoped
	connections *connections.Module
}

func NewSweepConnectionSettingsWorker(unscoped *ent.Unscoped, accounts *connections.Module) *SweepConnectionSettingsWorker {
	return &SweepConnectionSettingsWorker{unscoped: unscoped, connections: accounts}
}

func (*SweepConnectionSettingsWorker) Timeout(*river.Job[SweepConnectionSettingsArgs]) time.Duration {
	return settingsSweepTimeout
}

func (w *SweepConnectionSettingsWorker) Work(ctx context.Context, _ *river.Job[SweepConnectionSettingsArgs]) error {
	return w.connections.ReviewSettings(ctx, w.unscoped, integrations.SenderSettingsWriter())
}
