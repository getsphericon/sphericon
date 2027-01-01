package automations

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/sendingplaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/arrival"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/messagefailure"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// QueueSends is the river queue of the Steps that send. A send waits in its worker for its slot under a
// Provider limit (ADR 0409), so a few accounts with a low limit can take every worker of its queue: the
// Steps that send nothing, and every other job of the default queue, must not wait for them.
const QueueSends = "automation_sends"

// RunStepArgs is the job that executes one step of one Enrollment. StepID is the id of the Step
// the job expects the Enrollment to stand on (ADR 0122): a job delivered again after its step moved
// the Enrollment finds it elsewhere and ends quietly. An Enrollment erased with its Contact leaves the
// job to its worker (ADR 0021).
type RunStepArgs struct {
	jobkind.Workspace

	RunID  int64             `json:"run_id"`
	StepID automationstep.ID `json:"step_id"`
	// Sends says that the Step sends. It chooses the queue as the job is inserted and is not stored: the
	// job stays in its queue, and its worker reads it off that.
	Sends bool `json:"-"`
}

func (RunStepArgs) Kind() string { return "automation_run_step" }

// InsertOpts puts the job of a Step that sends in the queue of the sends.
func (a RunStepArgs) InsertOpts() river.InsertOpts {
	if a.Sends {
		return river.InsertOpts{Queue: QueueSends}
	}
	return river.InsertOpts{}
}

// stepJob is the job that executes step of the Enrollment runID.
func stepJob(s *scoped.Scoped, runID int64, step automationstep.Step) RunStepArgs {
	_, sends := step.Payload.(automationstep.Sending)
	return RunStepArgs{WorkspaceID: s.WorkspaceID(), RunID: runID, StepID: step.ID, Sends: sends}
}

// RunHTTPStepArgs is the job that makes the call of one HTTP step of one Enrollment, on a
// queue of its own. Like RunStepArgs it names the step it expects the Enrollment to be at.
type RunHTTPStepArgs struct {
	jobkind.Workspace

	RunID  int64             `json:"run_id"`
	StepID automationstep.ID `json:"step_id"`
}

func (RunHTTPStepArgs) Kind() string { return "automation_http_step" }

// InsertOpts puts the call on its own queue with the retry horizon of a hook. The job is unique
// by its args: an HTTP step makes no move of the Enrollment, so a step job delivered again while
// the call is in flight would queue a second one and the receiver would be called twice.
func (RunHTTPStepArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue:       jobkind.QueueHTTPCalls,
		MaxAttempts: webhook.HookMaxAttempts(),
		UniqueOpts:  river.UniqueOpts{ByArgs: true},
	}
}

// StepExecution walks Enrollments through their Automation's steps (ADR 0112): one operation
// executes one step of one Enrollment, moves it and queues the job of the next step in the same
// transaction, and the Enrollments an Event or a Rule starts are made with the job of their first
// step. A step that sends gets a turn in the backlog there in place of its job (ADR 0419). It is this
// module's, beside the Enrollment's lifecycle it moves, and composes only modules
// below orchestration: a tag step's change of the Contact's Tags is the Contacts module's
// (contacts.Module.ApplyTagIn, RemoveTagIn) and a send step is one Outbound send. It holds no raw database
// client: a job adapter loads the Enrollment's row, builds the Workspace scope from it (the job
// entry point of ADR 0017) and passes the scope in.
type StepExecution struct {
	enrollmentEvents

	out     *outboundmessages.Module
	fence   Fencer
	now     func() time.Time
	effects *StepEffects
	// conditions reads a Branch's Conditions for the enrolled Contact (branch).
	conditions *condition.Module
	// sources finds the Sources a Branch's or a Wait for event's Condition reads before it is judged.
	sources *contactsources.Module
	// trees keeps the decoded trees of the versions Enrollments step through (versionTrees).
	trees *versionTrees
	// places are those of the sending accounts in the queue of the Steps that send (backlog.go).
	places *sendingplaces.Places
}

// NewStepExecution builds the Step execution. The bus runs a move and the job that follows it in
// one transaction; out sends messages; effects apply writes named by an Automation Step; fence
// orders a send against an exit of the Enrollment. The Instance clock times waits and resumes.
func NewStepExecution(bus *events.Bus, out *outboundmessages.Module, effects *StepEffects, fence Fencer, now func() time.Time) *StepExecution {
	return &StepExecution{out: out, effects: effects, fence: fence, now: now,
		enrollmentEvents: newEnrollmentEvents(bus), conditions: condition.New(now), trees: newVersionTrees(),
		sources: contactsources.New(bus, contactlock.New(), now),
		places:  sendingplaces.New(bus, stepPlaces, now)}
}

// StepEffects applies a Step's Contact edits, Notifications and opt-outs while advancing its
// Enrollment. The opt-out use case is supplied by the layer that builds both (ADR 0277).
type StepEffects struct {
	contacts *contacts.Module
	notify   *notifies.Module
	optOuter rules.OptOuter
}

func NewStepEffects(people *contacts.Module, notify *notifies.Module, optOuter rules.OptOuter) *StepEffects {
	return &StepEffects{contacts: people, notify: notify, optOuter: optOuter}
}

// OnEventInput is an Event of a Contact handed to the Automations: the Contact and the Event.
type OnEventInput struct {
	ContactID int64
	Event     Event
}

// EnrollOnRuleInput is a Rule's Action that enrolls a Contact: the Automation, the Contact, the
// Firing whose Action it is, the source id of the Event the Rule fired on, and the Automations the
// chain of that Event passed through (events.Envelope.Automations, ADR 0127), which the entry
// skips as `cycle` when they name the Automation.
type EnrollOnRuleInput struct {
	AutomationID int64
	ContactID    int64
	FiringID     int64
	SourceID     string
	Chain        []int64
}

