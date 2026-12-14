// Package setupchecklist reads the Workspace's Setup checklist (GLOSSARY "Setup checklist"):
// two steps, each read off rows the Workspace already has, never ticked by hand; no step blocks
// another. The steps are read now, every time. Its one state is the moment the checklist was first
// found complete: from then on it is done for good, so a step that later regresses does not bring
// the onboarding back (the overview lists that as an item that needs attention).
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
	// CompletedAt is when every step was first found done; nil until then.
	CompletedAt *time.Time
}

// allDone reports whether every step is done now.
func (s Steps) allDone() bool {
	return s.Integration == Done && s.Contact == Done
}

// Module reads checklists and has the Workspaces module stamp the first complete one: the
// Workspace keeps the moment its checklist was first found complete, nil before, dated by that
// module's clock.
type Module struct {
	workspaces *workspaces.Module
}

// New builds the module over the Workspaces module, which keeps the moment.
func New(ws *workspaces.Module) *Module {
	return &Module{workspaces: ws}
}

// Read computes the checklist of the Workspace behind s. The read that first finds every step
// done stamps the Workspace, so the checklist stays complete after.
func (m *Module) Read(ctx context.Context, s *ent.Scoped) (Checklist, error) {
	c, err := steps(ctx, s)
	if err != nil {
		return Checklist{}, err
	}
	if c.CompletedAt, err = m.workspaces.SetupCompletedAt(ctx, s); err != nil {
		return Checklist{}, err
	}
	if c.CompletedAt != nil || !c.Steps.allDone() {
		return c, nil
	}
	at, err := m.workspaces.MarkSetupComplete(ctx, s)
	if err != nil {
		return Checklist{}, err
	}
	c.CompletedAt = &at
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
