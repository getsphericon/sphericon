package abusedetector

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
)

// Interval is how often the Edition runs the detector over every Workspace (Detector.Due,
// Detector.Judge).
const Interval = time.Hour

// Detector performs the Abuse detector's hourly detection (ADR 0026, GLOSSARY "Abuse detector"):
// it reads each Workspace's standing through its Watch and freezes the Workspace over the limits
// through the core suspension (actor `system`). The suspension's event tells the owners (ADR 0105),
// through the platform's System sender, never through a Workspace's own Integration, which a
// freeze holds. It never lifts a suspension: only a Staff member does, and unsuspending stamps
// cleared_at, after which only newer Events count. It does not warn: the deliverability warning is
// the core's (ADR 0273).
//
// It holds the raw client: like a job entry point it lists the Workspaces, and a pass scopes to the
// one it judges after reading its row.
type Detector struct {
	watch      *Watch
	client     *ent.Client
	suspend    *suspension.Suspender
	workspaces *workspaces.Module
}

// NewDetector builds the detector over the watch, whose license, limits and clock a pass judges
// by. A freeze suspends through suspender; the warning episode it ends is recorded on the
// Workspace's standing through ws.
func NewDetector(client *ent.Client, watch *Watch, suspender *suspension.Suspender, ws *workspaces.Module) *Detector {
	return &Detector{watch: watch, client: client, suspend: suspender, workspaces: ws}
}

// Outcome is what judging one Workspace did to it.
type Outcome int

const (
	// Unchanged is a Workspace not frozen by this pass.
	Unchanged Outcome = iota
	// Frozen is a Workspace this pass suspended.
	Frozen
)

// inReach matches the Workspaces the detector judges: live, not suspended and not exempt.
func inReach() predicate.Workspace {
	return workspace.And(suspension.NotSuspended(), workspace.AbuseExempt(false), workspaces.Live())
}

// Due is the Workspaces a pass judges one by one (Judge): the ones in its reach. Unlicensed it is
// none.
func (d *Detector) Due(ctx context.Context) ([]int64, error) {
	if !d.watch.Licensed() {
		return nil, nil
	}
	ids, err := d.client.Workspace.Query().
		Where(inReach()).
		Order(ent.Asc(workspace.FieldID)).
		IDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list workspaces for the abuse detector: %w", err)
	}
	return ids, nil
}

// Judge is one pass over the Workspace, at the watch's clock's now. Unlicensed it does nothing. A
// suspended, exempt or deleted Workspace is skipped (a suspended one keeps its first actor and
// reason). The rest is judged over the window since its last clearance: a breach of a freeze limit
// suspends it as `system`. It never lifts a suspension. The owners are told by the Notice of the
// suspension, which retries its own send.
func (d *Detector) Judge(ctx context.Context, workspaceID int64) (Outcome, error) {
	if !d.watch.Licensed() {
		return Unchanged, nil
	}
	now := d.watch.now()
	ws, err := d.client.Workspace.Query().
		Where(workspace.ID(workspaceID), inReach()).
		Only(ctx)
	if ent.IsNotFound(err) {
		return Unchanged, nil
	}
	if err != nil {
		return Unchanged, fmt.Errorf("read workspace %d for the abuse detector: %w", workspaceID, err)
	}
	breach, err := d.watch.standing(ctx, d.client.Scoped(ws.ID), ws, now)
	if err != nil {
		return Unchanged, fmt.Errorf("rates of workspace %d: %w", ws.ID, err)
	}
	if breach.Tier != TierFreeze {
		return Unchanged, nil
	}
	frozen, err := d.freeze(ctx, ws, breach)
	return lo.Ternary(frozen, Frozen, Unchanged), err
}

// freeze suspends the Workspace as the system, which tells its owners. A freeze ends the
// deliverability warning's episode, so the owners are not warned of what they were just told of.
func (d *Detector) freeze(ctx context.Context, ws *ent.Workspace, b Breach) (bool, error) {
	changed, err := d.suspend.Suspend(ctx, ws.ID, suspension.SuspendInput{By: suspension.System, Reason: b.Describe() + " (freeze)"})
	if err != nil || !changed {
		return false, err
	}
	if err := d.workspaces.ClearAbuseWarning(ctx, d.client, ws.ID); err != nil {
		slog.ErrorContext(ctx, "workspace frozen, but its warning episode could not be ended", "workspace_id", ws.ID, "error", err)
	}
	return true, nil
}