// OnEvent is what an Event of the Contact does to the Automations (#751): it first ends the
// Contact's active Enrollments whose version has an exit or goal event matching it
// (endOnEvent, in a transaction of its own, which it needs for the Contact's lock), then wakes the
// Contact's active Enrollments standing on a Wait for event it satisfies, down `arrived` (wake, ADR
// 0124; wakeOnMessage for an open or a click of a message one awaits), then enrolls the Contact
// into every active Automation whose live version's Trigger is the action (ADR 0065), one
// transaction per Automation (enrollOnTrigger), again after an earlier Enrollment
// ended when the version's Entry policy is `again` (ADR 0127). Each entry runs the entry checks,
// which skip one whose Event's chain already passed through the Automation (Event.Chain, `cycle`):
// its own Tag or lifecycle Event never enrolls the Contact again. An open or click of the
// Automation's own message carries no chain: it runs the same checks, and one active Enrollment at
// a time and the Entry policy bound it (ADR 0053, ADR 0127). The Event's OccurredAt is
// when it occurred, which
// an Event without one does not say, so it is refused. Every Enrollment it makes copies the stored
// Event's action and properties, read once (originOf, #752). An Event a write through an Agent connection
// without mcp:send published (Event.SendLocked) ends Enrollments as any other, and wakes and enrolls
// no one: it starts nothing that sends (ADR 0132), and the lifecycle Events of the endings it makes
// (automation.exited, automation.goal_reached) carry its mark, so they start nothing either.
func (m *StepExecution) OnEvent(ctx context.Context, s *scoped.Scoped, in OnEventInput) error {
	contactID, ev := in.ContactID, in.Event
	if ev.OccurredAt.IsZero() {
		return errEventWithoutTime
	}
	if ev.SendLocked {
		// The lifecycle Events its endings publish carry the mark on: they enroll no one either.
		ctx = events.SendLocked(ctx)
	}
	err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return m.endOnEvent(ctx, ts, contactID, ev, false)
	})
	if err != nil || ev.SendLocked {
		return err
	}
	// An Event that ended an Enrollment ended it first: it wakes only those still active.
	if err := m.wake(ctx, s, contactID, ev); err != nil {
		return err
	}
	if err := m.wakeOnMessage(ctx, s, contactID, ev); err != nil {
		return err
	}
	triggered, err := triggeredBy(ctx, s, ev, contactID)
	if err != nil {
		return err
	}
	if len(triggered) == 0 {
		return nil
	}
	o, err := originOf(ctx, s, ev)
	if err != nil {
		return err
	}
	for _, automationID := range triggered {
		if _, err := m.startOnTrigger(ctx, s, automationID, contactID, o); err != nil {
			return err
		}
	}
	return nil
}

// OnStoredEventInput names a stored Event by its row, and the Automations its chain passed through
// (ADR 0127), which the row does not hold.
type OnStoredEventInput struct {
	RowID int64
	Chain []int64
}

// OnStoredEvent is OnEvent for the Event of a row, in the Workspace s is scoped to. A row that is
// gone, or that names no Contact any more (an Erasure, a withdrawal of tracking), is no Event of
// anyone: it ends and makes no Enrollment.
func (m *StepExecution) OnStoredEvent(ctx context.Context, s *scoped.Scoped, in OnStoredEventInput) error {
	row, err := s.Event().Query().Where(event.ID(in.RowID), event.ContactIDNotNil()).Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read the Event the Automations evaluate: %w", err)
	}
	return m.OnEvent(ctx, s, OnEventInput{ContactID: *row.ContactID, Event: Event{
		Action: row.Action, SourceID: lo.FromPtr(row.SourceID), OccurredAt: row.OccurredAt,
		SendLocked: row.SendLocked, Chain: in.Chain,
	}})
}

// EnrollOnRuleResult is what a Rule's Enroll Action made: whether an Enrollment was made and, when
// the entry checks refused it, why (the reason its skipped entry records). Neither is set for a
// Firing run again whose Enrollment is there already.
type EnrollOnRuleResult struct {
	Enrolled bool
	Skipped  automationstep.SkipReason
}

// SkipDetail says why the Action made no Enrollment, as the Rule's Firing records it: the reason the
// entry checks recorded, or none for a Firing whose Enrollment is there already.
func (r EnrollOnRuleResult) SkipDetail() string {
	if r.Skipped == "" {
		return "the contact is already enrolled by this firing"
	}
	return "the entry was skipped: " + string(r.Skipped)
}

// EnrollOnRule enrolls the Contact in the Automation for a Rule's Action that fired on the Event
// stored with in.SourceID, by the entry checks and the Entry policy of the live version as a Trigger
// does (ADR 0127), and queues the job of its first step, or gives it its turn in the backlog, in the
// same transaction: a failed queue insert leaves no Enrollment that nothing will move, and a retry starts over. It reports no
// Enrollment, and queues nothing, when the entry checks refused it (with their reason) or the Firing
// made one already. An Enrollment an exit or goal Event recorded since that Event ended at once is
// made, with no step queued (enrollOnRule).
func (m *StepExecution) EnrollOnRule(ctx context.Context, s *scoped.Scoped, in EnrollOnRuleInput) (EnrollOnRuleResult, error) {
	return m.start(ctx, s, func(ts *scoped.Scoped) (entered, error) {
		return m.enrollOnRule(ctx, ts, in, m.now())
	})
}

// startOnTrigger is enrollOnRule for the Event of the origin (originOf): it enrolls
// nobody unless, when the Enrollment is made, the Automation is still active and started by that
// Event's action in its live version (enrollOnTrigger).
func (m *StepExecution) startOnTrigger(ctx context.Context, s *scoped.Scoped, automationID, contactID int64, o origin) (EnrollOnRuleResult, error) {
	return m.start(ctx, s, func(ts *scoped.Scoped) (entered, error) {
		return m.enrollOnTrigger(ctx, ts, automationID, contactID, o)
	})
}

