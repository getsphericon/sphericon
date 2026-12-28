package automations

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/matchercheck"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/stepcheck"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/automationversionbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Wait for event (ADR 0124) holds an Enrollment until an Event it awaits arrives or its timeout
// passes. Reaching it records its deadline as a wait's due moment (arrive), so its job runs at the
// deadline (timeout); an Event recorded meanwhile wakes the Enrollment at once (wake). Both move it
// off the Step by the compare-and-set on its cursor (advanceRun), so the first to commit wins and
// the other changes nothing.

// validateWaitForEvent checks a Wait for event on its own (ADR 0124, ADR 0136): its timeout and its
// name are within the contract's bounds (automationversionbounds.WaitForEventTimeout, and the name's form in the
// kernel's form); and it awaits at least one Event matcher, each one a matcher an
// Automation may wait on, and none twice. What the matchers' filters and
// its Condition name in the Workspace is checkWaits'. Whether its name is its own across the
// Automation is stepcheck.Names' and checkStepNamesHeld's, and whether an exit or goal ends the
// Enrollment on what it awaits is checkAwaitedEndings'. One on an Event takes no unknown path, which
// it could never take; whether the message one on an open or a click names can come before it is
// stepcheck.Messages', and its unknown path is Publish's (stepcheck.UnknownPaths).
func validateWaitForEvent(st *automationstep.Step, w automationstep.WaitForEvent) error {
	if w.TimeoutSeconds < automationversionbounds.WaitForEventTimeoutMin {
		return refuseAt(st, fieldname.TimeoutSeconds, i18n.Msg(i18n.ReasonsWaitEventMinTimeout, map[string]any{"Got": w.TimeoutSeconds, i18n.ArgCount: automationversionbounds.WaitForEventTimeoutMin}))
	}
	if err := refuseRule(stepcheck.Name(st, stepBounds, w.Name)); err != nil {
		return err
	}
	switch a := w.Awaits.(type) {
	case automationstep.AwaitedEvent:
		if w.Unknown != nil {
			return refuse(st, i18n.Msg(i18n.ReasonsWaitEventNoUnknown, nil))
		}
		err := validation.MinItems(fieldname.Matchers, len(a.Matchers), automationversionbounds.AwaitedMatchersMinItems)
		if bound, ok := boundRefusal(err); ok {
			return &stepRefusalError{step: st.ID, bound: bound, boundAt: validation.Nested(fieldname.Awaits, bound.Field())}
		}
		var seen []eventmatcher.Matcher
		for i, matcher := range a.Matchers {
			matcher = matcher.Normalized()
			if wrong := matcher.Selection().Check(systemevent.UseWait); wrong != nil {
				return refuseAt(st, matcherField(i, validation.Nested(fieldname.Selection, matchercheck.Field(wrong.Field))), i18n.Msg(i18n.ReasonsAwaitedEvent, map[string]any{i18n.ArgWhy: validation.SelectionReason(wrong)}))
			}
			if matcher.Filter != nil {
				if size := matcher.Filter.Size(); size > rules.MaxConditionNodes {
					return refuseAt(st, matcherField(i, fieldname.Filter), i18n.Msg(i18n.ReasonsFilterTooBig, map[string]any{i18n.ArgCount: rules.MaxConditionNodes, "Got": size}))
				}
				if _, err := matchercheck.Compile(matcher, *matcher.Filter); err != nil {
					at := matcherField(i, fieldname.Filter)
					if fields, ok := errors.AsType[*validation.FieldsError](err); ok {
						return refuseContent(st, fields.Under(at))
					}
					return refuseAt(st, at, i18n.Msg(i18n.ReasonsAwaitedEventFilter, map[string]any{i18n.ArgWhy: validation.TextOf(err)}))
				}
			}
			if slices.ContainsFunc(seen, func(o eventmatcher.Matcher) bool { return matchercheck.Same(o, matcher) }) {
				return refuseAt(st, matcherField(i, validation.Nested(fieldname.Selection, fieldname.Action)), i18n.Msg(i18n.ReasonsAwaitedTwice, map[string]any{"Action": matcher.Action}))
			}
			seen = append(seen, matcher)
		}
	case automationstep.AwaitedMessage:
	case nil:
		return refuse(st, i18n.Msg(i18n.ReasonsWaitEventNeedsAwaited, nil))
	}
	return nil
}

