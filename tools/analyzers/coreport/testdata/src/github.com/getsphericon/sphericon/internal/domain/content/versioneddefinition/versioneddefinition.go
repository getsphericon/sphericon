package versioneddefinition

// Definition is listed: the Automations and the Rules plug into it.
type Definition[O, V any] interface {
	Publish(o O) V
}

// Activating is listed too.
type Activating[O, V any] interface {
	Definition[O, V]
	Activate(o O) error
}

type Lifecycle[O, V any] struct{ d Definition[O, V] }

func New[O, V any](d Definition[O, V]) *Lifecycle[O, V] { return &Lifecycle[O, V]{d: d} }

func NewActivating[O, V any](d Activating[O, V]) *Lifecycle[O, V] { return &Lifecycle[O, V]{d: d} }
