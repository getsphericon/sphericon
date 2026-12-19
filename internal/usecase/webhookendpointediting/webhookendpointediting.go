// Package webhookendpointediting is the use case that creates and edits a Webhook endpoint where the
// Needs attention observation (ADR 0187) hangs on its subscription: the Webhooks module knows no
// observation, so the observation of a Workspace nobody subscribes to is dropped here, before a
// write that may begin a subscription. A subscription that begins after a gap, however short and
// however the last one ended (a deletion, an edit, a disabling, a failed delivery), then starts
// from a silent baseline and reports no resolution of an item the earlier one saw.
package webhookendpointediting

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/insights/attentionobservation"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// UseCase creates and edits Webhook endpoints. Every call receives the Workspace-scoped client
// (ADR 0017) built by the entry point.
type UseCase struct {
	bus         *events.Bus
	endpoints   *webhookendpoints.Module
	observation *attentionobservation.Module
}

// New builds the use case over the bus whose lock it takes, the Webhooks module and the Needs
// attention observation.
func New(bus *events.Bus, endpoints *webhookendpoints.Module, observation *attentionobservation.Module) *UseCase {
	return &UseCase{bus: bus, endpoints: endpoints, observation: observation}
}

// Create is webhookendpoints.Module.Create, after the observation is dropped when the endpoint may
// begin a subscription to attention and no endpoint subscribes.
func (u *UseCase) Create(ctx context.Context, s *ent.Scoped, in webhookendpoints.CreateInput) (webhookendpoints.Endpoint, error) {
	if webhookendpoints.NamesAttention(in.EventTypes) {
		if err := u.forgetUnsubscribed(ctx, s); err != nil {
			return webhookendpoints.Endpoint{}, err
		}
	}
	return u.endpoints.Create(ctx, s, in)
}

// Update is webhookendpoints.Module.Update, after the observation is dropped when the edit may begin
// a subscription to attention (a filter that names it, an enabling) and no endpoint subscribes.
func (u *UseCase) Update(ctx context.Context, s *ent.Scoped, id int64, in webhookendpoints.UpdateInput) (webhookendpoints.Endpoint, error) {
	types, retypes := in.EventTypes.Get()
	enabled, toggles := in.Enabled.Get()
	if (retypes && webhookendpoints.NamesAttention(types)) || (toggles && enabled) {
		if err := u.forgetUnsubscribed(ctx, s); err != nil {
			return webhookendpoints.Endpoint{}, err
		}
	}
	return u.endpoints.Update(ctx, s, id, in)
}

// forgetUnsubscribed drops the previous observation under the Workspace lock that serialises the
// subscription changes, when no endpoint subscribes.
func (u *UseCase) forgetUnsubscribed(ctx context.Context, s *ent.Scoped) error {
	return u.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		subscribed, err := u.endpoints.SubscribesToAttention(ctx, l.Scope())
		if err != nil || subscribed {
			return err
		}
		return u.observation.Forget(ctx, l)
	})
}
