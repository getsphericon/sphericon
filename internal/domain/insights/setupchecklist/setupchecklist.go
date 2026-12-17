// Package setupchecklist reads the Workspace's Setup checklist. Its steps reflect current
// configuration and its permanent completion comes from the Workspace's standing (ADR 0298).
package setupchecklist

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Status is where one step stands.
type Status string

const (
	Todo Status = "todo"
	Done Status = "done"
)

// Steps are the checklist's steps, in the order it shows them.
type Steps struct {
	Integration, Contact Status
}

// Checklist is the read model for one Workspace.
type Checklist struct {
	Steps Steps
	// CompletedAt is when the Workspace first completed setup; nil until then.
	CompletedAt *time.Time
}

// Module reads checklists.
type Module struct {
	workspaces *workspaces.Module
}

// New builds the module over the Workspaces module, which keeps the moment.
func New(ws *workspaces.Module) *Module {
	return &Module{workspaces: ws}
}

// Read computes the checklist of the Workspace behind s.
func (m *Module) Read(ctx context.Context, s *ent.Scoped) (Checklist, error) {
	c, err := steps(ctx, s)
	if err != nil {
		return Checklist{}, err
	}
	if c.CompletedAt, err = m.workspaces.SetupCompletedAt(ctx, s); err != nil {
		return Checklist{}, err
	}
	return c, nil
}

// steps reads where each step stands now.
func steps(ctx context.Context, s *ent.Scoped) (Checklist, error) {
	var c Checklist
	var err error

	// A Test inbox delivers only inside Sphericon. The scoped query already excludes archived Integrations.
	provider := s.Integration().Query().Where(integration.ProviderNEQ(providers.Inbox))
	if c.Steps.Integration, err = exists(provider.Exist(ctx)); err != nil {
		return Checklist{}, err
	}
	if c.Steps.Contact, err = exists(s.Contact().Query().Exist(ctx)); err != nil {
		return Checklist{}, err
	}
	return c, nil
}

func exists(found bool, err error) (Status, error) {
	if err != nil {
		return "", err
	}
	if found {
		return Done, nil
	}
	return Todo, nil
}