// matcherField is the field of a Wait for event the key of its i-th matcher is,
// `awaits.matchers[1].action`.
func matcherField(i int, key string) string {
	return validation.Nested(validation.Nested(fieldname.Awaits, fieldpath.Index(fieldname.Matchers, i)), key)
}

// checkWaits checks what each Wait for event of the tree awaits against the Workspace: a matcher's
// filter names only the Tags, Custom fields, Broadcasts and Automations it has (checkNamed), and
// its Condition is checked as a Branch path's is, bounded as a Rule's (condition.Module
// .CheckWaitForEvent). A refusal names the matcher's filter or the Condition; one of a Broadcast or Automation the Workspace
// does not have is ErrUnknownSender (ADR 0153).
func (m *DefinitionChecks) checkWaits(ctx context.Context, s *ent.Scoped, steps automationstep.Path) error {
	for st, w := range automationstep.WaitsForEvents(steps) {
		for i, matcher := range w.Matchers() {
			refusal := func(why i18n.Text) error {
				return refuseAt(st, matcherField(i, fieldname.Filter), i18n.Msg(i18n.ReasonsAwaitedEvent, map[string]any{i18n.ArgWhy: why}))
			}
			at := i18n.Msg(i18n.ReasonsStep, map[string]any{i18n.ArgStep: st.ID, "Kind": st.Kind(), i18n.ArgWhy: i18n.Msg(i18n.ReasonsAwaitedEvent, map[string]any{i18n.ArgWhy: i18n.Raw("")})})
			if err := m.checkNamed(ctx, s, matcher, at, refusal); err != nil {
				return err
			}
		}
		cond := w.Condition()
		if cond == nil {
			continue
		}
		check := func(ctx context.Context, s *ent.Scoped) error { return m.conditions.CheckWaitForEvent(ctx, s, *cond) }
		refusal := func(why i18n.Text) error {
			return refuseAt(st, validation.Nested(fieldname.Awaits, fieldname.Condition), why)
		}
		at := i18n.Msg(i18n.ReasonsCondition, map[string]any{i18n.ArgWhy: i18n.Raw("")})
		c := conditionCheck{step: st, group: cond.Group, check: check, refusal: refusal, at: at, sizeAt: i18n.Raw("")}
		if err := c.validate(ctx, s, m.senders); err != nil {
			return err
		}
	}
	return nil
}

// checkStepNamesHeld refuses, naming the Step, a Wait for event or an HTTP step that the steps
// rename, or that takes a name another named Step id holds, in any version of the Automation
// automationID, the draft being written over and a Step removed since included (ADR 0136, ADR
// 0161): a name belongs to one Step id for the Automation's whole life, so `awaited.<name>` or
// `http.<name>` never means two Steps. Called under the Workspace lock, so a concurrent save of the
// Automation cannot slip a version past it.
func checkStepNamesHeld(ctx context.Context, s *ent.Scoped, automationID int64, steps automationstep.Path) error {
	versions, err := s.AutomationVersion().Query().
		Where(automationversion.AutomationID(automationID)).
		Select(automationversion.FieldSteps).
		All(ctx)
	if err != nil {
		return err
	}
	nameOf := map[automationstep.ID]string{}
	holderOf := map[string]automationstep.ID{}
	for _, v := range versions {
		for st, n := range automationstep.NamedSteps(v.Steps) {
			nameOf[st.ID], holderOf[n.StepName()] = n.StepName(), st.ID
		}
	}
	for st, n := range automationstep.NamedSteps(steps) {
		name := n.StepName()
		if was, ok := nameOf[st.ID]; ok && was != name {
			return refuseAt(st, fieldname.Name, i18n.Msg(i18n.ReasonsStepNameFixed, map[string]any{i18n.ArgName: was}))
		}
		if holder, ok := holderOf[name]; ok && holder != st.ID {
			return refuseAt(st, fieldname.Name, i18n.Msg(i18n.ReasonsNameTakenInVersion, map[string]any{i18n.ArgName: name, i18n.ArgStep: holder}))
		}
	}
	return nil
}

