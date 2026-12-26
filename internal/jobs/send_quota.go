package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
)

// quotaRefreshBatchSize bounds how many Connections one hourly tick refreshes, like
// recheckBatchSize does for Sending domains; least-recently-checked go first.
const quotaRefreshBatchSize = 100

// --- hourly refresh of provider quotas (ADR 0023) ---

// RefreshSendQuotasArgs is the hourly tick that queues a quota read of every Connection due one,
// among those of the Providers that request periodic checks.
type RefreshSendQuotasArgs struct{}

func (RefreshSendQuotasArgs) Kind() string { return "send_quota_refresh" }

// run fans the hourly tick out into one RefreshConnectionQuota job per Connection (ADR 0327), so
// each lookup has its own isolation and retry (the Sending-domain recheck pattern).
func (RefreshSendQuotasArgs) run(ctx context.Context, d Deps) error {
	due, err := d.Connections.DueForQuotaRefresh(ctx, d.Unscoped, quotaRefreshBatchSize)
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
	integrations *integrations.EmailProvider
	senders      *integrations.Module
}

// NewRefreshConnectionQuotaWorker builds the worker that reads one Connection's provider send quota
// through its module.
func NewRefreshConnectionQuotaWorker(unscoped *ent.Unscoped, mod *integrations.EmailProvider, senders *integrations.Module) *RefreshConnectionQuotaWorker {
	return &RefreshConnectionQuotaWorker{ent: unscoped, integrations: mod, senders: senders}
}

// Work reads what the Connection's provider reports and stores it
// (integrations.EmailProvider.RefreshReadings), which skips a Connection left with no kept sender since the tick queued it (ADR 0099).
func (w *RefreshConnectionQuotaWorker) Work(ctx context.Context, job *river.Job[integrations.RefreshQuotaArgs]) error {
	s := w.ent.Scoped(job.Args.WorkspaceID)
	return w.integrations.RefreshReadings(ctx, s, job.Args.ConnectionID, w.senders)
}