// start makes the Enrollment makeEnrollment makes and, when a step is to run, queues the job of its first
// step, the one the Enrollment begins on, or gives it its turn in the backlog, in one transaction: the
// transaction the Contact's lock is held in until both commit.
func (m *StepExecution) start(ctx context.Context, s *scoped.Scoped, makeEnrollment func(ts *scoped.Scoped) (entered, error)) (EnrollOnRuleResult, error) {
	var made EnrollOnRuleResult
	var waits *turn
	err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		e, err := makeEnrollment(ts)
		made = EnrollOnRuleResult{Skipped: e.skipped}
		if err != nil || e.runID == 0 {
			return err
		}
		made.Enrolled = true
		waits, err = m.enqueueFirst(ctx, ts, e)
		return err
	})
	if err != nil {
		return EnrollOnRuleResult{}, err
	}
	m.fillAfter(ctx, s, waits)
	return made, nil
}

// enqueueFirst queues the job of the first step of the Enrollment e made, when a step is to run. One
// that sends waits in the backlog instead: its turn is returned, for its account to be filled once the
// transaction s is bound to has committed (fillAfter).
func (m *StepExecution) enqueueFirst(ctx context.Context, s *scoped.Scoped, e entered) (*turn, error) {
	if e.first == nil {
		return nil, nil
	}
	waits, err := m.turnAt(ctx, s, *e.first)
	if err != nil {
		return nil, err
	}
	if waits == nil {
		// A first Step that is a wait is due later: its job runs then.
		return nil, m.bus.EnqueueIn(ctx, s, stepJob(s, e.runID, *e.first), scheduled(e.due))
	}
	u := s.AutomationRun().Update().Where(automationrun.ID(e.runID))
	waits.arrive(u)
	return waits, u.Exec(ctx)
}

// standing loads the Enrollment runID and the version it began on, when the Enrollment can still
// take step; a nil run is a stale job that does nothing: the Enrollment is erased with its Contact
// (ADR 0021), has left `active`, or stands elsewhere than step. The context returned carries the
// chain the Enrollment keeps, however long it waited (ADR 0127), so what the step publishes is
// published on its behalf.
func (m *StepExecution) standing(ctx context.Context, s *scoped.Scoped, runID int64, step automationstep.ID) (context.Context, *ent.AutomationRun, runVersion, error) {
	run, err := s.AutomationRun().Get(ctx, runID)
	if ent.IsNotFound(err) {
		return ctx, nil, runVersion{}, nil
	}
	if err != nil {
		return ctx, nil, runVersion{}, fmt.Errorf("load run %d: %w", runID, err)
	}
	ctx = events.PassingThrough(ctx, run.Chain...)
	// The lifecycle table decides whether the Enrollment can still move: a step that finds it
	// exited, completed or failed stops before it sends, tags or advances.
	if live, err := isActive(ctx, run); err != nil {
		return ctx, nil, runVersion{}, err
	} else if !live || lo.FromPtr(run.CurrentStepID) != step {
		return ctx, nil, runVersion{}, nil
	}
	// The steps are the ones of the version the Enrollment began on, whatever the Automation
	// holds now (ADR 0049). The tree is indexed once, as it is decoded: where each Step stands and
	// what follows it.
	version, err := m.trees.loadByID(ctx, s, run.VersionID)
	if err != nil {
		return ctx, nil, runVersion{}, fmt.Errorf("load version %d of run %d: %w", run.VersionID, run.ID, err)
	}
	return ctx, run, version, nil
}

type executingStep struct {
	exec    *StepExecution
	run     *ent.AutomationRun
	version int
	at      place
	step    *automationstep.Step
}

// Step executes the Step of the id step of the Enrollment runID and queues what follows it, in one
// transaction with the move. When the Enrollment can no longer take that step (it is erased with its
// Contact, ADR 0021, has left `active`, or stands elsewhere than step because this job was delivered
// twice or a competing writer moved it), it moves nothing and only settles the message an earlier
// attempt left (settleLeft). A wait holds the Enrollment on itself until the due moment it recorded when the Enrollment reached it (ADR
// 0124): its job run before that moment queues itself for then and does nothing else, and at that
// moment it moves the Enrollment on. An End completes it at once. A Step id its version does not
// hold fails it. A send step is one Outbound send under the Automation's Sending source
// (ADR 0015): the Outbound module owns eligibility, the unsubscribe footer and the send record, and
// Step only turns its Outcome into the Enrollment's next state. Whatever the Step publishes carries
// the Enrollment's chain (ADR 0127).
func (m *StepExecution) Step(ctx context.Context, s *scoped.Scoped, runID int64, step automationstep.ID) error {
	ctx, run, version, err := m.standing(ctx, s, runID, step)
	if err != nil {
		return err
	}
	if run == nil {
		return m.settleLeft(ctx, s, runID, step)
	}
	st, ok := version.index.Step(step)
	if !ok {
		return m.fail(ctx, s, runPosition{runID: run.ID, step: step}, fmt.Errorf("step %s is not a step of version %d", step, version.id))
	}
	at := place{index: version.index, step: step}
	call := executingStep{exec: m, run: run, version: version.number, at: at, step: st}

	switch p := st.Payload.(type) {
	case automationstep.Wait, automationstep.WaitUntil:
		if run.ResumeAt != nil && run.ResumeAt.After(m.now()) {
			return m.requeue(ctx, s, run.ID, *st, *run.ResumeAt)
		}
		// Its due moment, recorded when the Enrollment reached it, has come; or a Wait until had
		// none to wait for, which its record says why, and goes on at once.
		return m.advance(ctx, s, run.ID, at, stepMove{})

	case automationstep.ApplyTag:
		return m.effects.applyTag(ctx, s, call, p)

	case automationstep.RemoveTag:
		return m.effects.removeTag(ctx, s, call, p)

	case automationstep.Enroll:
		return m.enrollStep(ctx, s, run, at, p)

	case automationstep.SetField:
		return m.effects.setFieldStep(ctx, s, call, p)

	case automationstep.Notify:
		return m.effects.notifyStep(ctx, s, call, p)

	case automationstep.OptOut:
		return m.effects.optOutStep(ctx, s, call, p)

	case automationstep.End:
		// An End finishes the path and completes the Enrollment at once (ADR 0124): whatever
		// its path holds after it is never reached.
		return m.end(ctx, s, run.ID, at)

	case automationstep.Branch:
		return call.branch(ctx, s, p)

	case automationstep.WaitForEvent:
		if a, onMessage := p.Message(); onMessage {
			return m.awaitMessage(ctx, s, run, at, p, a)
		}
		return m.timeout(ctx, s, run, version.enrollmentKey, at, p)

	case automationstep.Split:
		// The draw holds no random state (ADR 0124): the same Enrollment always lands on the same
		// path, and the move down it commits behind the compare-and-set on the cursor, so a job
		// delivered again finds the Enrollment moved on.
		draw := automationstep.Draw(run.ContactID, at.step, splitRound(run))
		return m.advance(ctx, s, run.ID, at, stepMove{path: &pathTaken{id: p.At(draw)}})

	case automationstep.HTTP:
		// The call runs on its own queue (ADR 0039); the job queued here makes it and moves
		// the Enrollment on through ExecuteHTTP.
		return m.enqueue(ctx, s, RunHTTPStepArgs{WorkspaceID: s.WorkspaceID(), RunID: run.ID, StepID: step}, nil)

	case automationstep.Sending:
		// The send names its Step by the id the Enrollment stands on (ADR 0122): the send
		// reads no position.
		return call.send(ctx, s)

	case nil:
	}
	return m.fail(ctx, s, runPosition{runID: run.ID, step: step}, fmt.Errorf("step %s does nothing", step))
}

