package webhookendpoints

import (
	"context"
	"errors"
	"time"

	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/ent/webhookendpointhealth"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
)

// pausedUntil is until when the receiver of e is paused at the Instance clock's now, nil with no pause
// or once its time has passed. It reads e through its health edge, as HealthOf does.
func (m *Module) pausedUntil(e *ent.WebhookEndpoint) *time.Time {
	until := HealthOf(e).PausedUntil
	if until == nil || !until.After(m.now()) {
		return nil
	}
	return until
}

// pauseAsked is until when the answer sendErr, heard at at, asks its receiver to be left alone. It is
// zero for an answer that asks for no pause, and for a call held back, which nobody refused just now.
func pauseAsked(sendErr error, at time.Time) time.Time {
	asked := webhook.PauseAsked(sendErr)
	if _, held := errors.AsType[*httpcall.HeldError](sendErr); held || asked == nil {
		return time.Time{}
	}
	return at.Add(webhook.HookSnooze(asked.RetryAfter, at))
}

// gateEndpoint is e, read with the endpoints that share its URL, as the gate hears of it before a call
// (httpcall.Receivers.CallFor).
func gateEndpoint(e *ent.WebhookEndpoint, sharing []*ent.WebhookEndpoint) httpcall.Endpoint {
	h := HealthOf(e)
	generations := lo.SliceToMap(sharing, func(o *ent.WebhookEndpoint) (int64, int64) { return o.ID, generation(o) })
	return httpcall.Endpoint{Generations: generations, PausedUntil: lo.FromPtr(h.PausedUntil), PausedStatus: lo.FromPtr(h.PausedStatus)}
}

// storePause adds to u until when change pauses the receiver, if it does, and says whether it did: only a
// later time moves the stored one.
func storePause(u *scoped.WebhookEndpointHealthScopedUpdate, before *ent.WebhookEndpoint, change HealthChange) bool {
	stored := HealthOf(before).PausedUntil
	if change.PausedUntil.IsZero() || stored != nil && !change.PausedUntil.After(*stored) {
		return false
	}
	u.SetPausedUntil(change.PausedUntil).SetPausedStatus(change.Failure.Status)
	return true
}

// clearPause ends the pause stored with an endpoint: it started anew, or another endpoint of its URL was
// enabled.
func clearPause(u *scoped.WebhookEndpointHealthScopedUpdate) {
	u.ClearPausedUntil().ClearPausedStatus()
}

// endPause ends the pause of the endpoints of the ids, whatever their failure runs hold by now. It writes
// each row, one with no pause stored as well, so that a refusal recorded at the same moment is judged again
// (swapRun).
func endPause(ctx context.Context, ts *scoped.Scoped, ids ...int64) error {
	u := ts.WebhookEndpointHealth().Update().Where(webhookendpointhealth.WebhookEndpointIDIn(ids...))
	clearPause(u)
	_, err := u.Save(ctx)
	return err
}

// endPauseOfOthers ends the pause for the other endpoints of the Workspace with the URL of e, which was
// enabled. A pause is the receiver's (ADR 0416), so one that stayed with them would hold e again. Their
// generation goes up with it, as that of e did, so that a refusal of a call made before stores none. What
// the pause put off goes out for them as well. It runs under the Workspace lock, and writes the endpoints
// before their health.
func (m *Module) endPauseOfOthers(ctx context.Context, ts *scoped.Scoped, e *ent.WebhookEndpoint) error {
	others, err := ts.WebhookEndpoint().Query().Where(webhookendpoint.URL(e.URL), webhookendpoint.IDNEQ(e.ID)).All(ctx)
	if err != nil || len(others) == 0 {
		return err
	}
	ids := lo.Map(others, func(o *ent.WebhookEndpoint, _ int) int64 { return o.ID })
	if err := ts.WebhookEndpoint().Update().Where(webhookendpoint.IDIn(ids...)).AddHealthGeneration(1).Exec(ctx); err != nil {
		return err
	}
	if err := endPause(ctx, ts, ids...); err != nil {
		return err
	}
	return m.bus.EnqueueManyIn(ctx, ts, lo.FilterMap(others, func(o *ent.WebhookEndpoint, _ int) (river.JobArgs, bool) {
		return RequeueArgs{WorkspaceID: o.WorkspaceID, EndpointID: o.ID}, IsEnabled(o)
	}))
}
