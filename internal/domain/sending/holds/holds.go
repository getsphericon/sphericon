// Package holds reads Staff holds (ADR 0009): the reversible freezes a service sets
// on the outbound sending of a Workspace, or of an Organization, which holds every Workspace of it
// (ADR 0411). It is the one place that decides a hold is active,
// so the send path, the site API and the frontend agree: a hold is active while its
// expiry is after the clock, and a lapsed one is ignored at once, with no cleanup job.
//
// It also sets (idempotently) and clears a hold for an Edition's endpoints, which only authorize and
// validate. A Workspace's holds it reaches through the scoped client, an Organization's too where the
// question is about one Workspace; the raw client is for the reads across Workspaces.
package holds

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	enthold "github.com/getsphericon/sphericon/ent/hold"
	entorganization "github.com/getsphericon/sphericon/ent/organization"
	entorganizationhold "github.com/getsphericon/sphericon/ent/organizationhold"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	entworkspace "github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/holdstanding"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// Message words a Workspace-level reason for a human, "" for any other reason. Outbound
// send's Detail reads it, so every surface that reports a Held outcome agrees.
func Message(reason holdreason.Reason) i18n.Text {
	switch reason {
	case holdreason.WorkspaceSuspended:
		return i18n.Msg(i18n.ReasonsHoldSuspended, nil)
	case holdreason.WorkspacePendingDeletion:
		return i18n.Msg(i18n.ReasonsHoldDeleted, nil)
	case holdreason.StaffHold:
		return i18n.Msg(i18n.ReasonsHoldStaff, nil)
	case holdreason.NoIntegration, holdreason.NoConnection, holdreason.UnverifiedDomain, holdreason.SettingsUnusable, holdreason.ProviderStopped, holdreason.ProviderRefused, holdreason.TemplateUnavailable, holdreason.HighBounces, holdreason.ContentRefused:
		// A source-level reason: Outbound send words it (outboundmessages.HoldDetail).
	}
	return i18n.Raw("")
}

// ActiveAt is the one rule for an active hold: its expiry is after now. It exists only as
// this SQL predicate and its twin for an Organization's holds; every read passes one of the two.
func ActiveAt(now time.Time) predicate.Hold { return enthold.ExpiresAtGT(now) }

func organizationActiveAt(now time.Time) predicate.OrganizationHold {
	return entorganizationhold.ExpiresAtGT(now)
}

// KeyPendingDeletion is the key of the pending-deletion Hold (ADR 0043).
const KeyPendingDeletion = "pending_deletion"

// Standing is a Workspace's standing: its independent freeze sources, never merged
// (glossary: Workspace suspension and Staff hold are independent reasons). Reason names
// the one a send reports, in priority order: deletion, suspension, Staff holds.
type Standing struct {
	// Deletion is the pending-deletion Hold of a deleted Workspace, nil for a live one.
	// It is not a row: Workspace deletion is its own source and lifts on restore. It
	// lasts to the erase date, the end of the window.
	Deletion *ent.Hold
	// SuspendedAt is when the Workspace was suspended (ADR 0007), nil when it is not.
	SuspendedAt *time.Time
	// Staff are the active Staff holds of the Workspace by key: none without the `staff` license.
	Staff []*ent.Hold
	// Organization are the active Staff holds of the Workspace's Organization by key, which hold
	// the Workspace as its own do and stand apart from them (ADR 0411): none without the license.
	Organization []*ent.OrganizationHold
}

// StaffSince is the earliest start among the current Staff holds, the Organization's included,
// zero when none is active.
func (st Standing) StaffSince() time.Time {
	var earliest time.Time
	since := func(createdAt time.Time, reactivatedAt *time.Time) {
		start := lo.FromPtrOr(reactivatedAt, createdAt)
		if earliest.IsZero() || start.Before(earliest) {
			earliest = start
		}
	}
	for _, hold := range st.Staff {
		since(hold.CreatedAt, hold.ReactivatedAt)
	}
	for _, hold := range st.Organization {
		since(hold.CreatedAt, hold.ReactivatedAt)
	}
	return earliest
}

// Reason is the reason a send is Held, "" when the Workspace may send.
func (st Standing) Reason() holdreason.Reason {
	switch {
	case st.Deletion != nil:
		return holdreason.WorkspacePendingDeletion
	case st.SuspendedAt != nil:
		return holdreason.WorkspaceSuspended
	case len(st.Staff) > 0 || len(st.Organization) > 0:
		return holdreason.StaffHold
	default:
		return ""
	}
}

// Holds is the Workspace's own list the owner sees: the pending-deletion Hold, if any, then the
// Staff holds. Suspension is not in it, it is the SuspendedAt field, and nor are the holds of the
// Organization, which are the Organization field.
func (st Standing) Holds() []*ent.Hold {
	if st.Deletion == nil {
		return st.Staff
	}
	return append([]*ent.Hold{st.Deletion}, st.Staff...)
}

// standingOf maps the Workspace row and the active Staff holds to the facts of holdstanding.Of
// (ADR 0312), which decides the sources, and the pending-deletion Hold it names back to a Hold.
func standingOf(ctx context.Context, ws *ent.Workspace, staff []*ent.Hold, organization []*ent.OrganizationHold, staffHonoured bool) Standing {
	facts := holdstanding.Workspace{SuspendedAt: ws.SuspendedAt, DiscardedAt: ws.DiscardedAt}
	if ws.DiscardedAt != nil {
		facts.EraseAt = workspaces.EraseDate(*ws.DiscardedAt)
	}
	decided := holdstanding.Of(facts, staff, organization, staffHonoured)
	st := Standing{SuspendedAt: decided.SuspendedAt, Staff: decided.Staff, Organization: decided.Organization}
	if d := decided.Deletion; d != nil {
		st.Deletion = &ent.Hold{
			Key:        KeyPendingDeletion,
			ReasonCode: string(holdreason.WorkspacePendingDeletion),
			Message:    Message(holdreason.WorkspacePendingDeletion).In(i18n.Of(ctx)),
			SetBy:      "system",
			CreatedAt:  d.DiscardedAt,
			ExpiresAt:  d.EraseAt,
		}
	}
	return st
}