// splitRound is the round the Enrollment's Contact draws in at a Split: the anniversary year of an
// Enrollment a yearly date Trigger made, so a holdout one year draws again the next (ADR 0126), and
// the Enrollment's ordinal otherwise (ADR 0127), a once date's included.
func splitRound(run *ent.AutomationRun) int {
	if run.Occurrence == nil {
		return run.Ordinal
	}
	switch o := run.Occurrence.Occurrence().(type) {
	case datetrigger.Yearly:
		return o.Year
	case datetrigger.Once:
	}
	return run.Ordinal
}

// branch decides a Branch for the Enrollment (ADR 0124): every path's Condition is read for its
// Contact, on its live data now, in one read, the Enrollment's `event` copy, the copies of the
// Events its Wait for event Steps arrived on and the bodies its HTTP steps kept given to the
// property tests (ADR 0180, ADR 0136, ADR 0161), and
// the first path whose Condition is not false decides: true takes it, unknown takes the unknown
// path, and none takes otherwise. The move down the path, the Branch's
// record of the path and of every path's outcome, and the reach of the Step it leads to commit in
// one transaction behind the compare-and-set on the cursor, so the path is decided once: a job
// delivered again finds the Enrollment moved on. A Condition that no longer reads (a Custom field
// retyped past it) fails the Enrollment; a failed read is retried.
func (call executingStep) branch(ctx context.Context, s *scoped.Scoped, b automationstep.Branch) error {
	m, run, at := call.exec, call.run, call.at
	messages, err := messagesOf(ctx, s, run.ID, b)
	if err != nil {
		return err
	}
	conds := b.Conditions()
	read := lo.Map(conds, func(c conditiontree.Branch, _ int) conditiontree.Group { return c.Group })
	kept, err := keptFor(ctx, s, run.ID, at.index, read...)
	if err != nil {
		return err
	}
	if err := m.sources.FindBeforeReading(ctx, s, run.ContactID, read...); err != nil {
		return err
	}
	truths, err := m.conditions.Outcomes(ctx, s, condition.OutcomesInput{
		ContactID: run.ContactID, Conditions: conds, Properties: run.EventProperties, Awaited: kept.awaited, HTTP: kept.http, Messages: messages,
	})
	if errors.Is(err, condition.ErrInvalid) {
		return m.fail(ctx, s, runPosition{runID: run.ID, step: at.step}, fmt.Errorf("branch step %s: %w", at.step, err))
	}
	if err != nil {
		return err
	}
	return m.advance(ctx, s, run.ID, at, stepMove{path: chosen(b, truths)})
}

// messagesOf is what the Branch's tests of the Enrollment's own messages read (ADR 0122): the
// message each send Step they name sent to the Enrollment run, by the Step, read as sentMessageOf
// reads it. A Step that sent the Enrollment no message (it was skipped, or the Enrollment never
// passed it) is absent, and so read unknown. None when the Branch tests no message of its own.
func messagesOf(ctx context.Context, s *scoped.Scoped, runID int64, b automationstep.Branch) (map[automationstep.ID]condition.SentMessage, error) {
	var steps []automationstep.ID
	for _, c := range b.Conditions() {
		for _, test := range condition.StepMessageTests(c.Group) {
			steps = append(steps, test.Step)
		}
	}
	if len(steps) == 0 {
		return nil, nil
	}
	named := lo.Uniq(steps)
	sent, err := s.OutboundMessage().Query().
		Where(outboundmessage.AutomationRunID(runID), outboundmessage.AutomationStepIDIn(named...)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the messages the branch tests: %w", err)
	}
	return lo.SliceToMap(sent, func(msg *ent.OutboundMessage) (automationstep.ID, condition.SentMessage) {
		// The query names a Step, so every message it reads has one.
		return lo.FromPtr(msg.AutomationStepID), sentMessageOf(msg)
	}), nil
}

// sentMessageOf is what a Step reads of the message msg a send Step sent to the Enrollment (ADR
// 0122): tracked only when it went out (sent) tracked and its tracking was not withdrawn since
// (outboundmessages.IsTracked, ADR 0120), and its stamps of the first human open and click, which
// no machine sets (ADR 0053). A Branch's test of the message and a Wait for event on its open or
// click read it alike.
func sentMessageOf(msg *ent.OutboundMessage) condition.SentMessage {
	return condition.SentMessage{
		Tracked: msg.DeliveryState == deliverystate.Sent && outboundmessages.IsTracked(msg),
		Opened:  msg.OpenedAt != nil,
		Clicked: msg.ClickedAt != nil,
	}
}

