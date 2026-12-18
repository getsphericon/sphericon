package automations

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationoccurrencecursor"
	"github.com/getsphericon/sphericon/ent/automationsegmentobservation"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jsonvalue"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/vocabulary/segmenttrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/tagname"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

var _ = db.Declare(db.Fault("automation_segment_observations_cursor_contact",
	"an observation is read and written while holding the Contact's lock"))

// loadSegmentObservation completes write responses assembled by the shared versioned lifecycle.
func loadSegmentObservation(ctx context.Context, s *ent.Scoped, a *ent.Automation) error {
	if !active(a) || a.LiveVersion() == nil || a.LiveVersion().TriggerSegment == nil {
		return nil
	}
	cur, err := s.AutomationOccurrenceCursor().Query().
		Where(automationoccurrencecursor.AutomationID(a.ID)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil // a concurrent Deactivate retired this span
	}
	a.Edges.OccurrenceCursor = cur
	return err
}

func prepareSegmentObservation(ctx context.Context, s *ent.Scoped, next, previous *ent.AutomationVersion, active bool, now time.Time) error {
	if next.TriggerSegment == nil && (previous == nil || previous.TriggerSegment == nil) {
		return nil
	}
	if active && previous != nil && previous.TriggerSegment != nil && next.TriggerSegment != nil &&
		jsonvalue.Same(previous.TriggerSegment.Condition, next.TriggerSegment.Condition) {
		return nil
	}
	if err := deleteOccurrenceCursor(ctx, s, next.AutomationID); err != nil {
		return err
	}
	if next.TriggerSegment == nil {
		return nil
	}
	return s.AutomationOccurrenceCursor().Create().SetAutomationID(next.AutomationID).
		SetSpanStartedAt(now).SetDecidedThroughAt(now).Exec(ctx)
}

func deleteOccurrenceCursor(ctx context.Context, s *ent.Scoped, automationID int64) error {
	_, err := s.AutomationOccurrenceCursor().Delete().Where(automationoccurrencecursor.AutomationID(automationID)).Exec(ctx)
	return err
}

func clearSegmentObservation(ctx context.Context, s *ent.Scoped, automationID int64) error {
	// Date cursors are reset by Publish. Delete a Segment cursor and its Contact observations
	// together so a pending worker's cursor cannot name a reactivated span.
	_, err := s.AutomationOccurrenceCursor().Delete().
		Where(automationoccurrencecursor.AutomationID(automationID),
			automationoccurrencecursor.HasAutomationWith(
				automation.HasLiveVersionWith(automationversion.TriggerSegmentNotNil()),
			)).Exec(ctx)
	return err
}

func (m *StepExecution) observeSegment(ctx context.Context, s *ent.Scoped, a *ent.Automation, now time.Time) error {
	cursor := a.Edges.OccurrenceCursor
	if cursor == nil || !now.After(cursor.DecidedThroughAt) {
		return nil
	}
	live := a.LiveVersion()
	cond := live.TriggerSegment.Condition
	plan, err := condition.ObserveSegmentEntry(cond)
	if err != nil {
		return err
	}
	var workspaceZone *string
	var zone *time.Location
	if plan.Window != nil {
		ws, err := s.Workspace(ctx)
		if err != nil {
			return err
		}
		workspaceZone = ws.Timezone
		zone, err = timezone.Location(workspaceZone)
		if err != nil {
			return err
		}
	}
	matches, err := m.conditions.CompileSegmentAt(ctx, s, cond, now, zone)
	if err != nil {
		return err
	}
	gap := now.Sub(cursor.DecidedThroughAt) > lateBound
	scan := segmentScan{
		cursor: cursor, version: live, now: now, matches: matches, plan: plan, zone: zone,
		baseline: cursor.SegmentObservedAt == nil || gap || !optional.Equal(cursor.WorkspaceZone, workspaceZone),
	}
	for after := int64(0); ; {
		ids, err := s.Contact().Query().Where(contact.IDGT(after)).
			Order(ent.Asc(contact.FieldID)).Limit(candidatePage).IDs(ctx)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if err := m.observeSegmentContact(ctx, s, scan, id); err != nil {
				return err
			}
		}
		if len(ids) < candidatePage {
			break
		}
		after = ids[len(ids)-1]
	}
	err = moveCursor(ctx, s, cursor.ID, cursorTick, positionOf(cursor),
		cursorPosition(cursor.SpanStartedAt, now), observed{segmentAt: &now, segmentGap: gap, workspaceZone: workspaceZone})
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil // the cursor reset or moved after this sweep read it
	}
	return err
}

