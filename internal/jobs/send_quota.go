package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
)

// quotaRefreshBatchSize bounds how many Integrations one hourly tick refreshes, like
// recheckBatchSize does for Sending domains; least-recently-checked go first.
const quotaRefreshBatchSize = 100

// --- hourly refresh of provider quotas (ADR 0023) ---

type RefreshSendQuotasArgs struct{}

func (RefreshSendQuotasArgs) Kind() string { return "send_quota_refresh" }

type RefreshSendQuotasWorker struct {
	river.WorkerDefaults[RefreshSendQuotasArgs]

	ent          *ent.Unscoped
	integrations *integrations.Module
}

// NewRefreshSendQuotasWorker builds the worker that queues a quota read of every Integration due one,
// which the Integrations module lists.
func NewRefreshSendQuotasWorker(unscoped *ent.Unscoped, mod *integrations.Module) *RefreshSendQuotasWorker {
	return &RefreshSendQuotasWorker{ent: unscoped, integrations: mod}
}

// Work fans the hourly tick out into one RefreshIntegrationQuota job per Integration,
// so each lookup has its own isolation and retry (the Sending-domain recheck pattern).
func (w *RefreshSendQuotasWorker) Work(ctx context.Context, _ *river.Job[RefreshSendQuotasArgs]) error {
	due, err := w.integrations.DueForQuotaRefresh(ctx, w.ent, quotaRefreshBatchSize)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, due, func(row *ent.Integration) river.JobArgs {
		return integrations.RefreshQuotaArgs{WorkspaceID: row.WorkspaceID, IntegrationID: row.ID}
	})
}

type RefreshIntegrationQuotaWorker struct {
	river.WorkerDefaults[integrations.RefreshQuotaArgs]

	ent          *ent.Unscoped
	integrations *integrations.Module
}

// NewRefreshIntegrationQuotaWorker builds the worker that reads one Integration's provider send quota
// through its module.
func NewRefreshIntegrationQuotaWorker(unscoped *ent.Unscoped, mod *integrations.Module) *RefreshIntegrationQuotaWorker {
	return &RefreshIntegrationQuotaWorker{ent: unscoped, integrations: mod}
}

// Work reads the Integration's provider quota and stores it (integrations.Module.RefreshQuota),
// which skips an Integration deleted since the tick queued it (ADR 0099).
func (w *RefreshIntegrationQuotaWorker) Work(ctx context.Context, job *river.Job[integrations.RefreshQuotaArgs]) error {
	return w.integrations.RefreshQuota(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args.IntegrationID)
}
