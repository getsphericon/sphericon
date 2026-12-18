package events

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
)

// Registry maps a bus event name to a constructor for its concrete type, so a serialized envelope
// can be decoded back into the right Go type, and keeps the old names of renamed events as
// aliases (ADR 0263). The composition root builds one (internal/app's EventRegistry) and injects it
// into the bus and into every place that decodes or lists names; there is no process-wide one. The
// bus names no event type but through it. An unknown name stays an error.
type Registry struct {
	ctors   map[string]func() DomainEvent
	aliases map[string]decodeAlias
	clashes []error // a name registered twice, found by Validate
}

type decodeAlias struct {
	name      string
	normalize func(DomainEvent) error
}

// NewRegistry is an empty Registry.
func NewRegistry() *Registry {
	return &Registry{ctors: map[string]func() DomainEvent{}, aliases: map[string]decodeAlias{}}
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
	r.DecodeAlias(oldName, name, nil)
}

// DecodeAlias keeps an older envelope readable, supplying values the old bus name
// implied or adapting fields whose meaning has changed. Only the current name is
// listed for producers and subscriptions.
func (r *Registry) DecodeAlias(oldName, name string, normalize func(DomainEvent) error) {
	if r.taken(oldName) {
		r.clashes = append(r.clashes, fmt.Errorf("events: alias %q is registered twice", oldName))
		return
	}
	r.aliases[oldName] = decodeAlias{name: name, normalize: normalize}
}

func (r *Registry) taken(name string) bool {
	_, isType := r.ctors[name]
	_, isAlias := r.aliases[name]
	return isType || isAlias
}

// lookup is the constructor of the type name (or an alias of it) is.
func (r *Registry) lookup(name string) (func() DomainEvent, bool) {
	if target, aliased := r.aliases[name]; aliased {
		name = target.name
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
	if alias, ok := r.aliases[env.Name]; ok && alias.normalize != nil {
		if err := alias.normalize(ev); err != nil {
			return nil, fmt.Errorf("events: normalize %q: %w", env.Name, err)
		}
	}
	return ev, nil
}

// SharedNames is what a type declares when its EventName depends on its content (a Channel, a
// resolution) and one type is registered under several names: every name it answers to. Validate
// checks the registered name is one of them.
type SharedNames interface {
	EventNames() []string
}

// Validate reports what is wrong with the Registry: a name registered twice (an alias counts), an
// alias of a name that is not registered, an event a Webhook endpoint may receive that has no
// webhook shape (WebhookShaped), a name its type does not answer to (EventName), a Projected event
// that declares no erasure policy (ErasurePolicy). nil when it is sound.
func (r *Registry) Validate() error {
	errs := slices.Clone(r.clashes)
	for oldName, alias := range r.aliases {
		if _, ok := r.ctors[alias.name]; !ok {
			errs = append(errs, fmt.Errorf("events: alias %q names %q, which is not registered", oldName, alias.name))
		}
	}
	for _, name := range r.Names() {
		ev := r.ctors[name]()
		// A type several names share (an Action) answers by the field its envelope carries.
		if err := json.Unmarshal([]byte(`{"action":`+strconv.Quote(name)+`}`), ev); err != nil {
			errs = append(errs, fmt.Errorf("events: %q (%T) does not decode: %w", name, ev, err))
		}
		if shared, isShared := ev.(SharedNames); isShared {
			if !slices.Contains(shared.EventNames(), name) {
				errs = append(errs, fmt.Errorf("events: %q is registered for %T, which answers to %q", name, ev, shared.EventNames()))
			}
		} else if got := ev.EventName(); got != name {
			errs = append(errs, fmt.Errorf("events: %q is registered for %T, which answers to %q", name, ev, got))
		}
		_, projected := ev.(Projected)
		_, optIn := ev.(OptInWebhook)
		if _, shaped := ev.(WebhookShaped); (projected || optIn) && !shaped {
			errs = append(errs, fmt.Errorf("events: %q (%T) is received by a Webhook endpoint and has no WebhookShape", name, ev))
		}
		if _, declared := ev.(ErasurePolicy); projected && !declared {
			errs = append(errs, fmt.Errorf("events: %q (%T) has an Event row and declares no erasure policy (ErasurePolicy)", name, ev))
		}
	}
	return errors.Join(errs...)
}

// IsUnprojected reports whether name is the bus type of events that are not Projected (an Audit
// entry): a name that is no bus type (a customer's action, a System event's action) is not.
func (r *Registry) IsUnprojected(name string) bool {
	newEvent, ok := r.lookup(name)
	if !ok {
		return false
	}
	_, projected := newEvent().(Projected)
	return !projected
}

// NamesContact reports whether the events called name are a Contact's (Projected, or a
// ContactNamer), so Erasure purges their jobs.
func (r *Registry) NamesContact(name string) bool {
	newEvent, ok := r.lookup(name)
	if !ok {
		return false
	}
	return namesContact(newEvent())
}

func namesContact(ev DomainEvent) bool {
	_, projected := ev.(Projected)
	_, names := ev.(ContactNamer)
	return projected || names
}

// contactEventNames are the names of the events that name a Contact, sorted: the ones Erasure
// purges the queued jobs of.
func (r *Registry) contactEventNames() []string {
	names := slices.AppendSeq(r.Names(), maps.Keys(r.aliases))
	names = slices.DeleteFunc(names, func(name string) bool { return !r.NamesContact(name) })
	slices.Sort(names)
	return names
}

// KeptOnErasure reports whether a Contact's Erasure keeps an Event of action as an anonymous row
// (an ErasurePolicy of ErasureKept) rather than deleting it; a customer's own action, which is no
// registered name, is never kept.
func (r *Registry) KeptOnErasure(action string) bool {
	newEvent, ok := r.lookup(action)
	if !ok {
		return false
	}
	p, declared := newEvent().(ErasurePolicy)
	return declared && p.OnErasure() == ErasureKept
}