// chosen records every outcome, including the Conditions after the deciding one.
func chosen(b automationstep.Branch, truths []conditiontree.Truth) *pathTaken {
	outcomes := make(map[automationstep.ID]conditiontree.Truth, len(b.Paths))
	for i, p := range b.Paths {
		outcomes[p.ID] = truths[i]
	}
	return &pathTaken{id: b.Choose(truths), outcomes: outcomes}
}

// enrollStep runs an Enroll step (ADR 0125): the Contact enters the target Automation's live
// version as the Enrollment moves on, in the same transaction, under the Contact's lock the move
// takes first. The new Enrollment begins at the Step's moment and copies this one's `event`, and its
// chain is this one's with the target added (enroll). The target's entry checks judge the entry; a
// refusal skips the Step with its reason and the Enrollment goes on. An inactive or archived target
// takes no entry, so none is judged or recorded there (`inactive_target`), nor does one whose live version
// has a date Trigger since this version was published (`date_trigger`, ADR 0126). The Enrollment made has
// its first Step's job, or its turn in the backlog, from the same transaction.
func (m *StepExecution) enrollStep(ctx context.Context, s *scoped.Scoped, run *ent.AutomationRun, at place, p automationstep.Enroll) error {
	var entrant *turn
	err := m.advance(ctx, s, run.ID, at, stepMove{contactID: run.ContactID, decide: func(ts *scoped.Scoped, now time.Time) (leaving, error) {
		o := origin{
			Action: lo.FromPtr(run.EventAction), OccurredAt: now, Properties: run.EventProperties,
			Cause: byStep{runID: run.ID, step: at.step}, Chain: run.Chain, BegunOnRunID: run.ID,
		}
		var reason automationstep.SkipReason
		e, err := (entryAttempt{steps: m, automationID: p.AutomationID, contactID: run.ContactID}).enroll(ctx, ts, o, func(a *ent.Automation, _ *ent.Contact, _ *origin) (bool, error) {
			reason = enrollmentTargetSkip(a)
			return reason == "", nil
		})
		if errors.Is(err, ErrNoVersion) {
			reason = automationstep.SkipInactiveTarget
		} else if err != nil {
			return leaving{}, err
		}
		if reason != "" {
			return leaving{skipped: reason}, nil
		}
		if e.skipped != "" {
			if err := checkEnrollStepSkip(e.skipped); err != nil {
				return leaving{}, err
			}
			return leaving{skipped: e.skipped}, nil
		}
		entrant, err = m.enqueueFirst(ctx, ts, e)
		return leaving{}, err
	}})
	if err != nil {
		return err
	}
	m.fillAfter(ctx, s, entrant)
	return nil
}

// setFieldStep runs a Set field step (ADR 0125): the Contact's Custom field takes the literal, the
// copy of a property of the Enrollment's `event`, of the copy a Wait for event kept (`awaited`) or
// of an HTTP step's body, or is cleared, as the Enrollment moves on, in the
// same transaction and under the Contact's lock the move takes first. The write is the `system`
// actor's, and the contact.field_changed it records carries the Enrollment's chain (the context
// Step runs with), so a matcher or a Trigger reading it sees the cycle. A property the copy lacks,
// a value the field's type does not read and a field the catalogue has no longer are each a skip
// with its reason, and the Enrollment goes on in every case. A literal the field's type does not
// read is the field having changed type since the version was published (the save checked it):
// `type_mismatch`, as for a copied value; `no_field` is only a field gone from the catalogue.
func (m *StepEffects) setFieldStep(ctx context.Context, s *scoped.Scoped, call executingStep, p automationstep.SetField) error {
	run, at := call.run, call.at
	properties := run.EventProperties
	if p.Value.Kind == ruleaction.Property && p.Value.Source != conditiontree.SourceTrigger {
		// What the named Wait for event (ADR 0136) or HTTP step (ADR 0161) kept; none kept leaves
		// nothing to copy from.
		kept, err := keptOn(ctx, s, run.ID, at.index)
		if err != nil {
			return err
		}
		properties = kept.Awaited[p.Value.Name].Properties
		if p.Value.Source == conditiontree.SourceHttp {
			properties = kept.HTTP[p.Value.Name].Body
		}
	}
	return call.exec.advance(ctx, s, run.ID, at, stepMove{contactID: run.ContactID, decide: func(ts *scoped.Scoped, _ time.Time) (leaving, error) {
		write := contacts.FieldWrite{Set: ruleaction.SetFieldMember(p), Source: properties}
		err := m.contacts.WriteFieldIn(ctx, call.exec.out.AsSystem(ts), run.ContactID, write)
		if reason, skipped := rules.FieldWriteSkip(err); skipped {
			return leaving{skipped: reason}, nil
		}
		if err != nil {
			return leaving{}, err
		}
		value, err := write.Value()
		if err != nil {
			return leaving{}, err
		}
		return leaving{effect: &automationstep.RecordedEffect{FieldValue: map[string]any{"value": lo.FromPtr(value)}}}, nil
	}})
}

