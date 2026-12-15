package app

import (
	"github.com/getsphericon/sphericon/ee"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
)

// EventRegistry is the Registry of every domain event type of the application (ADR 0263): the one
// list of them. The container builds the bus over it, and the test harness builds its Instance from
// the same container, so the tests and the app cannot register different events. A context's events package exports a Register(*events.Registry) that this function
// calls, one line each; an event added to a context is registered there, not here.
func EventRegistry() *events.Registry {
	r := events.NewRegistry()
	events.Register(r)
	sendingevents.Register(r)
	contactevents.Register(r)
	orchestrationevents.Register(r)
	identityevents.Register(r)
	// The Enterprise Edition's events: only its detector publishes the Abuse warning, and the core
	// declares none (ADR 0263). An edition built without ee drops this line with the rest of ee.
	ee.RegisterEvents(r)
	return r
}
