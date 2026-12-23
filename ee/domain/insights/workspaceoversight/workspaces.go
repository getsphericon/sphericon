package workspaceoversight

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ee/domain/insights/abusedetector"
	"github.com/getsphericon/sphericon/ent"
	entworkspace "github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var (
	// ErrWorkspaceNotFound is an id no Workspace has, on the console and the service endpoints alike.
	ErrWorkspaceNotFound = validation.NotFound("staff: workspace not found", i18n.ErrorsWorkspaceNotFound)
)

// SuspendWorkspaceInput is who suspends a Workspace and why.
type SuspendWorkspaceInput struct {
	By     *ent.StaffMember
	Reason string
}

// SuspendWorkspace freezes the Workspace's outbound sending as the Staff member in.By, through
// the same Suspender the command line uses (ADR 0007), which tells its owners via the
// system sender. It reports whether anything changed: an already-suspended
// Workspace is left as it was and its owners are not told twice. A failed notice does
// not undo the suspension; it is logged. A blank reason is suspension.ErrReasonRequired.
func (m *Module) SuspendWorkspace(ctx context.Context, workspaceID int64, in SuspendWorkspaceInput) (bool, error) {
	if err := m.licensed(); err != nil {
		return false, err
	}
	w, err := m.workspace(ctx, workspaceID)
	if err != nil {
		return false, err
	}
	return m.suspend.Suspend(ctx, w.ID, suspension.SuspendInput{By: suspension.StaffMember(in.By.ID), Reason: in.Reason})
}

// UnsuspendWorkspace lifts the Workspace's suspension as the Staff member; held sends
// resume on their own. It reports whether the Workspace was suspended.
func (m *Module) UnsuspendWorkspace(ctx context.Context, workspaceID int64, by *ent.StaffMember) (bool, error) {
	if err := m.licensed(); err != nil {
		return false, err
	}
	w, err := m.workspace(ctx, workspaceID)
	if err != nil {
		return false, err
	}
	return m.suspend.Unsuspend(ctx, w.ID, suspension.StaffMember(by.ID))
}

// workspace loads a Workspace row by its id (workspaces.Module.ByIDIn), the only address the
// console and the service endpoints take. ErrWorkspaceNotFound for an unknown id.
func (m *Module) workspace(ctx context.Context, workspaceID int64) (*ent.Workspace, error) {
	w, err := m.ws.ByIDIn(ctx, m.ent, workspaceID)
	if ent.IsNotFound(err) {
		return nil, ErrWorkspaceNotFound
	}
	return w, err
}

// scopeOver loads the Workspace row and scopes over it: the one place the console and the
// service endpoints turn a Workspace id into a scope (docs/architecture/workspace-scoping.md, scope list item 7).
// ErrWorkspaceNotFound for an unknown Workspace.
func (m *Module) scopeOver(ctx context.Context, workspaceID int64) (*ent.Scoped, error) {
	w, err := m.workspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	return m.ent.Scoped(w.ID), nil
}

// ListWorkspacesInput narrows the console's Workspace list: to any of some review states or reasons
// (ADR 0273), and to the Workspaces whose name contains Search or whose id it is. Its zero value
// lists every live Workspace.
type ListWorkspacesInput struct {
	Reviews []abusedetector.Review
	// Reasons are the signs of trouble to narrow it to, beside the review states: a Workspace is
	// listed for any one of them.
	Reasons []ReasonKind
	Search  string
}

// WorkspaceListing is a Workspace of the list with the reasons it shows now, newest first.
type WorkspaceListing struct {
	Workspace *ent.Workspace
	Reasons   []Reason
}

// ListWorkspaces is one page of every Workspace, newest first, optionally only those
// in a review state or showing a reason, and those whose name contains the search, case-insensitively,
// or whose id it is. Each comes with its reasons. It reads the Workspace rows themselves
// through the raw client: the Staff console shows tenant metadata only, never a
// Workspace's Contacts, content or Events, so no Workspace-scoped query is made.
func (m *Module) ListWorkspaces(ctx context.Context, in ListWorkspacesInput, p pagination.Params) (pagination.Page[WorkspaceListing], error) {
	if err := m.licensed(); err != nil {
		return pagination.Page[WorkspaceListing]{}, err
	}
	q := m.ent.Workspace.Query().WithStanding()
	if in.Search != "" {
		q.Where(workspaces.NameOrID(in.Search))
	}
	filter := abusedetector.Reviews(in.Reviews)
	if len(in.Reasons) > 0 {
		showing, err := m.reasonsOf(ctx, nil, in.Reasons...)
		if err != nil {
			return pagination.Page[WorkspaceListing]{}, err
		}
		reason := entworkspace.IDIn(lo.Keys(showing)...)
		filter = reason
		if len(in.Reviews) > 0 {
			filter = entworkspace.Or(abusedetector.Reviews(in.Reviews), reason)
		}
	}
	page, err := pagination.List(ctx, p, q.Where(filter).Order(ent.Desc(entworkspace.FieldID)))
	if err != nil {
		return pagination.Page[WorkspaceListing]{}, err
	}
	reasons, err := m.reasonsOf(ctx, lo.Map(page.Items, func(w *ent.Workspace, _ int) int64 { return w.ID }), allReasons...)
	if err != nil {
		return pagination.Page[WorkspaceListing]{}, err
	}
	return page.Map(func(w *ent.Workspace) WorkspaceListing {
		return WorkspaceListing{Workspace: w, Reasons: reasons[w.ID]}
	}), nil
}