// notifyStep runs a Notify step (ADR 0125): the Notify writes its row and the Notice's event as the
// Enrollment moves on, in the same transaction, so a Step that lost a race notifies nobody and one
// run twice notifies once. The Notice is delivered off the Enrollment, which an exit right after the
// Step cannot recall and a failed delivery never fails. A Notify with no Member left, no System
// sender, over the Workspace's cap or whose text cannot be rendered with this Contact's data is a
// skip with its reason: missing data never fails a flow.
func (m *StepEffects) notifyStep(ctx context.Context, s *scoped.Scoped, call executingStep, p automationstep.Notify) error {
	run, at := call.run, call.at
	kept, err := keptOn(ctx, s, run.ID, at.index)
	if err != nil {
		return err
	}
	return call.exec.advance(ctx, s, run.ID, at, stepMove{decide: func(ts *scoped.Scoped, _ time.Time) (leaving, error) {
		a, err := ts.Automation().Get(ctx, run.AutomationID)
		if err != nil {
			return leaving{}, err
		}
		out, err := m.notify.ForStep(ctx, ts, notifies.StepNotify{
			RunID: run.ID, StepID: at.step, ContactID: run.ContactID, AutomationName: a.Name,
			Variables:     enrollmentVariables(run, kept),
			MembershipIDs: p.MembershipIDs, Text: p.Text,
		})
		if err != nil {
			return leaving{}, err
		}
		if !out.Queued() {
			return leaving{skipped: out.StepReason()}, nil
		}
		return leaving{effect: &automationstep.RecordedEffect{RecipientIDs: out.RecipientIDs, Notification: out.Text}}, nil
	}})
}

// optOutStep runs a Record opt-out step (ADR 0277): the Contact's own Destination on the Channel
// opts out of the Sending source through the use case that records an Unsubscribe by hand, `via`
// `action`, so Confirmation and Event effects are the same as for other routes. It runs
// in transactions of its own, which the Enrollment's move comes after: the opt-out is idempotent, so
// a Step run again after a failure records nothing twice. A Contact with no Destination on the
// Channel is a skip with `no_destination`, and the Enrollment goes on. Covered sends are checked
// for eligibility when their Steps run. The Event the opt-out records carries the
// Enrollment's chain, so it may fire a Rule, once: an opt-out publishes only when it is new.
func (m *StepEffects) optOutStep(ctx context.Context, s *scoped.Scoped, call executingStep, p automationstep.OptOut) error {
	run, at := call.run, call.at
	out, err := m.optOuter.OptOut(ctx, s, rules.OptOutInput{ContactID: run.ContactID, Channel: p.Channel, Source: p.SendingSource})
	if err != nil {
		return err
	}
	var mv stepMove
	if out.NoDestination {
		mv.skipped = automationstep.SkipNoDestination
	}
	return call.exec.advance(ctx, s, run.ID, at, mv)
}

func (m *StepEffects) applyTag(ctx context.Context, s *scoped.Scoped, call executingStep, p automationstep.ApplyTag) error {
	return call.tag(ctx, s, func(sys *scoped.Scoped) error {
		_, err := m.contacts.ApplyTagIn(ctx, sys, call.run.ContactID, p.Tag)
		return err
	})
}

func (m *StepEffects) removeTag(ctx context.Context, s *scoped.Scoped, call executingStep, p automationstep.RemoveTag) error {
	return call.tag(ctx, s, func(sys *scoped.Scoped) error {
		return m.contacts.RemoveTagIn(ctx, sys, call.run.ContactID, p.Tag)
	})
}

// tag runs a tag step: change changes the Contact's Tags, and the Enrollment moves straight on;
// it sends nothing. It writes the Contact's row, so it locks the Contact before it moves the
// Enrollment, in the order an exit takes them (lockContact, #811). The change commits with the
// move, so a step that lost a race tags nothing. The change is
// the `system` actor's (ADR 0022): a Tag the step creates is audited.
func (call executingStep) tag(ctx context.Context, s *scoped.Scoped, change func(sys *scoped.Scoped) error) error {
	m, run, at := call.exec, call.run, call.at
	return m.advance(ctx, s, run.ID, at, stepMove{contactID: run.ContactID, decide: func(ts *scoped.Scoped, _ time.Time) (leaving, error) {
		return leaving{}, change(m.out.AsSystem(ts))
	}})
}

// send executes a send step: one Outbound send of the step's content on its Channel, through the
// Integration the step names (ADR 0081). Outbound send owns eligibility, the unsubscribe and the
// send record; send only turns its Outcome into the Enrollment's next state. A Hold or a Deferral
// asks again later at the same step, so a held Integration stops only the Enrollments standing on
// the steps that send through it; a Deferral records on the Enrollment since when, why and until
// when the send waits (wait, ADR 0178), and the send carries since when and why to its message. A Skipped send moves on to the next step, the skip recorded on
// the step's Outbound message for its report. Opt-outs skip covered sends. A configured exit can
// also end an active Enrollment when an opt-out matches it. A Failed
// send fails the Enrollment, except one the provider refused for that message alone
// (Result.MessageOnly), which moves on too.
func (call executingStep) send(ctx context.Context, s *scoped.Scoped) error {
	m, run, at := call.exec, call.run, call.at
	st, err := m.replacedStep(ctx, s, run.AutomationID, SendStep{Step: *call.step})
	if err != nil {
		return err
	}
	content, err := st.Content()
	if err != nil {
		return m.fail(ctx, s, runPosition{runID: run.ID, step: at.step}, err)
	}
	// Only a send step reads the Automation: its message is sent on the Automation's behalf.
	a, err := s.Automation().Get(ctx, run.AutomationID)
	if err != nil {
		return err
	}
	c, err := s.Contact().Get(ctx, run.ContactID)
	if err != nil {
		return err
	}
	kept, err := keptOn(ctx, s, run.ID, at.index)
	if err != nil {
		return err
	}
	// The send is fenced against an exit (Fencer): it starts only on an Enrollment that is
	// still active and an exit waits for it, so nothing is sent after an exit. The fence is let go
	// while the send waits for its slot, and an exit then stops it.
	var res outboundmessages.Result
	err = m.fence(ctx, s, run.ID, func(ctx context.Context, pause outboundmessages.Pause) error {
		var sendErr error
		req := (messageStep{automation: a, run: run, version: call.version, step: &st.Step, contact: c}).request(kept, content, waitedOf(run))
		// The claim holds the Automation's Topic as this send read it (ErrSourceMoved, ADR 0276).
		req.HoldSource = holdsTopic(a.ID, eligibility.AutomationTopic(content.Channel(), lo.FromPtr(a.TopicID)), content.Channel())
		req.Pause = pause
		res, sendErr = m.out.Send(ctx, s, req)
		return sendErr
	})
	m.places.Observe(ctx, s, sendingplaces.RouteOf(content.Channel(), st.Step.Integration()), res)
	if stale(err) {
		return m.settleLeft(ctx, s, run.ID, at.step)
	}
	if errors.Is(err, outboundmessages.ErrSourceMoved) {
		// The Automation's Topic changed after this send read the Automation: nothing was claimed, and
		// the Step runs again at once, reading it as it is now (ADR 0276).
		return m.requeue(ctx, s, run.ID, *call.step, m.now())
	}
	if err != nil {
		return err // retryable: the job's retry replays the same key
	}
	if res.SkippedReason == skipreason.ContactErased {
		return m.settleLeft(ctx, s, run.ID, at.step) // erased since it was read above, its Enrollment too
	}
	// A Hold or a Deferral waits and asks again later (an Automation step cannot snooze, so it
	// queues itself). A Deferral records its wait on the Enrollment (ADR 0178). A held one takes no
	// place meanwhile: other sends of its account may not be held.
	now := m.now()
	if retry := res.Retry(0, now); retry.Wanted {
		if res.Outcome == outboundmessages.Deferral {
			return m.wait(ctx, s, run, *call.step, deferral{since: lo.FromPtr(run.DeferredSince), cause: res.Cause, until: now.Add(retry.After), own: !res.Until.IsZero()}, now)
		}
		return m.requeue(ctx, s, run.ID, *call.step, now.Add(retry.After))
	}
	if mv, on := movePast(res); on {
		return m.advance(ctx, s, run.ID, at, mv)
	}
	return m.fail(ctx, s, runPosition{runID: run.ID, step: at.step}, fmt.Errorf("%s step %s: %s", st.Step.Kind(), at.step, res.Failure))
}

