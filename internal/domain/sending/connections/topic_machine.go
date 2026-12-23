package connections

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/topicstate"
)

// Where the last change of a subscription stands is kept as subscription_state: a machine
// (ADR 0109). A confirmed removal is no state of it: the row is deleted.

type topicTrigger string

const (
	// triggerAsk is a change the Member asked for.
	triggerAsk topicTrigger = "ask"
	// triggerConfirm and triggerFail are the Provider's answer to the change in flight.
	triggerConfirm topicTrigger = "confirm"
	triggerFail    topicTrigger = "fail"
)

// moveSubscription fires trigger on the subscription row, writing fields with the move, and only
// while the row is still in the state it was read in. A change that takes over one whose lease
// lapsed keeps the state pending, and only the fields are written.
func moveSubscription(ctx context.Context, s *ent.Scoped, row *ent.ConnectionTopicSubscription, trigger topicTrigger,
	fields func(*ent.ConnectionTopicSubscriptionScopedUpdate),
) error {
	storage := lifecycle.Storage[topicstate.State]{
		Write: func(ctx context.Context, from, to topicstate.State) (bool, error) {
			update := s.ConnectionTopicSubscription().Update()
			fields(update)
			n, err := update.Where(connectiontopicsubscription.ID(row.ID), connectiontopicsubscription.SubscriptionStateEQ(from)).
				SetSubscriptionState(to).Save(ctx)
			return n == 1, err
		},
	}
	m, rewrite := lifecycle.Loaded(row.SubscriptionState, storage.Write)
	m.Configure(topicstate.Pending).
		InternalTransition(triggerAsk, rewrite).
		Permit(triggerConfirm, topicstate.Active).
		Permit(triggerFail, topicstate.Failed)
	m.Configure(topicstate.Active).Permit(triggerAsk, topicstate.Pending)
	m.Configure(topicstate.Failed).Permit(triggerAsk, topicstate.Pending)
	return m.FireCtx(ctx, trigger)
}
