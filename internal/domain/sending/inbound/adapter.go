// Package inbound is the seam of the Inbound adapters (ADR 0254): the Adapter interface every
// adapter implements, its settings, and the registry of the built-in adapters. The facts an adapter
// returns, their limits and their validation are the stateless package
// internal/domain/sending/stateless/inboundfacts (ADR 0312). An adapter parses and verifies one
// provider's callbacks and reads no meaning into a fact: what a fact means is the core's, per
// Channel (internal/domain/sending/callbackinterpretation). The package does no I/O.
package inbound

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

// Adapter is the one small interface every Inbound adapter implements (ADR 0254), over its own
// settings type S: given the Integration's settings and the raw request, it verifies the request and
// returns the validated facts, an action for the caller to perform (the SNS subscription
// confirmation), or a typed error. It reads no meaning into a fact and does no I/O beyond what
// verification needs.
//
// Adding a provider is one package with its tests (docs/architecture/inbound-adapters.md): a
// constant in internal/vocabulary/inboundadapter, its settings type beside the others in this
// package, an implementation of this interface that returns every fact through a Builder, and one
// line in the builtin registry.
type Adapter[S Settings] interface {
	// Reporting is what the source reports besides bounces, read when a notice arrives (ADR 0232).
	Reporting(s S) Reporting
	// Handle verifies the request and turns its payload into facts. Nothing is read from a body
	// before it is verified. A refusal is one of the package's four errors; any other error is our
	// own failure.
	Handle(ctx context.Context, in Input, s S) (inboundfacts.Result, error)
}

// Input is what an adapter handles: the request, and the clock a scheme with a timestamp's
// tolerance is read at.
type Input struct {
	Request Request
	Now     time.Time
}

// Registered is an adapter bound to its settings type (Bind), as the Registry holds it.
type Registered struct {
	name inboundadapter.Adapter
	use  binding
}

// binding is an adapter with its settings type erased, the Registry's way to hand it the settings
// it decoded.
type binding interface {
	reporting(s Settings) (Reporting, error)
	handle(ctx context.Context, in Input, s Settings) (inboundfacts.Result, error)
}

// Bind registers an adapter under the name its settings type declares.
func Bind[S Settings](a Adapter[S]) Registered {
	var zero S
	return Registered{name: zero.Adapter(), use: bound[S]{adapter: a}}
}

type bound[S Settings] struct{ adapter Adapter[S] }

func (b bound[S]) reporting(s Settings) (Reporting, error) {
	typed, ok := s.(S)
	if !ok {
		return Reporting{}, errSettingsOfAnother
	}
	return b.adapter.Reporting(typed), nil
}

func (b bound[S]) handle(ctx context.Context, in Input, s Settings) (inboundfacts.Result, error) {
	typed, ok := s.(S)
	if !ok {
		return inboundfacts.Result{}, errSettingsOfAnother
	}
	return b.adapter.Handle(ctx, in, typed)
}

var errSettingsOfAnother = errors.New("inbound: the settings are of another adapter")

// Registry holds the built-in Inbound adapters of an Instance.
type Registry struct {
	byName map[inboundadapter.Adapter]binding
}

// NewRegistry builds the registry of adapters: a name taken twice is a programming error.
func NewRegistry(adapters ...Registered) *Registry {
	r := &Registry{byName: make(map[inboundadapter.Adapter]binding, len(adapters))}
	for _, a := range adapters {
		if _, taken := r.byName[a.name]; taken {
			panic(fmt.Sprintf("inbound: the adapter %q is registered twice", a.name))
		}
		r.byName[a.name] = a.use
	}
	return r
}

func (r *Registry) of(name inboundadapter.Adapter) (binding, error) {
	b, ok := r.byName[name]
	if !ok {
		return nil, fmt.Errorf("inbound: the adapter %q is not built", name)
	}
	return b, nil
}

// Reporting is what the source an adapter reads with these settings reports.
func (r *Registry) Reporting(s Settings) (Reporting, error) {
	b, err := r.of(s.Adapter())
	if err != nil {
		return Reporting{}, err
	}
	return b.reporting(s)
}

// Handle hands the request to the adapter these settings are of.
func (r *Registry) Handle(ctx context.Context, in Input, s Settings) (inboundfacts.Result, error) {
	b, err := r.of(s.Adapter())
	if err != nil {
		return inboundfacts.Result{}, err
	}
	return b.handle(ctx, in, s)
}
