package eligibility

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/controlgroupperiod"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/controlgroupperiodbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// ControlGroups is the Workspace's Control group as a setting (ADR 0163): the periods of the group
// (eligibility owns their table, which the draw in controlgroup.go reads), the rule that turns it on,
// off, changes its share or resets it, and its edit on the Workspace's revision. The Workspace row
// keeps no column of it, so the edit touches the row through workspaces.
type ControlGroups struct {
	bus        *events.Bus
	workspaces *workspaces.Module
	now        func() time.Time
}

// NewControlGroups builds the Control group setting over the bus its transactions run on, the
// Workspaces module whose revision it moves and the Instance clock.
func NewControlGroups(bus *events.Bus, ws *workspaces.Module, now func() time.Time) *ControlGroups {
	return &ControlGroups{bus: bus, workspaces: ws, now: now}
}

// The unique constraint of the Control group (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault("control_group_periods_open",
		"SetControlGroup ends the open period before it opens one, in a transaction that edits the Workspace on its revision, so two changes on one revision are one write and a refusal"),
)

// The Diff keys of a `workspace.control_group_change` Audit entry: what changed, from what it was
// to what it became. A new period (turned on, a new share, a reset) is DiffControlGroupPeriod
// becoming its start.
const (
	DiffControlGroupEnabled = "control_group_enabled"
	DiffControlGroupShare   = "control_group_share"
	DiffControlGroupPeriod  = "control_group_period"
)

// DefaultControlGroupShare is the share of a Control group before its first period (ADR 0163).
const DefaultControlGroupShare = 5

// ErrControlGroupOff refuses a reset or a new share of a Control group that is off: there is no
// group to draw anew until it is turned on, which takes the share with it.
var ErrControlGroupOff = validation.Conflict("eligibility: the control group is off", i18n.ErrorsControlGroupOff)

// ErrControlGroupTurnedOff refuses a change that turns the Control group off and also resets it or
// gives it a new share: the change contradicts itself.
var ErrControlGroupTurnedOff = validation.RefuseField(fieldname.Enabled, "eligibility: the change turns the control group off", i18n.ErrorsControlGroupTurnedOff)

// ControlGroup is the Workspace's Control group (ADR 0163) with the Workspace's revision it was read
// at (ADR 0119): whether it is on, its share (the running period's, else the last period's, the
// contract's default before the first) and when its running period began (nil while it is off).
type ControlGroup struct {
	Enabled   bool
	Share     int
	StartedAt *time.Time
	Revision  int64
}

// ControlGroup reads the scoped Workspace's Control group with its revision.
func (m *ControlGroups) ControlGroup(ctx context.Context, s *scoped.Scoped) (ControlGroup, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return ControlGroup{}, err
	}
	g, err := groupOf(ctx, s)
	if err != nil {
		return ControlGroup{}, err
	}
	g.Revision = ws.Revision
	return g, nil
}

// SetControlGroupInput is a change of the Control group made on Revision (ADR 0119): a nil field
// stays as it is, and Reset draws a new group with the share it has.
type SetControlGroupInput struct {
	Revision *int64
	Enabled  *bool
	Share    *int
	Reset    bool
}

