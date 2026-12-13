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

// planAudience plans a Broadcast already sending through the module and returns its recipient ids, as the
// send worker does before it enqueues the recipient jobs.
func planAudience(ctx context.Context, env *testhelper.TestEnv, mod *outboundmessages.Module, broadcastID int64) ([]int64, error) {
	b, err := env.Unscoped.Broadcast.Get(ctx, broadcastID)
	if err != nil {
		return nil, err
	}
	// test writes: planning the Broadcast's recipients is the operation under test: the test asserts the recipients it freezes
	return deliveryOf(env, mod).Plan(ctx, env.DB.Scoped(b.WorkspaceID), broadcastID)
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
	// test writes: the delivery of one recipient is the operation under test: the helper's callers assert what it sends and records
	return deliveryOf(env, mod).SendRecipient(ctx, env.DB.Scoped(rec.WorkspaceID), recipientID)
}