// Holds answers the send path's "may this Workspace send now" from the standing, and sets and
// clears a Staff hold. The one thing that varies between editions is whether Staff holds are
// honoured (the `staff` license).
type Holds struct {
	client *scoped.Unscoped
	bus    *events.Bus
	// organizations refuses a hold on an Organization that does not exist.
	organizations *organizations.Module
	honoured      func() bool
	now           func() time.Time
}

// New builds the module. client is the raw client of the reads across Workspaces and of an
// Organization's holds; bus carries the change of an Organization's hold with its Audit entries;
// honoured reports whether Staff holds count at all (deletion and suspension always do); now is the
// clock a hold's expiry is read and checked against.
func New(client *scoped.Unscoped, bus *events.Bus, orgs *organizations.Module, honoured func() bool, now func() time.Time) *Holds {
	return &Holds{client: client, bus: bus, organizations: orgs, honoured: honoured, now: now}
}

// Standing is the standing of the scope's Workspace now, as this instance honours it: one query
// for its row and one for each kind of active Staff hold (none are read when they are not
// honoured).
func (h *Holds) Standing(ctx context.Context, s *scoped.Scoped) (Standing, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return Standing{}, err
	}
	return h.StandingWith(ctx, s, ws)
}

// StandingWith is Standing for a caller that already holds the scope's Workspace row ws: one query
// for its active Staff holds and one for its Organization's (none when they are not honoured).
func (h *Holds) StandingWith(ctx context.Context, s *scoped.Scoped, ws *ent.Workspace) (Standing, error) {
	honoured := h.honoured()
	var staff []*ent.Hold
	var organization []*ent.OrganizationHold
	if honoured {
		var err error
		staff, err = s.Hold().Query().Where(ActiveAt(h.now())).Order(enthold.ByKey()).All(ctx)
		if err != nil {
			return Standing{}, err
		}
		if ws.OrganizationID != nil {
			organization, err = s.QueryWorkspace().QueryOrganization().QueryHolds().
				Where(organizationActiveAt(h.now())).Order(entorganizationhold.ByKey()).All(ctx)
			if err != nil {
				return Standing{}, err
			}
		}
	}
	return standingOf(ctx, ws, staff, organization, honoured), nil
}

// StandingsWith is StandingWith of each Workspace row of wss, by Workspace id, whose active Staff
// holds it reads in one query for all of them, and their Organizations' in another (none when they
// are not honoured).
func (h *Holds) StandingsWith(ctx context.Context, wss []*ent.Workspace) (map[int64]Standing, error) {
	honoured := h.honoured()
	var staff map[int64][]*ent.Hold
	var organization map[int64][]*ent.OrganizationHold
	if honoured && len(wss) > 0 {
		rows, err := h.client.Hold.Query().
			Where(enthold.WorkspaceIDIn(lo.Map(wss, func(ws *ent.Workspace, _ int) int64 { return ws.ID })...), ActiveAt(h.now())).
			Order(enthold.ByWorkspaceID(), enthold.ByKey()).
			All(ctx)
		if err != nil {
			return nil, err
		}
		staff = lo.GroupBy(rows, func(r *ent.Hold) int64 { return r.WorkspaceID })
		organizationRows, err := h.client.OrganizationHold.Query().
			Where(entorganizationhold.OrganizationIDIn(lo.FilterMap(wss, func(ws *ent.Workspace, _ int) (int64, bool) {
				return lo.FromPtr(ws.OrganizationID), ws.OrganizationID != nil
			})...), organizationActiveAt(h.now())).
			Order(entorganizationhold.ByKey()).
			All(ctx)
		if err != nil {
			return nil, err
		}
		organization = lo.GroupBy(organizationRows, func(r *ent.OrganizationHold) int64 { return r.OrganizationID })
	}
	return lo.SliceToMap(wss, func(ws *ent.Workspace) (int64, Standing) {
		return ws.ID, standingOf(ctx, ws, staff[ws.ID], organization[lo.FromPtr(ws.OrganizationID)], honoured)
	}), nil
}

// ReasonOf is the reason a send is Held for the scope's Workspace, whose row is ws, "" when it may
// send. It is the send path's question, asked for every message, so it costs one query at most,
// which asks of the Workspace's holds and its Organization's at once.
func (h *Holds) ReasonOf(ctx context.Context, s *scoped.Scoped, ws *ent.Workspace) (holdreason.Reason, error) {
	honoured := h.honoured()
	if reason := standingOf(ctx, ws, nil, nil, honoured).Reason(); reason != "" || !honoured {
		return reason, nil
	}
	now := h.now()
	held, err := s.QueryWorkspace().Where(entworkspace.Or(
		entworkspace.HasHoldsWith(ActiveAt(now)),
		entworkspace.HasOrganizationWith(entorganization.HasHoldsWith(organizationActiveAt(now))),
	)).Exist(ctx)
	if err != nil {
		return "", fmt.Errorf("holds: freeze check: %w", err)
	}
	if held {
		return holdreason.StaffHold, nil
	}
	return "", nil
}
