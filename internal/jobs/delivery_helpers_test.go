package jobs_test

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// deliveryOf is the Broadcast delivery over mod, its sends scheduled as recipient jobs, as the
// wiring builds it.
func deliveryOf(env *testhelper.TestEnv, mod *outboundmessages.Module) *broadcasts.Delivery {
	return broadcasts.NewDelivery(env.Bus, mod, jobs.RecipientJobs{})
}

// planAudience plans a Broadcast through the module and returns its recipient ids, as the
// send worker does before it enqueues the recipient jobs.
func planAudience(ctx context.Context, env *testhelper.TestEnv, mod *outboundmessages.Module, broadcastID int64) ([]int64, error) {
	if err := armed(ctx, env.Unscoped, broadcastID); err != nil {
		return nil, err
	}
	b, err := env.Unscoped.Broadcast.Get(ctx, broadcastID)
	if err != nil {
		return nil, err
	}
	return deliveryOf(env, mod).Plan(ctx, env.DB.Scoped(b.WorkspaceID), broadcastID)
}

// armed gives a draft the copy of its Segment's Condition that arming it takes (ADR 0065), for a
// test that plans it or moves it past draft without Schedule; one that holds a copy keeps it.
func armed(ctx context.Context, unscoped *ent.Unscoped, broadcastID int64) error {
	b, err := unscoped.Broadcast.Get(ctx, broadcastID)
	if err != nil || b.Condition != nil || b.SegmentID == nil {
		return err
	}
	segment, err := unscoped.Segment.Get(ctx, *b.SegmentID)
	if err != nil {
		return err
	}
	return unscoped.Broadcast.UpdateOneID(broadcastID).SetCondition(&segment.Condition).Exec(ctx)
}

// deliverRecipient sends one recipient through the module, as the recipient worker does.
func deliverRecipient(ctx context.Context, env *testhelper.TestEnv, mod *outboundmessages.Module, recipientID int64) error {
	rec, err := env.Unscoped.BroadcastRecipient.Get(ctx, recipientID)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return deliveryOf(env, mod).SendRecipient(ctx, env.DB.Scoped(rec.WorkspaceID), recipientID)
}