// SetControlGroup turns the scoped Workspace's Control group on or off, changes its share or resets
// it (ADR 0163). A period is one group, drawn by its own salt at its own share, so turning the group
// on, a new share and a reset each end the running period, if any, and open a new one with a new
// salt, and turning it off ends it; an ended period stays for the report. A share outside the
// contract's bounds (controlgroupperiodbounds.ControlGroupShare) is refused; so are a reset and a new share of a group
// that is off (ErrControlGroupOff: the share is chosen when it is turned on), or that the same
// change turns off (ErrControlGroupTurnedOff). It is an edit made on in.Revision, as every
// edit of the Workspace's settings is: a change moves the Workspace's revision and is recorded as
// one `workspace.control_group_change` Audit entry of the scope's actor; one that changes nothing
// writes and records nothing, and is still refused on a stale revision (ErrRevisionChanged).
func (m *ControlGroups) SetControlGroup(ctx context.Context, s *scoped.Scoped, in SetControlGroupInput) (ControlGroup, error) {
	if in.Share != nil {
		if err := validation.Range(fieldname.Share, *in.Share, controlgroupperiodbounds.ControlGroupShareMin, controlgroupperiodbounds.ControlGroupShareMax); err != nil {
			return ControlGroup{}, err
		}
	}
	err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		before, err := groupOf(ctx, ts)
		if err != nil {
			return err
		}
		after := before
		if in.Enabled != nil {
			after.Enabled = *in.Enabled
		}
		if in.Share != nil {
			after.Share = *in.Share
		}
		if !after.Enabled && (in.Reset || after.Share != before.Share) {
			// A share is kept by the period it draws, so an off group has none to change.
			if in.Enabled != nil {
				return ErrControlGroupTurnedOff
			}
			return ErrControlGroupOff
		}
		diff := map[string]any{}
		if after.Enabled != before.Enabled {
			diff[DiffControlGroupEnabled] = events.Change(before.Enabled, after.Enabled)
		}
		if after.Share != before.Share {
			diff[DiffControlGroupShare] = events.Change(before.Share, after.Share)
		}
		newPeriod := after.Enabled && (!before.Enabled || after.Share != before.Share || in.Reset)
		endPeriod := before.Enabled && (!after.Enabled || newPeriod)
		if !newPeriod && !endPeriod {
			return m.workspaces.CheckSettingsRevisionIn(ctx, ts, in.Revision)
		}
		now := m.now()
		// The periods live beside the Workspace, so its revision is moved by touching it: a form
		// read before this change is refused, as for any other of its settings.
		ws, err := m.workspaces.EditSettingsIn(ctx, ts, in.Revision)
		if err != nil {
			return err
		}
		if endPeriod {
			if err := endOpenPeriod(ctx, ts, now); err != nil {
				return err
			}
		}
		if newPeriod {
			err := ts.ControlGroupPeriod().Create().
				SetSalt(rand.Text()).SetShare(after.Share).SetStartedAt(now).Exec(ctx)
			if err != nil {
				return fmt.Errorf("open a control group period: %w", err)
			}
			diff[DiffControlGroupPeriod] = events.Became(now)
		}
		return m.bus.RecordAuditIn(ctx, ts, events.WorkspaceAudit(ws, ts.Actor(), auditaction.WorkspaceControlGroupChange, diff))
	})
	if err != nil {
		return ControlGroup{}, err
	}
	return m.ControlGroup(ctx, s)
}

// endOpenPeriod ends the scoped Workspace's open Control group period at now, on ts, the transaction
// of the change that ends it.
func endOpenPeriod(ctx context.Context, ts *scoped.Scoped, now time.Time) error {
	return lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := ts.ControlGroupPeriod().Update().
			Where(controlgroupperiod.EndedAtIsNil()).
			SetEndedAt(now).
			Save(ctx)
		return n > 0, err
	})
}

// groupOf reads the scoped Workspace's Control group from its periods: on while one is open,
// at the share of the latest.
func groupOf(ctx context.Context, s *scoped.Scoped) (ControlGroup, error) {
	latest, err := s.ControlGroupPeriod().Query().
		Order(ent.Desc(controlgroupperiod.FieldStartedAt), ent.Desc(controlgroupperiod.FieldID)).
		First(ctx)
	if ent.IsNotFound(err) {
		return ControlGroup{Share: DefaultControlGroupShare}, nil
	}
	if err != nil {
		return ControlGroup{}, fmt.Errorf("control group: %w", err)
	}
	g := ControlGroup{Share: latest.Share}
	if latest.EndedAt == nil {
		g.Enabled = true
		g.StartedAt = &latest.StartedAt
	}
	return g, nil
}