// checkAwaitedEndings refuses, naming its matcher, or its engagement when it awaits an open or a
// click, a Wait for event that awaits an action an exit or the goal of the definition matches with no
// filter (ADR 0124 as amended by ADR 0133): every such Event ends the Enrollment first, so `arrived`
// could never be taken. One with a filter is allowed, since an Event it does not match still arrives.
// A scoped opt-out exit can also miss an Event.
func checkAwaitedEndings(def definition) error {
	ending := slices.Clone(def.exits)
	if def.goal != nil {
		ending = append(ending, *def.goal)
	}
	ends := func(action string, on []channels.Channel) bool {
		return slices.ContainsFunc(ending, func(m eventmatcher.Matcher) bool {
			return m.Action == action && m.Filter == nil && !m.CoversAutomationEmail && lo.Every(m.SelectedChannels(), on)
		})
	}
	for st, w := range automationstep.WaitsForEvents(def.steps) {
		refusal := func(field, action string) error {
			return refuseAt(st, field, i18n.Msg(i18n.ReasonsAwaitsEndedAction, map[string]any{"Action": action}))
		}
		for i, matcher := range w.Matchers() {
			if ends(matcher.Action, matcher.SelectedChannels()) {
				return refusal(matcherField(i, validation.Nested(fieldname.Selection, fieldname.Action)), matcher.Action)
			}
		}
		awaited, onMessage := w.Message()
		if !onMessage {
			continue
		}
		channel, sends := sendChannel(def.steps, awaited.Step)
		if !sends {
			continue // stepcheck.Messages refuses it
		}
		for _, action := range engagementActions(awaited.Engagement, channel) {
			if ends(action, []channels.Channel{channel}) {
				return refusal(validation.Nested(fieldname.Awaits, fieldname.Engagement), action)
			}
		}
	}
	return nil
}

// sendChannel is the Channel the send Step of the id in the tree sends on; false for a Step that is
// not there or sends nothing.
func sendChannel(steps automationstep.Path, id automationstep.ID) (channels.Channel, bool) {
	st, ok := automationstep.NewIndex(steps).Step(id)
	if !ok {
		return "", false
	}
	return st.Kind().Channel()
}

// anyMatcher is the predicate that a stored Event matches one of the matchers (condition.EventMatching): its
// action and its properties passing the matcher's filter, which Postgres runs (ADR 0180).
func anyMatcher(workspaceID int64, matchers []eventmatcher.Matcher) (predicate.Event, error) {
	preds := make([]predicate.Event, 0, len(matchers))
	for _, m := range matchers {
		if m.Selection().Check(systemevent.UseWait) != nil {
			continue
		}
		p, err := condition.EventMatching(workspaceID, m)
		if err != nil {
			return nil, err
		}
		preds = append(preds, p)
	}
	if len(preds) == 0 {
		return event.ID(0), nil
	}
	return event.Or(preds...), nil
}

// conditionHolds reports whether the Wait for event's Condition, if any, holds for the
// Enrollment's Contact now, its property tests reading the Event the Enrollment began with and the
// copies of the Events its earlier Wait for event Steps of index arrived on (ADR 0136): false and
// unknown are no match (ADR 0124). A Condition that no longer compiles (a Custom field it tests was
// retyped since) is condition.ErrInvalid, which fails the Enrollment, as a Branch's does; any other
// error is a failure to read.
func (m *StepExecution) conditionHolds(ctx context.Context, s *ent.Scoped, run *ent.AutomationRun, index *automationstep.Index, w automationstep.WaitForEvent) (bool, error) {
	cond := w.Condition()
	if cond == nil {
		return true, nil
	}
	kept, err := keptFor(ctx, s, run.ID, index, cond.Group)
	if err != nil {
		return false, fmt.Errorf("read the kept events: %w", err)
	}
	return m.conditions.Holds(ctx, s, condition.WaitForEventInput{ContactID: run.ContactID, Condition: *cond, Properties: run.EventProperties, Awaited: kept.awaited})
}

