package outboundmessages

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// ErrRouteHeld refuses to arm a send (an Automation's Publish, a Broadcast's Schedule) whose Send
// route cannot send: the Integration it names is disabled, archived or of another Channel, or the
// Channel has no default to send through. Drafts and edits may still name such an Integration; only the moment a
// send is armed is refused, and a route that stops sending after it holds the send instead.
var ErrRouteHeld = validation.Conflict("outbound: the send route cannot send", i18n.ErrorsSendRouteHeld)

// Route is the Send route of an Integration (GLOSSARY): the one answer to which Integration a send
// on a Channel goes through, with what provider adapter, at what pace, and whether it can send at
// all. Every send asks it (Send, a Test send, the Broadcast planner's Preflight and pace, Publish
// and Schedule), so the rule "a named Integration that cannot send, or one of another Channel,
// holds the send, never the default in its place" is written once, in Route.
type Route struct {
	// Integration is the Integration the send goes through: the one named, else its Channel's
	// default. Nil only when the route is held for want of one (holdreason.NoIntegration); a route
	// held because the provider stopped or refused its account keeps it.
	Integration *ent.Integration
	// Sender is the Channel's provider adapter built for the Integration; nil when the route is held.
	Sender Adapter
	// Limits are the effective Provider limit of the Integration's Connection (ADR 0327), shared by
	// every Integration through it, and the Integration's own under it (ADR 0403).
	Limits providerlimit.Limits
	// Hold is why nothing can go through the route (holdreason.NoIntegration, holdreason.NoConnection, holdreason.ProviderStopped); ""
	// when it can send.
	Hold holdreason.Reason
}

// DeliversOutside is the sender's own word that its messages leave sphericon (ADR 0058): on email
// a send through it needs a verified Sending domain. A sender that keeps its messages (a Test inbox)
// does not, nor does a held route, which has no sender.
func (r Route) DeliversOutside() bool { return r.Sender != nil && r.Sender.DeliversOutside() }

// Captures reports that the route has a sender and it keeps what it is given (a Test inbox): the
// one case in which a send counts the consent given through a Captured message's links. A held route
// captures nothing.
func (r Route) Captures() bool { return r.Sender != nil && !r.Sender.DeliversOutside() }

// Held reports whether nothing can go through the route.
func (r Route) Held() bool { return r.Hold != "" }

// Interval is the step between two sends through the route at its Provider limit: zero when nothing
// limits it. The Broadcast planner paces by it, and the progress estimate reads it.
func (r Route) Interval() time.Duration { return r.Limits.Interval() }

// Armable refuses to arm a send through a route with no Integration that can send, with
// ErrRouteHeld. A provider that has stopped the account (holdreason.ProviderStopped) or refused the
// credentials (holdreason.ProviderRefused) does not refuse it: that standing lifts once a quota read finds
// the account sending again or the Connection is saved with working credentials, and the sends
// wait for it.
func (r Route) Armable() error {
	if r.Hold == holdreason.NoIntegration {
		return ErrRouteHeld
	}
	return nil
}

// Route resolves the Send route on ch of the Integration integrationID names, else of ch's
// default. A named Integration that is disabled, archived, of another Workspace or of another
// Channel holds the route (holdreason.NoIntegration) and never falls back to the default; so does a
// Channel with no default, or an Integration the provider adapter cannot be built for
// (messaging.ErrNoProvider) or one whose stored configuration builds no sender
// (messaging.ErrUnusableConfig). An Integration whose provider has stopped its account holds it too
// (holdreason.ProviderStopped), and so does one whose credentials the provider refused at send time
// (holdreason.ProviderRefused): both are the standing of its Connection, shared by every Integration
// through it (ADR 0327). A sender of a Provider that is not a Built-in provider and has no Connection
// holds it as well (holdreason.NoConnection, messaging.ErrNoConnection). It says nothing of the Workspace freeze or the Channel's own check (the
// From's Sending domain on email): those are the send's own checks (gate).
func (m *Module) Route(ctx context.Context, s *scoped.Scoped, ch channels.Channel, integrationID *int64) (Route, error) {
	return m.route(ctx, s, ch, integrationID, false)
}

func (m *Module) route(ctx context.Context, s *scoped.Scoped, ch channels.Channel, integrationID *int64, lock bool) (Route, error) {
	part, err := m.channel(ch)
	if err != nil {
		return Route{}, err
	}
	return m.resolve(ctx, s, ch, integrationID, lock, part)
}

func (m *Routing) resolve(ctx context.Context, s *scoped.Scoped, ch channels.Channel, integrationID *int64, lock bool, part channel) (Route, error) {
	routes := integrations.NewRoutes()
	selectRoute := routes.ForSend
	if lock {
		selectRoute = routes.ForSendLocked
	}
	integ, err := selectRoute(ctx, s, ch, integrationID)
	if err != nil && !errors.Is(err, messaging.ErrNoProvider) {
		return Route{}, fmt.Errorf("outbound: load integration: %w", err)
	}
	if integ == nil {
		return Route{Hold: holdreason.NoIntegration}, nil
	}
	return m.routeOf(ctx, s, integ, part)
}

// routeOf is the Send route through integ, an Integration that can send (integrations.CanSend), read
// with its provider state, its Connection and the provider state of that.
func (m *Routing) routeOf(ctx context.Context, s *scoped.Scoped, integ *ent.Integration, part channel) (Route, error) {
	r := Route{Integration: integ, Limits: providerlimit.EffectiveOf(integ).Limits()}
	// The account's standing is its Connection's (ADR 0327): a stopped account or refused
	// credentials hold every Integration through it at once.
	// A refusal of this Integration alone holds it and no other (ADR 0403).
	if hold := providerlimit.HoldOf(integ); hold != "" {
		r.Hold = hold
		return r, nil
	}
	adapter, err := part.adapter(ctx, s, m, integ)
	if errors.Is(err, messaging.ErrNoConnection) {
		// A fault, not a Built-in provider's sender: no account to send through (ADR 0327). It is an
		// ErrUnusableConfig too, so it is told apart first.
		return Route{Integration: integ, Hold: holdreason.NoConnection}, nil
	}
	if errors.Is(err, messaging.ErrSettingsUnusable) {
		r.Hold = holdreason.SettingsUnusable
		return r, nil
	}
	if errors.Is(err, messaging.ErrNoProvider) || errors.Is(err, messaging.ErrUnusableConfig) {
		return Route{Hold: holdreason.NoIntegration}, nil
	}
	if err != nil {
		return Route{}, fmt.Errorf("outbound: resolve sender: %w", err)
	}
	r.Sender = adapter
	return r, nil
}
