// Package webhookendpointediting is the use case that creates and edits a Webhook endpoint where the
// Needs attention observation (ADR 0187) hangs on its subscription: the Webhooks module knows no
// observation, so the observation of a Workspace nobody subscribes to is dropped here, in the
// transaction of the write, under the Workspace lock that serialises every subscription change. A
// subscription that begins after a gap, however short and however the last one ended (a deletion, an
// edit, a disabling, a failed delivery), then starts from a silent baseline and reports no
// resolution of an item the earlier one saw. The module refuses a create or an update without the
// guard this use case supplies, so a path that begins a subscription cannot bypass it; a deletion
// or a disabling only ends one and needs none.
package webhookendpointediting

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/insights/attentionobservation"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
)

// UseCase creates and edits Webhook endpoints. Every call receives the Workspace-scoped client
// (ADR 0017) built by the entry point.
type UseCase struct {
	endpoints   *webhookendpoints.Module
	observation *attentionobservation.Module
}

// New builds the use case over the Webhooks module and the Needs attention observation.
func New(endpoints *webhookendpoints.Module, observation *attentionobservation.Module) *UseCase {
	return &UseCase{endpoints: endpoints, observation: observation}
}

// Create is webhookendpoints.Module.Create, with the observation dropped in its transaction while no
// endpoint subscribes.
func (u *UseCase) Create(ctx context.Context, s *scoped.Scoped, in webhookendpoints.CreateInput) (webhookendpoints.Endpoint, error) {
	in.Guard = u.forgetUnsubscribed
	return u.endpoints.Create(ctx, s, in)
}

// Update is webhookendpoints.Module.Update, with the observation dropped in its transaction while no
// endpoint subscribes.
func (u *UseCase) Update(ctx context.Context, s *scoped.Scoped, id int64, in webhookendpoints.UpdateInput) (webhookendpoints.Endpoint, error) {
	in.Guard = u.forgetUnsubscribed
	return u.endpoints.Update(ctx, s, id, in)
}

// forgetUnsubscribed drops the previous observation when no endpoint subscribes, before the write
// that may begin a subscription, in the same transaction as the write.
func (u *UseCase) forgetUnsubscribed(ctx context.Context, l *scoped.WorkspaceLocked) error {
	subscribed, err := u.endpoints.SubscribesToAttention(ctx, l.Scope())
	if err != nil || subscribed {
		return err
	}
	return u.observation.Forget(ctx, l)
}