// awaitWindow is what an Event must be to satisfy a Wait for event an Enrollment stands on: the
// Contact's, matched by one of the awaited matchers (matched), occurred from when the Enrollment
// reached the Step through its deadline, not the Event the Enrollment began on (begunOn, "" for
// none), none of the Events the wake found the Condition false for (declined), and, when the
// Enrollment is one of a keyed version, carrying none of the key or its value (key and keyValue,
// nil when unkeyed).
type awaitWindow struct {
	contactID         int64
	matched           predicate.Event
	reached, deadline time.Time
	begunOn           string
	declined          []int64
	key, keyValue     *string
}

// satisfying is the one predicate an Event stored for the Contact satisfies the window by (ADR
// 0124), read by the wake on the Event just recorded and by the timeout on every Event recorded:
// matched by one of the awaited matchers, occurred within the window, made by a person (a machine
// open or click never counts, ADR 0053), live (loaded history never counts), not written through an
// Agent connection without mcp:send (its mark, ADR 0132: it may not start a send), not the Event that
// began the Enrollment, not one the Condition was false for when it was handled and, for a keyed
// Enrollment, carrying none of the key or the Enrollment's value (ADR 0165), as an exit or goal
// Event must.
func satisfying(w awaitWindow) []predicate.Event {
	where := []predicate.Event{
		event.ContactID(w.contactID),
		w.matched,
		event.OccurredAtGTE(w.reached),
		event.OccurredAtLTE(w.deadline),
		startingOccurrence(),
	}
	if w.begunOn != "" {
		where = append(where, event.Or(event.SourceIDIsNil(), event.SourceIDNEQ(w.begunOn)))
	}
	if len(w.declined) > 0 {
		where = append(where, notDeclined(w.declined))
	}
	if w.key != nil && w.keyValue != nil {
		where = append(where, ofKey(*w.key, *w.keyValue))
	}
	return where
}

// windowOf is the window of the Wait for event w that the Enrollment run, standing on it, waits in:
// from its Step record's reached moment through its due moment, the deadline recorded when it
// reached the Step, without the Events the record says the wake declined; key is the Enrollment key
// of the version it runs (nil for none). False when the Enrollment has no open record of the Step
// (it left it).
func (m *StepExecution) windowOf(ctx context.Context, s *ent.Scoped, run *ent.AutomationRun, key *string, step automationstep.ID, w automationstep.WaitForEvent) (awaitWindow, bool, error) {
	rec, err := openRecord(ctx, s, run.ID, step)
	if err != nil || rec == nil {
		return awaitWindow{}, false, err
	}
	if rec.DueAt == nil {
		return awaitWindow{}, false, fmt.Errorf("wait for event step %s of run %d has no deadline", step, run.ID)
	}
	begunOn, err := m.begunOnSource(ctx, s, run)
	if err != nil {
		return awaitWindow{}, false, err
	}
	matched, err := anyMatcher(s.WorkspaceID(), w.Matchers())
	if err != nil {
		return awaitWindow{}, false, err
	}
	return awaitWindow{
		contactID: run.ContactID, matched: matched, reached: rec.ReachedAt, deadline: *rec.DueAt, begunOn: begunOn,
		declined: rec.DeclinedEventIds, key: key, keyValue: run.KeyValue,
	}, true, nil
}

// begunOnSource is the source id of the Event the Enrollment began on: its Trigger's, or the one
// the Rule whose Firing enrolled it fired on; "" for none.
func (m enrollmentEvents) begunOnSource(ctx context.Context, s *ent.Scoped, run *ent.AutomationRun) (string, error) {
	if run.TriggerSourceID != nil {
		return *run.TriggerSourceID, nil
	}
	if run.FiringID == nil {
		return "", nil
	}
	return m.firings.SourceOf(ctx, s, *run.FiringID)
}

