// Package deliverabilitywarning is the use case of the deliverability warning's episodes (ADR 0273,
// GLOSSARY "Abuse warning"): once an hour it judges each Workspace's Sending domains against the
// warning's limits (reputation.Module.Warnings, over the last 7 days), and tells the Owners once
// when an episode starts. The episode is the time the Workspace stays in the warning: it is marked
// on the Workspace's standing in the transaction that publishes the warning, so the warning exists
// iff the marker does, and the marker is cleared when the Workspace leaves the warning, so a new
// episode warns again. The Needs attention item is read live (needsattentionreport) and needs none
// of this. The use case warns and nothing else: it freezes nothing and holds nothing, and it runs on
// every Instance; where there is no system mail the Notice is simply not sent.
//
// It lists the Workspaces, so it takes the access across Workspaces, and it writes the standing of
// the Workspace it judges in a bus transaction.
package deliverabilitywarning

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

// Interval is how often the runner judges every Workspace.
const Interval = time.Hour

// UseCase judges the Workspaces' warnings.
type UseCase struct {
	unscoped   *ent.Unscoped
	bus        *events.Bus
	rates      *reputation.Module
	workspaces *workspaces.Module
}

// New builds the use case over the access across Workspaces its listing needs, the bus its writes
// go through, the rates it judges, which read the Instance clock, and the Workspaces' standing it marks.
func New(unscoped *ent.Unscoped, bus *events.Bus, rates *reputation.Module, ws *workspaces.Module) *UseCase {
	return &UseCase{unscoped: unscoped, bus: bus, rates: rates, workspaces: ws}
}

// Due is the Workspaces a pass judges one by one (Judge): the ones the warning is about, and the
// ones still marked as warned whose episode a pass ends (a Workspace suspended, exempted or deleted
// since).
func (u *UseCase) Due(ctx context.Context) ([]int64, error) {
	ids, err := u.unscoped.Workspace.Query().
		Where(workspace.Or(workspaces.AbuseWatched(), workspaces.AbuseWarned())).
		Order(ent.Asc(workspace.FieldID)).
		IDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list workspaces for the deliverability warning: %w", err)
	}
	return ids, nil
}

// Judge is one pass over the Workspace at the Instance clock's now (the rates'): the Owners are told once when it
// first has a Sending domain over a limit, and the episode ends when it has none, or when the
// Workspace is no longer one the warning is about. It reports whether this pass warned the Owners.
func (u *UseCase) Judge(ctx context.Context, workspaceID int64) (bool, error) {
	ws, err := u.unscoped.Workspace.Query().Where(workspace.ID(workspaceID)).WithStanding().Only(ctx)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read workspace %d for the deliverability warning: %w", workspaceID, err)
	}
	marked := workspaces.StandingOf(ws).AbuseWarningNotifiedAt != nil
	var warnings []reputation.Warning
	if workspaces.IsAbuseWatched(ws) {
		warnings, err = u.rates.Warnings(ctx, u.unscoped.Scoped(ws.ID))
		if err != nil {
			return false, fmt.Errorf("rates of workspace %d: %w", ws.ID, err)
		}
	}
	switch {
	case len(warnings) > 0 && !marked:
		return true, u.warn(ctx, ws.ID, warnings[0])
	case len(warnings) == 0 && marked:
		return false, u.end(ctx, ws.ID)
	}
	return false, nil
}

// warn starts the episode: the marker is set and the warning published in one transaction. It names
// the first Sending domain over a limit; Needs attention lists them all.
func (u *UseCase) warn(ctx context.Context, workspaceID int64, w reputation.Warning) error {
	limit := map[reputation.Metric]int{reputation.MetricComplaint: reputation.WarningComplaintBP, reputation.MetricBounce: reputation.WarningBounceBP}[w.Metric]
	names := map[reputation.Metric]i18n.ID{reputation.MetricComplaint: i18n.MetricComplaint, reputation.MetricBounce: i18n.MetricBounce}
	err := u.bus.WithinTx(ctx, func(tx *ent.Client, pub events.Publisher) error {
		if err := u.workspaces.MarkAbuseWarned(ctx, tx, workspaceID); err != nil {
			return fmt.Errorf("record the warning of workspace %d: %w", workspaceID, err)
		}
		return pub.Publish(ctx, &identityevents.AbuseWarned{
			WorkspaceID: workspaceID, Domain: w.Domain, Metric: i18n.T(names[w.Metric], nil),
			Rate: reputation.Percent(w.Rate()), Limit: reputation.Percent(float64(limit) / 10000),
			Count: int64(w.Numerator), Total: int64(w.Denominator),
		})
	})
	if err != nil {
		return fmt.Errorf("warn workspace %d: %w", workspaceID, err)
	}
	return nil
}

// end ends the episode, so a new one warns the Owners again.
func (u *UseCase) end(ctx context.Context, workspaceID int64) error {
	err := u.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		return u.workspaces.ClearAbuseWarning(ctx, tx, workspaceID)
	})
	if err != nil {
		return fmt.Errorf("end the warning episode of workspace %d: %w", workspaceID, err)
	}
	return nil
}