// errNoLongerTaken is the failure of a message whose Enrollment left the Step before a retry sent it.
var errNoLongerTaken = messagefailure.Cause(messagefailure.EnrollmentEnded)

// settleLeft gives up the message an earlier attempt at the Step of the id step left pending for its
// retry, once the Enrollment can no longer take the Step: this job was that retry, and no other
// settles it. A message already decided stays as it is, and a Step that sent nothing has none.
func (m *StepExecution) settleLeft(ctx context.Context, s *scoped.Scoped, runID int64, step automationstep.ID) error {
	_, err := m.out.MarkFailed(ctx, s, messageKey(runID, step), errNoLongerTaken)
	return err
}

// movePast is how the Enrollment moves past a send Step whose message came to res, and whether it
// does: a Failed that is not the message's alone, or no message at all, ends the Enrollment instead.
func movePast(res outboundmessages.Result) (stepMove, bool) {
	switch res.Outcome {
	case outboundmessages.Sent, outboundmessages.Unconfirmed:
		// A crash between the send and the move replays the recorded Sent on retry, so the
		// step never sends twice. An Unconfirmed message (ADR 0245) is final and never resent: the
		// sequence goes on to its next step as after a sent one.
		return stepMove{}, true
	case outboundmessages.Skipped:
		// No Destination on the step's Channel, an opt-out from the Channel or from this
		// Automation, or a Suppression: the sequence goes on with its next step, so one Channel's
		// absence never ends it, and the step's record says why it was skipped.
		return stepMove{skipped: sendSkip(res.SkippedReason)}, true
	case outboundmessages.Failed:
		// The provider refused this one message (an invalid number, an answer that concerns no
		// one else): it is recorded Failed, and the sequence goes on (ADR 0079).
		return stepMove{}, res.MessageOnly()
	case outboundmessages.Held, outboundmessages.Deferral, outboundmessages.Refused, outboundmessages.Withdrawn:
		// Nothing was decided for the message, so there is nothing to go on past.
	}
	return stepMove{}, false
}

// waitedOf is how the send of the Step the Enrollment stands on has waited so far: none until its
// first Deferral there.
func waitedOf(run *ent.AutomationRun) outboundmessages.Waited {
	if run.DeferredSince == nil {
		return outboundmessages.Waited{}
	}
	return outboundmessages.Waited{Since: *run.DeferredSince, Cause: lo.FromPtr(run.DeferralCause)}
}

// wait records that the send of step is deferred, as d says, and queues the step again for d.until or
// puts it back in the backlog (queueAgain), in one transaction: the first Deferral at the Step (d.since zero) waits
// since now, a later one keeps its moment. An Enrollment that moved on or ended meanwhile records
// nothing and queues nothing, so the message an earlier attempt left is settled here (settleLeft).
func (m *StepExecution) wait(ctx context.Context, s *scoped.Scoped, run *ent.AutomationRun, step automationstep.Step, d deferral, now time.Time) error {
	if d.since.IsZero() {
		d.since = now
	}
	err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		if err := deferRun(ctx, ts, run.ID, step.ID, d); err != nil {
			return err
		}
		return m.queueAgain(ctx, ts, run.ID, step, d)
	})
	if stale(err) {
		return m.settleLeft(ctx, s, run.ID, step.ID)
	}
	return err
}

// stepMove is what an advance does besides moving the Enrollment: leaving is how the Enrollment
// leaves the Step, which its record keeps (skipped, or down a fork's path, which is where the move
// goes). contactID, set when decide writes the Contact's row, is that Contact: its lock is taken
// before the Enrollment's (the lock order of lockContact).
type stepMove struct {
	leaving

	contactID int64
	// decide makes what the Step does in the transaction of the move, before the Step's record is
	// stamped, and says how the Enrollment leaves it (an Enroll step, whose entry's verdict is its
	// record's outcome). It may queue the jobs of what it made.
	decide func(ts *scoped.Scoped, now time.Time) (leaving, error)
}

// place is the Step an Enrollment stands on: its id, and the index of the tree of the
// Enrollment's version that holds it.
type place struct {
	index *automationstep.Index
	step  automationstep.ID
}

