package events

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"sync/atomic"
)

// Registry maps a bus event name to a constructor for its concrete type, so a serialized envelope
// can be decoded back into the right Go type, and keeps the old names of renamed events as
// aliases (ADR 0263). The composition root builds it (internal/app's EventRegistry) and installs
// it once; the bus names no event type but through it. An unknown name stays an error.
type Registry struct {
	ctors   map[string]func() DomainEvent
	aliases map[string]string // an old name to the name now registered
	clashes []error           // a name registered twice, found by Validate

	derivedOnce sync.Once
	contacts    []string        // names of the events that name a Contact, sorted
	kept        map[string]bool // names whose Event a Contact's Erasure keeps
}

// NewRegistry is an empty Registry.
func NewRegistry() *Registry {
	return &Registry{ctors: map[string]func() DomainEvent{}, aliases: map[string]string{}}
}

// Register adds the constructor of the type that bus event name is. A name already registered,
// as a type or as an alias, is a mistake that Validate reports.
func (r *Registry) Register(name string, newEvent func() DomainEvent) {
	if r.taken(name) {
		r.clashes = append(r.clashes, fmt.Errorf("events: %q is registered twice", name))
		return
	}
	r.ctors[name] = newEvent
}

// Alias keeps oldName, the name a renamed event had, decoding as the event now registered as name,
// so a job or a journal entry written under it still decodes. The name must be registered when
// Validate runs.
func (r *Registry) Alias(oldName, name string) {
	if r.taken(oldName) {
		r.clashes = append(r.clashes, fmt.Errorf("events: alias %q is registered twice", oldName))
		return
	}
	r.aliases[oldName] = name
}

func (r *Registry) taken(name string) bool {
	_, isType := r.ctors[name]
	_, isAlias := r.aliases[name]
	return isType || isAlias
}

// lookup is the constructor of the type name (or an alias of it) is.
func (r *Registry) lookup(name string) (func() DomainEvent, bool) {
	if target, aliased := r.aliases[name]; aliased {
		name = target
	}
	newEvent, ok := r.ctors[name]
	return newEvent, ok
}

// Names are the bus types of every event the Registry knows, sorted, aliases not included.
func (r *Registry) Names() []string {
	return slices.Sorted(maps.Keys(r.ctors))
}

// Decode reconstructs the typed event from an envelope.
func (r *Registry) Decode(env Envelope) (DomainEvent, error) {
	newEvent, ok := r.lookup(env.Name)
	if !ok {
		return nil, fmt.Errorf("events: unknown event %q", env.Name)
	}
	ev := newEvent()
	if err := json.Unmarshal(env.Data, ev); err != nil {
		return nil, fmt.Errorf("events: decode %q: %w", env.Name, err)
	}
	return ev, nil
}

// Validate reports what is wrong with the Registry: a name registered twice (an alias counts), an
// alias of a name that is not registered, an event a Webhook endpoint may receive that has no
// webhook shape (WebhookShaped), a name its type does not answer to. nil when it is sound.
func (r *Registry) Validate() error {
	errs := slices.Clone(r.clashes)
	for oldName, name := range r.aliases {
		if _, ok := r.ctors[name]; !ok {
			errs = append(errs, fmt.Errorf("events: alias %q names %q, which is not registered", oldName, name))
		}
	}
	for _, name := range r.Names() {
		ev := r.ctors[name]()
		_, projected := ev.(Projected)
		_, optIn := ev.(OptInWebhook)
		if _, shaped := ev.(WebhookShaped); (projected || optIn) && !shaped {
			errs = append(errs, fmt.Errorf("events: %q (%T) is received by a Webhook endpoint and has no WebhookShape", name, ev))
		}
	}
	return errors.Join(errs...)
}

// derive computes, once, what the bus reads of every registered type: the policy it declares.
func (r *Registry) derive() {
	r.derivedOnce.Do(func() {
		r.kept = map[string]bool{}
		for _, name := range r.Names() {
			ev := r.ctors[name]()
			_, projected := ev.(Projected)
			_, names := ev.(ContactNamer)
			if projected || names {
				r.contacts = append(r.contacts, name)
			}
			_, kept := ev.(ErasureKept)
			r.kept[name] = kept
		}
	})
}

// installed is the Registry of the process. Decode and the readers of the types are called from
// places that hold no Bus (a consumer job, a test), so the composition root installs it once, and
// every container of a process builds the same one.
var installed atomic.Pointer[Registry]

// Install makes r the Registry of the process; it panics when r is not sound (Validate), so a
// binary that registers a wrong set does not start.
func Install(r *Registry) {
	if err := r.Validate(); err != nil {
		panic(err)
	}
	r.derive()
	installed.Store(r)
}

func current() *Registry {
	r := installed.Load()
	if r == nil {
		panic("events: no Registry installed; the composition root installs the one internal/app's EventRegistry builds")
	}
	return r
}

// Names are the bus types of every event Decode knows, sorted.
func Names() []string { return current().Names() }

// Decode reconstructs the typed event from an envelope, by the installed Registry.
func Decode(env Envelope) (DomainEvent, error) { return current().Decode(env) }

// ContactEventNames are the names of the events that name a Contact (Projected or a ContactNamer),
// sorted: the ones Erasure purges the queued jobs of.
func ContactEventNames() []string {
	r := current()
	r.derive()
	return r.contacts
}
