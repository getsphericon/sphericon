package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
)

// quotaRefreshBatchSize bounds how many Connections one hourly tick refreshes, like
// recheckBatchSize does for Sending domains; least-recently-checked go first.
const quotaRefreshBatchSize = 100

// --- hourly refresh of provider quotas (ADR 0023) ---

type RefreshSendQuotasArgs struct{}

func (RefreshSendQuotasArgs) Kind() string { return "send_quota_refresh" }

type RefreshSendQuotasWorker struct {
	river.WorkerDefaults[RefreshSendQuotasArgs]

	ent         *ent.Unscoped
	connections *connections.Module
	catalog     *providercatalog.Module
}

// NewRefreshSendQuotasWorker builds the worker that queues a quota read of every Connection due one,
// among those of the Providers that request periodic checks.
func NewRefreshSendQuotasWorker(unscoped *ent.Unscoped, accounts *connections.Module, catalog *providercatalog.Module) *RefreshSendQuotasWorker {
	return &RefreshSendQuotasWorker{ent: unscoped, connections: accounts, catalog: catalog}
}

// Work fans the hourly tick out into one RefreshConnectionQuota job per Connection (ADR 0327), so
// each lookup has its own isolation and retry (the Sending-domain recheck pattern).
func (w *RefreshSendQuotasWorker) Work(ctx context.Context, _ *river.Job[RefreshSendQuotasArgs]) error {
	periodic, err := w.catalog.PeriodicQuotaProviders(ctx)
	if err != nil {
		return err
	}
	due, err := w.connections.DueForQuotaRefresh(ctx, w.ent, periodic, quotaRefreshBatchSize)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, due, func(row *ent.Connection) river.JobArgs {
		return integrations.RefreshQuotaArgs{WorkspaceID: row.WorkspaceID, ConnectionID: row.ID}
	})
}

type RefreshConnectionQuotaWorker struct {
	river.WorkerDefaults[integrations.RefreshQuotaArgs]

	ent          *ent.Unscoped
	integrations *integrations.Module
}

// NewRefreshConnectionQuotaWorker builds the worker that reads one Connection's provider send quota
// through its module.
func NewRefreshConnectionQuotaWorker(unscoped *ent.Unscoped, mod *integrations.Module) *RefreshConnectionQuotaWorker {
	return &RefreshConnectionQuotaWorker{ent: unscoped, integrations: mod}
}

// Work reads the Connection's provider quota and stores it (integrations.Module.RefreshQuota),
// which skips a Connection left with no kept sender since the tick queued it (ADR 0099).
func (w *RefreshConnectionQuotaWorker) Work(ctx context.Context, job *river.Job[integrations.RefreshQuotaArgs]) error {
	return w.integrations.RefreshQuota(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args.ConnectionID)
}
