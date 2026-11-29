// Package brandkitsaving is the use case that saves a Brand kit (ADR 0102, ADR 0195): the Brand kit's
// save, which on its first save also makes the starter Templates in its brand, and the starter
// Templates made again from the saved Brand kit. The Brand kit module sits below the templates
// module, which reads the brand from it for the lint, so the Templates a save makes are written
// here, through the templates module, in the save's transaction.
package brandkitsaving

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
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

// New builds the use case over the bus, the Brand kit module and the templates module, through which
// the starter Templates are written so they are ordinary Templates in every respect.
func New(bus *events.Bus, kits *brandkits.Module, templates *emailtemplates.Module) *UseCase {
	return &UseCase{bus: bus, kits: kits, templates: templates}
}

// Save stores the Brand kit (brandkits.Module.SaveIn). The first save creates it and, in the same
// transaction, the starter Templates in its brand; a later save replaces the values and creates
// nothing. An invalid value is a validation refusal of its field, and a save on a revision the
// Brand kit has moved past is brandkits.ErrRevisionChanged.
func (u *UseCase) Save(ctx context.Context, s *ent.Scoped, in brandkits.Input) (brandkits.Kit, error) {
	kit, err := brandkits.KitOf(in)
	if err != nil {
		return brandkits.Kit{}, err
	}
	// The starters of a first save are rendered here, before the transaction that writes them.
	current, err := u.kits.Get(ctx, s)
	if err != nil {
		return brandkits.Kit{}, err
	}
	var starters []emailtemplates.CreatePreparedInput
	if !current.Saved {
		if starters, err = u.renderStarters(ctx, kit); err != nil {
			return brandkits.Kit{}, err
		}
	}
	var saved brandkits.SaveResult
	err = u.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		var err error
		if saved, err = u.kits.SaveIn(ctx, ts, in); err != nil {
			return err
		}
		if !saved.First {
			return nil
		}
		_, err = u.createStarters(ctx, ts, starters)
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
func (u *UseCase) RecreateStarterTemplates(ctx context.Context, s *ent.Scoped) ([]*ent.EmailTemplate, error) {
	kit, err := u.kits.Get(ctx, s)
	if err != nil {
		return nil, err
	}
	if !kit.Saved {
		return nil, ErrNotSaved
	}
	starters, err := u.renderStarters(ctx, kit)
	if err != nil {
		return nil, err
	}
	var made []*ent.EmailTemplate
	err = u.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		var err error
		made, err = u.createStarters(ctx, ts, starters)
		return err
	})
	return made, err
}

// renderStarters renders the four starter documents of the Brand kit (brandkits.Starters). The
// first render of a process starts the document runtime, which takes seconds, so it runs before a
// transaction opens: a transaction never holds its database connection through a render.
func (u *UseCase) renderStarters(ctx context.Context, kit brandkits.Kit) ([]emailtemplates.CreatePreparedInput, error) {
	var out []emailtemplates.CreatePreparedInput
	for _, starter := range brandkits.Starters(kit) {
		authored, err := u.templates.Prepare(ctx, &starter.Subject, starter.Doc)
		if err != nil {
			return nil, err
		}
		out = append(out, emailtemplates.CreatePreparedInput{
			Name: starter.Name, Subject: starter.Subject, Doc: starter.Doc, Authored: authored,
		})
	}
	return out, nil
}

// createStarters writes rendered starters as Templates inside the caller's transaction. They record
// no author (emailtemplates.Module.CreatePrepared): the app wrote them.
func (u *UseCase) createStarters(ctx context.Context, ts *ent.Scoped, starters []emailtemplates.CreatePreparedInput) ([]*ent.EmailTemplate, error) {
	made := make([]*ent.EmailTemplate, 0, len(starters))
	for _, in := range starters {
		tpl, err := u.templates.CreatePrepared(ctx, ts, in)
		if err != nil {
			return nil, err
		}
		made = append(made, tpl)
	}
	return made, nil
}
