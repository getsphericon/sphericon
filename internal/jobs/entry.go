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
// returns nil, nil for a row erased after the job was queued, which ends the job quietly.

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

// runScope scopes to the Workspace of an Enrollment (an AutomationRun), erased with its Contact
// (ADR 0021).
func runScope(ctx context.Context, unscoped *ent.Unscoped, runID int64) (*ent.Scoped, error) {
	run, err := unscoped.AutomationRun.Query().Where(automationrun.ID(runID)).Select(automationrun.FieldWorkspaceID).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return unscoped.Scoped(run.WorkspaceID), nil
}

// firingScope scopes to the Workspace of a Rule's Firing, erased with its Contact.
func firingScope(ctx context.Context, unscoped *ent.Unscoped, firingID int64) (*ent.Scoped, error) {
	f, err := unscoped.RuleFiring.Query().Where(rulefiring.ID(firingID)).Select(rulefiring.FieldWorkspaceID).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return unscoped.Scoped(f.WorkspaceID), nil
}

// integrationScope scopes to the Workspace of an Integration, erased with its Workspace.
func integrationScope(ctx context.Context, unscoped *ent.Unscoped, integrationID int64) (*ent.Scoped, error) {
	i, err := unscoped.Integration.Query().Where(integration.ID(integrationID)).Select(integration.FieldWorkspaceID).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return unscoped.Scoped(i.WorkspaceID), nil
}

// endpointScope scopes to the Workspace of a webhook endpoint, deleted since a delivery was queued.
func endpointScope(ctx context.Context, unscoped *ent.Unscoped, endpointID int64) (*ent.Scoped, error) {
	e, err := unscoped.WebhookEndpoint.Query().Where(webhookendpoint.ID(endpointID)).Select(webhookendpoint.FieldWorkspaceID).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return unscoped.Scoped(e.WorkspaceID), nil
}
