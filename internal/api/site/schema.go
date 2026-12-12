package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// errMigrationsNotOffered is a server that does not run migrations from the page: a development
// server's button, so the shared mapper answers it like any other refusal.
var errMigrationsNotOffered = validation.NotFound("schema: this server does not run migrations from the page", i18n.ErrorsMigrationsNotOffered)

// SiteSchemaApplyMigrations runs the pending migrations, the button of the error page of a
// development server (ADR 0033). A server that does not offer it answers 404.
func (h *Handlers) SiteSchemaApplyMigrations(ctx context.Context) error {
	if h.Migrations == nil {
		return errMigrationsNotOffered
	}
	if _, err := h.Migrations.Apply(ctx); err != nil {
		return err
	}
	return nil
}
