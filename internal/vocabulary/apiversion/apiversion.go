// Package apiversion is the version of the external API (ADR 0222): a date the contract's ApiVersion
// enum lists, which a request names in the Sphericon-Version header and a credential and a Webhook
// endpoint pin. The header's name, the list and the current version are generated (versions_gen.go);
// this file is what reads them.
package apiversion

import (
	"context"
	"net/http"
	"slices"

	// easement:disable-next-line dependency -- leaves with #2658 (ADR 0253)
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	// easement:disable-next-line dependency -- leaves with #2658 (ADR 0253)
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Version is a version of the external API: a date, such as "2026-12-10".
type Version string

// errUnknown refuses a version the API does not have, or no longer serves: one a request names in
// the Sphericon-Version header, or one a credential pinned that has since been retired.
var errUnknown = validation.Refuse("api version: the version is not one the API serves",
	i18n.ErrorsUnknownApiVersion).Coded(validation.CodeUnknownApiVersion)

// Known reports whether v is a version the API serves.
func Known(v Version) bool { return slices.Contains(Versions, v) }

// answer is the version a request is answered at, kept for the one place that learns it late: the
// credential's pin is known only once the request is authenticated, after the response headers
// were started.
type answer struct {
	header http.Header
	// named is true when the request named a version: it wins over the credential's pin.
	named bool
}

type answerKey struct{}

// Begin starts the answer to a request: it writes the version the request named, or else the current
// one (the version of an answer that never reaches a credential), into header, the response's. Pin
// replaces it with the credential's pin when the request named none. A version the API does not serve
// is refused, and the answer to the refusal is at the current version, which the request did not name
// validly.
//
// The answer travels as a mutable value in the context, not through the response writer or the
// returned context, because the security handler learns the pin: ogen calls it with the request's
// context and no ResponseWriter, and a context it returns reaches the operation, not the middleware
// that owns the response. Writing the header at the first WriteHeader instead would need a wrapped
// ResponseWriter that every handler, the replay of an Idempotency-Key and the problem writer share.
func Begin(ctx context.Context, header http.Header, requested Version) (context.Context, error) {
	if requested != "" && !Known(requested) {
		header.Set(Header, string(Current))
		return ctx, errUnknown
	}
	version := requested
	if version == "" {
		version = Current
	}
	header.Set(Header, string(version))
	return context.WithValue(ctx, answerKey{}, &answer{header: header, named: requested != ""}), nil
}

// Pin makes the answer's version the version a credential pins, unless the request named one, which
// wins. A pin the API no longer serves is refused, as a version a request names is. Outside Begin it
// does nothing.
func Pin(ctx context.Context, pinned Version) error {
	a, ok := ctx.Value(answerKey{}).(*answer)
	if !ok || a.named {
		return nil
	}
	if !Known(pinned) {
		return errUnknown
	}
	a.header.Set(Header, string(pinned))
	return nil
}
