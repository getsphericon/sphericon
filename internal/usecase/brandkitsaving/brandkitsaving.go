// Package brandkitsaving is the use case that saves a Brand kit (ADR 0102, ADR 0195): the Brand kit's
// save, which on its first save also makes the starter Templates in its brand, and the starter
// Templates made again from the saved Brand kit. The Brand kit module sits below the templates
// module, which reads the brand from it for the lint, so the Templates a save makes are written
// here, through the templates module, in the save's transaction.
package brandkitsaving

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrNotSaved means the Workspace has no saved Brand kit, so there is nothing to make starter
// Templates from.
var ErrNotSaved = validation.Refuse("brandkit: the Brand kit is not saved yet", i18n.ErrorsBrandkitNotSaved)

// UseCase saves the Brand kit and makes its starter Templates. Every call receives the
// Workspace-scoped client (ADR 0017) built by the entry point.
type UseCase struct {
	bus       *events.Bus
	kits      *brandkits.Module
	templates *emailtemplates.Module
}

// New builds the use case over the bus and the templates module, through which the starter
// Templates are written so they are ordinary Templates in every respect.
func New(bus *events.Bus, templates *emailtemplates.Module) *UseCase {
	return &UseCase{bus: bus, kits: brandkits.New(), templates: templates}
}

// Save stores the Brand kit (brandkits.Module.SaveIn). The first save creates it and, in the same
// transaction, the starter Templates in its brand; a later save replaces the values and creates
// nothing. An invalid value is a validation refusal of its field, and a save on a revision the
// Brand kit has moved past is brandkits.ErrRevisionChanged.
func (u *UseCase) Save(ctx context.Context, s *scoped.Scoped, in brandkits.Input) (brandkits.Kit, error) {
	prepared, err := brandkits.PrepareSave(in)
	if err != nil {
		return brandkits.Kit{}, err
	}
	var saved brandkits.SaveResult
	err = u.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		var err error
		if saved, err = u.kits.SaveIn(ctx, ts, prepared); err != nil {
			return err
		}
		if !saved.First {
			return nil
		}
		_, err = u.createStarters(ctx, ts, saved.Kit)
		return err
	})
	if err != nil {
		return brandkits.Kit{}, err
	}
	return saved.Kit, nil
}

// RecreateStarterTemplates makes the four starter Templates again from the saved Brand kit and
// returns them. It only adds Templates: an existing Template, Broadcast or Automation step is not
// touched. ErrNotSaved until the Brand kit has been saved.
func (u *UseCase) RecreateStarterTemplates(ctx context.Context, s *scoped.Scoped) ([]*ent.EmailTemplate, error) {
	kit, err := u.kits.Get(ctx, s)
	if err != nil {
		return nil, err
	}
	if !kit.Saved {
		return nil, ErrNotSaved
	}
	var made []*ent.EmailTemplate
	err = u.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		var err error
		made, err = u.createStarters(ctx, ts, kit)
		return err
	})
	return made, err
}

// createStarters writes the starter Templates of the kit (brandkits.Starters) inside the caller's
// transaction, each rendered in it as any Template's save renders. They record no author
// (emailtemplates.Module.CreateStarter): the app wrote them.
func (u *UseCase) createStarters(ctx context.Context, ts *scoped.Scoped, kit brandkits.Kit) ([]*ent.EmailTemplate, error) {
	starters := brandkits.Starters(kit)
	made := make([]*ent.EmailTemplate, 0, len(starters))
	for i := range starters {
		tpl, err := u.templates.CreateStarter(ctx, ts, starters[i])
		if err != nil {
			return nil, err
		}
		made = append(made, tpl)
	}
	return made, nil
}