// advance moves the Enrollment off the Step it stands on, in one transaction with mv's own writes
// and the Step records of the move (ADR 0124): onto the next Step, which it reaches then, queueing
// the job that runs it (at the due moment of a wait, which holds the Enrollment on itself until
// then, and at once otherwise; a Step that sends gets its job from the backlog, as its account has a
// place, ADR 0419), or, with no next Step,
// to its end: it completes, on the Step it left, and nothing is queued. The next Step is the one
// after the Step left (Index.Next) or, down a fork's path, the path's first Step or, for an empty path, the Step after the fork (Index.Enter). A move that finds
// the Enrollment gone or elsewhere, or its Contact gone, writes nothing and returns nil.
func (m *StepExecution) advance(ctx context.Context, s *scoped.Scoped, runID int64, from place, mv stepMove) error {
	next, more := from.index.Next(from.step)
	if mv.path != nil {
		next, more = from.index.Enter(mv.path.id)
	}
	now := m.now()
	var waits *turn
	err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		if mv.contactID != 0 {
			_, locked, err := m.lockContact(ctx, ts, mv.contactID)
			if err != nil || !locked {
				return err // an erased Contact's Enrollment is erased with it
			}
		}
		how := mv.leaving
		if mv.decide != nil {
			decided, err := mv.decide(ts, now)
			if err != nil {
				return err
			}
			how = decided
		}
		how, err := stillKept(ctx, ts, how)
		if err != nil {
			return err
		}
		var arrived automationstep.Due
		if more {
			var err error
			arrived, err = arrival.Arrive(next, now, arrival.Facts{
				Contact: func() (automationstep.Contact, error) { return runCalendar(ctx, ts, runID) },
				Message: awaitedBy(next, func(a automationstep.AwaitedMessage) (arrival.Heard, error) { return runHeard(ctx, ts, runID, a) }),
			})
			if err != nil {
				return err
			}
			if waits, err = m.turnAt(ctx, ts, *next); err != nil {
				return err
			}
			if err := advanceRun(ctx, ts, runID, from.step, next.ID, footing{resumeAt: arrival.DueAt(arrived), turn: waits}); err != nil {
				return err
			}
			if err := leave(ctx, ts, runID, from.step, now, how); err != nil {
				return err
			}
		} else if err := (runPosition{runID: runID, step: from.step}).completeOn(ctx, ts, m.bus, now, how); err != nil {
			return err
		}
		if !more {
			return nil
		}
		if err := reach(ctx, ts, runID, next.ID, now, arrived); err != nil {
			return err
		}
		if waits != nil {
			return nil
		}
		return m.bus.EnqueueIn(ctx, ts, stepJob(ts, runID, *next), scheduled(arrival.DueAt(arrived)))
	})
	if err != nil {
		return quiet(err)
	}
	m.fillAfter(ctx, s, waits)
	return nil
}

// end completes the Enrollment on the End it stands on (ADR 0124), the End's record stamped in
// the same transaction; one that is no longer active or no longer there stays as it is.
func (m *StepExecution) end(ctx context.Context, s *scoped.Scoped, runID int64, at place) error {
	now := m.now()
	return quiet(m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return (runPosition{runID: runID, step: at.step}).completeOn(ctx, ts, m.bus, now, leaving{})
	}))
}

type runPosition struct {
	runID int64
	step  automationstep.ID
}

// completeOn completes the Enrollment on the Step of the id, which it leaves at now as how says, in
// the transaction s is bound to. A Wait for event it leaves keeps no copy of the Event it arrived
// on, and an HTTP step keeps its status but no response body. The end clears every copy and body
// (clearKept), and no Step comes after to read them.
func (p runPosition) completeOn(ctx context.Context, s *scoped.Scoped, bus *events.Bus, now time.Time, how leaving) error {
	if err := completeRun(ctx, s, bus, p.runID, p.step, now); err != nil {
		return err
	}
	if how.path != nil && how.path.kept != nil {
		path := *how.path
		path.kept = nil
		how.path = &path
	}
	if how.response != nil {
		how.response = &responseKept{status: how.response.status, dropped: how.response.dropped}
	}
	return leave(ctx, s, p.runID, p.step, now, how)
}

// requeue queues the same step again for at.
func (m *StepExecution) requeue(ctx context.Context, s *scoped.Scoped, runID int64, step automationstep.Step, at time.Time) error {
	return m.enqueue(ctx, s, stepJob(s, runID, step), &at)
}

func (m *StepExecution) enqueue(ctx context.Context, s *scoped.Scoped, args river.JobArgs, at *time.Time) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return m.bus.EnqueueIn(ctx, ts, args, scheduled(at))
	})
}

func scheduled(at *time.Time) *river.InsertOpts {
	if at == nil {
		return nil
	}
	return &river.InsertOpts{ScheduledAt: *at}
}

// fail ends the Enrollment `failed` and returns cause for the job, or nothing when the run
// had already left `active` or the Step. A failed write is returned with the cause, never dropped. The
// end and the leaving of the Step it stood on commit in one transaction.
func (m *StepExecution) fail(ctx context.Context, s *scoped.Scoped, at runPosition, cause error) error {
	err := m.failIn(ctx, s, at, failure{})
	if stale(err) {
		return nil
	}
	if err != nil {
		return errors.Join(cause, fmt.Errorf("fail run %d: %w", at.runID, err))
	}
	return cause
}

// failIn ends the Enrollment `failed` with f in a transaction of its own, so the end and the
// leaving of the Step it stood on commit together (moved).
func (m *StepExecution) failIn(ctx context.Context, s *scoped.Scoped, at runPosition, f failure) error {
	now := m.now()
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return failRun(ctx, ts, m.bus, at, now, f)
	})
}

// quiet turns a write on an Enrollment that is gone or no longer active (an exit won while the
// step ran, or the Contact was erased) into a finished step, and returns any other error as it
// is.
func quiet(err error) error {
	if stale(err) {
		return nil
	}
	return err
}
