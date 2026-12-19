// Package holds reads Staff holds (ADR 0009): the reversible freezes a service sets
// on a Workspace's outbound sending. It is the one place that decides a hold is active,
// so the send path, the site API and the console agree: a hold is active while its
// expiry is after the clock, and a lapsed one is ignored at once, with no cleanup job.
//
// It also sets (idempotently) and clears a hold for the service endpoints (ee/api/staff, through
// the module ee/domain/insights/workspaceoversight), which only authorize and validate. It works through the scoped client, and holds the raw client only for StandingsWith, the one read across Workspaces.
package holds

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	enthold "github.com/getsphericon/sphericon/ent/hold"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/holdstanding"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// Message words a Workspace-level reason for a human, "" for any other reason. Outbound
// send's Detail reads it, so every surface that reports a Held outcome agrees.
func Message(reason holdreason.Reason) string {
	switch reason {
	case holdreason.WorkspaceSuspended:
		return "sending is suspended for this workspace"
	case holdreason.WorkspacePendingDeletion:
		return "this workspace is deleted and pending erasure"
	case holdreason.StaffHold:
		return "sending is on hold for this workspace"
	case holdreason.NoIntegration, holdreason.UnverifiedDomain, holdreason.ProviderStopped, holdreason.ProviderRefused, holdreason.HighBounces, holdreason.ContentRefused:
		// A source-level reason: Outbound send words it (outboundmessages.HoldDetail).
	}
	return ""
}

// ActiveAt is the one rule for an active hold: its expiry is after now. It exists only as
// this SQL predicate; every read passes it.
func ActiveAt(now time.Time) predicate.Hold { return enthold.ExpiresAtGT(now) }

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
	// Staff are the active Staff holds by key: none without the `staff` license.
	Staff []*ent.Hold
}

// StaffSince is the earliest start among the current Staff holds, zero when none is active.
func (st Standing) StaffSince() time.Time {
	var earliest time.Time
	for _, hold := range st.Staff {
		start := hold.CreatedAt
		if hold.ReactivatedAt != nil {
			start = *hold.ReactivatedAt
		}
		if earliest.IsZero() || start.Before(earliest) {
			earliest = start
		}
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
	case len(st.Staff) > 0:
		return holdreason.StaffHold
	default:
		return ""
	}
}

// Holds is the list the owner sees: the pending-deletion Hold, if any, then the Staff
// holds. Suspension is not in it: it is the SuspendedAt field.
func (st Standing) Holds() []*ent.Hold {
	if st.Deletion == nil {
		return st.Staff
	}
	return append([]*ent.Hold{st.Deletion}, st.Staff...)
}

// standingOf maps the Workspace row and its active Staff holds to the facts of holdstanding.Of
// (ADR 0312), which decides the sources, and the pending-deletion Hold it names back to a Hold.
func standingOf(ws *ent.Workspace, staff []*ent.Hold, staffHonoured bool) Standing {
	facts := holdstanding.Workspace{SuspendedAt: ws.SuspendedAt, DiscardedAt: ws.DiscardedAt}
	if ws.DiscardedAt != nil {
		facts.EraseAt = workspaces.EraseDate(*ws.DiscardedAt)
	}
	held := make(map[string]*ent.Hold, len(staff))
	holds := make([]holdstanding.Hold, len(staff))
	for i, h := range staff {
		held[h.Key] = h
		holds[i] = holdstanding.Hold{Key: h.Key}
	}
	decided := holdstanding.Of(facts, holds, staffHonoured)
	st := Standing{SuspendedAt: decided.SuspendedAt}
	for _, h := range decided.Staff {
		st.Staff = append(st.Staff, held[h.Key])
	}
	if d := decided.Deletion; d != nil {
		st.Deletion = &ent.Hold{
			Key:        KeyPendingDeletion,
			ReasonCode: string(holdreason.WorkspacePendingDeletion),
			Message:    Message(holdreason.WorkspacePendingDeletion),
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
	client    *ent.Unscoped
	honoured  func() bool
	maxExpiry time.Duration
	now       func() time.Time
}

// New builds the module. client is the raw client of StandingsWith, the one read across Workspaces;
// honoured reports whether Staff holds count at all (deletion and
// suspension always do); maxExpiry is how far ahead of the clock a set may put a hold's expiry
// (SPHERICON_STAFF_HOLD_MAX_EXPIRY; zero is DefaultMaxExpiry); now is the clock a hold's expiry is
// read and checked against.
func New(client *ent.Unscoped, honoured func() bool, maxExpiry time.Duration, now func() time.Time) *Holds {
	if maxExpiry <= 0 {
		maxExpiry = DefaultMaxExpiry
	}
	return &Holds{client: client, honoured: honoured, maxExpiry: maxExpiry, now: now}
}

// Standing is the standing of the scope's Workspace now, as this instance honours it: one query
// for its row and one for its active Staff holds (none are read when they are not honoured).
func (h *Holds) Standing(ctx context.Context, s *ent.Scoped) (Standing, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return Standing{}, err
	}
	return h.StandingWith(ctx, s, ws)
}

// StandingWith is Standing for a caller that already holds the scope's Workspace row ws: one query,
// for its active Staff holds (none when they are not honoured).
func (h *Holds) StandingWith(ctx context.Context, s *ent.Scoped, ws *ent.Workspace) (Standing, error) {
	honoured := h.honoured()
	var staff []*ent.Hold
	if honoured {
		var err error
		staff, err = s.Hold().Query().Where(ActiveAt(h.now())).Order(enthold.ByKey()).All(ctx)
		if err != nil {
			return Standing{}, err
		}
	}
	return standingOf(ws, staff, honoured), nil
}

// StandingsWith is StandingWith of each Workspace row of wss, by Workspace id, whose active Staff
// holds it reads in one query for all of them (none when they are not honoured).
func (h *Holds) StandingsWith(ctx context.Context, wss []*ent.Workspace) (map[int64]Standing, error) {
	honoured := h.honoured()
	staff := map[int64][]*ent.Hold{}
	if honoured && len(wss) > 0 {
		rows, err := h.client.Hold.Query().
			Where(enthold.WorkspaceIDIn(lo.Map(wss, func(ws *ent.Workspace, _ int) int64 { return ws.ID })...), ActiveAt(h.now())).
			Order(enthold.ByWorkspaceID(), enthold.ByKey()).
			All(ctx)
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			staff[r.WorkspaceID] = append(staff[r.WorkspaceID], r)
		}
	}
	return lo.SliceToMap(wss, func(ws *ent.Workspace) (int64, Standing) {
		return ws.ID, standingOf(ws, staff[ws.ID], honoured)
	}), nil
}

// ReasonOf is the reason a send is Held for the scope's Workspace, whose row is ws, "" when it may
// send.
func (h *Holds) ReasonOf(ctx context.Context, s *ent.Scoped, ws *ent.Workspace) (holdreason.Reason, error) {
	st, err := h.StandingWith(ctx, s, ws)
	if err != nil {
		return "", fmt.Errorf("holds: freeze check: %w", err)
	}
	return st.Reason(), nil
}
