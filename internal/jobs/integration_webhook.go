package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
)

// --- the release of a deleted Telegram bot's webhook (ADR 0145) ---

type ReleaseWebhookWorker struct {
	river.WorkerDefaults[integrations.ReleaseWebhookArgs]

	ent          *scoped.Unscoped
	integrations *integrations.Module
}

// NewReleaseWebhookWorker builds the worker that lets a deleted Telegram bot go of its webhook
// through its module.
func NewReleaseWebhookWorker(unscoped *scoped.Unscoped, mod *integrations.Module) *ReleaseWebhookWorker {
	return &ReleaseWebhookWorker{ent: unscoped, integrations: mod}
}

// Work releases the webhook of the Integration the deletion queued the job for
// (integrations.Module.ReleaseWebhook), best effort, unless a kept Integration holds the bot again.
// An Integration gone since, with its Workspace's erase, is nothing to do.
func (w *ReleaseWebhookWorker) Work(ctx context.Context, job *river.Job[integrations.ReleaseWebhookArgs]) error {
	return w.integrations.ReleaseWebhook(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args.IntegrationID)
}

// ReleaseAccountCallbackWorker lets the Provider of a deleted Connection go of the account's own
// callback address (ADR 0309).
type ReleaseAccountCallbackWorker struct {
	river.WorkerDefaults[connections.ReleaseAccountCallbackArgs]

	ent          *scoped.Unscoped
	integrations *integrations.Module
}

// NewReleaseAccountCallbackWorker builds the worker over the integrations module.
func NewReleaseAccountCallbackWorker(unscoped *scoped.Unscoped, mod *integrations.Module) *ReleaseAccountCallbackWorker {
	return &ReleaseAccountCallbackWorker{ent: unscoped, integrations: mod}
}

// Work releases the address (integrations.Module.ReleaseAccountCallback).
func (w *ReleaseAccountCallbackWorker) Work(ctx context.Context, job *river.Job[connections.ReleaseAccountCallbackArgs]) error {
	return w.integrations.ReleaseAccountCallback(ctx, w.ent, job.Args)
}