type segmentScan struct {
	cursor   *ent.AutomationOccurrenceCursor
	version  *ent.AutomationVersion
	now      time.Time
	matches  predicate.Contact
	plan     condition.SegmentEntryObservation
	zone     *time.Location
	baseline bool
}

func (m *StepExecution) observeSegmentContact(ctx context.Context, s *ent.Scoped, scan segmentScan, contactID int64) error {
	_, err := m.start(ctx, s, func(ts *ent.Scoped, pub events.Publisher) (entered, error) {
		if scan.plan.Window != nil {
			// Take the stronger Contact lock before enrollment takes any other lock.
			if _, err := contactlock.New().LockForObservation(ctx, ts, contactID); ent.IsNotFound(err) {
				return entered{}, ent.ErrNotInWorkspace
			} else if err != nil {
				return entered{}, err
			}
		}
		return m.enroll(ctx, ts, pub, scan.version.AutomationID, contactID, origin{OccurredAt: scan.now},
			func(a *ent.Automation, _ *ent.Contact, o *origin) (bool, error) {
				if !active(a) || a.LiveVersion().TriggerSegment == nil {
					return false, nil
				}
				cur, err := ts.AutomationOccurrenceCursor().Get(ctx, scan.cursor.ID)
				if ent.IsNotFound(err) {
					return false, nil
				}
				if err != nil || !cur.DecidedThroughAt.Equal(scan.cursor.DecidedThroughAt) {
					return false, err
				}
				seen := scan
				seen.version = a.LiveVersion()
				return seen.contact(ctx, ts, contactID, o, m.conditions)
			})
	})
	if errors.Is(err, ent.ErrNotInWorkspace) {
		return nil // the Contact or Automation went away after the page was read
	}
	return err
}

func (scan segmentScan) contact(ctx context.Context, s *ent.Scoped, id int64, o *origin, conditions *condition.Module) (bool, error) {
	q := s.AutomationSegmentObservation().Query().
		Where(automationsegmentobservation.CursorID(scan.cursor.ID), automationsegmentobservation.ContactID(id))
	previous, err := q.Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return false, err
	}
	if previous != nil && !scan.now.After(previous.ObservedAt) {
		return false, nil
	}
	verdict, err := segmentVerdict(ctx, s, id, scan.matches)
	if err != nil {
		return false, err
	}
	var cutoff int64
	if previous != nil {
		cutoff = previous.EventWatermark
	}
	var evidence *ent.Event
	var next int64
	if scan.plan.Window != nil {
		evidence, next, err = scan.clockEvidence(ctx, s, id, previous, verdict, conditions)
	} else {
		evidence, next, err = scan.tagEvidence(ctx, s, id, cutoff, previous == nil)
	}
	if err != nil {
		return false, err
	}
	if previous == nil {
		err = s.AutomationSegmentObservation().Create().SetCursorID(scan.cursor.ID).
			SetContactID(id).SetObservedAt(scan.now).SetVerdict(verdict).SetEventWatermark(next).Exec(ctx)
	} else {
		err = s.AutomationSegmentObservation().UpdateOneID(previous.ID).
			SetObservedAt(scan.now).SetVerdict(verdict).SetEventWatermark(next).Exec(ctx)
	}
	if err != nil || scan.baseline || verdict != automationsegmentobservation.VerdictInside {
		return false, err
	}
	if previous != nil && previous.Verdict != automationsegmentobservation.VerdictOutside {
		return false, nil // unknown establishes no crossing in either direction
	}
	if evidence == nil {
		return false, nil
	}
	o.Cause = bySegment{observation: segmenttrigger.Entry{
		Revision: scan.version.TriggerSegment.Revision, ObservedAt: scan.now,
	}}
	o.Chain = evidence.AutomationChain
	return true, nil
}

