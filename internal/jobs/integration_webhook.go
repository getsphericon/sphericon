package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
)

// --- the release of a deleted Telegram bot's webhook (ADR 0145) ---

type ReleaseWebhookWorker struct {
	river.WorkerDefaults[integrations.ReleaseWebhookArgs]

	ent          *ent.Unscoped
	integrations *integrations.Module
}

// NewReleaseWebhookWorker builds the worker that lets a deleted Telegram bot go of its webhook
// through its module.
func NewReleaseWebhookWorker(unscoped *ent.Unscoped, mod *integrations.Module) *ReleaseWebhookWorker {
	return &ReleaseWebhookWorker{ent: unscoped, integrations: mod}
}

// Work releases the webhook of the Integration the deletion queued the job for
// (integrations.Module.ReleaseWebhook), best effort, unless a kept Integration holds the bot again.
// An Integration gone since, with its Workspace's erase, is nothing to do.
func (w *ReleaseWebhookWorker) Work(ctx context.Context, job *river.Job[integrations.ReleaseWebhookArgs]) error {
	s, err := integrationScope(ctx, w.ent, job.Args.IntegrationID)
	if err != nil || s == nil {
		return err
	}
	return w.integrations.ReleaseWebhook(ctx, s, job.Args.IntegrationID)
}

// ReleaseAccountCallbackWorker lets the Provider of a deleted Connection go of the account's own
// callback address (ADR 0309).
type ReleaseAccountCallbackWorker struct {
	river.WorkerDefaults[connections.ReleaseAccountCallbackArgs]

	ent          *ent.Unscoped
	integrations *integrations.Module
}

// NewReleaseAccountCallbackWorker builds the worker over the integrations module.
func NewReleaseAccountCallbackWorker(unscoped *ent.Unscoped, mod *integrations.Module) *ReleaseAccountCallbackWorker {
	return &ReleaseAccountCallbackWorker{ent: unscoped, integrations: mod}
}

// Work releases the address (integrations.Module.ReleaseAccountCallback).
func (w *ReleaseAccountCallbackWorker) Work(ctx context.Context, job *river.Job[connections.ReleaseAccountCallbackArgs]) error {
	return w.integrations.ReleaseAccountCallback(ctx, w.ent, job.Args)
}
