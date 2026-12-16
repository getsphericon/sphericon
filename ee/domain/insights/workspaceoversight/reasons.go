package workspaceoversight

import (
	"context"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	entworkspace "github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

// ReasonWindow is how long after it last occurred a reason keeps its Workspace on the list (ADR
// 0273).
const ReasonWindow = 7 * 24 * time.Hour

// ReasonKind is a sign of trouble at any volume that puts a Workspace on the Staff list (ADR 0273).
type ReasonKind string

const (
	// ReasonBounceHeld: a Broadcast was held for its bounces (ADR 0269), also when it has been
	// continued or cancelled since.
	ReasonBounceHeld ReasonKind = "bounce_held"
	// ReasonSenderRejections: a Mailbox provider rejects a Sending domain's mail, by the limits of
	// the Needs attention item (ADR 0267).
	ReasonSenderRejections ReasonKind = "sender_rejections"
	// ReasonVolumeJump: a Sending domain sent more than 1,000 messages in 24 hours and more than
	// twice its busiest day of the 90 before (ADR 0272).
	ReasonVolumeJump ReasonKind = "volume_jump"
)

// allReasons are the kinds of reason, in the order the console names them.
var allReasons = []ReasonKind{ReasonBounceHeld, ReasonSenderRejections, ReasonVolumeJump}

// Reason is one sign of trouble a Workspace shows, and when it last occurred.
type Reason struct {
	Kind ReasonKind
	At   time.Time
}

// reasonsOf reads the reasons of the kinds wanted over the last ReasonWindow, for the Workspaces
// ids name (every Workspace when ids is nil), of those the list surfaces. Each is computed from
// what is recorded: no state is kept on the Workspace, so a Workspace leaves the list when its
// last reason is older than the window, and a Staff member who exempts or suspends it takes it
// off at once. A Workspace's reasons are newest first.
func (m *Module) reasonsOf(ctx context.Context, ids []int64, wanted ...ReasonKind) (map[int64][]Reason, error) {
	now := m.now()
	since := now.Add(-ReasonWindow)
	found := map[int64][]Reason{}
	add := func(kind ReasonKind, at map[int64]time.Time) {
		for id, t := range at {
			found[id] = append(found[id], Reason{Kind: kind, At: t})
		}
	}
	if slices.Contains(wanted, ReasonBounceHeld) {
		at, err := m.bounceHeld(ctx, since, now, ids)
		if err != nil {
			return nil, err
		}
		add(ReasonBounceHeld, at)
	}
	if slices.Contains(wanted, ReasonSenderRejections) {
		at, err := m.rates.RejectionsSince(ctx, m.unscoped, reputation.Window{Since: since, Until: now}, ids)
		if err != nil {
			return nil, err
		}
		add(ReasonSenderRejections, at)
	}
	var bursts []reputation.Burst
	if slices.Contains(wanted, ReasonVolumeJump) {
		var err error
		if bursts, err = m.rates.Bursts(ctx, m.unscoped, int(ReasonWindow/(24*time.Hour)), ids); err != nil {
			return nil, err
		}
	}
	candidates := lo.Uniq(append(lo.Keys(found), lo.Map(bursts, func(b reputation.Burst, _ int) int64 { return b.WorkspaceID })...))
	if len(candidates) == 0 {
		return found, nil
	}
	rows, err := m.ent.Workspace.Query().Where(entworkspace.IDIn(candidates...), workspaces.AbuseWatched()).All(ctx)
	if err != nil {
		return nil, err
	}
	eligible := lo.SliceToMap(rows, func(w *ent.Workspace) (int64, *ent.Workspace) { return w.ID, w })
	// A jump is judged against the domain's history, which takes a read of its own: only for the
	// domains of Workspaces the list surfaces.
	jumped := map[int64]time.Time{}
	for _, b := range bursts {
		w, ok := eligible[b.WorkspaceID]
		if !ok {
			continue
		}
		loc, err := timezone.Location(w.Timezone)
		if err != nil {
			return nil, err
		}
		at, err := m.rates.JumpedAt(ctx, m.unscoped.Scoped(w.ID), loc, b)
		if err != nil {
			return nil, err
		}
		if at.After(jumped[w.ID]) {
			jumped[w.ID] = at
		}
	}
	add(ReasonVolumeJump, jumped)
	out := map[int64][]Reason{}
	for id, reasons := range found {
		if _, ok := eligible[id]; !ok {
			continue
		}
		slices.SortFunc(reasons, func(a, b Reason) int { return b.At.Compare(a.At) })
		out[id] = reasons
	}
	return out, nil
}

// bounceRow is a Workspace and when its last Broadcast was held for its bounces.
type bounceRow struct {
	WorkspaceID int64     `json:"workspace_id"`
	At          time.Time `json:"at"`
}

// bounceHeld is, per Workspace, when a Broadcast was last held for its bounces between the moments
// (ADR 0269): kept on the Broadcast after Continue and Cancel, so it is read from there.
func (m *Module) bounceHeld(ctx context.Context, since, until time.Time, ids []int64) (map[int64]time.Time, error) {
	q := m.unscoped.Broadcast.Query().Where(broadcast.BounceHeldAtGTE(since), broadcast.BounceHeldAtLTE(until))
	if ids != nil {
		q.Where(broadcast.WorkspaceIDIn(ids...))
	}
	var rows []bounceRow
	err := q.GroupBy(broadcast.FieldWorkspaceID).Aggregate(ent.As(ent.Max(broadcast.FieldBounceHeldAt), "at")).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(rows, func(r bounceRow) (int64, time.Time) { return r.WorkspaceID, r.At }), nil
}
