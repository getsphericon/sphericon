// Package apiversion is the version of the external API (ADR 0222): a date the contract's ApiVersion
// enum lists, which a request names in the Sphericon-Version header and a credential and a Webhook
// endpoint pin. The list and the current version are generated (versions_gen.go); this file is what
// reads them.
package apiversion

import (
	"context"
	"net/http"
	"slices"
)

// Header is the request header that names a version and the response header that says the version
// an answer was made at.
const Header = "Sphericon-Version"

// Known reports whether v is a version the API serves.
func Known(v string) bool { return slices.Contains(Versions, v) }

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
// replaces it with the credential's pin when the request named none.
func Begin(ctx context.Context, header http.Header, requested string) context.Context {
	version := requested
	if version == "" {
		version = Current
	}
	header.Set(Header, version)
	return context.WithValue(ctx, answerKey{}, &answer{header: header, named: requested != ""})
}

// Pin makes the answer's version the version a credential pins, unless the request named one.
// Outside Begin it does nothing.
func Pin(ctx context.Context, pinned string) {
	if a, ok := ctx.Value(answerKey{}).(*answer); ok && !a.named {
		a.header.Set(Header, pinned)
	}
}
