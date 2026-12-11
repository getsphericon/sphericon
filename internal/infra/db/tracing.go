package db

import (
	"github.com/exaring/otelpgx"

	"github.com/getsphericon/sphericon/internal/infra/redactspan"
)

func newQueryTracer() *otelpgx.Tracer {
	// Keep statements and SQLSTATE. pgx encoding errors and PostgreSQL error messages
	// can contain bound values even when otelpgx's argument recording is disabled.
	return otelpgx.NewTracer(otelpgx.WithTracerProvider(redactspan.NewProvider()))
}
