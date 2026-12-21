package automations

import (
	"context"
	"errors"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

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
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/segmenttrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/segmentverdict"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/tagname"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

var _ = db.Declare(db.Fault("automation_segment_observations_cursor_contact",
	"an observation is read and written while holding the Contact's lock"))

// loadSegmentObservation completes write responses assembled by the shared versioned lifecycle.
func loadSegmentObservation(ctx context.Context, s *ent.Scoped, a *ent.Automation) error {
	if !active(a) || a.LiveVersion() == nil || a.LiveVersion().TriggerSegmentID == nil {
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

func (m *Module) prepareSegmentObservation(ctx context.Context, s *ent.Scoped, next, previous *ent.AutomationVersion, active bool, now time.Time) error {
	if next.TriggerSegmentID == nil && (previous == nil || previous.TriggerSegmentID == nil) {
		return nil
	}
	// The pinned Segment and version decide, not the Condition text or the Segment's name: a rename
	// keeps the observation, and a Publish that pins a new version starts a silent baseline (ADR 0316).
	if active && previous != nil && samePin(previous, next) {
		return nil
	}
	if err := deleteOccurrenceCursor(ctx, s, next.AutomationID); err != nil {
		return err
	}
	if next.TriggerSegmentID == nil {
		return nil
	}
	cond, err := pinnedCondition(ctx, s, next)
	if err != nil {
		return err
	}
	plan, zone, workspaceZone, err := segmentObservationPlan(ctx, s, cond)
	if err != nil {
		return err
	}
	matches, err := m.conditions.CompileSegmentAt(ctx, s, cond, condition.Observation{At: now, Zone: zone})
	if err != nil {
		return err
	}
	cursor, err := s.AutomationOccurrenceCursor().Create().SetAutomationID(next.AutomationID).
		SetSpanStartedAt(now).SetDecidedThroughAt(now).SetNillableWorkspaceZone(workspaceZone).Save(ctx)
	if err != nil {
		return err
	}
	return captureSegmentBaseline(ctx, s, cursor, plan, matches)
}

// captureSegmentBaseline reads the verdicts and their evidence cutoff in one MVCC
// snapshot at activation. Contacts or facts committed later are picked up by the
// first sweep. Hold key-share locks only to keep the baseline's Contact references
// valid if an Erasure runs before all the observation rows are inserted.
func captureSegmentBaseline(ctx context.Context, s *ent.Scoped, cursor *ent.AutomationOccurrenceCursor, plan condition.SegmentEntryObservation, matches predicate.Contact) error {
	actions := []string{systemevent.ContactTagged, systemevent.ContactUntagged, systemevent.ContactCreated}
	if plan.Window != nil {
		actions = []string{plan.Window.Action}
	}
	var rows []struct {
		ID        int64 `sql:"id"`
		Matches   *bool `sql:"matches"`
		Watermark int64 `sql:"watermark"`
	}
	err := s.Contact().Query().Unique(false).Modify(func(sel *sql.Selector) {
		match := sel.Clone().SetP(nil)
		matches(match)
		selector := sql.Dialect(sel.Dialect())
		facts := selector.Table(event.Table)
		latest := selector.Select(facts.C(event.FieldID)).From(facts).Where(sql.And(
			sql.ColumnsEQ(facts.C(event.FieldContactID), sel.C(contact.FieldID)),
			sql.ColumnsEQ(facts.C(event.FieldWorkspaceID), sel.C(contact.FieldWorkspaceID)),
			sql.In(facts.C(event.FieldAction), lo.ToAnySlice(actions)...),
		)).OrderBy(sql.Desc(facts.C(event.FieldID))).Limit(1)
		// raw sql: ent has no boolean projection of a Contact predicate or a correlated scalar subquery.
		sel.Select(sel.C(contact.FieldID)).
			AppendSelectExprAs(sql.ExprFunc(func(b *sql.Builder) {
				if match.P() == nil {
					b.WriteString("TRUE")
					return
				}
				b.Wrap(func(b *sql.Builder) { b.Join(match.P()) })
			}), "matches").
			AppendSelectExprAs(sql.ExprFunc(func(b *sql.Builder) {
				b.WriteString("COALESCE(").Wrap(func(b *sql.Builder) { b.Join(latest) }).WriteString(", 0)")
			}), "watermark").
			For(sql.LockKeyShare)
	}).Scan(ctx, &rows)
	if err != nil {
		return err
	}

	observations := s.AutomationSegmentObservation()
	for batch := range slices.Chunk(rows, candidatePage) {
		creates := make([]*ent.AutomationSegmentObservationScopedCreate, 0, len(batch))
		for _, row := range batch {
			verdict := segmentverdict.VerdictUnknown
			if row.Matches != nil {
				verdict = lo.Ternary(*row.Matches, segmentverdict.VerdictInside, segmentverdict.VerdictOutside)
			}
			creates = append(creates, observations.Create().SetCursorID(cursor.ID).SetContactID(row.ID).
				SetObservedAt(cursor.SpanStartedAt).SetVerdict(verdict).SetEventWatermark(row.Watermark))
		}
		if err := observations.CreateBulk(creates...).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

func segmentObservationPlan(ctx context.Context, s *ent.Scoped, cond conditiontree.Segment) (condition.SegmentEntryObservation, *time.Location, *string, error) {
	plan, err := condition.ObserveSegmentEntry(cond)
	if err != nil || plan.Window == nil {
		return plan, nil, nil, err
	}
	ws, err := s.Workspace(ctx)
	if err != nil {
		return plan, nil, nil, err
	}
	zone, err := timezone.Location(ws.Timezone)
	return plan, zone, ws.Timezone, err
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
				automation.HasLiveVersionWith(automationversion.TriggerSegmentIDNotNil()),
			)).Exec(ctx)
	return err
}

func (m *StepExecution) observeSegment(ctx context.Context, s *ent.Scoped, a *ent.Automation, now time.Time) error {
	cursor := a.Edges.OccurrenceCursor
	if cursor == nil || !now.After(cursor.DecidedThroughAt) {
		return nil
	}
	live := a.LiveVersion()
	cond, err := pinnedCondition(ctx, s, live)
	if err != nil {
		return err
	}
	plan, zone, workspaceZone, err := segmentObservationPlan(ctx, s, cond)
	if err != nil {
		return err
	}
	matches, err := m.conditions.CompileSegmentAt(ctx, s, cond, condition.Observation{At: now, Zone: zone})
	if err != nil {
		return err
	}
	gap := now.Sub(cursor.DecidedThroughAt) > lateBound
	scan := segmentScan{
		cursor: cursor, version: live, cond: cond, now: now, matches: matches, plan: plan, zone: zone,
		baseline: gap || !optional.Equal(cursor.WorkspaceZone, workspaceZone),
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
	err = moveCursor(ctx, s, cursor, cursorTick,
		cursorPosition(cursor.SpanStartedAt, now), observed{segmentAt: &now, segmentGap: gap, workspaceZone: workspaceZone})
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil // the cursor reset or moved after this sweep read it
	}
	return err
}

type segmentScan struct {
	cursor   *ent.AutomationOccurrenceCursor
	version  *ent.AutomationVersion
	cond     conditiontree.Segment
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
		return (entryAttempt{steps: m, automationID: scan.version.AutomationID, contactID: contactID}).enroll(ctx, ts, pub, origin{OccurredAt: scan.now},
			func(a *ent.Automation, _ *ent.Contact, o *origin) (bool, error) {
				if !active(a) || a.LiveVersion().TriggerSegmentID == nil || !samePin(a.LiveVersion(), scan.version) {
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
	if err != nil || scan.baseline || verdict != segmentverdict.VerdictInside {
		return false, err
	}
	if previous != nil && previous.Verdict != segmentverdict.VerdictOutside {
		return false, nil // unknown establishes no crossing in either direction
	}
	if evidence == nil {
		return false, nil
	}
	o.Cause = bySegment{observation: segmenttrigger.Entry{
		Version: *scan.version.TriggerSegmentVersion, ObservedAt: scan.now,
	}}
	o.Chain = evidence.AutomationChain
	return true, nil
}

func segmentVerdict(ctx context.Context, s *ent.Scoped, id int64, matches predicate.Contact) (segmentverdict.Verdict, error) {
	q := s.Contact().Query().Where(contact.ID(id))
	inside, err := q.Clone().Where(matches).Exist(ctx)
	if err != nil || inside {
		return segmentverdict.VerdictInside, err
	}
	outside, err := q.Where(contact.Not(matches)).Exist(ctx)
	if err != nil || outside {
		return segmentverdict.VerdictOutside, err
	}
	return segmentverdict.VerdictUnknown, nil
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
		// The activation snapshot and completed sweeps captured the existing Contacts.
		// A creation can commit after a snapshot even when its Event was stamped earlier.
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
func (scan segmentScan) clockEvidence(ctx context.Context, s *ent.Scoped, id int64, previous *ent.AutomationSegmentObservation, verdict segmentverdict.Verdict, conditions *condition.Module) (*ent.Event, int64, error) {
	window := scan.plan.Window
	q := s.Event().Query().Where(event.ContactID(id), event.Action(window.Action))
	ids, err := q.Clone().Order(ent.Desc(event.FieldID)).Limit(1).IDs(ctx)
	if err != nil || len(ids) == 0 {
		return nil, 0, err
	}
	next := ids[0]
	if scan.baseline || previous == nil || previous.Verdict != segmentverdict.VerdictOutside ||
		verdict != segmentverdict.VerdictInside {
		return nil, next, nil
	}
	before, err := conditions.CompileSegmentAt(ctx, s, scan.cond, condition.Observation{At: previous.ObservedAt, Zone: scan.zone})
	if err != nil {
		return nil, 0, err
	}
	past, err := segmentVerdict(ctx, s, id, before)
	if err != nil || past != segmentverdict.VerdictOutside {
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
	return fact.LinkedOnRecording && !events.WasHistory(fact) && !fact.SendLocked && !fact.Machine && !fact.ReactionSuppressed
}