func segmentVerdict(ctx context.Context, s *ent.Scoped, id int64, matches predicate.Contact) (automationsegmentobservation.Verdict, error) {
	q := s.Contact().Query().Where(contact.ID(id))
	inside, err := q.Clone().Where(matches).Exist(ctx)
	if err != nil || inside {
		return automationsegmentobservation.VerdictInside, err
	}
	outside, err := q.Where(contact.Not(matches)).Exist(ctx)
	if err != nil || outside {
		return automationsegmentobservation.VerdictOutside, err
	}
	return automationsegmentobservation.VerdictUnknown, nil
}

func (scan segmentScan) tagEvidence(ctx context.Context, s *ent.Scoped, id, cutoff int64, newContact bool) (*ent.Event, int64, error) {
	q := s.Event().Query().Where(event.ContactID(id), event.IDGT(cutoff),
		event.ActionIn(systemevent.ContactTagged, systemevent.ContactUntagged, systemevent.ContactCreated)).
		Order(ent.Desc(event.FieldID))
	if scan.baseline {
		ids, err := q.Limit(1).IDs(ctx)
		if err != nil || len(ids) == 0 {
			return nil, cutoff, err
		}
		return nil, ids[0], nil
	}
	facts, err := q.All(ctx)
	if err != nil || len(facts) == 0 {
		return nil, cutoff, err
	}
	var decisive *ent.Event
	var created *ent.Event
	for _, fact := range facts {
		if fact.Action == systemevent.ContactCreated {
			created = fact
			continue
		}
		name, _ := fact.Properties[events.TagProperty].(string)
		if !slices.Contains(scan.plan.Tags, tagname.Key(name)) {
			continue
		}
		if decisive != nil || !usableSegmentFact(fact) {
			return nil, facts[0].ID, nil // coalesced or silent changes only update the baseline
		}
		decisive = fact
	}
	if newContact {
		// A complete sweep already visited the existing Contacts. A concurrent creation can
		// commit after that sweep read its page even when its Event was stamped earlier.
		if created == nil || !usableSegmentFact(created) {
			return nil, facts[0].ID, nil
		}
		if decisive == nil {
			decisive = created
		}
	}
	return decisive, facts[0].ID, nil
}

// clockEvidence proves that the same Event history moves across the window, and finds
// the last purchase to expire. The purchase must already have been observed. When two
// purchases share the decisive timestamp there is no single origin to carry into entry.
func (scan segmentScan) clockEvidence(ctx context.Context, s *ent.Scoped, id int64, previous *ent.AutomationSegmentObservation, verdict automationsegmentobservation.Verdict, conditions *condition.Module) (*ent.Event, int64, error) {
	window := scan.plan.Window
	q := s.Event().Query().Where(event.ContactID(id), event.Action(window.Action))
	ids, err := q.Clone().Order(ent.Desc(event.FieldID)).Limit(1).IDs(ctx)
	if err != nil || len(ids) == 0 {
		return nil, 0, err
	}
	next := ids[0]
	if scan.baseline || previous == nil || previous.Verdict != automationsegmentobservation.VerdictOutside ||
		verdict != automationsegmentobservation.VerdictInside {
		return nil, next, nil
	}
	before, err := conditions.CompileSegmentAt(ctx, s, scan.version.TriggerSegment.Condition, previous.ObservedAt, scan.zone)
	if err != nil {
		return nil, 0, err
	}
	past, err := segmentVerdict(ctx, s, id, before)
	if err != nil || past != automationsegmentobservation.VerdictOutside {
		return nil, next, err
	}
	from := condition.EventWindowStart(previous.ObservedAt, window.Days, scan.zone)
	until := condition.EventWindowStart(scan.now, window.Days, scan.zone)
	expired, err := q.Where(event.OccurredAtGTE(from), event.OccurredAtLT(until)).
		Order(ent.Desc(event.FieldOccurredAt)).Limit(2).All(ctx)
	if err != nil || len(expired) == 0 {
		return nil, next, err
	}
	last := expired[0]
	if last.ID > previous.EventWatermark || !usableSegmentFact(last) ||
		(len(expired) > 1 && last.OccurredAt.Equal(expired[1].OccurredAt)) {
		return nil, next, nil
	}
	return last, next, nil
}

func usableSegmentFact(fact *ent.Event) bool {
	return fact.LinkedOnRecording && !events.WasHistory(fact) && !fact.SendLocked && !fact.Machine
}
