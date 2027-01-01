package visitors

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitstart"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// ActionPageView is the action of a page a person saw, as the tracker and an Event source report it.
const ActionPageView = "page.view"

// recordVisit records the visit evt, which the tracker says has started. Two tabs opened at once, or
// a browser that keeps nothing, may each say so: a visit the Visitor's last one goes on with is
// accepted and not recorded again. The key it comes with is public, so what is kept is read here
// (visitstart.ReadProperties), whoever sent it.
func (c *collection) recordVisit(ctx context.Context, evt CollectEventInput) error {
	entry, ok := visitstart.ReadProperties(evt.Properties)
	if !ok {
		return eventintake.Reject(i18n.Msg(i18n.ErrorsVisitUrlInvalid, nil))
	}
	ref := events.VisitorRef{VisitorID: strings.TrimSpace(evt.VisitorID)}
	ev := &contactevents.VisitStarted{
		WorkspaceID: c.scoped.WorkspaceID(), VisitorID: ref.VisitorID,
		Properties: entry.Properties(), OccurredAt: c.happened(evt.OccurredAt),
		DedupID: events.DedupKey(events.SourceCollect, c.scoped.WorkspaceID(), evt.ClientEventID),
	}
	if err := c.module.bus.WithinScopedTx(ctx, c.scoped, func(ts *scoped.Scoped) error {
		return eventintake.Refusal(c.module.bus.ReserveAndPublishIn(ctx, ts, ev, func(ctx context.Context, available bool) (bool, error) {
			if !available {
				trackingintake.Duplicate(ctx)
				return false, nil
			}
			// It also locks the Visitor, so of two visits at once the later one sees the earlier.
			who, err := resolveIdentity(ctx, ts, Ref{VisitorID: ref.VisitorID}, c.now)
			if err != nil {
				return false, err
			}
			ev.ContactID, ev.SubjectID, ev.Email, ev.Phone = who.ContactID, who.SubjectID, who.Email, who.Phone
			trackingintake.Attribute(ctx, who.ContactID)
			current, err := visitAround(ctx, ts, ref.EventMatch(), ev.OccurredAt, func(started time.Time) (bool, error) {
				return ev.OccurredAt.Sub(started) < visitstart.Idle, nil
			})
			if err != nil {
				return false, err
			}
			if !visitstart.Starts(current, entry) {
				trackingintake.Duplicate(ctx)
				return false, nil
			}
			return true, nil
		}))
	}); err != nil {
		return err
	}
	trackingintake.Committed(ctx)
	return nil
}

// StartVisitIn records the visit that page, a page an Event source reports, starts, if it starts
// one, inside the transaction ts is bound to and before page itself is published. The visit is of
// whom page is and happened with it; ctx carries the cause page is published under. A page without
// a web address starts none.
func (m *Module) StartVisitIn(ctx context.Context, ts *scoped.Scoped, page *events.CollectedEvent) error {
	entry, ok := visitstart.ReadProperties(page.Properties)
	if !ok {
		return nil
	}
	at := page.OccurredAt
	if at.IsZero() {
		at = m.now()
	}
	theirs := events.VisitorRef{EventSourceID: &page.EventSourceID, VisitorID: page.VisitorID}.EventMatch()
	switch {
	case page.ContactID != 0:
		// Two pages of one Contact at once: the later one sees the visit of the earlier. The pages of a
		// Visitor wait for each other on its row (SeeIn).
		if err := m.bus.LockIn(ctx, ts, postgres.WorkspaceKey("contact-visits", page.ContactID)); err != nil {
			return fmt.Errorf("lock the visits of the Contact: %w", err)
		}
		theirs = event.ContactID(page.ContactID)
	case page.VisitorID == "":
		return nil
	}
	current, err := visitAround(ctx, ts, theirs, at, func(started time.Time) (bool, error) {
		return activeSince(ctx, ts, theirs, started, at)
	})
	if err != nil {
		return err
	}
	if !visitstart.Starts(current, entry) {
		return nil
	}
	visit := &contactevents.VisitStarted{CollectedEvent: *page}
	visit.Action, visit.Properties, visit.OccurredAt = "", entry.Properties(), at
	return m.bus.PublishIn(ctx, ts, visit)
}

// activeSince says whether the browser of the Events theirs matches was active from the time from to
// the time to without a pause of visitstart.Idle. Each step back is the longest the pause allows, so
// two of them cover at least that time.
func activeSince(ctx context.Context, s *scoped.Scoped, theirs predicate.Event, from, to time.Time) (bool, error) {
	for to.Sub(from) >= visitstart.Idle {
		// A server may name the Contact too, so of its Events only the pages and those of a Visitor say
		// that its browser was active.
		earlier, err := s.Event().Query().Where(
			theirs, event.OccurredAtGT(to.Add(-visitstart.Idle)), event.OccurredAtLT(to),
			event.Or(event.ActionIn(ActionPageView, systemevent.VisitStarted), event.VisitorIDNotNil()),
		).Order(ent.Asc(event.FieldOccurredAt, event.FieldID)).First(ctx)
		if ent.IsNotFound(err) {
			return false, nil
		}
		if err != nil {
			return false, fmt.Errorf("look for the activity before a page: %w", err)
		}
		to = earlier.OccurredAt
	}
	return true, nil
}

// visitAround is the visit, of the Events theirs matches, that was on at the time at: the last one
// started by then, if goesOn says it still was, or else the first one within visitstart.Idle after it,
// for a client may report out of order. It is nil when there is none.
func visitAround(ctx context.Context, s *scoped.Scoped, theirs predicate.Event, at time.Time, goesOn func(started time.Time) (bool, error)) (*visitstart.Entry, error) {
	visits := func() *ent.EventQuery { return s.Event().Query().Where(theirs, event.Action(systemevent.VisitStarted)) }
	row, err := visits().Where(event.OccurredAtLTE(at)).Order(ent.Desc(event.FieldOccurredAt, event.FieldID)).First(ctx)
	on := false
	if err == nil {
		on, err = goesOn(row.OccurredAt)
	}
	if err == nil && !on || ent.IsNotFound(err) {
		row, err = visits().Where(event.OccurredAtGT(at), event.OccurredAtLT(at.Add(visitstart.Idle))).
			Order(ent.Asc(event.FieldOccurredAt, event.FieldID)).First(ctx)
	}
	if ent.IsNotFound(err) {
		return nil, nil //nolint:nilnil // no visit is a finding, which visitstart.Starts reads as such
	}
	if err != nil {
		return nil, fmt.Errorf("find the visit of the time: %w", err)
	}
	kept := visitstart.Kept(row.Properties)
	return &kept, nil
}
