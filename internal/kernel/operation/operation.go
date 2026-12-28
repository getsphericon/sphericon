// Package operation carries the id of the Idempotency-Key row a request runs under (ADR 0245) in its
// context: stable for the key's life, whichever attempt holds it, so an effect keyed by it is made
// once. The module that runs a request under a key puts it in; the module that makes the effect reads it.
package operation

import "context"

type contextKey struct{}

// With returns a context carrying the id of the key row the request runs under.
func With(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, contextKey{}, id)
}

// FromContext returns the id of the key row the request runs under, or zero outside a request under a key.
func FromContext(ctx context.Context) int64 {
	id, _ := ctx.Value(contextKey{}).(int64)
	return id
}

type organizationContextKey struct{}

// WithOrganization is With for a request of an Organization token (ADR 0412), whose key rows are a
// table of their own, with ids of their own.
func WithOrganization(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, organizationContextKey{}, id)
}

// OrganizationFromContext returns the id of the Organization token's key row the request runs under,
// or zero outside one.
func OrganizationFromContext(ctx context.Context) int64 {
	id, _ := ctx.Value(organizationContextKey{}).(int64)
	return id
}