// WorkspaceDetail is what the Staff console shows of one Workspace.
type WorkspaceDetail struct {
	Workspace *ent.Workspace
	// Reasons are the signs of trouble the Workspace shows now (ADR 0273), newest first.
	Reasons        []Reason
	Deliverability abusedetector.Deliverability
	Holds          []*ent.Hold
	// Warning is the core's deliverability warning now (ADR 0273): the first of its Sending domains
	// over a limit, nil when there is none or the Workspace is not one the warning is about.
	Warning *reputation.Warning
	// SentLast24h is the Workspace's sends over the last 24 hours, the figure shown next to its
	// Send cap; nil on an Instance without Send caps.
	SentLast24h *int
}

// GetWorkspace is one Workspace as the Staff console shows it: its metadata row, its
// deliverability, its active Holds, its abuse warning and, with Send caps, its sends over the
// last 24 hours. ErrWorkspaceNotFound when it does not exist.
func (m *Module) GetWorkspace(ctx context.Context, workspaceID int64) (WorkspaceDetail, error) {
	if err := m.licensed(); err != nil {
		return WorkspaceDetail{}, err
	}
	w, err := m.workspace(ctx, workspaceID)
	if err != nil {
		return WorkspaceDetail{}, err
	}
	if w.Edges.Standing, err = w.QueryStanding().Only(ctx); err != nil {
		return WorkspaceDetail{}, err
	}
	d := WorkspaceDetail{Workspace: w}
	if d.Deliverability, err = m.deliverability(ctx, w); err != nil {
		return WorkspaceDetail{}, err
	}
	if d.Holds, err = m.holdsOf(ctx, w); err != nil {
		return WorkspaceDetail{}, err
	}
	if d.Warning, err = m.warning(ctx, w); err != nil {
		return WorkspaceDetail{}, err
	}
	if workspaces.IsAbuseWatched(w) {
		reasons, err := m.reasonsOf(ctx, []int64{w.ID}, allReasons...)
		if err != nil {
			return WorkspaceDetail{}, err
		}
		d.Reasons = reasons[w.ID]
	}
	if m.sendCaps {
		sent, err := m.sentLast24h(ctx, w)
		if err != nil {
			return WorkspaceDetail{}, err
		}
		d.SentLast24h = &sent
	}
	return d, nil
}

// warning is the first deliverability warning of the Workspace now, nil for none.
func (m *Module) warning(ctx context.Context, w *ent.Workspace) (*reputation.Warning, error) {
	if !workspaces.IsAbuseWatched(w) {
		return nil, nil
	}
	warnings, err := m.rates.Warnings(ctx, m.ent.Scoped(w.ID))
	if err != nil || len(warnings) == 0 {
		return nil, err
	}
	return &warnings[0], nil
}

// deliverability is the rates of one Workspace, by the existing reputation
// computation (ADR 0011, no new one), and its send volume. The Bounce rate stays undefined
// while its Sending domain sent fewer than the volume floor in the window; the Complaint rate is
// the reputation module's as it is, under that module's own floor (ADR 0185), so the console
// shows the rate /api and /site show. The
// reputation module reads through a Workspace scope, so one is built here over the
// Workspace being looked at, for this read and the Audit read (AuditEntries) only.
//
// The send volume is the sum of each Sending domain's bounce-rate denominator, which
// the reputation module defines as the count of the domain's email.sent Events in the
// window: it is exactly the messages sent in the window from the Workspace's Sending
// domains (a send naming no Sending domain of the Workspace belongs to no rate).
func (m *Module) deliverability(ctx context.Context, w *ent.Workspace) (abusedetector.Deliverability, error) {
	floor := m.watch.Limits().VolumeFloor
	rates, err := m.rates.Rates(ctx, m.ent.Scoped(w.ID), abusedetector.WindowFor(w, m.now()))
	if err != nil {
		return abusedetector.Deliverability{}, err
	}
	out := abusedetector.Deliverability{Window: abusedetector.Window, VolumeFloor: floor, ComplaintFloor: m.rates.ComplaintFloor(), Domains: make([]abusedetector.DomainRates, 0, len(rates))}
	for _, r := range rates {
		sent := r.Bounce.Denominator
		out.SendVolume += sent
		d := abusedetector.DomainRates{SendingDomainID: r.Domain.ID, Domain: r.Domain.Domain, Complaint: r.Complaint, ComplaintCoverage: r.ComplaintCoverage, Bounce: r.Bounce}
		if sent < floor {
			d.Bounce.Rate = nil
		}
		out.Domains = append(out.Domains, d)
	}
	return out, nil
}

// SetAbuseExemptInput is who changes a Workspace's exemption from the abuse detector, and whether
// it is exempt after the change.
type SetAbuseExemptInput struct {
	By     *ent.StaffMember
	Exempt bool
}

// SetAbuseExempt exempts the Workspace from the abuse detector (in.Exempt), or polices it again,
// as the Staff member in.By (ADR 0026), through the same core mechanism, audited. It reports whether
// the flag changed. The Workspace stays listed with its rates and can still be suspended
// by hand.
func (m *Module) SetAbuseExempt(ctx context.Context, workspaceID int64, in SetAbuseExemptInput) (bool, error) {
	if err := m.licensed(); err != nil {
		return false, err
	}
	w, err := m.workspace(ctx, workspaceID)
	if err != nil {
		return false, err
	}
	return m.suspend.SetAbuseExempt(ctx, w.ID, suspension.SetAbuseExemptInput{By: suspension.StaffMember(in.By.ID), Exempt: in.Exempt})
}