// timeout runs the job of a Wait for event of the version at its deadline (ADR 0124): before it, a
// job run early (a restart) queues itself for the deadline and moves nothing; at it, the Enrollment
// takes `arrived` when a satisfying Event is already recorded, one that occurred within the window
// but was recorded late included, keeping a copy of the first by occurrence (ADR 0136), and
// `timed_out` otherwise. The Condition is read when an Event is handled: an Event the wake handled
// and found it false for is no candidate (declined), and the first other one is handled here, the
// Condition read now, whatever an earlier Event's handling found. The move is the compare-and-set on the cursor, so a wake that committed
// first leaves this job nothing to move.
func (m *StepExecution) timeout(ctx context.Context, s *ent.Scoped, run *ent.AutomationRun, enrollmentKey *string, at place, w automationstep.WaitForEvent) error {
	if run.ResumeAt != nil && run.ResumeAt.After(m.now()) {
		return m.requeue(ctx, s, run.ID, at.step, *run.ResumeAt)
	}
	win, open, err := m.windowOf(ctx, s, run, enrollmentKey, at.step, w)
	if err != nil || !open {
		return err
	}
	arrival, err := firstSatisfying(ctx, s, satisfying(win))
	if err != nil {
		return err
	}
	taken := pathTaken{id: w.TimedOut.ID}
	if arrival != nil {
		ended, err := m.endOnArrival(ctx, s, run, arrival)
		if err != nil || ended {
			return err
		}
		holds, err := m.conditionHolds(ctx, s, run, at.index, w)
		if errors.Is(err, condition.ErrInvalid) {
			return m.fail(ctx, s, runPosition{runID: run.ID, step: at.step}, fmt.Errorf("wait for event step %s: %w", at.step, err))
		}
		if err != nil {
			return err
		}
		if holds {
			taken = pathTaken{id: w.Arrived.ID, kept: keptOf(arrival)}
		}
	}
	return m.advance(ctx, s, run.ID, at, stepMove{path: &taken})
}

// endOnArrival applies the same goal and exit priority as OnEvent when the wait's own job beats the
// Event consumer: at the deadline of a wait on an Event, and whenever the job of one on an open or a
// click runs. What selected the arrival already checked its origin and time.
func (m *StepExecution) endOnArrival(ctx context.Context, s *ent.Scoped, run *ent.AutomationRun, arrival *ent.Event) (bool, error) {
	v, err := s.AutomationVersion().Query().Where(automationversion.ID(run.VersionID)).Select(automationversion.FieldGoal, automationversion.FieldExits, automationversion.FieldEnrollmentKey).Only(ctx)
	if err != nil {
		return false, err
	}
	var owner *ent.Automation
	if arrival.Action == systemevent.EmailUnsubscribed {
		owner, err = s.Automation().QueryWithArchived().Where(automation.ID(run.AutomationID)).Select(automation.FieldTopicID).Only(ctx)
		if err != nil {
			return false, err
		}
	}
	row := event.ID(arrival.ID)
	if v.EnrollmentKey != nil && run.KeyValue != nil {
		row = event.And(row, ofKey(*v.EnrollmentKey, *run.KeyValue))
	}
	t, ends, err := (endingMatch{version: v, automation: owner, action: arrival.Action, row: row}).endingOf(ctx, s, false)
	if err != nil || !ends {
		return false, err
	}
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error {
		_, locked, err := m.lockContact(ctx, ts, run.ContactID)
		if err != nil || !locked {
			return err
		}
		return (runTransition{runID: run.ID, trigger: t}).move(ctx, ts, m.bus, arrival.OccurredAt, eventEndingDetails(t, arrival.Action))
	})
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return true, nil
	}
	return true, err
}

// firstSatisfying is the first Event by occurrence, then as recorded, among those where selects; nil
// for none: the one a Wait for event arrives on and keeps a copy of (satisfying, ADR 0136), and the
// one that ends an Enrollment as it is made (endedSince).
func firstSatisfying(ctx context.Context, s *ent.Scoped, where []predicate.Event) (*ent.Event, error) {
	first, err := s.Event().Query().Where(where...).
		Order(ent.Asc(event.FieldOccurredAt), ent.Asc(event.FieldID)).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return first, err
}

