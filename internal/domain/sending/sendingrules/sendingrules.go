// Package sendingrules is the Workspace's sending rules as one setting (ADR 0134, ADR 0137): its
// Frequency caps and its Sending windows, read together with the Workspace's revision and replaced
// as a whole on it. It owns no table: the caps are frequencycap's and the windows sendingwindow's,
// each with its own checks, and the Workspace's revision is moved through workspaces. A Workspace
// holds no row it has not been given, so the caps and windows of a new one are the defaults of their
// owners (frequencycap.Default, sendingwindow.Default).
package sendingrules

import (
	"context"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingwindow"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// The Diff keys of a `workspace.sending_rules_change` Audit entry: each list that changed, from
// what it was to what it became.
const (
	DiffFrequencyCaps  = "frequency_caps"
	DiffSendingWindows = "sending_windows"
)

// Module reads and replaces the sending rules of a Workspace.
type Module struct {
	bus        *events.Bus
	workspaces *workspaces.Module
	caps       *frequencycap.Module
	windows    *sendingwindow.Module
}

// New builds the module over the bus its transaction runs on, the Workspaces module whose revision
// it moves and the modules that own the caps and the windows.
func New(bus *events.Bus, ws *workspaces.Module, caps *frequencycap.Module, windows *sendingwindow.Module) *Module {
	return &Module{bus: bus, workspaces: ws, caps: caps, windows: windows}
}

// Rules are the Workspace's sending rules (ADR 0134, ADR 0137): its Frequency caps and its Sending
// windows, each in the order Channel then country (the Channel's own row first), with the
// Workspace's revision they were read at (ADR 0119).
type Rules struct {
	FrequencyCaps  []frequencycap.Setting
	SendingWindows []sendingwindow.Setting
	Revision       int64
}

// ReplaceInput is the whole of the Workspace's sending rules, made on Revision (ADR 0119): a cap or
// a window it leaves out is removed, and a Channel with a default that is left with no own row is
// given a row with no cap and a row open all day, so that the default does not apply to it.
type ReplaceInput struct {
	Revision       *int64
	FrequencyCaps  []frequencycap.Setting
	SendingWindows []sendingwindow.SettingInput
}

// Rules reads the sending rules of the scoped Workspace with its revision.
func (m *Module) Rules(ctx context.Context, s *scoped.Scoped) (Rules, error) {
	ws, err := m.workspaces.Get(ctx, s)
	if err != nil {
		return Rules{}, err
	}
	return m.RulesWith(ctx, s, ws)
}

// RulesWith is Rules for a caller that already holds the scope's Workspace row ws, whose revision
// the rules carry.
func (m *Module) RulesWith(ctx context.Context, s *scoped.Scoped, ws *ent.Workspace) (Rules, error) {
	rules, err := m.read(ctx, s)
	if err != nil {
		return Rules{}, err
	}
	rules.Revision = ws.Revision
	return rules, nil
}

func (m *Module) read(ctx context.Context, s *scoped.Scoped) (Rules, error) {
	caps, err := m.caps.Settings(ctx, s)
	if err != nil {
		return Rules{}, err
	}
	windows, err := m.windows.Settings(ctx, s)
	if err != nil {
		return Rules{}, err
	}
	return Rules{FrequencyCaps: caps, SendingWindows: windows}, nil
}

// Replace replaces the sending rules of the scoped Workspace as a whole: each cap and window is
// checked first by its owner (frequencycap.Check, sendingwindow.Check), and the first refusal is
// returned with nothing written. It is an edit made on in.Revision, as every edit of the Workspace's
// settings is (ADR 0119): a change moves the Workspace's revision and is recorded as one
// `workspace.sending_rules_change` Audit entry of the scope's actor naming each list that changed;
// a replacement that changes nothing writes and records nothing, and is still refused on a stale
// revision (workspaces.ErrRevisionChanged).
func (m *Module) Replace(ctx context.Context, s *scoped.Scoped, in ReplaceInput) (Rules, error) {
	caps, err := frequencycap.Check(in.FrequencyCaps)
	if err != nil {
		return Rules{}, err
	}
	windows, err := sendingwindow.Check(in.SendingWindows)
	if err != nil {
		return Rules{}, err
	}
	// A Channel with a default that the request leaves out gets the row that lifts it, so what is
	// left out stays unlimited as it was before the defaults.
	caps, windows = frequencycap.WithoutFallback(caps), sendingwindow.WithoutFallback(windows)
	err = m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		before, err := m.read(ctx, ts)
		if err != nil {
			return err
		}
		diff := map[string]any{}
		if !slices.EqualFunc(before.FrequencyCaps, caps, frequencycap.Same) {
			diff[DiffFrequencyCaps] = events.Change(before.FrequencyCaps, caps)
		}
		if !slices.EqualFunc(before.SendingWindows, windows, sendingwindow.Same) {
			diff[DiffSendingWindows] = events.Change(before.SendingWindows, windows)
		}
		if len(diff) == 0 {
			return m.workspaces.CheckSettingsRevisionIn(ctx, ts, in.Revision)
		}
		// The rows live beside the Workspace, so its revision is moved by touching it: a form read
		// before this change is refused, as for any other of its settings.
		ws, err := m.workspaces.EditSettingsIn(ctx, ts, in.Revision)
		if err != nil {
			return err
		}
		if err := m.caps.ReplaceIn(ctx, ts, caps); err != nil {
			return err
		}
		if err := m.windows.ReplaceIn(ctx, ts, windows); err != nil {
			return err
		}
		return m.bus.RecordAuditIn(ctx, ts, events.WorkspaceAudit(ws, ts.Actor(), auditaction.WorkspaceSendingRulesChange, diff))
	})
	if err != nil {
		return Rules{}, err
	}
	return m.Rules(ctx, s)
}
