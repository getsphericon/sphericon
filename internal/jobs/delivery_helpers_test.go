package jobs_test

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// deliveryOf is the Broadcast delivery over mod, its sends scheduled as recipient jobs, as the
// wiring builds it.
func deliveryOf(env *testhelper.TestEnv, mod *outboundmessages.Module) *broadcasts.Delivery {
	conditions := condition.New(mod.Now)
	return broadcasts.NewDelivery(env.Bus, mod, jobs.RecipientJobs{}, conditions, segments.New(env.Bus, conditions, mod.Now), mod.Now)
}

// planAudience plans a Broadcast already sending through the module and returns its recipient ids, as the
// send worker does before it enqueues the recipient jobs.
func planAudience(ctx context.Context, env *testhelper.TestEnv, mod *outboundmessages.Module, broadcastID int64) ([]int64, error) {
	b, err := env.Unscoped.Broadcast.Get(ctx, broadcastID)
	if err != nil {
		return nil, err
	}
	// test writes: planning the Broadcast's recipients, as the send worker does before the recipient jobs, is the engine step under test: each test asserts who is frozen as a recipient or what the plan refuses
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
	// test writes: delivering one recipient, as the recipient job does, is the engine step under test: each test asserts the send it makes and the record it leaves
	return deliveryOf(env, mod).SendRecipient(ctx, env.DB.Scoped(rec.WorkspaceID), recipientID)
}