// wake moves down `arrived` each of the Contact's active Enrollments that stands on a Wait for
// event the Event satisfies (satisfying, on the Event stored with ev.SourceID), each in a move of
// its own that keeps a copy of the Event (ADR 0136). An Enrollment that left the Step, or that the
// timeout moved first, is left as it is.
func (m *StepExecution) wake(ctx context.Context, s *ent.Scoped, contactID int64, ev Event) error {
	if ev.SourceID == "" {
		return nil // an Event with no stored row satisfies no wait
	}
	runs, err := s.AutomationRun().Query().
		Where(automationrun.ContactID(contactID), automationrun.ProgressStateEQ(runstate.ProgressStateActive), automationrun.CurrentStepIDNotNil()).
		WithVersion(func(q *ent.AutomationVersionQuery) { q.Select(versionHead...) }).
		All(ctx)
	if err != nil {
		return err
	}
	for _, run := range runs {
		// The tree is the kept one of the version unless it was written since (versionTrees).
		version, err := m.trees.loadFromHead(ctx, s, run.Edges.Version)
		if err != nil {
			return fmt.Errorf("wake enrollment %d: %w", run.ID, err)
		}
		index := version.index
		st, ok := index.Step(*run.CurrentStepID)
		if !ok {
			continue
		}
		w, waits := st.Payload.(automationstep.WaitForEvent)
		if !waits || !slices.Contains(w.Actions(), ev.Action) {
			continue
		}
		win, open, err := m.windowOf(ctx, s, run, version.enrollmentKey, st.ID, w)
		if err != nil {
			return fmt.Errorf("wake enrollment %d: %w", run.ID, err)
		}
		if !open {
			continue
		}
		arrival, err := firstSatisfying(ctx, s, append(satisfying(win), event.SourceID(ev.SourceID)))
		if err != nil {
			return fmt.Errorf("wake enrollment %d: %w", run.ID, err)
		}
		if arrival == nil {
			continue
		}
		holds, err := m.conditionHolds(ctx, s, run, index, w)
		if errors.Is(err, condition.ErrInvalid) {
			// The Enrollment fails, as at a Branch; the Event goes on to wake and enroll the others.
			if err := quiet(m.failIn(ctx, s, runPosition{runID: run.ID, step: st.ID}, failure{})); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return fmt.Errorf("wake enrollment %d: %w", run.ID, err)
		}
		if !holds {
			if err := decline(ctx, s, run.ID, st.ID, arrival.ID); err != nil {
				return fmt.Errorf("wake enrollment %d: %w", run.ID, err)
			}
			continue
		}
		at := place{index: index, step: st.ID}
		if err := m.advance(ctx, s, run.ID, at, stepMove{path: &pathTaken{id: w.Arrived.ID, kept: keptOf(arrival)}}); err != nil {
			return err
		}
	}
	return nil
}

// decline records on the Enrollment runID's open record of the Wait for event step that its wake
// handled the Event eventID and found the Condition false (ADR 0124): the timeout then never takes
// `arrived` on it. A record the Enrollment left meanwhile is left as it is.
func decline(ctx context.Context, s *ent.Scoped, runID int64, step automationstep.ID, eventID int64) error {
	return s.AutomationStepRecord().Update().
		Where(automationsteprecord.RunID(runID), automationsteprecord.StepID(step), automationsteprecord.LeftAtIsNil()).
		AppendDeclinedEventIds([]int64{eventID}).
		Exec(ctx)
}

// notDeclined is the predicate that a stored Event is none of the declined, bound as one array
// parameter: a wait may decline more Events than a statement takes parameters, one per id.
func notDeclined(declined []int64) predicate.Event {
	return func(s *sql.Selector) {
		// raw sql: ent binds a list as one parameter per item; an array is one parameter.
		s.Where(sql.P(func(b *sql.Builder) {
			b.WriteString("NOT (").WriteString(s.C(event.FieldID)).WriteString(" = ANY(").Arg(declined).WriteString("::bigint[]))")
		}))
	}
}
