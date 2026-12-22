package jobs

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
)

// The job entry points (ADR 0017) that scope from the row a job names: each reads only the row's
// Workspace with the raw client, since the module reads the row again in its own scope, and
// returns nil, nil for a row erased after the job was queued, which ends the job quietly, a Step's once
// it settled the message an earlier attempt left (RunStepWorker).

// contactScope scopes to the Workspace of the Contact an Event's job names. A Contact of another
// Workspace than the job's is nil, nil too: stale or forged job args never act across Workspaces.
func contactScope(ctx context.Context, unscoped *ent.Unscoped, contactID, workspaceID int64) (*ent.Scoped, error) {
	c, err := unscoped.Contact.Query().Where(contact.ID(contactID)).Select(contact.FieldWorkspaceID).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if c.WorkspaceID != workspaceID {
		return nil, nil
	}
	return unscoped.Scoped(c.WorkspaceID), nil
}

// scopeOf scopes to the Workspace of the row a lookup found, and to none (nil) when the row is gone:
// erased, or deleted since the job was queued.
func scopeOf[T any](unscoped *ent.Unscoped, row *T, err error, workspaceID func(*T) int64) (*ent.Scoped, error) {
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return unscoped.Scoped(workspaceID(row)), nil
}

// runScope scopes to the Workspace of an Enrollment (an AutomationRun), erased with its Contact
// (ADR 0021).
func runScope(ctx context.Context, unscoped *ent.Unscoped, runID int64) (*ent.Scoped, error) {
	run, err := unscoped.AutomationRun.Query().Where(automationrun.ID(runID)).Select(automationrun.FieldWorkspaceID).Only(ctx)
	return scopeOf(unscoped, run, err, func(r *ent.AutomationRun) int64 { return r.WorkspaceID })
}

// firingScope scopes to the Workspace of a Rule's Firing, erased with its Contact.
func firingScope(ctx context.Context, unscoped *ent.Unscoped, firingID int64) (*ent.Scoped, error) {
	f, err := unscoped.RuleFiring.Query().Where(rulefiring.ID(firingID)).Select(rulefiring.FieldWorkspaceID).Only(ctx)
	return scopeOf(unscoped, f, err, func(r *ent.RuleFiring) int64 { return r.WorkspaceID })
}

// integrationScope scopes to the Workspace of an Integration, erased with its Workspace.
func integrationScope(ctx context.Context, unscoped *ent.Unscoped, integrationID int64) (*ent.Scoped, error) {
	i, err := unscoped.Integration.Query().Where(integration.ID(integrationID)).Select(integration.FieldWorkspaceID).Only(ctx)
	return scopeOf(unscoped, i, err, func(r *ent.Integration) int64 { return r.WorkspaceID })
}

// endpointScope scopes to the Workspace of a webhook endpoint, deleted since a delivery was queued.
func endpointScope(ctx context.Context, unscoped *ent.Unscoped, endpointID int64) (*ent.Scoped, error) {
	e, err := unscoped.WebhookEndpoint.Query().Where(webhookendpoint.ID(endpointID)).Select(webhookendpoint.FieldWorkspaceID).Only(ctx)
	return scopeOf(unscoped, e, err, func(r *ent.WebhookEndpoint) int64 { return r.WorkspaceID })
}
